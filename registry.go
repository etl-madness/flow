package flowcore

import (
	"context"
	cryptorand "crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	redis "github.com/redis/go-redis/v9"

	badger "github.com/dgraph-io/badger/v4"
	_ "github.com/go-sql-driver/mysql"  // MySQL driver
	_ "github.com/lib/pq"               // PostgreSQL driver
	_ "github.com/microsoft/go-mssqldb"          // MSSQL driver
	_ "github.com/sijms/go-ora/v2"               // Pure Go Oracle driver
	_ "github.com/trinodb/trino-go-client/trino" // Trino / Presto SQL-on-Hadoop driver
	goBolt "go.etcd.io/bbolt"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/concurrency"
	_ "modernc.org/sqlite" // Pure Go SQLite driver
)

// DBHandle encapsulates an active sql.DB connection pool along with its driver name.
type DBHandle struct {
	Conn   *sql.DB // Connection pool handle
	Driver string  // Database driver name (e.g. "sqlite", "mysql")
}

// Registry is a thread-safe container that manages active database connection pools
// and dynamic pipeline environment variables.
type Registry struct {
	dbRegistry     map[string]DBHandle
	boltRegistry   map[string]*goBolt.DB       // Track active BBolt instances
	badgerRegistry map[string]*badger.DB       // Track active BadgerDB instances
	etcdRegistry   map[string]*clientv3.Client // Track active etcd client connections
	redisRegistry  map[string]*redis.Client    // Track active Redis/Valkey clients
	hdfsRegistry   map[string]HDFSStore        // Track active HDFS / WebHDFS stores
	dbMu           sync.RWMutex
	varRegistry    map[string]interface{}
	varMu          sync.RWMutex
	dirtyVars      map[string]struct{} // Tracks keys set after snapshotting
	workDir        string              // Optional confined working directory for file-backed stores
}

// NewRegistry instantiates and returns an empty Registry context.
func NewRegistry() *Registry {
	return &Registry{
		dbRegistry:     make(map[string]DBHandle),
		boltRegistry:   make(map[string]*goBolt.DB),
		badgerRegistry: make(map[string]*badger.DB),
		etcdRegistry:   make(map[string]*clientv3.Client),
		redisRegistry:  make(map[string]*redis.Client),
		hdfsRegistry:   make(map[string]HDFSStore),
		varRegistry:    make(map[string]interface{}),
		dirtyVars:      make(map[string]struct{}),
	}
}

// SetWorkDir configures a confined working directory for local file-backed databases
// and key-value stores (sqlite, bbolt, badger). An empty string disables confinement.
func (r *Registry) SetWorkDir(dir string) {
	r.dbMu.Lock()
	defer r.dbMu.Unlock()
	r.workDir = strings.TrimSpace(dir)
}

// WorkDir returns the configured working directory, or empty string if unset.
func (r *Registry) WorkDir() string {
	r.dbMu.RLock()
	defer r.dbMu.RUnlock()
	return r.workDir
}

// SetVar sets an environment variable value in a thread-safe manner.
func (r *Registry) SetVar(name string, value interface{}) {
	r.varMu.Lock()
	defer r.varMu.Unlock()
	r.varRegistry[name] = value
	if r.dirtyVars != nil {
		r.dirtyVars[name] = struct{}{}
	}
}

// SetVars sets multiple environment variables in a single lock acquisition.
func (r *Registry) SetVars(vars map[string]interface{}) {
	if len(vars) == 0 {
		return
	}
	r.varMu.Lock()
	defer r.varMu.Unlock()
	for k, v := range vars {
		r.varRegistry[k] = v
		if r.dirtyVars != nil {
			r.dirtyVars[k] = struct{}{}
		}
	}
}

