package flowcore

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/embedded"
)

// --- 1.1 SQL Lexer Tests ---

func TestSQLLexerDMLDetection(t *testing.T) {
	dmlQueries := []string{
		`INSERT INTO orders (note) VALUES ('Customer returning item')`,
		`UPDATE items SET label = 'Select option', status = 'output'`,
		`INSERT INTO log (msg) VALUES ('It''s returning @@ROWCOUNT')`,
		"-- SELECT * FROM t\nINSERT INTO t VALUES (1)",
		`/* OUTPUT INSERTED.id */ UPDATE t SET x = 1`,
		`INSERT INTO dst SELECT id, name FROM src`,
		`WITH cte AS (SELECT id FROM src) INSERT INTO dst SELECT id FROM cte`,
		`DELETE FROM t WHERE col = 'RETURNING'`,
		`CREATE TABLE "select_returning" (id INT)`,
		`UPDATE [output_table] SET [returning] = 'SELECT'`,
	}
	for _, q := range dmlQueries {
		if !isDMLQuery(q) {
			t.Errorf("expected isDMLQuery(%q) = true, got false", q)
		}
	}

	nonDMLQueries := []string{
		`SELECT * FROM orders`,
		`WITH cte AS (SELECT id FROM src) SELECT * FROM cte`,
		`INSERT INTO t (a) VALUES (1) RETURNING id`,
		`UPDATE t SET a = 1 OUTPUT INSERTED.a`,
		`UPDATE t SET a = 1; SELECT @@ROWCOUNT`,
		`INSERT INTO t VALUES (1); SELECT * FROM t`,
		`-- just a comment`,
		``,
	}
	for _, q := range nonDMLQueries {
		if isDMLQuery(q) {
			t.Errorf("expected isDMLQuery(%q) = false, got true", q)
		}
	}
}

func TestExecuteSQLQueryLiteralReturningRoutesToExec(t *testing.T) {
	reg := NewRegistry()
	if err := reg.InitDatabases([]DatabaseConfig{{Name: "db", Driver: "sqlite", ConnectionString: ":memory:"}}); err != nil {
		t.Fatal(err)
	}
	defer reg.CloseDatabases()

	exec := NewExecutor(reg)
	ctx := context.Background()
	if _, _, err := exec.executeSQLQuery(ctx, "db", `CREATE TABLE notes (id INT, note TEXT)`); err != nil {
		t.Fatal(err)
	}
	logOut, rawOut, err := exec.executeSQLQuery(ctx, "db", `INSERT INTO notes (id, note) VALUES (1, 'Customer returning item and Select option')`)
	if err != nil {
		t.Fatalf("expected INSERT with literal 'returning' to succeed via ExecContext: %v", err)
	}
	if !strings.Contains(logOut, "(1 row(s) affected)") || rawOut != "1" {
		t.Fatalf("unexpected DML output: log=%q raw=%q", logOut, rawOut)
	}
}

// --- 1.2 Dialect-Aware Identifier Validation & Quoting Tests ---

func TestIdentifierQuotingAndValidation(t *testing.T) {
	if err := ValidateSQLTableRef("target_table", "orders"); err != nil {
		t.Fatalf("expected valid table ref: %v", err)
	}
	if err := ValidateSQLTableRef("target_table", "dbo.orders"); err != nil {
		t.Fatalf("expected valid qualified table ref: %v", err)
	}
	for _, bad := range []string{"", "orders; DROP TABLE users", "a.b.c", "123bad", "bad name"} {
		if err := ValidateSQLTableRef("target_table", bad); err == nil {
			t.Errorf("expected ValidateSQLTableRef(%q) to fail", bad)
		}
	}

	if got := quoteIdent("sqlserver", "a]b"); got != "[a]]b]" {
		t.Errorf("mssql quoteIdent = %q", got)
	}
	if got := quoteIdent("mysql", "a`b"); got != "`a``b`" {
		t.Errorf("mysql quoteIdent = %q", got)
	}
	if got := quoteIdent("postgres", `a"b`); got != `"a""b"` {
		t.Errorf("postgres quoteIdent = %q", got)
	}
	if got := quoteTableRef("postgres", "dbo.orders"); got != `"dbo"."orders"` {
		t.Errorf("postgres quoteTableRef = %q", got)
	}
	if got := quoteTableRef("sqlserver", "dbo.orders"); got != "[dbo].[orders]" {
		t.Errorf("mssql quoteTableRef = %q", got)
	}
}

