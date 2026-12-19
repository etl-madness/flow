package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/etl-madness/flowcore"
)

// stubSQLDriver is a lightweight in-memory database/sql/driver for testing
// dialect-specific session identity queries and column metadata detection.
type stubSQLDriver struct{}

type stubSQLState struct {
	mu         sync.Mutex
	queryFunc  func(query string) ([]string, [][]driver.Value, error)
	execErr    error
	colTypeMap map[string]string
	colLenMap  map[string]int64
}

var (
	stubDriverOnce sync.Once
	stubState      = &stubSQLState{}
)

func registerStubSQLDriver() {
	stubDriverOnce.Do(func() {
		sql.Register("flow_test_stub", &stubSQLDriver{})
	})
}

func (d *stubSQLDriver) Open(_ string) (driver.Conn, error) {
	return &stubSQLConn{}, nil
}

type stubSQLConn struct{}

func (c *stubSQLConn) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *stubSQLConn) Close() error              { return nil }
func (c *stubSQLConn) Begin() (driver.Tx, error) { return nil, errors.New("not implemented") }

func (c *stubSQLConn) ExecContext(_ context.Context, _ string, _ []driver.NamedValue) (driver.Result, error) {
	stubState.mu.Lock()
	err := stubState.execErr
	stubState.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return driver.RowsAffected(1), nil
}

func (c *stubSQLConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	stubState.mu.Lock()
	fn := stubState.queryFunc
	typeMap := stubState.colTypeMap
	lenMap := stubState.colLenMap
	stubState.mu.Unlock()
	if fn == nil {
		return nil, errors.New("no query handler")
	}
	cols, rows, err := fn(query)
	if err != nil {
		return nil, err
	}
	return &stubSQLRows{cols: cols, rows: rows, typeMap: typeMap, lenMap: lenMap}, nil
}

type stubSQLRows struct {
	cols    []string
	rows    [][]driver.Value
	idx     int
	typeMap map[string]string
	lenMap  map[string]int64
}

func (r *stubSQLRows) Columns() []string { return r.cols }
func (r *stubSQLRows) Close() error      { return nil }
func (r *stubSQLRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}
func (r *stubSQLRows) ColumnTypeDatabaseTypeName(index int) string {
	if r.typeMap != nil {
		if t, ok := r.typeMap[r.cols[index]]; ok {
			return t
		}
	}
	return "VARCHAR"
}
func (r *stubSQLRows) ColumnTypeLength(index int) (int64, bool) {
	if r.lenMap != nil {
		if l, ok := r.lenMap[r.cols[index]]; ok {
			return l, true
		}
	}
	return 0, false
}

type errEventSink struct{ err error }

func (e errEventSink) Emit(_ context.Context, _ flowcore.ExecutionEvent) error { return e.err }