// SetRowVars binds a SQL result row's columns (exact, lowercase, uppercase) and LOOP_INDEX in a single lock acquisition.
func (r *Registry) SetRowVars(cols, lowerCols, upperCols []string, vals []interface{}, loopIndex int) {
	r.varMu.Lock()
	defer r.varMu.Unlock()
	for i, col := range cols {
		var strVal string
		if vals[i] == nil {
			strVal = "NULL"
		} else if b, ok := vals[i].([]byte); ok {
			strVal = string(b)
		} else if s, ok := vals[i].(string); ok {
			strVal = s
		} else {
			strVal = fmt.Sprintf("%v", vals[i])
		}
		r.varRegistry[col] = strVal
		r.varRegistry[lowerCols[i]] = strVal
		r.varRegistry[upperCols[i]] = strVal
		if r.dirtyVars != nil {
			r.dirtyVars[col] = struct{}{}
			r.dirtyVars[lowerCols[i]] = struct{}{}
			r.dirtyVars[upperCols[i]] = struct{}{}
		}
	}
	r.varRegistry["LOOP_INDEX"] = loopIndex
	if r.dirtyVars != nil {
		r.dirtyVars["LOOP_INDEX"] = struct{}{}
	}
}

// InterpolateVars replaces {{VarName}} placeholders using a single-pass scan under a read lock
// without cloning the variable map. Returns input immediately if no "{{" is present.
func (r *Registry) InterpolateVars(input string) string {
	if !strings.Contains(input, "{{") {
		return input
	}
	r.varMu.RLock()
	defer r.varMu.RUnlock()
	return interpolateVars(input, r.varRegistry)
}

// GetVar retrieves an environment variable's raw interface value in a thread-safe manner.
func (r *Registry) GetVar(name string) interface{} {
	r.varMu.RLock()
	defer r.varMu.RUnlock()
	return r.varRegistry[name]
}

// GetVarString retrieves a variable and returns its value formatted as a string.
func (r *Registry) GetVarString(name string) string {
	val := r.GetVar(name)
	if val == nil {
		return ""
	}
	if v, ok := val.(string); ok {
		return v
	}
	return fmt.Sprintf("%v", val)
}

// GetVarInt retrieves a variable and returns its value as an integer (parsing strings if necessary).
func (r *Registry) GetVarInt(name string) int {
	val := r.GetVar(name)
	if val == nil {
		return 0
	}
	switch v := val.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return 0
}

func (r *Registry) GetVarBool(name string) bool {
	val := r.GetVar(name)
	if val == nil {
		return false
	}
	if v, ok := val.(bool); ok {
		return v
	}
	if str, ok := val.(string); ok {
		if b, err := strconv.ParseBool(str); err == nil {
			return b
		}
	}
	return false
}

func (r *Registry) GetVarFloat(name string) float64 {
	val := r.GetVar(name)
	if val == nil {
		return 0.0
	}
	switch v := val.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		if f, err := r.parseFloat(v); err == nil {
			return f
		}
	}
	return 0.0
}

func (r *Registry) parseFloat(val string) (float64, error) {
	return strconv.ParseFloat(val, 64)
}

// GetDB returns the direct sql.DB pointer for the requested database name, if registered.
func (r *Registry) GetDB(name string) (*sql.DB, error) {
	r.dbMu.RLock()
	defer r.dbMu.RUnlock()

	handle, ok := r.dbRegistry[name]
	if !ok {
		return nil, fmt.Errorf("database connection '%s' not registered", name)
	}
	return handle.Conn, nil
}

// GetDBHandle returns the DBHandle wrapper (containing sql.DB and Driver name) for the database.
func (r *Registry) GetDBHandle(name string) (DBHandle, error) {
	r.dbMu.RLock()
	defer r.dbMu.RUnlock()

	handle, ok := r.dbRegistry[name]
	if !ok {
		return DBHandle{}, fmt.Errorf("database connection '%s' not registered", name)
	}
	return handle, nil
}

// InitVariables registers and parses multiple environment variables based on type configuration.
func (r *Registry) InitVariables(configs []VariableConfig) error {
	r.varMu.Lock()
	defer r.varMu.Unlock()

	for _, cfg := range configs {
		switch cfg.Type {
		case "int", "integer":
			val, err := strconv.Atoi(cfg.Value)
			if err != nil {
				return fmt.Errorf("invalid int value '%s' for variable '%s'", cfg.Value, cfg.Name)
			}
			r.varRegistry[cfg.Name] = val
		case "bool", "boolean":
			val, err := strconv.ParseBool(cfg.Value)
			if err != nil {
				return fmt.Errorf("invalid bool value '%s' for variable '%s'", cfg.Value, cfg.Name)
			}
			r.varRegistry[cfg.Name] = val
		case "float", "double", "float64":
			val, err := r.parseFloat(cfg.Value)
			if err != nil {
				return fmt.Errorf("invalid float value '%s' for variable '%s'", cfg.Value, cfg.Name)
			}
			r.varRegistry[cfg.Name] = val
		default:
			r.varRegistry[cfg.Name] = cfg.Value
		}
	}
	return nil
}

