package flowcore

import (
	"context"
	"crypto/tls"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/beltran/gohive"
)

func init() {
	drv := &hiveSQLDriver{}
	for _, name := range []string{"hive", "hive2", "impala", "sparksql"} {
		sql.Register(name, drv)
	}
}

type hiveDSNConfig struct {
	Host        string
	Port        int
	Database    string
	User        string
	Password    string
	Auth        string
	Service     string
	Transport   string
	HTTPPath    string
	UseTLS      bool
	TLSInsecure bool
	FetchSize   int64
	HiveConf    map[string]string
}

func parseHiveDSN(raw string) (hiveDSNConfig, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return hiveDSNConfig{}, fmt.Errorf("hive DSN cannot be empty")
	}
	if !strings.Contains(s, "://") {
		s = "hive://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return hiveDSNConfig{}, fmt.Errorf("invalid hive DSN: %w", err)
	}

	host := u.Hostname()
	if host == "" {
		return hiveDSNConfig{}, fmt.Errorf("hive DSN missing host")
	}
	port := 10000
	if p := u.Port(); p != "" {
		parsedPort, pErr := strconv.Atoi(p)
		if pErr != nil || parsedPort <= 0 {
			return hiveDSNConfig{}, fmt.Errorf("invalid hive port %q", p)
		}
		port = parsedPort
	}

	cfg := hiveDSNConfig{
		Host:      host,
		Port:      port,
		Database:  strings.TrimPrefix(u.Path, "/"),
		Auth:      "NOSASL",
		Service:   "hive",
		Transport: "binary",
		HTTPPath:  "cliservice",
		FetchSize: 1000,
		HiveConf:  make(map[string]string),
	}
	if cfg.Database == "" {
		cfg.Database = "default"
	}
	if u.User != nil {
		cfg.User = u.User.Username()
		cfg.Password, _ = u.User.Password()
		if cfg.User != "" && cfg.Password != "" {
			cfg.Auth = "PLAIN"
		}
	}

	q := u.Query()
	if v := strings.TrimSpace(q.Get("auth")); v != "" {
		cfg.Auth = strings.ToUpper(v)
	}
	if v := strings.TrimSpace(q.Get("service")); v != "" {
		cfg.Service = v
	}
	if v := strings.TrimSpace(q.Get("transport")); v != "" {
		cfg.Transport = strings.ToLower(v)
	}
	if v := strings.TrimSpace(q.Get("http_path")); v != "" {
		cfg.HTTPPath = v
	}
	if strings.EqualFold(q.Get("tls"), "true") || strings.EqualFold(q.Get("ssl"), "true") {
		cfg.UseTLS = true
	}
	if strings.EqualFold(q.Get("tls_insecure_skip_verify"), "true") {
		cfg.TLSInsecure = true
		cfg.UseTLS = true
	}
	if v := strings.TrimSpace(q.Get("fetch_size")); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			cfg.FetchSize = n
		}
	}
	for k, vals := range q {
		if strings.HasPrefix(k, "hiveconf.") && len(vals) > 0 {
			cfg.HiveConf[strings.TrimPrefix(k, "hiveconf.")] = vals[0]
		}
	}
	return cfg, nil
}

type hiveSQLDriver struct{}

func (d *hiveSQLDriver) Open(dsn string) (driver.Conn, error) {
	cfg, err := parseHiveDSN(dsn)
	if err != nil {
		return nil, err
	}
	connCfg := gohive.NewConnectConfiguration()
	connCfg.Username = cfg.User
	connCfg.Password = cfg.Password
	connCfg.Database = cfg.Database
	connCfg.Service = cfg.Service
	connCfg.TransportMode = cfg.Transport
	connCfg.HTTPPath = cfg.HTTPPath
	connCfg.FetchSize = cfg.FetchSize
	if len(cfg.HiveConf) > 0 {
		connCfg.HiveConfiguration = cfg.HiveConf
	}
	if cfg.UseTLS {
		connCfg.TLSConfig = &tls.Config{InsecureSkipVerify: cfg.TLSInsecure} // #nosec G402 -- explicit operator opt-in
	}

	conn, err := gohive.Connect(cfg.Host, cfg.Port, cfg.Auth, connCfg)
	if err != nil {
		return nil, fmt.Errorf("hive connect to %s failed: %w", net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)), err)
	}
	return &hiveSQLConn{conn: conn}, nil
}

