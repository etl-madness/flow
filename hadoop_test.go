package flowcore

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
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
)

// --- WebHDFS Mock Server & <hdfs> Node Tests ---

func newMockWebHDFSServer(t *testing.T) (*httptest.Server, map[string][]byte, *sync.Mutex) {
	t.Helper()
	var mu sync.Mutex
	files := make(map[string][]byte)
	dirs := map[string]bool{"/": true}

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		op := strings.ToUpper(r.URL.Query().Get("op"))
		isDataNode := r.URL.Query().Get("dn") == "1"
		hdfsPath := strings.TrimPrefix(r.URL.Path, "/webhdfs/v1")
		if hdfsPath == "" {
			hdfsPath = "/"
		}

		mu.Lock()
		defer mu.Unlock()

		switch op {
		case "MKDIRS":
			dirs[hdfsPath] = true
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"boolean":true}`))

		case "CREATE":
			if !isDataNode {
				loc := fmt.Sprintf("%s/webhdfs/v1%s?op=CREATE&dn=1", srv.URL, hdfsPath)
				w.Header().Set("Location", loc)
				w.WriteHeader(http.StatusTemporaryRedirect)
				return
			}
			body, _ := io.ReadAll(r.Body)
			files[hdfsPath] = body
			w.WriteHeader(http.StatusCreated)

		case "OPEN":
			if !isDataNode {
				loc := fmt.Sprintf("%s/webhdfs/v1%s?op=OPEN&dn=1", srv.URL, hdfsPath)
				w.Header().Set("Location", loc)
				w.WriteHeader(http.StatusTemporaryRedirect)
				return
			}
			data, ok := files[hdfsPath]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"RemoteException":{"exception":"FileNotFoundException","message":"not found"}}`))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)

		case "LISTSTATUS":
			var list []webHDFSFileStatus
			prefix := strings.TrimSuffix(hdfsPath, "/") + "/"
			for p, data := range files {
				if strings.HasPrefix(p, prefix) {
					rel := strings.TrimPrefix(p, prefix)
					if !strings.Contains(rel, "/") {
						list = append(list, webHDFSFileStatus{
							PathSuffix:       rel,
							Type:             "FILE",
							Length:           int64(len(data)),
							ModificationTime: time.Now().UnixMilli(),
							Owner:            "etl",
							Group:            "supergroup",
							Permission:       "644",
						})
					}
				}
			}
			resp := map[string]any{"FileStatuses": map[string]any{"FileStatus": list}}
			_ = json.NewEncoder(w).Encode(resp)

		case "GETFILESTATUS":
			if data, ok := files[hdfsPath]; ok {
				resp := map[string]any{"FileStatus": webHDFSFileStatus{
					PathSuffix:       "",
					Type:             "FILE",
					Length:           int64(len(data)),
					ModificationTime: time.Now().UnixMilli(),
					Owner:            "etl",
					Permission:       "644",
				}}
				_ = json.NewEncoder(w).Encode(resp)
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"RemoteException":{"exception":"FileNotFoundException","message":"not found"}}`))

		case "RENAME":
			dest := r.URL.Query().Get("destination")
			data, ok := files[hdfsPath]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			files[dest] = data
			delete(files, hdfsPath)
			_, _ = w.Write([]byte(`{"boolean":true}`))

		case "DELETE":
			delete(files, hdfsPath)
			delete(dirs, hdfsPath)
			_, _ = w.Write([]byte(`{"boolean":true}`))

		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))

	return srv, files, &mu
}

func TestWebHDFSNodeEndToEndAndWorkDirConfinement(t *testing.T) {
	srv, _, _ := newMockWebHDFSServer(t)
	defer srv.Close()

	workDir := t.TempDir()
	localUpload := filepath.Join(workDir, "input.txt")
	if err := os.WriteFile(localUpload, []byte("hello-hadoop-world"), 0600); err != nil {
		t.Fatal(err)
	}

	xmlCfg := fmt.Sprintf(`<pipeline>
		<databases>
			<database name="lake" driver="webhdfs" connection_string="%s/webhdfs/v1?user=etl" />
		</databases>
		<flow>
			<hdfs id="mk" db="lake" op="mkdir" remote_path="/data/in" />
			<hdfs id="put1" db="lake" op="put" local_path="input.txt" remote_path="/data/in/file1.txt" overwrite="true" output_variable="put_bytes" />
			<hdfs id="stat1" db="lake" op="stat" remote_path="/data/in/file1.txt" output_variable="stat_json" />
			<hdfs id="list1" db="lake" op="list" remote_path="/data/in" output_variable="list_json" />
			<hdfs id="mv1" db="lake" op="move" remote_path="/data/in/file1.txt" dest_path="/data/in/file2.txt" />
			<hdfs id="get1" db="lake" op="get" remote_path="/data/in/file2.txt" local_path="downloaded.txt" output_variable="get_bytes" />
			<hdfs id="del1" db="lake" op="delete" remote_path="/data/in/file2.txt" />
		</flow>
	</pipeline>`, srv.URL)

	cfg, err := ParseXMLConfig([]byte(xmlCfg))
	if err != nil {
		t.Fatalf("ParseXMLConfig: %v", err)
	}
	if err := ValidateAST(cfg.PreflightNodes, cfg.FlowNodes, cfg.Databases); err != nil {
		t.Fatalf("ValidateAST: %v", err)
	}

	reg := NewRegistry()
	if err := reg.InitDatabases(cfg.Databases); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}
	defer reg.CloseDatabases()

	exec := NewExecutor(reg)
	exec.SetWorkDir(workDir)
	if _, err := exec.ExecuteRun(context.Background(), cfg.FlowNodes); err != nil {
		t.Fatalf("ExecuteRun(<hdfs>): %v", err)
	}

	if got := reg.GetVarString("put_bytes"); got != "18" {
		t.Fatalf("expected put_bytes='18', got %q", got)
	}
	if got := reg.GetVarString("get_bytes"); got != "18" {
		t.Fatalf("expected get_bytes='18', got %q", got)
	}
	if !strings.Contains(reg.GetVarString("list_json"), "file1.txt") {
		t.Fatalf("expected list_json to contain file1.txt, got %q", reg.GetVarString("list_json"))
	}
	dlBytes, err := os.ReadFile(filepath.Join(workDir, "downloaded.txt"))
	if err != nil || string(dlBytes) != "hello-hadoop-world" {
		t.Fatalf("downloaded file mismatch: %q, err=%v", string(dlBytes), err)
	}

	// Verify workDir confinement rejects path traversal on <hdfs op="get">
	escapeNodes := []PipelineNode{
		{Kind: NodeHDFS, HDFS: &HDFSElement{ID: "bad_get", DBName: "lake", Op: "get", RemotePath: "/data/in/x", LocalPath: "../escape.txt"}},
	}
	if _, err := exec.ExecuteRun(context.Background(), escapeNodes); err == nil {
		t.Fatal("expected <hdfs op='get'> with ../escape.txt to fail under workDir confinement")
	}
}

// --- Hive DSN, Dialect Quoting & HDFS-Staged StreamETL Tests ---

func TestHiveDSNParsingAndDialectHelpers(t *testing.T) {
	cfg, err := parseHiveDSN("hive://alice:s3cr3t@hive.local:10001/analytics?auth=LDAP&tls=true&fetch_size=2500&hiveconf.hive.exec.dynamic.partition=true")
	if err != nil {
		t.Fatalf("parseHiveDSN: %v", err)
	}
	if cfg.Host != "hive.local" || cfg.Port != 10001 || cfg.Database != "analytics" || cfg.User != "alice" || cfg.Auth != "LDAP" || !cfg.UseTLS || cfg.FetchSize != 2500 {
		t.Fatalf("unexpected hiveDSNConfig: %+v", cfg)
	}
	if cfg.HiveConf["hive.exec.dynamic.partition"] != "true" {
		t.Fatalf("missing hiveconf param: %+v", cfg.HiveConf)
	}

	if got := quoteIdent("hive", "order"); got != "`order`" {
		t.Errorf("hive quoteIdent = %q", got)
	}
	if got := quoteIdent("trino", "order"); got != `"order"` {
		t.Errorf("trino quoteIdent = %q", got)
	}
	if got := formatPlaceholder("hive", 1); got != "?" {
		t.Errorf("hive placeholder = %q", got)
	}
	if got := formatPlaceholder("trino", 2); got != "?" {
		t.Errorf("trino placeholder = %q", got)
	}
	if got := interpolateHiveParams("INSERT INTO t VALUES (?, ?, ?)", []driver.NamedValue{
		{Ordinal: 1, Value: int64(7)},
		{Ordinal: 2, Value: "o'reilly"},
		{Ordinal: 3, Value: nil},
	}); got != `INSERT INTO t VALUES (7, 'o\'reilly', NULL)` {
		t.Errorf("interpolateHiveParams = %q", got)
	}
}

// Mock SQL driver capturing executed LOAD DATA INPATH statements for Hive staging tests.
type mockHiveCaptureDriver struct {
	mu      sync.Mutex
	queries []string
}

func (d *mockHiveCaptureDriver) Open(_ string) (driver.Conn, error) {
	return &mockHiveCaptureConn{drv: d}, nil
}

type mockHiveCaptureConn struct {
	drv *mockHiveCaptureDriver
}

func (c *mockHiveCaptureConn) Prepare(string) (driver.Stmt, error) { return nil, fmt.Errorf("not impl") }
func (c *mockHiveCaptureConn) Close() error                        { return nil }
func (c *mockHiveCaptureConn) Begin() (driver.Tx, error)           { return nil, fmt.Errorf("no tx") }
func (c *mockHiveCaptureConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.drv.mu.Lock()
	c.drv.queries = append(c.drv.queries, query)
	c.drv.mu.Unlock()
	return driver.RowsAffected(0), nil
}

type memHDFSStore struct {
	mu    sync.Mutex
	files map[string]*bytes.Buffer
}

func (m *memHDFSStore) List(context.Context, string) ([]HDFSFileInfo, error) { return nil, nil }
func (m *memHDFSStore) Stat(context.Context, string) (HDFSFileInfo, error)   { return HDFSFileInfo{}, nil }
func (m *memHDFSStore) MkdirAll(context.Context, string) error               { return nil }
func (m *memHDFSStore) Remove(_ context.Context, p string, _ bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.files, p)
	return nil
}
func (m *memHDFSStore) Rename(context.Context, string, string) error { return nil }
func (m *memHDFSStore) OpenReader(context.Context, string) (io.ReadCloser, error) {
	return nil, io.EOF
}
func (m *memHDFSStore) OpenWriter(_ context.Context, p string, _ bool) (io.WriteCloser, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	buf := &bytes.Buffer{}
	m.files[p] = buf
	return &nopWriteCloser{buf}, nil
}
func (m *memHDFSStore) Close() error { return nil }

type nopWriteCloser struct{ *bytes.Buffer }

func (nopWriteCloser) Close() error { return nil }

var (
	mockHiveOnce sync.Once
	mockHiveDrv  = &mockHiveCaptureDriver{}
)

func TestStreamETLToHiveViaHDFSStaging(t *testing.T) {
	mockHiveOnce.Do(func() {
		sql.Register("mock_hive_stage", mockHiveDrv)
	})
	mockHiveDrv.mu.Lock()
	mockHiveDrv.queries = nil
	mockHiveDrv.mu.Unlock()

	reg := NewRegistry()
	if err := reg.InitDatabases([]DatabaseConfig{
		{Name: "src", Driver: "sqlite", ConnectionString: ":memory:"},
	}); err != nil {
		t.Fatal(err)
	}
	defer reg.CloseDatabases()

	srcDB, _ := reg.GetDB("src")
	_, _ = srcDB.Exec(`CREATE TABLE orders (id INT, customer TEXT)`)
	_, _ = srcDB.Exec(`INSERT INTO orders VALUES (1, 'Alice'), (2, NULL)`)

	// Register mock Hive destination DB handle directly with driver="hive"
	hiveDB, err := sql.Open("mock_hive_stage", "")
	if err != nil {
		t.Fatal(err)
	}
	defer hiveDB.Close()
	reg.dbMu.Lock()
	reg.dbRegistry["hive_dw"] = DBHandle{Conn: hiveDB, Driver: "hive"}
	reg.dbMu.Unlock()

	memStore := &memHDFSStore{files: make(map[string]*bytes.Buffer)}
	reg.RegisterHDFS("hdfs_stage", memStore)

	copied, err := StreamETL(context.Background(), reg, "src", `SELECT id, customer FROM orders ORDER BY id`, "hive_dw", "analytics.orders", ETLOptions{
		StageStore:  "hdfs_stage",
		StagePrefix: "/tmp/stage_test",
		StageFormat: "tsv",
	})
	if err != nil {
		t.Fatalf("StreamETL via HDFS stage failed: %v", err)
	}
	if copied != 2 {
		t.Fatalf("expected 2 rows staged, got %d", copied)
	}

	// Verify staged TSV content
	if len(memStore.files) != 1 {
		t.Fatalf("expected 1 staged file, got %d", len(memStore.files))
	}
	for p, buf := range memStore.files {
		if !strings.HasPrefix(p, "/tmp/stage_test/flow_stage_") || !strings.HasSuffix(p, ".tsv") {
			t.Errorf("unexpected stage path: %q", p)
		}
		want := "1\tAlice\n2\\N\n"
		if buf.String() != "1\tAlice\n2\t\\N\n" {
			t.Errorf("unexpected staged TSV content: %q (want %q)", buf.String(), want)
		}
	}

	// Verify LOAD DATA INPATH statement
	mockHiveDrv.mu.Lock()
	defer mockHiveDrv.mu.Unlock()
	if len(mockHiveDrv.queries) != 1 || !strings.Contains(mockHiveDrv.queries[0], "LOAD DATA INPATH '/tmp/stage_test/flow_stage_") || !strings.Contains(mockHiveDrv.queries[0], "INTO TABLE `analytics`.`orders`") {
		t.Fatalf("unexpected Hive LOAD query: %v", mockHiveDrv.queries)
	}
}

// --- Apache Livy & YARN <hadoop_job> Tests ---

func TestHadoopJobLivyAndYARN(t *testing.T) {
	// 1. Mock Apache Livy server
	var livyPolls atomic.Int32
	var livyKilled atomic.Bool
	livySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/batches":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":99,"state":"starting"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/batches/99/state":
			n := livyPolls.Add(1)
			if n < 2 {
				_, _ = w.Write([]byte(`{"id":99,"state":"running"}`))
				return
			}
			_, _ = w.Write([]byte(`{"id":99,"state":"success"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/batches/99":
			livyKilled.Store(true)
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer livySrv.Close()

	// 2. Mock YARN ResourceManager server
	var yarnPolls atomic.Int32
	yarnSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/ws/v1/cluster/apps/new-application":
			_, _ = w.Write([]byte(`{"application-id":"application_1700000000000_0001"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/ws/v1/cluster/apps":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{}`))
		case r.Method == http.MethodGet && r.URL.Path == "/ws/v1/cluster/apps/application_1700000000000_0001":
			n := yarnPolls.Add(1)
			if n < 2 {
				_, _ = w.Write([]byte(`{"app":{"state":"RUNNING","finalStatus":"UNDEFINED"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"app":{"state":"FINISHED","finalStatus":"SUCCEEDED"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer yarnSrv.Close()

	xmlCfg := fmt.Sprintf(`<pipeline>
		<flow>
			<hadoop_job id="spark_etl" engine="livy" url="%s" file="hdfs:///jobs/etl.jar" class_name="com.acme.ETL" args="2026-12-03,prod" queue="etl" poll_interval="10ms" job_id_var="livy_id" output_variable="livy_out" />
			<yarn_job id="yarn_etl" url="%s" queue="default" job_name="nightly_mr" poll_interval="10ms" job_id_var="yarn_id" output_variable="yarn_out">
				{"application-type":"MAPREDUCE","am-container-spec":{"commands":{"command":"echo ok"}}}
			</yarn_job>
		</flow>
	</pipeline>`, livySrv.URL, yarnSrv.URL)

	cfg, err := ParseXMLConfig([]byte(xmlCfg))
	if err != nil {
		t.Fatalf("ParseXMLConfig: %v", err)
	}
	if err := ValidateAST(cfg.PreflightNodes, cfg.FlowNodes, cfg.Databases); err != nil {
		t.Fatalf("ValidateAST: %v", err)
	}

	reg := NewRegistry()
	exec := NewExecutor(reg)
	if _, err := exec.ExecuteRun(context.Background(), cfg.FlowNodes); err != nil {
		t.Fatalf("ExecuteRun(<hadoop_job>): %v", err)
	}
	if reg.GetVarString("livy_id") != "99" {
		t.Fatalf("expected livy_id='99', got %q", reg.GetVarString("livy_id"))
	}
	if reg.GetVarString("yarn_id") != "application_1700000000000_0001" {
		t.Fatalf("expected yarn_id, got %q", reg.GetVarString("yarn_id"))
	}

	// Verify cancellation kills remote Livy batch via DELETE
	livyPolls.Store(-100) // keep returning "running"
	cancelCtx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	_, err = exec.ExecuteRun(cancelCtx, []PipelineNode{cfg.FlowNodes[0]})
	if err == nil {
		t.Fatal("expected canceled Livy job to return error")
	}
	if !livyKilled.Load() {
		t.Fatal("expected DELETE /batches/99 to be sent on cancellation")
	}
}

func TestHadoopCoverageHelpersAndErrorPaths(t *testing.T) {
	// 1. defaultHadoopUser, joinHDFSPath, krbOptsFromQuery
	t.Setenv("HADOOP_USER_NAME", "hadoop_ci")
	if got := defaultHadoopUser(); got != "hadoop_ci" {
		t.Fatalf("defaultHadoopUser = %q", got)
	}
	t.Setenv("HADOOP_USER_NAME", "")
	if got := defaultHadoopUser(); got == "" {
		t.Fatal("expected non-empty fallback hadoop user")
	}
	for _, tc := range [][3]string{
		{"", "rel/a", "/rel/a"},
		{"base", "rel/b", "/base/rel/b"},
		{"/base", "", "/base"},
		{"/base", "/abs/c", "/abs/c"},
	} {
		if got := joinHDFSPath(tc[0], tc[1]); got != tc[2] {
			t.Errorf("joinHDFSPath(%q, %q) = %q, want %q", tc[0], tc[1], got, tc[2])
		}
	}

	// 2. OpenNativeHDFS error & DSN parsing paths
	for _, bad := range []string{
		"",
		"hdfs:///",
		"hdfs://nn1:8020?%zz",
		"hdfs://user:pass@nn1:8020,nn2:8020/base?auth=kerberos&krb5_conf=/nonexistent/krb5.conf",
	} {
		if _, err := OpenNativeHDFS(bad); err == nil {
			t.Errorf("expected OpenNativeHDFS(%q) to fail", bad)
		}
	}

	// 3. OpenWebHDFS URL normalization, auth, TLS & error paths
	if _, err := OpenWebHDFS(""); err == nil {
		t.Fatal("expected empty OpenWebHDFS to fail")
	}
	if _, err := OpenWebHDFS("http://nn:9870?auth=kerberos&krb5_conf=/nonexistent/krb5.conf"); err == nil {
		t.Fatal("expected bad kerberos OpenWebHDFS to fail")
	}
	for _, dsn := range []string{
		"webhdfs://u:p@127.0.0.1:1/base?timeout=2s",
		"swebhdfs://127.0.0.1:1/base?tls_insecure_skip_verify=true",
		"https://127.0.0.1:1/gateway/default/webhdfs/v1/lake?user.name=etl",
		"127.0.0.1:1/raw",
	} {
		st, err := OpenWebHDFS(dsn)
		if err != nil {
			t.Fatalf("OpenWebHDFS(%q) failed: %v", dsn, err)
		}
		_ = st.Close()
	}

	// 4. WebHDFS HTTP error responses (RemoteException + plain text)
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("op") == "LISTSTATUS" {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("internal error"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"RemoteException":{"exception":"FileNotFoundException","message":"missing"}}`))
	}))
	defer errSrv.Close()
	ws, err := OpenWebHDFS(errSrv.URL + "/webhdfs/v1?user=etl")
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	ctx := context.Background()
	if _, err := ws.List(ctx, "/a"); err == nil {
		t.Error("expected List HTTP 500 error")
	}
	if _, err := ws.Stat(ctx, "/a"); err == nil {
		t.Error("expected Stat 404 error")
	}
	if _, err := ws.OpenReader(ctx, "/a"); err == nil {
		t.Error("expected OpenReader 404 error")
	}
	if _, err := ws.OpenWriter(ctx, "/a", true); err == nil {
		t.Error("expected OpenWriter 404 error")
	}
	if err := ws.MkdirAll(ctx, "/a"); err == nil {
		t.Error("expected MkdirAll 404 error")
	}
	if err := ws.Remove(ctx, "/a", true); err == nil {
		t.Error("expected Remove 404 error")
	}
	if err := ws.Rename(ctx, "/a", "/b"); err == nil {
		t.Error("expected Rename 404 error")
	}

	// 5. Kerberos client & SPNEGO wrapper error/validation paths
	tmpKrb := filepath.Join(t.TempDir(), "krb5.conf")
	_ = os.WriteFile(tmpKrb, []byte("[libdefaults]\n  default_realm = EXAMPLE.COM\n[realms]\n  EXAMPLE.COM = {\n    kdc = 127.0.0.1:88\n  }\n"), 0600)
	t.Setenv("KRB5CCNAME", "")
	t.Setenv("KRB5_KTNAME", "")
	for _, ko := range []Krb5AuthOptions{
		{ConfigPath: "/nonexistent/krb5.conf"},
		{ConfigPath: tmpKrb},
		{ConfigPath: tmpKrb, KeytabPath: "/nonexistent/etl.keytab", Principal: "etl@EXAMPLE.COM"},
		{ConfigPath: tmpKrb, KeytabPath: "/nonexistent/etl.keytab"},
		{ConfigPath: tmpKrb, CCachePath: "/nonexistent/ccache"},
	} {
		if _, err := NewKerberosClient(ko); err == nil {
			t.Errorf("expected NewKerberosClient(%+v) to fail", ko)
		}
	}
	if cli := NewSPNEGOHTTPClient(nil, nil, "HTTP/host"); cli == nil {
		t.Fatal("expected non-nil SPNEGO HTTP client")
	}

	// 6. Hive DSN, literals, driver error paths & stmt/conn methods
	for _, bad := range []string{"", "hive://:10000", "hive://host:badport"} {
		if _, err := parseHiveDSN(bad); err == nil {
			t.Errorf("expected parseHiveDSN(%q) to fail", bad)
		}
	}
	if cfg, err := parseHiveDSN("host.local:10000?transport=http&http_path=cli&service=hs2&tls_insecure_skip_verify=true"); err != nil || !cfg.TLSInsecure || cfg.Transport != "http" {
		t.Fatalf("unexpected parseHiveDSN: %+v err=%v", cfg, err)
	}
	for _, v := range []any{int64(1), float64(1.5), true, false, []byte("ab"), "x'y", struct{}{}, nil} {
		if formatHiveLiteral(v) == "" {
			t.Errorf("empty formatHiveLiteral for %T", v)
		}
	}
	drv := &hiveSQLDriver{}
	if _, err := drv.Open(""); err == nil {
		t.Error("expected hiveSQLDriver.Open empty DSN error")
	}
	hConn := &hiveSQLConn{}
	if _, err := hConn.Begin(); err == nil {
		t.Error("expected hive Begin unsupported error")
	}
	st, _ := hConn.Prepare("SELECT 1")
	if st.NumInput() != -1 || st.Close() != nil || hConn.Close() != nil {
		t.Error("unexpected hiveSQLStmt/Conn helper result")
	}
}