const (
	defaultDBMaxOpenConns = 25
	defaultDBMaxIdleConns = 10
	defaultDBConnMaxLife  = 5 * time.Minute
	defaultDBConnMaxIdle  = 2 * time.Minute
)

func resolveDatabasePoolSettings(cfg DatabaseConfig) (maxOpenConns, maxIdleConns int, connMaxLifetime, connMaxIdleTime time.Duration) {
	maxOpenConns = defaultDBMaxOpenConns
	maxIdleConns = defaultDBMaxIdleConns
	connMaxLifetime = defaultDBConnMaxLife
	connMaxIdleTime = defaultDBConnMaxIdle

	switch strings.ToLower(strings.TrimSpace(cfg.Workload)) {
	case "bulk":
		maxOpenConns = 50
		maxIdleConns = 25
		connMaxLifetime = 30 * time.Minute
		connMaxIdleTime = 10 * time.Minute
	case "analytics":
		maxOpenConns = 15
		maxIdleConns = 8
		connMaxLifetime = 30 * time.Minute
		connMaxIdleTime = 10 * time.Minute
	case "hadoop", "warehouse":
		maxOpenConns = 10
		maxIdleConns = 5
		connMaxLifetime = 45 * time.Minute
		connMaxIdleTime = 15 * time.Minute
	case "batch":
		maxOpenConns = 20
		maxIdleConns = 10
		connMaxLifetime = 15 * time.Minute
		connMaxIdleTime = 5 * time.Minute
	case "oltp", "":
		// Uses defaultDB* constants
	}

	if cfg.MaxOpenConns > 0 {
		maxOpenConns = cfg.MaxOpenConns
	}
	if cfg.MaxIdleConns > 0 {
		maxIdleConns = cfg.MaxIdleConns
	}
	if maxIdleConns > maxOpenConns {
		maxIdleConns = maxOpenConns
	}
	if cfg.ConnMaxLifetime > 0 {
		connMaxLifetime = cfg.ConnMaxLifetime
	}
	if cfg.ConnMaxIdleTime > 0 {
		connMaxIdleTime = cfg.ConnMaxIdleTime
	}
	if connMaxIdleTime > connMaxLifetime {
		connMaxIdleTime = connMaxLifetime
	}
	return maxOpenConns, maxIdleConns, connMaxLifetime, connMaxIdleTime
}

func applyDatabasePoolSettings(dbConn *sql.DB, cfg DatabaseConfig) {
	maxOpenConns, maxIdleConns, connMaxLifetime, connMaxIdleTime := resolveDatabasePoolSettings(cfg)

	dbConn.SetMaxOpenConns(maxOpenConns)
	dbConn.SetMaxIdleConns(maxIdleConns)
	dbConn.SetConnMaxLifetime(connMaxLifetime)
	dbConn.SetConnMaxIdleTime(connMaxIdleTime)
}

// InitDatabases opens connection pools for all supplied DatabaseConfigs with variable interpolation in connection strings.
func (r *Registry) InitDatabases(configs []DatabaseConfig) error {
	return r.InitDatabasesWithContext(context.Background(), configs)
}