func TestStreamETLReservedColumnsAndInvalidTable(t *testing.T) {
	reg := NewRegistry()
	if err := reg.InitDatabases([]DatabaseConfig{
		{Name: "src", Driver: "sqlite", ConnectionString: ":memory:"},
		{Name: "dst", Driver: "sqlite", ConnectionString: ":memory:"},
	}); err != nil {
		t.Fatal(err)
	}
	defer reg.CloseDatabases()

	srcDB, _ := reg.GetDB("src")
	dstDB, _ := reg.GetDB("dst")

	if _, err := srcDB.Exec(`CREATE TABLE src_tbl ("order" INT, "group" TEXT, "user" TEXT, "first name" TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := srcDB.Exec(`INSERT INTO src_tbl VALUES (1, 'eng', 'alice', 'Alice Smith'), (2, 'ops', 'bob', 'Bob Jones')`); err != nil {
		t.Fatal(err)
	}
	if _, err := dstDB.Exec(`CREATE TABLE dst_tbl ("order" INT, "group" TEXT, "user" TEXT, "first name" TEXT)`); err != nil {
		t.Fatal(err)
	}

	// Reject SQL injection in targetTable
	if _, err := StreamETL(context.Background(), reg, "src", `SELECT * FROM src_tbl`, "dst", "dst_tbl; DROP TABLE dst_tbl", ETLOptions{}); err == nil {
		t.Fatal("expected StreamETL to reject invalid targetTable")
	}

	copied, err := StreamETL(context.Background(), reg, "src", `SELECT "order", "group", "user", "first name" FROM src_tbl`, "dst", "dst_tbl", ETLOptions{BatchSize: 10})
	if err != nil {
		t.Fatalf("StreamETL with reserved/spaced column names failed: %v", err)
	}
	if copied != 2 {
		t.Fatalf("expected 2 rows copied, got %d", copied)
	}
}

// --- 1.3 Parallel Transaction/Session Guardrails & workDir Propagation ---

func TestValidateASTParallelTxSessionGuardrail(t *testing.T) {
	dbs := []DatabaseConfig{
		{Name: "db1", Driver: "sqlite", ConnectionString: ":memory:"},
		{Name: "db2", Driver: "sqlite", ConnectionString: ":memory:"},
	}

	// Transaction group with parallel targeting same DB -> must fail
	txParallelSame := []PipelineNode{
		{
			Kind:        NodeGroup,
			GroupID:     "tx_grp",
			Transaction: true,
			DBName:      "db1",
			Children: []PipelineNode{
				{
					Kind: NodeParallel,
					Children: []PipelineNode{
						{Kind: NodeSQL, SQL: &SQLElement{ID: "s1", DBName: "db1", Code: "SELECT 1"}},
						{Kind: NodeSQL, SQL: &SQLElement{ID: "s2", DBName: "db1", Code: "SELECT 2"}},
					},
				},
			},
		},
	}
	err := ValidateAST(nil, txParallelSame, dbs)
	if err == nil || !strings.Contains(err.Error(), "parallel block cannot share active transaction or session on database 'db1'") {
		t.Fatalf("expected parallel tx guardrail error, got: %v", err)
	}

	// Session group with parallel targeting same DB -> must fail
	sessParallelSame := []PipelineNode{
		{
			Kind:    NodeGroup,
			GroupID: "sess_grp",
			Session: true,
			DBName:  "db1",
			Children: []PipelineNode{
				{
					Kind: NodeParallel,
					Children: []PipelineNode{
						{Kind: NodeSQL, SQL: &SQLElement{ID: "s1", DBName: "db1", Code: "SELECT 1"}},
					},
				},
			},
		},
	}
	if err := ValidateAST(nil, sessParallelSame, dbs); err == nil {
		t.Fatal("expected parallel session guardrail error")
	}

	// Transaction group on db1 with parallel targeting disjoint db2 -> allowed
	txParallelDisjoint := []PipelineNode{
		{
			Kind:        NodeGroup,
			GroupID:     "tx_grp",
			Transaction: true,
			DBName:      "db1",
			Children: []PipelineNode{
				{
					Kind: NodeParallel,
					Children: []PipelineNode{
						{Kind: NodeSQL, SQL: &SQLElement{ID: "s1", DBName: "db2", Code: "SELECT 1"}},
					},
				},
			},
		},
	}
	if err := ValidateAST(nil, txParallelDisjoint, dbs); err != nil {
		t.Fatalf("expected disjoint DB parallel inside tx group to pass validation, got: %v", err)
	}
}

func TestParallelWorkerInheritsWorkDir(t *testing.T) {
	workDir := t.TempDir()
	reg := NewRegistry()
	exec := NewExecutor(reg)
	exec.SetWorkDir(workDir)

	// Escape attempt inside <parallel> must fail
	escapeNodes := []PipelineNode{
		{
			Kind: NodeParallel,
			Children: []PipelineNode{
				{Kind: NodeFileSave, FileSave: &FileSaveElement{ID: "fs_escape", File: "../escape.txt", Content: "nope"}},
			},
		},
	}
	if _, err := exec.ExecuteRun(context.Background(), escapeNodes); err == nil {
		t.Fatal("expected parallel branch path escape to fail when workDir is set")
	}

	// Confined write inside <parallel> must succeed inside workDir
	okNodes := []PipelineNode{
		{
			Kind: NodeParallel,
			Children: []PipelineNode{
				{Kind: NodeFileSave, FileSave: &FileSaveElement{ID: "fs_ok", File: "branch_ok.txt", Content: "hello"}},
			},
		},
	}
	if _, err := exec.ExecuteRun(context.Background(), okNodes); err != nil {
		t.Fatalf("expected confined parallel write to succeed: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(workDir, "branch_ok.txt"))
	if err != nil || string(data) != "hello" {
		t.Fatalf("expected branch_ok.txt inside workDir, got data=%q err=%v", string(data), err)
	}
}

// --- 2.1 Yaegi Sandboxing Tests ---

func TestYaegiSandboxing(t *testing.T) {
	workDir := t.TempDir()
	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("top-secret"), 0600); err != nil {
		t.Fatal(err)
	}

	reg := NewRegistry()
	exec := NewExecutor(reg)
	exec.SetWorkDir(workDir)

	// 1. os/exec import must be blocked when sandboxed
	execScript := []PipelineNode{
		{
			Kind: NodeScript,
			Script: &ScriptItem{
				ID:       "blocked_exec",
				Language: "go",
				Code:     `package main; import "os/exec"; func main() { _ = exec.Command("echo", "hi") }`,
			},
		},
	}
	if _, err := exec.ExecuteRun(context.Background(), execScript); err == nil {
		t.Fatal("expected os/exec import to fail in sandboxed Yaegi")
	}

	// 2. Reading outside workDir via os.ReadFile must be blocked
	outsideRead := []PipelineNode{
		{
			Kind: NodeScript,
			Script: &ScriptItem{
				ID:       "blocked_read",
				Language: "go",
				Code: fmt.Sprintf(`package main
import ("fmt"; "os")
func main() {
	_, err := os.ReadFile(%q)
	if err != nil {
		panic(err.Error())
	}
	fmt.Println("escaped")
}`, outsideFile),
			},
		},
	}
	if _, err := exec.ExecuteRun(context.Background(), outsideRead); err == nil {
		t.Fatal("expected os.ReadFile outside workDir to fail in sandboxed Yaegi")
	}

	// 3. Writing and reading inside workDir must succeed
	confinedRW := []PipelineNode{
		{
			Kind: NodeScript,
			Script: &ScriptItem{
				ID:        "confined_rw",
				Language:  "go",
				OutputVar: "go_out",
				Code: `package main
import ("fmt"; "os")
func main() {
	if err := os.WriteFile("inside.txt", []byte("safe-data"), 0600); err != nil {
		panic(err.Error())
	}
	b, err := os.ReadFile("inside.txt")
	if err != nil {
		panic(err.Error())
	}
	fmt.Print(string(b))
}`,
			},
		},
	}
	if _, err := exec.ExecuteRun(context.Background(), confinedRW); err != nil {
		t.Fatalf("expected confined os.WriteFile/ReadFile to succeed: %v", err)
	}
	if got := reg.GetVarString("go_out"); got != "safe-data" {
		t.Fatalf("expected go_out='safe-data', got %q", got)
	}

	// 4. Disabling sandbox explicitly restores unrestricted access
	exec.SetSandboxMode(false)
	if _, err := exec.ExecuteRun(context.Background(), outsideRead); err != nil {
		t.Fatalf("expected os.ReadFile outside workDir to succeed when sandbox disabled: %v", err)
	}
}

// --- 2.2 Node-Level Retries & Backoff Tests ---

type collectingSink struct {
	mu     sync.Mutex
	events []ExecutionEvent
}

func (c *collectingSink) Emit(_ context.Context, ev ExecutionEvent) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.events = append(c.events, ev)
	return nil
}

func (c *collectingSink) snapshot() []ExecutionEvent {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]ExecutionEvent, len(c.events))
	copy(out, c.events)
	return out
}

func TestNodeRetriesAndBackoff(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n <= 2 {
			// Force transport-level error (ErrorClassHTTP)
			hj, ok := w.(http.Hijacker)
			if ok {
				conn, _, err := hj.Hijack()
				if err == nil {
					_ = conn.Close()
					return
				}
			}
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("recovered"))
	}))
	defer srv.Close()

	xmlCfg := fmt.Sprintf(`<pipeline>
		<flow>
			<http_client id="flaky_http" url="%s" output_variable="resp" retries="3" retry_delay="10ms" retry_backoff="exponential" retry_max_delay="40ms" retry_on="http" />
		</flow>
	</pipeline>`, srv.URL)

	cfg, err := ParseXMLConfig([]byte(xmlCfg))
	if err != nil {
		t.Fatalf("ParseXMLConfig: %v", err)
	}
	reg := NewRegistry()
	exec := NewExecutor(reg)
	sink := &collectingSink{}
	exec.SetEventSink(sink)

	run, err := exec.ExecuteRun(context.Background(), cfg.FlowNodes)
	if err != nil {
		t.Fatalf("expected flaky_http to succeed after retries: %v", err)
	}
	if reg.GetVarString("resp") != "recovered" {
		t.Fatalf("expected resp='recovered', got %q", reg.GetVarString("resp"))
	}
	if len(run.Nodes) != 1 || len(run.Nodes[0].Attempts) != 3 {
		t.Fatalf("expected 3 attempts recorded, got %+v", run.Nodes)
	}
	if run.Nodes[0].Attempts[0].Status != RunStatusFailed || run.Nodes[0].Attempts[1].Status != RunStatusFailed || run.Nodes[0].Attempts[2].Status != RunStatusSucceeded {
		t.Fatalf("unexpected attempt statuses: %+v", run.Nodes[0].Attempts)
	}

	// Verify attempt events emitted
	var started, finished int
	for _, ev := range sink.snapshot() {
		if ev.Type == EventAttemptStarted {
			started++
		}
		if ev.Type == EventAttemptFinished {
			finished++
		}
	}
	if started != 3 || finished != 3 {
		t.Fatalf("expected 3 attempt.started and 3 attempt.finished events, got %d and %d", started, finished)
	}

	// Verify non-retryable error class fails fast on attempt 1
	if isRetryableErrorClass(ErrorClassValidation, "*") || isRetryableErrorClass(ErrorClassCanceled, "*") || isRetryableErrorClass(ErrorClassConfiguration, "*") {
		t.Fatal("validation, canceled, and configuration errors must never be retryable")
	}
}

// --- 2.3 Distributed Pipeline & Resource Locking Tests ---

func TestDistributedLockSQLiteAndXML(t *testing.T) {
	// 1. Verify DDL includes flow_locks across all 5 dialects
	tcfg := DefaultTableConfig()
	if tcfg.Locks != DefaultTableLocks {
		t.Fatalf("expected default Locks=%q, got %q", DefaultTableLocks, tcfg.Locks)
	}
	for _, dialect := range []string{"sqlite", "postgres", "sqlserver", "mysql", "oracle"} {
		ddl, err := tcfg.RenderDDL(dialect)
		if err != nil {
			t.Fatalf("RenderDDL(%s): %v", dialect, err)
		}
		if !strings.Contains(ddl, DefaultTableLocks) {
			t.Errorf("RenderDDL(%s) missing %s table", dialect, DefaultTableLocks)
		}
	}

	// 2. Test SQLite AcquireLock mutual exclusion, release, and TTL takeover
	dbFile := filepath.Join(t.TempDir(), "locks.db")
	reg := NewRegistry()
	if err := reg.InitDatabases([]DatabaseConfig{{Name: "lockdb", Driver: "sqlite", ConnectionString: dbFile}}); err != nil {
		t.Fatal(err)
	}
	defer reg.CloseDatabases()

	ctx := context.Background()
	rel1, err := reg.AcquireLock(ctx, "lockdb", "warehouse:orders", 5*time.Second)
	if err != nil {
		t.Fatalf("first AcquireLock failed: %v", err)
	}

	if _, err := reg.AcquireLock(ctx, "lockdb", "warehouse:orders", 5*time.Second); !errors.Is(err, ErrLockBusy) {
		t.Fatalf("expected ErrLockBusy on contended lock, got: %v", err)
	}

	if err := rel1(); err != nil {
		t.Fatalf("release failed: %v", err)
	}

	// Acquire with short TTL and verify takeover after expiration
	rel2, err := reg.AcquireLock(ctx, "lockdb", "warehouse:orders", 30*time.Millisecond)
	if err != nil {
		t.Fatalf("second AcquireLock after release failed: %v", err)
	}
	time.Sleep(60 * time.Millisecond)

	rel3, err := reg.AcquireLock(ctx, "lockdb", "warehouse:orders", 5*time.Second)
	if err != nil {
		t.Fatalf("AcquireLock after TTL expiry failed: %v", err)
	}
	_ = rel2()
	_ = rel3()

	// 3. Test XML <lock> parsing, validation, and execution
	xmlCfg := fmt.Sprintf(`<pipeline>
		<databases>
			<database name="lockdb" driver="sqlite" connection_string="%s" />
		</databases>
		<flow>
			<lock id="orders_lock" db="lockdb" key="etl:orders" timeout="500ms" ttl="5s">
				<sql id="inside_lock" db="lockdb" output_variable="lock_val">SELECT 42</sql>
			</lock>
		</flow>
	</pipeline>`, dbFile)

	cfg, err := ParseXMLConfig([]byte(xmlCfg))
	if err != nil {
		t.Fatalf("ParseXMLConfig(<lock>): %v", err)
	}
	if err := ValidateAST(cfg.PreflightNodes, cfg.FlowNodes, cfg.Databases); err != nil {
		t.Fatalf("ValidateAST(<lock>): %v", err)
	}
	exec := NewExecutor(reg)
	if _, err := exec.ExecuteRun(ctx, cfg.FlowNodes); err != nil {
		t.Fatalf("ExecuteRun(<lock>): %v", err)
	}
	if got := reg.GetVarString("lock_val"); got != "42" {
		t.Fatalf("expected lock_val='42', got %q", got)
	}
}

// --- 3.1 Live Streaming Progress Events ---

func TestLiveProgressHeartbeats(t *testing.T) {
	reg := NewRegistry()
	if err := reg.InitDatabases([]DatabaseConfig{
		{Name: "src", Driver: "sqlite", ConnectionString: ":memory:"},
		{Name: "dst", Driver: "sqlite", ConnectionString: ":memory:"},
	}); err != nil {
		t.Fatal(err)
	}
	defer reg.CloseDatabases()

	srcDB, _ := reg.GetDB("src")
	dstDB, _ := reg.GetDB("dst")
	_, _ = srcDB.Exec(`CREATE TABLE s (id INT)`)
	_, _ = dstDB.Exec(`CREATE TABLE d (id INT)`)
	for i := 1; i <= 20; i++ {
		_, _ = srcDB.Exec(`INSERT INTO s VALUES (?)`, i)
	}

	var cbCalls int
	var lastWritten int64
	copied, err := StreamETL(context.Background(), reg, "src", `SELECT id FROM s`, "dst", "d", ETLOptions{
		BatchSize:        5,
		ProgressInterval: time.Nanosecond,
		ProgressCallback: func(rowsRead, rowsWritten int64, elapsed time.Duration) {
			cbCalls++
			lastWritten = rowsWritten
		},
	})
	if err != nil {
		t.Fatalf("StreamETL: %v", err)
	}
	if copied != 20 || cbCalls == 0 || lastWritten == 0 || lastWritten > 20 {
		t.Fatalf("expected progress callbacks during StreamETL: copied=%d cbCalls=%d lastWritten=%d", copied, cbCalls, lastWritten)
	}

	// Verify makeProgressCallback emits EventNodeProgress with RowsPerSec & ElapsedMs
	sink := &collectingSink{}
	collector := newRunCollector([]EventSink{sink}, "")
	nodeCtx, execID := collector.startNode(context.Background(), "", "bulk_1", "sql_bulk", "sql_bulk[0]")
	cb := makeProgressCallback(nodeCtx, "sql_bulk", "bulk_1")
	cb(100, 100, 500*time.Millisecond)

	var found bool
	for _, ev := range sink.snapshot() {
		if ev.Type == EventNodeProgress {
			found = true
			if ev.ExecutionID != execID || ev.NodeID != "bulk_1" || ev.RowCounts.Written != 100 || ev.ElapsedMs != 500 || ev.RowsPerSec < 199 {
				t.Fatalf("unexpected progress event: %+v", ev)
			}
		}
	}
	if !found {
		t.Fatal("expected EventNodeProgress to be emitted")
	}
}

// --- 3.2 Per-Run Cancellation & Active Run Registry ---

func TestPerRunCancellationAndActiveRunIDs(t *testing.T) {
	startedCh := make(chan struct{}, 2)
	releaseRun2 := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startedCh <- struct{}{}
		if r.URL.Path == "/run1" {
			<-r.Context().Done()
			return
		}
		<-releaseRun2
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("done"))
	}))
	defer srv.Close()

	reg := NewRegistry()
	exec := NewExecutor(reg)

	if exec.CancelRun("does-not-exist") {
		t.Fatal("CancelRun should return false for unknown runID")
	}

	run1Nodes := []PipelineNode{{Kind: NodeHTTPClient, HTTPClient: &HTTPClientElement{ID: "h1", URL: srv.URL + "/run1"}}}
	run2Nodes := []PipelineNode{{Kind: NodeHTTPClient, HTTPClient: &HTTPClientElement{ID: "h2", URL: srv.URL + "/run2"}}}

	var wg sync.WaitGroup
	var res1, res2 RunResult
	var err1, err2 error

	run1Sink := &collectingSink{}
	run1IDCh := make(chan string, 1)
	exec.SetEventSink(EventSinkFunc(func(_ context.Context, ev ExecutionEvent) error {
		_ = run1Sink.Emit(context.Background(), ev)
		if ev.Type == EventNodeStarted && ev.NodeID == "h1" {
			select {
			case run1IDCh <- ev.RunID:
			default:
			}
		}
		return nil
	}))

	wg.Add(2)
	go func() {
		defer wg.Done()
		res1, err1 = exec.ExecuteRun(context.Background(), run1Nodes)
	}()
	go func() {
		defer wg.Done()
		res2, err2 = exec.ExecuteRun(context.Background(), run2Nodes)
	}()

	<-startedCh
	<-startedCh

	active := exec.ActiveRunIDs()
	if len(active) != 2 {
		t.Fatalf("expected 2 active runs, got %d (%v)", len(active), active)
	}

	run1ID := <-run1IDCh
	if !exec.CancelRun(run1ID) {
		t.Fatalf("expected CancelRun(%s) to return true", run1ID)
	}

	close(releaseRun2)
	wg.Wait()

	if err1 == nil || res1.Status != RunStatusCanceled {
		t.Fatalf("expected run1 to be canceled, got status=%s err=%v", res1.Status, err1)
	}
	if err2 != nil || res2.Status != RunStatusSucceeded {
		t.Fatalf("expected run2 to succeed, got status=%s err=%v", res2.Status, err2)
	}
	if len(exec.ActiveRunIDs()) != 0 {
		t.Fatalf("expected 0 active runs after completion, got %v", exec.ActiveRunIDs())
	}
}

type EventSinkFunc func(context.Context, ExecutionEvent) error

func (f EventSinkFunc) Emit(ctx context.Context, ev ExecutionEvent) error {
	return f(ctx, ev)
}

// --- 3.3 PrometheusSink & OTelTraceSink Tests ---

type mockSpan struct {
	embedded.Span
	name       string
	parentName string
	attrs      map[string]any
	statusCode codes.Code
	ended      bool
}

func (s *mockSpan) End(_ ...trace.SpanEndOption)                 { s.ended = true }
func (s *mockSpan) AddEvent(_ string, _ ...trace.EventOption)    {}
func (s *mockSpan) AddLink(_ trace.Link)                         {}
func (s *mockSpan) IsRecording() bool                            { return true }
func (s *mockSpan) RecordError(_ error, _ ...trace.EventOption)  {}
func (s *mockSpan) SpanContext() trace.SpanContext               { return trace.SpanContext{} }
func (s *mockSpan) SetStatus(c codes.Code, _ string)             { s.statusCode = c }
func (s *mockSpan) SetName(name string)                          { s.name = name }
func (s *mockSpan) TracerProvider() trace.TracerProvider         { return nil }
func (s *mockSpan) SetAttributes(kv ...attribute.KeyValue) {
	for _, a := range kv {
		s.attrs[string(a.Key)] = a.Value.AsInterface()
	}
}

type mockSpanCtxKey struct{}

type mockTracer struct {
	embedded.Tracer
	mu    sync.Mutex
	spans []*mockSpan
}

func (m *mockTracer) Start(ctx context.Context, spanName string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	cfg := trace.NewSpanStartConfig(opts...)
	parentName := ""
	if p, ok := ctx.Value(mockSpanCtxKey{}).(*mockSpan); ok && p != nil {
		parentName = p.name
	}
	sp := &mockSpan{
		name:       spanName,
		parentName: parentName,
		attrs:      make(map[string]any),
	}
	for _, a := range cfg.Attributes() {
		sp.attrs[string(a.Key)] = a.Value.AsInterface()
	}
	m.mu.Lock()
	m.spans = append(m.spans, sp)
	m.mu.Unlock()
	return context.WithValue(ctx, mockSpanCtxKey{}, sp), sp
}

func TestPrometheusSinkAndOTelTraceSink(t *testing.T) {
	reg := NewRegistry()
	if err := reg.InitDatabases([]DatabaseConfig{{Name: "db", Driver: "sqlite", ConnectionString: ":memory:"}}); err != nil {
		t.Fatal(err)
	}
	defer reg.CloseDatabases()

	db, _ := reg.GetDB("db")
	_, _ = db.Exec(`CREATE TABLE t (id INT)`)

	promSink := NewPrometheusSink()
	tracer := &mockTracer{}
	otelSink := NewOTelTraceSink(tracer)

	exec := NewExecutor(reg)
	exec.SetEventSinks(promSink, otelSink)

	nodes := []PipelineNode{
		{Kind: NodeSQL, SQL: &SQLElement{ID: "ins1", DBName: "db", Code: "INSERT INTO t VALUES (1), (2)"}},
	}
	if _, err := exec.ExecuteRun(context.Background(), nodes); err != nil {
		t.Fatalf("ExecuteRun: %v", err)
	}

	// Scrape PrometheusSink
	rec := httptest.NewRecorder()
	promSink.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()
	for _, want := range []string{
		`flow_runs_total{status="succeeded"} 1`,
		`flow_node_duration_seconds_count{node_kind="sql",status="succeeded"} 1`,
		`flow_rows_processed_total{direction="affected",node_kind="sql"} 2`,
		`flow_active_nodes{node_kind="sql"} 0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("Prometheus output missing %q:\n%s", want, body)
		}
	}

	// Verify OTel spans
	if len(tracer.spans) != 2 {
		t.Fatalf("expected 2 OTel spans (run + sql node), got %d", len(tracer.spans))
	}
	root, child := tracer.spans[0], tracer.spans[1]
	if root.name != "flow.run" || !root.ended {
		t.Fatalf("unexpected root span: %+v", root)
	}
	if child.name != "flow.node.sql" || child.parentName != "flow.run" || !child.ended {
		t.Fatalf("unexpected child span: %+v", child)
	}
	if child.attrs["rows_affected"] != int64(2) {
		t.Fatalf("expected child span rows_affected=2, got %v", child.attrs["rows_affected"])
	}

	// Cover error status paths on PrometheusSink, OTelTraceSink, NewOTelTraceSink(nil), and AcquireLock validation
	if NewOTelTraceSink(nil) == nil {
		t.Fatal("expected NewOTelTraceSink(nil) to use default global tracer")
	}
	_, _ = exec.ExecuteRun(context.Background(), []PipelineNode{
		{Kind: NodeSQL, SQL: &SQLElement{ID: "bad_sql", DBName: "db", Code: "SELECT * FROM nonexistent_tbl"}},
	})
	if hashLockKey64("lock_key") == 0 {
		t.Fatal("expected non-zero hashLockKey64")
	}
	if _, err := reg.AcquireLock(context.Background(), "db", "", time.Second); err == nil {
		t.Fatal("expected empty lock key error")
	}
	if _, err := reg.AcquireLock(context.Background(), "missing_db", "k", time.Second); err == nil {
		t.Fatal("expected unregistered lock db error")
	}
	if _, err := reg.GetHDFS("missing_hdfs"); err == nil {
		t.Fatal("expected unregistered hdfs store error")
	}
}