func TestHadoopJobEdgeCasesAndCSVStaging(t *testing.T) {
	// 1. Livy dead state + log fetch, inline JSON, wait=false, YARN FAILED & cancel kill
	var yarnKilled atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/batches":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":7,"state":"starting"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/batches/7/state":
			_, _ = w.Write([]byte(`{"id":7,"state":"dead"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/batches/7/log":
			_, _ = w.Write([]byte(`{"log":["NullPointerException"]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/ws/v1/cluster/apps":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{}`))
		case r.Method == http.MethodGet && r.URL.Path == "/ws/v1/cluster/apps/app_fail":
			_, _ = w.Write([]byte(`{"app":{"state":"FINISHED","finalStatus":"FAILED","diagnostics":"OOM"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/ws/v1/cluster/apps/app_hang":
			_, _ = w.Write([]byte(`{"app":{"state":"RUNNING","finalStatus":"UNDEFINED"}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/ws/v1/cluster/apps/app_hang/state":
			yarnKilled.Store(true)
			_, _ = w.Write([]byte(`{"state":"KILLED"}`))
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	reg := NewRegistry()
	exec := NewExecutor(reg)

	// Livy wait=false with inline payload & basic auth
	if _, err := exec.ExecuteRun(context.Background(), []PipelineNode{{
		Kind: NodeHadoopJob,
		HadoopJob: &HadoopJobElement{
			ID: "livy_async", Engine: "livy", URL: srv.URL, Auth: "basic", User: "u", Password: "p",
			Payload: `{"file":"hdfs:///a.py"}`, Wait: false, JobIDVar: "async_id",
		},
	}}); err != nil || reg.GetVarString("async_id") != "7" {
		t.Fatalf("livy async failed: err=%v id=%q", err, reg.GetVarString("async_id"))
	}

	// Livy dead state returns error
	if _, err := exec.ExecuteRun(context.Background(), []PipelineNode{{
		Kind: NodeHadoopJob,
		HadoopJob: &HadoopJobElement{
			ID: "livy_dead", Engine: "livy", URL: srv.URL, File: "hdfs:///a.jar",
			Args: `["a","b"]`, Conf: `{"spark.cores":"2"}`, Wait: true, PollInterval: "5ms",
		},
	}}); err == nil {
		t.Fatal("expected livy dead batch to fail")
	}

	// YARN FINISHED/FAILED returns error
	if _, err := exec.ExecuteRun(context.Background(), []PipelineNode{{
		Kind: NodeHadoopJob,
		HadoopJob: &HadoopJobElement{
			ID: "yarn_fail", Engine: "yarn", URL: srv.URL, Wait: true, PollInterval: "5ms",
			Payload: `{"application-id":"app_fail"}`,
		},
	}}); err == nil {
		t.Fatal("expected YARN FAILED app to fail")
	}

	// YARN cancellation sends KILLED
	cCtx, cancel := context.WithTimeout(context.Background(), 35*time.Millisecond)
	defer cancel()
	_, _ = exec.ExecuteRun(cCtx, []PipelineNode{{
		Kind: NodeHadoopJob,
		HadoopJob: &HadoopJobElement{
			ID: "yarn_kill", Engine: "yarn", URL: srv.URL, Wait: true, PollInterval: "10ms",
			Payload: `{"application-id":"app_hang"}`,
		},
	}})
	if !yarnKilled.Load() {
		t.Fatal("expected YARN KILLED PUT on context cancellation")
	}

	// ValidateAST errors for <hdfs>, <hadoop_job>, <lock>
	err := ValidateAST(nil, []PipelineNode{
		{Kind: NodeHDFS, HDFS: &HDFSElement{ID: "h1", Op: "badop"}},
		{Kind: NodeHDFS, HDFS: &HDFSElement{ID: "h2", DBName: "missing", Op: "get"}},
		{Kind: NodeHDFS, HDFS: &HDFSElement{ID: "h3", DBName: "missing", Op: "move"}},
		{Kind: NodeHDFS, HDFS: &HDFSElement{ID: "h4", DBName: "missing", Op: "list"}},
		{Kind: NodeHadoopJob, HadoopJob: &HadoopJobElement{ID: "j1", Engine: "livy"}},
		{Kind: NodeHadoopJob, HadoopJob: &HadoopJobElement{ID: "j2", Engine: "yarn", URL: "http://x"}},
		{Kind: NodeHadoopJob, HadoopJob: &HadoopJobElement{ID: "j3", Engine: "bad", URL: "http://x"}},
		{Kind: NodeLock, Lock: &LockElement{ID: "l1", Timeout: "bad", TTL: "bad"}},
	}, nil)
	if err == nil {
		t.Fatal("expected ValidateAST errors for invalid hdfs/hadoop_job/lock nodes")
	}

	// CSV staging format + empty rows + missing stage store
	if err := reg.InitDatabases([]DatabaseConfig{{Name: "src", Driver: "sqlite", ConnectionString: ":memory:"}}); err != nil {
		t.Fatal(err)
	}
	defer reg.CloseDatabases()
	srcDB, _ := reg.GetDB("src")
	_, _ = srcDB.Exec(`CREATE TABLE items (id INT, name TEXT)`)
	_, _ = srcDB.Exec(`INSERT INTO items VALUES (1, 'a,b')`)
	hiveDB, _ := sql.Open("mock_hive_stage", "")
	defer hiveDB.Close()
	reg.dbMu.Lock()
	reg.dbRegistry["hive_csv"] = DBHandle{Conn: hiveDB, Driver: "hive"}
	reg.dbMu.Unlock()

	if _, err := StreamETL(context.Background(), reg, "src", `SELECT id, name FROM items`, "hive_csv", "t", ETLOptions{StageStore: "unregistered"}); err == nil {
		t.Fatal("expected error for unregistered StageStore")
	}
	mem := &memHDFSStore{files: make(map[string]*bytes.Buffer)}
	reg.RegisterHDFS("csv_stage", mem)
	n, err := StreamETL(context.Background(), reg, "src", `SELECT id, name FROM items`, "hive_csv", "t", ETLOptions{StageStore: "csv_stage", StageFormat: "csv", ProgressInterval: time.Nanosecond, ProgressCallback: func(int64, int64, time.Duration) {}})
	if err != nil || n != 1 {
		t.Fatalf("CSV staging failed: n=%d err=%v", n, err)
	}
	if maxParametersForDriver("hive") != 1000 || maxParametersForDriver("oracle") != 32767 {
		t.Fatal("unexpected maxParametersForDriver")
	}

	// Empty result set (0 rows) and LOAD DATA INPATH failure cleanup
	_, _ = srcDB.Exec(`DELETE FROM items`)
	if n, err := StreamETL(context.Background(), reg, "src", `SELECT id, name FROM items`, "hive_csv", "t", ETLOptions{StageStore: "csv_stage"}); err != nil || n != 0 {
		t.Fatalf("expected 0 rows for empty hive stage, got n=%d err=%v", n, err)
	}

	// executeHDFSNode error paths against failing WebHDFS server
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer failSrv.Close()
	failStore, _ := OpenWebHDFS(failSrv.URL + "/webhdfs/v1?user=etl")
	defer failStore.Close()
	reg.RegisterHDFS("fail_hdfs", failStore)
	exec.SetWorkDir(t.TempDir())
	_ = os.WriteFile(filepath.Join(exec.WorkDir(), "ok.txt"), []byte("data"), 0600)

	for _, elem := range []HDFSElement{
		{ID: "e0", DBName: "missing", Op: "list", RemotePath: "/"},
		{ID: "e1", DBName: "fail_hdfs", Op: "list", RemotePath: "/", Timeout: "5s"},
		{ID: "e2", DBName: "fail_hdfs", Op: "stat", RemotePath: "/a"},
		{ID: "e3", DBName: "fail_hdfs", Op: "mkdir", RemotePath: "/a"},
		{ID: "e4", DBName: "fail_hdfs", Op: "delete", RemotePath: "/a"},
		{ID: "e5", DBName: "fail_hdfs", Op: "move", RemotePath: "/a", DestPath: "/b"},
		{ID: "e6", DBName: "fail_hdfs", Op: "get", RemotePath: "/a", LocalPath: "out.txt"},
		{ID: "e7", DBName: "fail_hdfs", Op: "put", RemotePath: "/a", LocalPath: "missing.txt"},
		{ID: "e8", DBName: "fail_hdfs", Op: "put", RemotePath: "/a", LocalPath: "../escape.txt"},
		{ID: "e9", DBName: "fail_hdfs", Op: "put", RemotePath: "/a", LocalPath: "ok.txt"},
		{ID: "e10", DBName: "fail_hdfs", Op: "unknown_op", RemotePath: "/a"},
	} {
		if _, err := exec.ExecuteRun(context.Background(), []PipelineNode{{Kind: NodeHDFS, HDFS: &elem}}); err == nil {
			t.Errorf("expected executeHDFSNode %s (%s) to fail", elem.ID, elem.Op)
		}
	}

	// executeHadoopJobNode error branches
	for _, hj := range []HadoopJobElement{
		{ID: "hj1", URL: ""},
		{ID: "hj2", Engine: "bad", URL: failSrv.URL},
		{ID: "hj3", Engine: "livy", URL: failSrv.URL, Auth: "kerberos", Krb5Conf: "/nonexistent/krb5.conf", TLSInsecure: true},
		{ID: "hj4", Engine: "livy", URL: failSrv.URL, File: "a.jar", Conf: "{bad-json"},
		{ID: "hj5", Engine: "livy", URL: failSrv.URL, File: "a.jar"},
		{ID: "hj6", Engine: "yarn", URL: failSrv.URL, Payload: "{bad-json"},
		{ID: "hj7", Engine: "yarn", URL: failSrv.URL, Payload: `{"application-type":"YARN"}`},
		{ID: "hj8", Engine: "yarn", URL: failSrv.URL, Payload: `{"application-id":"app1"}`},
	} {
		if _, err := exec.ExecuteRun(context.Background(), []PipelineNode{{Kind: NodeHadoopJob, HadoopJob: &hj}}); err == nil {
			t.Errorf("expected executeHadoopJobNode %s to fail", hj.ID)
		}
	}

	// hiveSQLDriver.Open with unreachable port (covers config setup) & rows/interpolate helpers
	drv := &hiveSQLDriver{}
	if _, err := drv.Open("hive://u:p@127.0.0.1:1/db?tls=true&hiveconf.a=b"); err == nil {
		t.Error("expected hive Open to closed port to fail")
	}
	if interpolateHiveParams("SELECT '?' FROM t", nil) != "SELECT '?' FROM t" {
		t.Error("unexpected interpolateHiveParams nil args")
	}
	if interpolateHiveParams("SELECT '?', ?", []driver.NamedValue{{Ordinal: 1, Value: int64(5)}}) != "SELECT '?', 5" {
		t.Error("unexpected interpolateHiveParams quoted ?")
	}
	hr := &hiveSQLRows{cols: []string{"c1"}}
	if len(hr.Columns()) != 1 || hr.Close() != nil {
		t.Error("unexpected hiveSQLRows helpers")
	}
}