// InitDatabasesWithContext opens connection pools using the supplied context for cancellation and timeouts.
// On partial failure, any databases opened during the invocation are automatically rolled back/closed.
func (r *Registry) InitDatabasesWithContext(ctx context.Context, configs []DatabaseConfig) error {
	r.dbMu.Lock()
	defer r.dbMu.Unlock()

	r.varMu.RLock()
	defer r.varMu.RUnlock()

	var openedBolt []string
	var openedBadger []string
	var openedEtcd []string
	var openedRedis []string
	var openedHDFS []string
	var openedSQL []string

	cleanupOpened := func() {
		for _, name := range openedBolt {
			if db, ok := r.boltRegistry[name]; ok {
				_ = db.Close()
				delete(r.boltRegistry, name)
			}
		}
		for _, name := range openedBadger {
			if db, ok := r.badgerRegistry[name]; ok {
				_ = db.Close()
				delete(r.badgerRegistry, name)
			}
		}
		for _, name := range openedEtcd {
			if cli, ok := r.etcdRegistry[name]; ok {
				_ = cli.Close()
				delete(r.etcdRegistry, name)
			}
		}
		for _, name := range openedRedis {
			if cli, ok := r.redisRegistry[name]; ok {
				_ = cli.Close()
				delete(r.redisRegistry, name)
			}
		}
		for _, name := range openedHDFS {
			if st, ok := r.hdfsRegistry[name]; ok {
				_ = st.Close()
				delete(r.hdfsRegistry, name)
			}
		}
		for _, name := range openedSQL {
			if h, ok := r.dbRegistry[name]; ok {
				_ = h.Conn.Close()
				delete(r.dbRegistry, name)
			}
		}
	}

	for _, cfg := range configs {
		if err := ctx.Err(); err != nil {
			cleanupOpened()
			return err
		}

		connStr := interpolateVars(cfg.ConnectionString, r.varRegistry)

		driverName := strings.ToLower(cfg.Driver)

		if driverName == "bbolt" || driverName == "bolt" {
			resolvedConnStr, pathErr := resolveLocalDBDSN(r.workDir, driverName, connStr)
			if pathErr != nil {
				cleanupOpened()
				return fmt.Errorf("invalid bbolt database path for '%s': %w", cfg.Name, pathErr)
			}
			connStr = resolvedConnStr

			// Ensure path directory exists
			dir := filepath.Dir(connStr)
			if dir != "" && dir != "." {
				if err := os.MkdirAll(dir, 0755); err != nil {
					cleanupOpened()
					return fmt.Errorf("failed to create directory for bbolt db '%s': %w", cfg.Name, err)
				}
			}

			db, err := goBolt.Open(connStr, 0600, &goBolt.Options{Timeout: 2 * time.Second})
			if err != nil {
				cleanupOpened()
				return fmt.Errorf("failed to open bbolt database '%s' at path '%s': %w", cfg.Name, connStr, err)
			}
			r.boltRegistry[cfg.Name] = db
			openedBolt = append(openedBolt, cfg.Name)
			continue
		}
		if driverName == "badger" || driverName == "badgerdb" {
			resolvedConnStr, pathErr := resolveLocalDBDSN(r.workDir, driverName, connStr)
			if pathErr != nil {
				cleanupOpened()
				return fmt.Errorf("invalid badger database path for '%s': %w", cfg.Name, pathErr)
			}
			connStr = resolvedConnStr

			// Badger stores data inside a directory
			if err := os.MkdirAll(connStr, 0755); err != nil {
				cleanupOpened()
				return fmt.Errorf("failed to create directory for badger db '%s': %w", cfg.Name, err)
			}

			// Open BadgerDB with standard options (suppress verbose logger)
			opts := badger.DefaultOptions(connStr).WithLogger(nil)
			db, err := badger.Open(opts)
			if err != nil {
				cleanupOpened()
				return fmt.Errorf("failed to open badger database '%s' at path '%s': %w", cfg.Name, connStr, err)
			}
			r.badgerRegistry[cfg.Name] = db
			openedBadger = append(openedBadger, cfg.Name)
			continue
		}
		if driverName == "etcd" || driverName == "etcdv3" {
			endpoints := strings.Split(connStr, ",")
			for i, ep := range endpoints {
				endpoints[i] = strings.TrimSpace(ep)
			}
			cli, err := clientv3.New(clientv3.Config{
				Endpoints:   endpoints,
				DialTimeout: 5 * time.Second,
			})
			if err != nil {
				cleanupOpened()
				return fmt.Errorf("failed to connect to etcd database '%s' at '%s': %w", cfg.Name, connStr, err)
			}
			r.etcdRegistry[cfg.Name] = cli
			openedEtcd = append(openedEtcd, cfg.Name)
			continue
		}
		if driverName == "redis" || driverName == "valkey" {
			var opts *redis.Options
			var err error

			if strings.HasPrefix(connStr, "redis://") || strings.HasPrefix(connStr, "rediss://") {
				opts, err = redis.ParseURL(connStr)
				if err != nil {
					cleanupOpened()
					return fmt.Errorf("invalid redis connection url for '%s': %w", cfg.Name, err)
				}
			} else {
				opts = &redis.Options{
					Addr: connStr,
				}
			}

			client := redis.NewClient(opts)

			// Create scoped context and call cancel() explicitly right after Ping (no defer in loop)
			pingCtx, pingCancel := context.WithTimeout(ctx, 3*time.Second)
			pingErr := client.Ping(pingCtx).Err()
			pingCancel() // Explicitly release timer resources immediately

			if pingErr != nil {
				_ = client.Close() // Prevent connection leak on ping failure
				cleanupOpened()
				return fmt.Errorf("failed to ping redis database '%s' at '%s': %w", cfg.Name, connStr, pingErr)
			}

			r.redisRegistry[cfg.Name] = client
			openedRedis = append(openedRedis, cfg.Name)
			continue
		}
		if driverName == "hdfs" {
			store, err := OpenNativeHDFS(connStr)
			if err != nil {
				cleanupOpened()
				return fmt.Errorf("failed to open hdfs store '%s': %w", cfg.Name, err)
			}
			r.hdfsRegistry[cfg.Name] = store
			openedHDFS = append(openedHDFS, cfg.Name)
			continue
		}
		if driverName == "webhdfs" || driverName == "swebhdfs" || driverName == "httpfs" {
			store, err := OpenWebHDFS(connStr)
			if err != nil {
				cleanupOpened()
				return fmt.Errorf("failed to open webhdfs store '%s': %w", cfg.Name, err)
			}
			r.hdfsRegistry[cfg.Name] = store
			openedHDFS = append(openedHDFS, cfg.Name)
			continue
		}
		if driverName == "" {
			driverName = "sqlserver"
		}
		if driverName == "sqlite" || driverName == "sqlite3" {
			resolvedConnStr, pathErr := resolveLocalDBDSN(r.workDir, driverName, connStr)
			if pathErr != nil {
				cleanupOpened()
				return fmt.Errorf("invalid sqlite database path for '%s': %w", cfg.Name, pathErr)
			}
			connStr = resolvedConnStr
		}

		dbConn, err := sql.Open(driverName, connStr)
		if err != nil {
			cleanupOpened()
			return fmt.Errorf("failed to open database '%s' (%s): %w", cfg.Name, driverName, err)
		}

		applyDatabasePoolSettings(dbConn, cfg)

		r.dbRegistry[cfg.Name] = DBHandle{
			Conn:   dbConn,
			Driver: driverName,
		}
		openedSQL = append(openedSQL, cfg.Name)
	}
	return nil
}