type mockLockDriver struct {
	mu       sync.Mutex
	acquired bool
}

func (d *mockLockDriver) Open(_ string) (driver.Conn, error) { return &mockLockConn{drv: d}, nil }

type mockLockConn struct{ drv *mockLockDriver }

func (c *mockLockConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("na") }
func (c *mockLockConn) Close() error                        { return nil }
func (c *mockLockConn) Begin() (driver.Tx, error)           { return nil, errors.New("na") }
func (c *mockLockConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(1), nil
}
func (c *mockLockConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.drv.mu.Lock()
	ok := c.drv.acquired
	c.drv.mu.Unlock()
	if strings.Contains(query, "pg_try_advisory_lock") {
		return &singleValRows{val: ok}, nil
	}
	if ok {
		return &singleValRows{val: int64(1)}, nil
	}
	return &singleValRows{val: int64(-1)}, nil
}

type singleValRows struct {
	val  driver.Value
	done bool
}

func (r *singleValRows) Columns() []string { return []string{"res"} }
func (r *singleValRows) Close() error      { return nil }
func (r *singleValRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	dest[0] = r.val
	return nil
}

var (
	mockLockOnce sync.Once
	mockLockDrv  = &mockLockDriver{}
)

func TestAcquireLockSQLDialects(t *testing.T) {
	mockLockOnce.Do(func() { sql.Register("mock_lock_sql", mockLockDrv) })
	db, err := sql.Open("mock_lock_sql", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	reg := NewRegistry()
	ctx := context.Background()
	for _, dialect := range []string{"postgres", "sqlserver", "mysql"} {
		reg.dbMu.Lock()
		reg.dbRegistry[dialect] = DBHandle{Conn: db, Driver: dialect}
		reg.dbMu.Unlock()

		mockLockDrv.mu.Lock()
		mockLockDrv.acquired = true
		mockLockDrv.mu.Unlock()
		rel, err := reg.AcquireLock(ctx, dialect, "job:1", 5*time.Second)
		if err != nil {
			t.Fatalf("AcquireLock(%s) expected success, got: %v", dialect, err)
		}
		if err := rel(); err != nil {
			t.Fatalf("release(%s) failed: %v", dialect, err)
		}

		mockLockDrv.mu.Lock()
		mockLockDrv.acquired = false
		mockLockDrv.mu.Unlock()
		if _, err := reg.AcquireLock(ctx, dialect, "job:1", 5*time.Second); !errors.Is(err, ErrLockBusy) {
			t.Fatalf("AcquireLock(%s) expected ErrLockBusy, got: %v", dialect, err)
		}
	}
}

var _ *sql.DB // ensure database/sql import remains valid if refactored