type hiveSQLConn struct {
	conn *gohive.Connection
}

func (c *hiveSQLConn) Prepare(query string) (driver.Stmt, error) {
	return &hiveSQLStmt{conn: c, query: query}, nil
}

func (c *hiveSQLConn) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *hiveSQLConn) Begin() (driver.Tx, error) {
	return nil, fmt.Errorf("hive driver does not support multi-statement SQL transactions")
}

func (c *hiveSQLConn) Ping(ctx context.Context) error {
	cur := c.conn.Cursor()
	defer cur.Close()
	cur.Exec(ctx, "SELECT 1")
	return cur.Err
}

func interpolateHiveParams(query string, args []driver.NamedValue) string {
	if len(args) == 0 {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + len(args)*8)
	argIdx := 0
	inSingle := false
	for i := 0; i < len(query); i++ {
		ch := query[i]
		if ch == '\'' {
			inSingle = !inSingle
			b.WriteByte(ch)
			continue
		}
		if !inSingle && ch == '?' && argIdx < len(args) {
			b.WriteString(formatHiveLiteral(args[argIdx].Value))
			argIdx++
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func formatHiveLiteral(v any) string {
	if v == nil {
		return "NULL"
	}
	switch val := v.(type) {
	case int64:
		return strconv.FormatInt(val, 10)
	case float64:
		return strconv.FormatFloat(val, 'g', -1, 64)
	case bool:
		if val {
			return "TRUE"
		}
		return "FALSE"
	case []byte:
		return "'" + strings.ReplaceAll(string(val), "'", "\\'") + "'"
	case string:
		return "'" + strings.ReplaceAll(val, "'", "\\'") + "'"
	default:
		return "'" + strings.ReplaceAll(fmt.Sprintf("%v", val), "'", "\\'") + "'"
	}
}

func (c *hiveSQLConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	cur := c.conn.Cursor()
	defer cur.Close()
	cur.Exec(ctx, interpolateHiveParams(query, args))
	if cur.Err != nil {
		return nil, cur.Err
	}
	return driver.RowsAffected(0), nil
}

func (c *hiveSQLConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	cur := c.conn.Cursor()
	cur.Exec(ctx, interpolateHiveParams(query, args))
	if cur.Err != nil {
		cur.Close()
		return nil, cur.Err
	}
	desc := cur.Description()
	cols := make([]string, len(desc))
	for i, d := range desc {
		if len(d) > 0 {
			cols[i] = d[0]
		}
	}
	return &hiveSQLRows{ctx: ctx, cur: cur, cols: cols}, nil
}

type hiveSQLStmt struct {
	conn  *hiveSQLConn
	query string
}

func (s *hiveSQLStmt) Close() error  { return nil }
func (s *hiveSQLStmt) NumInput() int { return -1 }
func (s *hiveSQLStmt) Exec(args []driver.Value) (driver.Result, error) {
	named := make([]driver.NamedValue, len(args))
	for i, a := range args {
		named[i] = driver.NamedValue{Ordinal: i + 1, Value: a}
	}
	return s.conn.ExecContext(context.Background(), s.query, named)
}
func (s *hiveSQLStmt) Query(args []driver.Value) (driver.Rows, error) {
	named := make([]driver.NamedValue, len(args))
	for i, a := range args {
		named[i] = driver.NamedValue{Ordinal: i + 1, Value: a}
	}
	return s.conn.QueryContext(context.Background(), s.query, named)
}

type hiveSQLRows struct {
	ctx  context.Context
	cur  *gohive.Cursor
	cols []string
}

func (r *hiveSQLRows) Columns() []string { return r.cols }

func (r *hiveSQLRows) Close() error {
	if r.cur != nil {
		r.cur.Close()
	}
	return nil
}

func (r *hiveSQLRows) Next(dest []driver.Value) error {
	if !r.cur.HasMore(r.ctx) {
		if r.cur.Err != nil {
			return r.cur.Err
		}
		return io.EOF
	}
	rowMap := r.cur.RowMap(r.ctx)
	if r.cur.Err != nil {
		return r.cur.Err
	}
	for i, col := range r.cols {
		if i < len(dest) {
			dest[i] = rowMap[col]
		}
	}
	return nil
}