// CloseDatabases closes all open database connections tracked inside the registry and removes them.
func (r *Registry) CloseDatabases() {
	r.dbMu.Lock()
	defer r.dbMu.Unlock()
	for name, db := range r.boltRegistry {
		db.Close()
		delete(r.boltRegistry, name)
	}

	for name, db := range r.badgerRegistry {
		db.Close()
		delete(r.badgerRegistry, name)
	}
	for name, cli := range r.etcdRegistry {
		_ = cli.Close()
		delete(r.etcdRegistry, name)
	}
	for name, cli := range r.redisRegistry {
		_ = cli.Close()
		delete(r.redisRegistry, name)
	}
	for name, st := range r.hdfsRegistry {
		_ = st.Close()
		delete(r.hdfsRegistry, name)
	}

	for name, handle := range r.dbRegistry {
		handle.Conn.Close()
		delete(r.dbRegistry, name)
	}
}

func (r *Registry) GetBadgerDB(name string) (*badger.DB, error) {
	r.dbMu.RLock()
	defer r.dbMu.RUnlock()
	db, ok := r.badgerRegistry[name]
	if !ok {
		return nil, fmt.Errorf("badger database connection '%s' not registered", name)
	}
	return db, nil
}

func (r *Registry) GetBoltDB(name string) (*goBolt.DB, error) {
	r.dbMu.RLock()
	defer r.dbMu.RUnlock()
	db, ok := r.boltRegistry[name]
	if !ok {
		return nil, fmt.Errorf("bbolt database connection '%s' not registered", name)
	}
	return db, nil
}

// CopyVariables creates and returns a thread-safe snapshot map of all current environment variables.
func (r *Registry) CopyVariables() map[string]interface{} {
	r.varMu.RLock()
	defer r.varMu.RUnlock()
	copyMap := make(map[string]interface{}, len(r.varRegistry))
	for k, v := range r.varRegistry {
		copyMap[k] = v
	}
	return copyMap
}