func TestMultiSinkReturnsFirstError(t *testing.T) {
	want := errors.New("sink boom")
	ms := &MultiSink{Sinks: []flowcore.EventSink{errEventSink{err: want}, errEventSink{err: errors.New("second")}}}
	if err := ms.Emit(context.Background(), flowcore.ExecutionEvent{}); !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func TestDefaultApplicationNameFallback(t *testing.T) {
	orig := os.Args[0]
	t.Cleanup(func() { os.Args[0] = orig })
	os.Args[0] = ""
	if got := defaultApplicationName(); got != "flow" {
		t.Fatalf("defaultApplicationName() = %q, want flow", got)
	}
}

func TestFormatDBServerLabelAndBulkPair(t *testing.T) {
	if got := formatDBServerLabel("srv", "db"); got != "srv/db" {
		t.Fatalf("got %q", got)
	}
	if got := formatDBServerLabel("srv", ""); got != "srv" {
		t.Fatalf("got %q", got)
	}
	if got := formatDBServerLabel("", "db"); got != "db" {
		t.Fatalf("got %q", got)
	}
	if got := formatBulkServerPair("s1", "s2"); got != "s1->s2" {
		t.Fatalf("got %q", got)
	}
	if got := formatBulkServerPair("", "s2"); got != "s2" {
		t.Fatalf("got %q", got)
	}
	if got := formatBulkServerPair("s1", ""); got != "s1" {
		t.Fatalf("got %q", got)
	}
}

func TestFetchDatabaseSessionIdentityDialects(t *testing.T) {
	registerStubSQLDriver()
	db, err := sql.Open("flow_test_stub", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	// Helper to run a scenario
	setHandler := func(fn func(string) ([]string, [][]driver.Value, error)) {
		stubState.mu.Lock()
		stubState.queryFunc = fn
		stubState.mu.Unlock()
	}

	// 1. Primary 5-column query succeeds for sqlserver, postgres, mysql, oracle
	for _, drv := range []string{"sqlserver", "postgres", "mysql", "oracle"} {
		setHandler(func(q string) ([]string, [][]driver.Value, error) {
			return []string{"spid", "usr", "app", "srv", "db"}, [][]driver.Value{{int64(42), "sa", "", "srv1", "mydb"}}, nil
		})
		spid, usr, app, srv, err := FetchDatabaseSessionIdentityWithServer(ctx, db, drv)
		if err != nil || spid != 42 || usr != "sa" || app == "" || srv != "srv1/mydb" {
			t.Fatalf("%s primary: got (%d,%q,%q,%q,%v)", drv, spid, usr, app, srv, err)
		}
	}

	// 2. Fallback 3-column query succeeds when 5-column query fails (sqlserver, postgres, oracle)
	for _, drv := range []string{"sqlserver", "postgres", "oracle"} {
		calls := 0
		setHandler(func(q string) ([]string, [][]driver.Value, error) {
			calls++
			if calls == 1 {
				return nil, nil, errors.New("primary failed")
			}
			return []string{"spid", "usr", "app"}, [][]driver.Value{{int64(77), "u2", ""}}, nil
		})
		spid, usr, app, srv, err := FetchDatabaseSessionIdentityWithServer(ctx, db, drv)
		if err != nil || spid != 77 || usr != "u2" || app == "" || srv != "" {
			t.Fatalf("%s fallback: got (%d,%q,%q,%q,%v)", drv, spid, usr, app, srv, err)
		}
	}

	// 3. MySQL 2nd fallback (5-col without program_name) and 3rd fallback (2-col)
	calls := 0
	setHandler(func(q string) ([]string, [][]driver.Value, error) {
		calls++
		if calls == 1 {
			return nil, nil, errors.New("no program_name")
		}
		return []string{"spid", "usr", "app", "srv", "db"}, [][]driver.Value{{int64(88), "myuser", "", "myhost", "mydb"}}, nil
	})
	if spid, usr, _, srv, err := FetchDatabaseSessionIdentityWithServer(ctx, db, "mysql"); err != nil || spid != 88 || usr != "myuser" || srv != "myhost/mydb" {
		t.Fatalf("mysql 2nd fallback: got (%d,%q,%q,%v)", spid, usr, srv, err)
	}

	calls = 0
	setHandler(func(q string) ([]string, [][]driver.Value, error) {
		calls++
		if calls <= 2 {
			return nil, nil, errors.New("fail")
		}
		return []string{"spid", "usr"}, [][]driver.Value{{int64(99), "myuser2"}}, nil
	})
	if spid, usr, _, _, err := FetchDatabaseSessionIdentityWithServer(ctx, db, "mysql"); err != nil || spid != 99 || usr != "myuser2" {
		t.Fatalf("mysql 3rd fallback: got (%d,%q,%v)", spid, usr, err)
	}

	// 4. SQLite PRAGMA database_list with file path
	setHandler(func(q string) ([]string, [][]driver.Value, error) {
		return []string{"seq", "name", "file"}, [][]driver.Value{{int64(0), "main", "/tmp/demo.db"}}, nil
	})
	if _, _, _, srv, err := FetchDatabaseSessionIdentityWithServer(ctx, db, "sqlite"); err != nil || srv != "sqlite:demo.db" {
		t.Fatalf("sqlite pragma: got srv=%q err=%v", srv, err)
	}
}

func TestDatabaseSinkGettersAndEdgeCases(t *testing.T) {
	// Nil DB constructor and detectColumns
	nilSink := NewDatabaseSink(nil, "sqlite")
	nilSink.detectColumns(context.Background())
	if len(nilSink.configuredCols) == 0 {
		t.Fatal("expected default cols for nil DB")
	}

	// SetSessionIdentity & getters
	nilSink.appName = ""
	nilSink.SetSessionIdentity(123, "admin", "", "srv/db")
	if nilSink.SPID() != 123 || nilSink.SSPID() != 123 || nilSink.DBUser() != "admin" || nilSink.ApplicationName() == "" || nilSink.DBServer() != "srv/db" {
		t.Fatalf("unexpected getters: spid=%d sspid=%d user=%q app=%q srv=%q",
			nilSink.SPID(), nilSink.SSPID(), nilSink.DBUser(), nilSink.ApplicationName(), nilSink.DBServer())
	}

	// SetDBSessionIdentity with dbServer
	nilSink.SetDBSessionIdentity("db1", 10, "u1", "a1", "srv1")
	ident, err := nilSink.getOrFetchSessionIdentity(context.Background(), "")
	if err != nil || ident.SPID != 123 {
		t.Fatalf("expected default identity for empty dbName, got %+v, %v", ident, err)
	}
	if _, err := nilSink.getOrFetchSessionIdentity(context.Background(), "unregistered"); err == nil {
		t.Fatal("expected error when registry is nil")
	}

	// resolveDBName with nil registry
	if got := nilSink.resolveDBName("{{missing}}"); got != "{{missing}}" {
		t.Fatalf("got %q", got)
	}

	// RegisterNodes with ElseNodes & unknown node kind
	nilSink.RegisterNodes([]flowcore.PipelineNode{
		{
			Kind: flowcore.NodeIf,
			ElseNodes: []flowcore.PipelineNode{
				{Kind: flowcore.NodeSQL, SQL: &flowcore.SQLElement{ID: "else_sql", DBName: "db_else"}},
			},
		},
	})
	if kind, id := nodeIdentityFromAST(flowcore.PipelineNode{Kind: flowcore.NodeKind(999)}); kind != "unknown" || id != "" {
		t.Fatalf("unexpected unknown node identity: %q, %q", kind, id)
	}

	// resolveEventIdentity fallbacks for sql_bulk (empty TargetDB + failed fetch) and non-bulk failed fetch
	nilSink.RegisterNodeTarget("bulk_no_tgt", NodeDBTarget{NodeKind: "sql_bulk", DBName: "unregistered"})
	spid, _, _, _, _ := nilSink.resolveEventIdentity(context.Background(), flowcore.ExecutionEvent{NodeID: "bulk_no_tgt"})
	if spid != int64(123) {
		t.Fatalf("expected default spid 123, got %v", spid)
	}
	nilSink.RegisterNodeTarget("sql_fail", NodeDBTarget{NodeKind: "sql", DBName: "unregistered"})
	spid, _, _, _, _ = nilSink.resolveEventIdentity(context.Background(), flowcore.ExecutionEvent{NodeID: "sql_fail"})
	if spid != int64(123) {
		t.Fatalf("expected default spid 123, got %v", spid)
	}
}

func TestDatabaseSinkStubDetectAndEmitAndRecordOutputs(t *testing.T) {
	registerStubSQLDriver()
	db, err := sql.Open("flow_test_stub", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	// 1. Table with no known columns falls back to defaultEventCols
	stubState.mu.Lock()
	stubState.queryFunc = func(q string) ([]string, [][]driver.Value, error) {
		return []string{"unrelated_col"}, nil, nil
	}
	stubState.colTypeMap = nil
	stubState.colLenMap = nil
	stubState.execErr = nil
	stubState.mu.Unlock()

	s := &DatabaseSink{DB: db, Driver: "postgres"}
	s.detectColumns(ctx)
	if len(s.configuredCols) != len(defaultEventCols) {
		t.Fatalf("expected fallback to defaultEventCols, got %v", s.configuredCols)
	}

	// 2. Numeric SPID + node_output with small column length + db_server + unknown col in Emit
	stubState.mu.Lock()
	stubState.queryFunc = func(q string) ([]string, [][]driver.Value, error) {
		return []string{"run_id", "spid", "db_server", "node_output"}, nil, nil
	}
	stubState.colTypeMap = map[string]string{"spid": "INT"}
	stubState.colLenMap = map[string]int64{"node_output": 32}
	stubState.execErr = nil
	stubState.mu.Unlock()

	s2 := &DatabaseSink{DB: db, Driver: "postgres", logNodeOutput: true}
	// colsDetected == false triggers detectColumns inside Emit
	if err := s2.Emit(ctx, flowcore.ExecutionEvent{
		RunID:       "r1",
		ExecutionID: "e1",
		NodeID:      "n1",
		Type:        flowcore.EventNodeFinished,
	}); err != nil {
		t.Fatalf("Emit failed: %v", err)
	}
	if !s2.isNumericSPID || s2.nodeOutputMaxLen != 32 {
		t.Fatalf("expected isNumericSPID=true and nodeOutputMaxLen=32, got %v, %d", s2.isNumericSPID, s2.nodeOutputMaxLen)
	}

	// Emit with empty query/cols triggers fallback rebuild + default switch branch
	s2.configuredCols = []string{"custom_unknown_col"}
	s2.insertQuery = "INSERT INTO t (c) VALUES ($1)"
	if err := s2.Emit(ctx, flowcore.ExecutionEvent{RunID: "r1"}); err != nil {
		t.Fatalf("Emit with unknown col failed: %v", err)
	}
	s2.insertQuery = ""
	s2.configuredCols = nil
	if err := s2.Emit(ctx, flowcore.ExecutionEvent{RunID: "r1"}); err != nil {
		t.Fatalf("Emit with empty query failed: %v", err)
	}

	// RecordNodeOutputs: !colsDetected, maxColLen truncation, ExecContext error
	s2.colsDetected = false
	stubState.mu.Lock()
	stubState.execErr = errors.New("update failed")
	stubState.mu.Unlock()
	if err := s2.RecordNodeOutputs(ctx, []flowcore.ScriptResult{{ScriptID: "n1", ResultsString: strings.Repeat("x", 100)}}); err == nil {
		t.Fatal("expected exec error from RecordNodeOutputs")
	}

	// RecordNodeOutputs with no matching results
	if err := s2.RecordNodeOutputs(ctx, []flowcore.ScriptResult{{ScriptID: "other", ResultsString: "ok"}}); err != nil {
		t.Fatalf("expected nil for unmatched outputs, got %v", err)
	}

	// RecordNodeOutputs with missing runID
	s2.runID = ""
	if err := s2.RecordNodeOutputs(ctx, []flowcore.ScriptResult{{ScriptID: "n1", ResultsString: "ok"}}); err != nil {
		t.Fatalf("expected nil for empty runID, got %v", err)
	}
}

func TestTruncateRedactMatchAndQueries(t *testing.T) {
	// Short maxLen <= len(suffix) with multi-byte UTF-8 boundary
	got := truncateNodeOutput("héllo", 2)
	if got != "h" {
		t.Fatalf("got %q, want %q", got, "h")
	}
	// Normal truncation hitting UTF-8 boundary
	prefix := strings.Repeat("a", 5) + "é" + strings.Repeat("b", 30)
	got2 := truncateNodeOutput(prefix, len(nodeOutputTruncationSuffix)+6)
	if !strings.HasSuffix(got2, nodeOutputTruncationSuffix) {
		t.Fatalf("expected truncation suffix, got %q", got2)
	}
	if redactNodeOutput("") != "" {
		t.Fatal("expected empty string")
	}

	// buildUpdateNodeFinishedOutputQuery dialects
	if !strings.Contains(buildUpdateNodeFinishedOutputQuery("postgres", "pipeline_events"), "$1") {
		t.Fatal("expected postgres placeholder")
	}
	if !strings.Contains(buildUpdateNodeFinishedOutputQuery("sqlserver", "pipeline_events"), "@p1") {
		t.Fatal("expected sqlserver placeholder")
	}
	if !strings.Contains(buildUpdateNodeFinishedOutputQuery("oracle", "pipeline_events"), ":1") {
		t.Fatal("expected oracle placeholder")
	}

	// matchNodeOutputs edge cases
	if m := matchNodeOutputs(nil, nil); len(m) != 0 {
		t.Fatalf("expected empty map, got %v", m)
	}
	finished := []finishedNodeEvent{
		{ExecutionID: "e1", NodeID: "n1"},
		{ExecutionID: "e2", NodeID: "n1"},
	}
	results := []flowcore.ScriptResult{
		{ScriptID: "n1", ResultsString: "first"},
		{ScriptID: "n1", ResultsString: "second"},
	}
	matched := matchNodeOutputs(finished, results)
	if matched["e1"] != "first" || matched["e2"] != "second" {
		t.Fatalf("unexpected matched outputs: %v", matched)
	}
}

func TestMaskingFilterDriverAndTableNameEdges(t *testing.T) {
	// db:// prefix
	masked := maskSensitiveSourceForDB("db://postgres@postgres://u:secret@host/db#table=t", false)
	if strings.Contains(masked, "secret") || !strings.HasPrefix(masked, "db://") {
		t.Fatalf("unexpected db:// masking: %q", masked)
	}
	// Empty username in URL
	if got := maskURLUserInfo("http://:pass@example.com/path"); got != "http://:pass@example.com/path" {
		t.Fatalf("got %q", got)
	}
	// URL with fragment
	if got := maskURLUserInfo("http://user:pass@example.com/path?a=1#frag"); !strings.Contains(got, "#frag") || strings.Contains(got, "pass") {
		t.Fatalf("got %q", got)
	}

	// filterAvailableRunCols fallback
	if cols := filterAvailableRunCols([]string{"nope"}); len(cols) != len(defaultRunCols) {
		t.Fatalf("expected defaultRunCols, got %v", cols)
	}

	// detectDriverType across real registered drivers + nil + stub
	if got := detectDriverType(nil); got != "unknown" {
		t.Fatalf("nil driver = %q", got)
	}
	for driverName, want := range map[string]string{
		"postgres":       "postgres",
		"mysql":          "mysql",
		"sqlserver":      "sqlserver",
		"oracle":         "oracle",
		"flow_test_stub": "*main.stubsqldriver",
	} {
		registerStubSQLDriver()
		d, err := sql.Open(driverName, "")
		if err != nil {
			t.Fatalf("sql.Open(%s): %v", driverName, err)
		}
		got := detectDriverType(d)
		d.Close()
		if got != want {
			t.Fatalf("detectDriverType(%s) = %q, want %q", driverName, got, want)
		}
	}

	// resolveCLITableName branches
	if got := resolveCLITableName("mysql", "dbo.pipeline_runs"); got != "pipeline_runs" {
		t.Fatalf("mysql dbo strip = %q", got)
	}
	if got := resolveCLITableName("mysql", "pipeline_runs"); got != "pipeline_runs" {
		t.Fatalf("mysql plain = %q", got)
	}
	if got := resolveCLITableName("sqlserver", "custom.pipeline_runs"); got != "custom.pipeline_runs" {
		t.Fatalf("sqlserver qualified = %q", got)
	}
	origCfg := activeTableConfig
	t.Cleanup(func() { activeTableConfig = origCfg })
	activeTableConfig.Schema = "analytics"
	if got := resolveCLITableName("postgres", "pipeline_runs"); got != "analytics.pipeline_runs" {
		t.Fatalf("postgres custom schema = %q", got)
	}
}

func TestLogRunSummaryToDBWithDBServerColumn(t *testing.T) {
	registerStubSQLDriver()
	db, err := sql.Open("flow_test_stub", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	stubState.mu.Lock()
	stubState.queryFunc = func(q string) ([]string, [][]driver.Value, error) {
		return []string{"run_id", "db_server"}, nil, nil
	}
	stubState.execErr = nil
	stubState.mu.Unlock()

	if err := LogRunSummaryToDB(context.Background(), db, "postgres", RunSummaryRecord{DBServer: "srv/db"}, false); err != nil {
		t.Fatalf("LogRunSummaryToDB failed: %v", err)
	}
}