// GetVarTime retrieves a variable and returns its value as time.Time (parsing string dates if necessary).
func (r *Registry) GetVarTime(name string) time.Time {
	val := r.GetVar(name)
	if val == nil {
		return time.Time{}
	}
	if t, ok := val.(time.Time); ok {
		return t
	}
	if str, ok := val.(string); ok {
		str = strings.TrimSpace(str)
		if str == "" {
			return time.Time{}
		}

		// Common SQL, ISO, and standard date/time layouts
		layouts := []string{
			"2006-01-02 15:04:05",
			"2006-01-02 15:04:05.999",
			"2006-01-02 15:04:05.999999",
			time.RFC3339,
			"2006-01-02T15:04:05",
			"2006-01-02",
		}

		for _, layout := range layouts {
			if t, err := time.Parse(layout, str); err == nil {
				return t
			}
		}
	}
	return time.Time{}
}

// MergeVariables copies variable key-value pairs into the parent registry.
func (r *Registry) MergeVariables(src map[string]interface{}) {
	r.varMu.Lock()
	defer r.varMu.Unlock()
	for k, v := range src {
		r.varRegistry[k] = v
	}
}

// Snapshot returns a new Registry instance with isolated variable storage
// while sharing the underlying database connection handles.
func (r *Registry) Snapshot() *Registry {
	r.dbMu.RLock()
	r.varMu.RLock()
	defer r.dbMu.RUnlock()
	defer r.varMu.RUnlock()

	varsCopy := make(map[string]interface{}, len(r.varRegistry))
	for k, v := range r.varRegistry {
		varsCopy[k] = v
	}

	dbCopy := make(map[string]DBHandle, len(r.dbRegistry))
	for k, v := range r.dbRegistry {
		dbCopy[k] = v
	}
	boltCopy := make(map[string]*goBolt.DB, len(r.boltRegistry))
	for k, v := range r.boltRegistry {
		boltCopy[k] = v
	}
	badgerCopy := make(map[string]*badger.DB, len(r.badgerRegistry))
	for k, v := range r.badgerRegistry {
		badgerCopy[k] = v
	}
	etcdCopy := make(map[string]*clientv3.Client, len(r.etcdRegistry))
	for k, v := range r.etcdRegistry {
		etcdCopy[k] = v
	}
	redisCopy := make(map[string]*redis.Client, len(r.redisRegistry))
	for k, v := range r.redisRegistry {
		redisCopy[k] = v
	}
	hdfsCopy := make(map[string]HDFSStore, len(r.hdfsRegistry))
	for k, v := range r.hdfsRegistry {
		hdfsCopy[k] = v
	}

	return &Registry{
		dbRegistry:     dbCopy,
		boltRegistry:   boltCopy,
		badgerRegistry: badgerCopy,
		etcdRegistry:   etcdCopy,
		redisRegistry:  redisCopy,
		hdfsRegistry:   hdfsCopy,
		varRegistry:    varsCopy,
		dirtyVars:      make(map[string]struct{}),
	}
}

// RegisterHDFS registers an HDFSStore (native HDFS or WebHDFS) under the given name.
func (r *Registry) RegisterHDFS(name string, store HDFSStore) {
	r.dbMu.Lock()
	defer r.dbMu.Unlock()
	if r.hdfsRegistry == nil {
		r.hdfsRegistry = make(map[string]HDFSStore)
	}
	r.hdfsRegistry[name] = store
}

// GetHDFS returns the registered HDFSStore for name.
func (r *Registry) GetHDFS(name string) (HDFSStore, error) {
	r.dbMu.RLock()
	defer r.dbMu.RUnlock()
	st, ok := r.hdfsRegistry[name]
	if !ok {
		return nil, fmt.Errorf("hdfs store '%s' not registered", name)
	}
	return st, nil
}

func (r *Registry) GetEtcdDB(name string) (*clientv3.Client, error) {
	r.dbMu.RLock()
	defer r.dbMu.RUnlock()
	cli, ok := r.etcdRegistry[name]
	if !ok {
		return nil, fmt.Errorf("etcd database connection '%s' not registered", name)
	}
	return cli, nil
}

func (r *Registry) GetRedisDB(name string) (*redis.Client, error) {
	r.dbMu.RLock()
	defer r.dbMu.RUnlock()
	cli, ok := r.redisRegistry[name]
	if !ok {
		return nil, fmt.Errorf("redis database connection '%s' not registered", name)
	}
	return cli, nil
}

// ErrLockBusy is returned by AcquireLock when the requested distributed lock is currently held.
var ErrLockBusy = errors.New("distributed lock is already held")

var redisUnlockScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("DEL", KEYS[1])
else
	return 0
end
`)

func newLockToken() string {
	b := make([]byte, 16)
	if _, err := cryptorand.Read(b); err != nil {
		return fmt.Sprintf("owner-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func hashLockKey64(key string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	return int64(h.Sum64())
}

// AcquireLock acquires a distributed mutual-exclusion lock on the named registered
// database (Redis, etcd, Postgres, MSSQL, MySQL/MariaDB, SQLite, or Oracle).
// Returns a release function that must be called to free the lock, or ErrLockBusy
// if the lock is currently held by another owner.
func (r *Registry) AcquireLock(ctx context.Context, dbName, lockKey string, ttl time.Duration) (func() error, error) {
	lockKey = strings.TrimSpace(lockKey)
	if lockKey == "" {
		return nil, fmt.Errorf("lock key cannot be empty")
	}
	if ttl <= 0 {
		ttl = 30 * time.Second
	}

	// 1. Redis / Valkey: SET key token NX PX ttl + atomic Lua compare-and-delete
	if redisClient, err := r.GetRedisDB(dbName); err == nil {
		token := newLockToken()
		redisKey := "flow_lock:" + lockKey
		ok, setErr := redisClient.SetNX(ctx, redisKey, token, ttl).Result()
		if setErr != nil {
			return nil, fmt.Errorf("redis lock acquire error: %w", setErr)
		}
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrLockBusy, lockKey)
		}
		return func() error {
			relCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			return redisUnlockScript.Run(relCtx, redisClient, []string{redisKey}, token).Err()
		}, nil
	}

	// 2. etcd: concurrency.NewSession + concurrency.NewMutex
	if etcdClient, err := r.GetEtcdDB(dbName); err == nil {
		ttlSec := int(ttl.Seconds())
		if ttlSec < 1 {
			ttlSec = 1
		}
		sess, sErr := concurrency.NewSession(etcdClient, concurrency.WithTTL(ttlSec))
		if sErr != nil {
			return nil, fmt.Errorf("etcd lock session error: %w", sErr)
		}
		mu := concurrency.NewMutex(sess, "/flow_locks/"+lockKey)
		if lErr := mu.TryLock(ctx); lErr != nil {
			_ = sess.Close()
			if errors.Is(lErr, concurrency.ErrLocked) {
				return nil, fmt.Errorf("%w: %s", ErrLockBusy, lockKey)
			}
			return nil, fmt.Errorf("etcd lock acquire error: %w", lErr)
		}
		return func() error {
			relCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			uErr := mu.Unlock(relCtx)
			cErr := sess.Close()
			if uErr != nil {
				return uErr
			}
			return cErr
		}, nil
	}

	// 3. SQL databases
	handle, err := r.GetDBHandle(dbName)
	if err != nil {
		return nil, fmt.Errorf("lock database '%s' not registered", dbName)
	}
	driver := strings.ToLower(strings.TrimSpace(handle.Driver))

	switch driver {
	case "postgres", "postgresql", "pgx", "pq":
		conn, cErr := handle.Conn.Conn(ctx)
		if cErr != nil {
			return nil, fmt.Errorf("postgres lock connection error: %w", cErr)
		}
		lockID := hashLockKey64(lockKey)
		var acquired bool
		if qErr := conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock($1)", lockID).Scan(&acquired); qErr != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("postgres advisory lock error: %w", qErr)
		}
		if !acquired {
			_ = conn.Close()
			return nil, fmt.Errorf("%w: %s", ErrLockBusy, lockKey)
		}
		return func() error {
			relCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, uErr := conn.ExecContext(relCtx, "SELECT pg_advisory_unlock($1)", lockID)
			cErr := conn.Close()
			if uErr != nil {
				return uErr
			}
			return cErr
		}, nil

	case "sqlserver", "mssql", "azuresql", "azuread":
		conn, cErr := handle.Conn.Conn(ctx)
		if cErr != nil {
			return nil, fmt.Errorf("mssql lock connection error: %w", cErr)
		}
		var result int
		qErr := conn.QueryRowContext(ctx,
			"DECLARE @rc INT; EXEC @rc = sp_getapplock @Resource = @p1, @LockMode = 'Exclusive', @LockOwner = 'Session', @LockTimeout = 0; SELECT @rc;",
			lockKey,
		).Scan(&result)
		if qErr != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("mssql applock acquire error: %w", qErr)
		}
		if result < 0 {
			_ = conn.Close()
			return nil, fmt.Errorf("%w: %s", ErrLockBusy, lockKey)
		}
		return func() error {
			relCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, uErr := conn.ExecContext(relCtx,
				"EXEC sp_releaseapplock @Resource = @p1, @LockOwner = 'Session';",
				lockKey,
			)
			cErr := conn.Close()
			if uErr != nil {
				return uErr
			}
			return cErr
		}, nil

	case "mysql", "mariadb":
		conn, cErr := handle.Conn.Conn(ctx)
		if cErr != nil {
			return nil, fmt.Errorf("mysql lock connection error: %w", cErr)
		}
		var acquired sql.NullInt64
		if qErr := conn.QueryRowContext(ctx, "SELECT GET_LOCK(?, 0)", lockKey).Scan(&acquired); qErr != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("mysql GET_LOCK error: %w", qErr)
		}
		if !acquired.Valid || acquired.Int64 != 1 {
			_ = conn.Close()
			return nil, fmt.Errorf("%w: %s", ErrLockBusy, lockKey)
		}
		return func() error {
			relCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, uErr := conn.ExecContext(relCtx, "SELECT RELEASE_LOCK(?)", lockKey)
			cErr := conn.Close()
			if uErr != nil {
				return uErr
			}
			return cErr
		}, nil

	default:
		// SQLite / Oracle transactional lease table (flow_locks)
		lockTable := DefaultTableConfig().Resolve(driver, DefaultTableLocks)
		if driver == "sqlite" || driver == "sqlite3" {
			createSQL := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
				lock_key TEXT PRIMARY KEY,
				owner_id TEXT NOT NULL,
				acquired_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				expires_at DATETIME NOT NULL
			)`, lockTable)
			if _, err := handle.Conn.ExecContext(ctx, createSQL); err != nil {
				return nil, fmt.Errorf("failed ensuring lock table '%s': %w", lockTable, err)
			}
		}

		token := newLockToken()
		now := time.Now().UTC()
		expiresAt := now.Add(ttl)

		tx, txErr := handle.Conn.BeginTx(ctx, nil)
		if txErr != nil {
			return nil, fmt.Errorf("lock transaction begin error: %w", txErr)
		}
		defer func() { _ = tx.Rollback() }()

		isOracle := driver == "oracle" || driver == "ora" || driver == "godror" || driver == "go-ora"
		var delSQL, insSQL, relSQL string
		if isOracle {
			delSQL = fmt.Sprintf("DELETE FROM %s WHERE lock_key = :1 AND expires_at <= :2", lockTable)
			insSQL = fmt.Sprintf("INSERT INTO %s (lock_key, owner_id, acquired_at, expires_at) VALUES (:1, :2, :3, :4)", lockTable)
			relSQL = fmt.Sprintf("DELETE FROM %s WHERE lock_key = :1 AND owner_id = :2", lockTable)
		} else {
			delSQL = fmt.Sprintf("DELETE FROM %s WHERE lock_key = ? AND expires_at <= ?", lockTable)
			insSQL = fmt.Sprintf("INSERT INTO %s (lock_key, owner_id, acquired_at, expires_at) VALUES (?, ?, ?, ?)", lockTable)
			relSQL = fmt.Sprintf("DELETE FROM %s WHERE lock_key = ? AND owner_id = ?", lockTable)
		}

		if _, err := tx.ExecContext(ctx, delSQL, lockKey, now); err != nil {
			return nil, fmt.Errorf("lock lease cleanup error: %w", err)
		}
		if _, err := tx.ExecContext(ctx, insSQL, lockKey, token, now, expiresAt); err != nil {
			return nil, fmt.Errorf("%w: %s", ErrLockBusy, lockKey)
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("lock lease commit error: %w", err)
		}

		return func() error {
			relCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, err := handle.Conn.ExecContext(relCtx, relSQL, lockKey, token)
			return err
		}, nil
	}
}
