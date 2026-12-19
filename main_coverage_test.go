package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/etl-madness/flowcore"
)

func runCLIForTest(t *testing.T, args ...string) int {
	t.Helper()
	oldFlags, oldArgs := flag.CommandLine, os.Args
	t.Cleanup(func() { flag.CommandLine, os.Args = oldFlags, oldArgs })
	flag.CommandLine = flag.NewFlagSet("flow", flag.ContinueOnError)
	os.Args = append([]string{"flow"}, args...)
	return runCLI()
}

func TestLoadProductMetadataPanics(t *testing.T) {
	orig := productVersionJSON
	t.Cleanup(func() { productVersionJSON = orig })

	cases := []struct {
		name string
		raw  string
	}{
		{"invalid_json", "{bad"},
		{"missing_version", `{"title":"T","description":"D"}`},
		{"missing_title", `{"version":"1.0","description":"D"}`},
		{"missing_desc", `{"version":"1.0","title":"T"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			productVersionJSON = []byte(tc.raw)
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected panic for %s", tc.name)
				}
			}()
			loadProductMetadata()
		})
	}
}

func TestApplyFlowTableConfigAndImportExportDialects(t *testing.T) {
	origCfg := activeTableConfig
	t.Cleanup(func() { _ = applyFlowTableConfig(origCfg) })

	// Invalid table config
	if err := applyFlowTableConfig(flowcore.TableConfig{Schema: "bad;schema"}); err == nil {
		t.Fatal("expected error for invalid table config")
	}
	// Valid table config
	validCfg := flowcore.DefaultTableConfig()
	validCfg.Schema = "etl"
	if err := applyFlowTableConfig(validCfg); err != nil {
		t.Fatalf("applyFlowTableConfig failed: %v", err)
	}
	if !strings.HasPrefix(pipeline_runs, "etl.") {
		t.Fatalf("pipeline_runs = %q", pipeline_runs)
	}

	// importExportDriver & unsupported driver errors
	if drv, _ := importExportDriver("postgres://u:p@localhost/db"); drv != "postgres" {
		t.Fatalf("got %q", drv)
	}
	if drv, _ := importExportDriver("mysql://u:p@localhost/db"); drv != "mysql" {
		t.Fatalf("got %q", drv)
	}
	if _, err := exportFromDatabase("sql://no_such_driver@dsn", "pipeline", "x"); err == nil {
		t.Fatal("expected error for unknown driver in export")
	}
	if err := importToDatabase("sql://no_such_driver@dsn", "pipeline", "x", "d", "c"); err == nil {
		t.Fatal("expected error for unknown driver in import")
	}
	if err := importToDatabase("sql://oracle@oracle://localhost/orcl", "pipeline", "x", "d", "c"); err == nil || !strings.Contains(err.Error(), "unsupported database driver") {
		t.Fatalf("expected unsupported driver error, got %v", err)
	}
	// Exercise query building for sqlserver, postgres, mysql (fails on ExecContext without server, but hits switch cases)
	for _, dsn := range []string{
		"sql://postgres@host=127.0.0.1 port=1 dbname=x connect_timeout=1",
		"sql://mysql@user:pass@tcp(127.0.0.1:1)/db?timeout=100ms",
		"sql://sqlserver@sqlserver://u:p@127.0.0.1:1?dial+timeout=1",
	} {
		_ = importToDatabase(dsn, "pipeline", "x", "d", "c")
	}
	_, _ = exportFromDatabase("sql://postgres@host=127.0.0.1 port=1 dbname=x connect_timeout=1", "pipeline", "x")
}

func TestRunCLIFlagsAndMetadataPaths(t *testing.T) {
	dir := t.TempDir()

	// -version
	if code := runCLIForTest(t, "-version"); code != 0 {
		t.Fatalf("-version returned %d", code)
	}

	// -print-ddl valid and invalid
	if code := runCLIForTest(t, "-print-ddl", "sqlite"); code != 0 {
		t.Fatalf("-print-ddl sqlite returned %d", code)
	}
	if code := runCLIForTest(t, "-print-ddl", "bogus_dialect"); code == 0 {
		t.Fatal("expected error for bogus -print-ddl")
	}

	// -tables-config valid, missing, and invalid
	origCfg := activeTableConfig
	t.Cleanup(func() { _ = applyFlowTableConfig(origCfg) })
	validTblFile := filepath.Join(dir, "tables.json")
	if err := os.WriteFile(validTblFile, []byte(`{"schema":"custom"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if code := runCLIForTest(t, "-tables-config", validTblFile, "-version"); code != 0 {
		t.Fatalf("-tables-config valid returned %d", code)
	}
	if code := runCLIForTest(t, "-tables-config", filepath.Join(dir, "missing.json"), "-version"); code == 0 {
		t.Fatal("expected error for missing -tables-config")
	}
	badTblFile := filepath.Join(dir, "bad_tables.json")
	if err := os.WriteFile(badTblFile, []byte(`{"schema":"bad;schema"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if code := runCLIForTest(t, "-tables-config", badTblFile, "-version"); code == 0 {
		t.Fatal("expected error for invalid -tables-config")
	}

	// FLOW_BUILDER_PORT and PORT env var parsing + -secure-key warning
	t.Setenv("FLOW_BUILDER_PORT", "8088")
	if code := runCLIForTest(t, "-secure-key", "cli-secret", "-version"); code != 0 {
		t.Fatalf("returned %d", code)
	}
	t.Setenv("FLOW_BUILDER_PORT", "")
	t.Setenv("PORT", "9099")
	if code := runCLIForTest(t, "-version"); code != 0 {
		t.Fatalf("returned %d", code)
	}
}

func TestRunCLIImportExportAndOptionsErrorPaths(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "builder.db")
	t.Setenv("FLOW_SECURE_KEY", "")
	t.Setenv("SECURE_KEY", "")

	// -options error
	if code := runCLIForTest(t, "-options", filepath.Join(dir, "missing-opt.xml")); code == 0 {
		t.Fatal("expected error for missing options file")
	}
	// -options with secure-key set via XML & CLI
	optXML := filepath.Join(dir, "opt.xml")
	if err := os.WriteFile(optXML, []byte(`<flow_cli_options><secure_key>xmlkey</secure_key></flow_cli_options>`), 0600); err != nil {
		t.Fatal(err)
	}
	validPipe := filepath.Join(dir, "pipe.xml")
	if err := os.WriteFile(validPipe, []byte(`<pipeline><flow/></pipeline>`), 0600); err != nil {
		t.Fatal(err)
	}
	if code := runCLIForTest(t, "-options", optXML, "-file", validPipe, "-validate"); code != 0 {
		t.Fatalf("options + validate returned %d", code)
	}
	if code := runCLIForTest(t, "-options", optXML, "-secure-key", "clikey", "-file", validPipe, "-validate"); code != 0 {
		t.Fatalf("options + cli secure-key returned %d", code)
	}

	// -export-file error cases & stdout export "-"
	if code := runCLIForTest(t, "-builder-db", db, "-export-file", filepath.Join(dir, "out.xml")); code == 0 {
		t.Fatal("expected error when -export-name is empty")
	}
	if code := runCLIForTest(t, "-builder-db", db, "-export-file", filepath.Join(dir, "out.xml"), "-export-name", "x", "-export-type", "invalid"); code == 0 {
		t.Fatal("expected error for invalid -export-type")
	}
	if code := runCLIForTest(t, "-builder-db", db, "-export-file", filepath.Join(dir, "out.xml"), "-export-name", "missing", "-export-type", "pipeline"); code == 0 {
		t.Fatal("expected error for missing pipeline export")
	}
	if code := runCLIForTest(t, "-dsn", "sql://no_driver@x", "-export-file", filepath.Join(dir, "out.xml"), "-export-name", "x"); code == 0 {
		t.Fatal("expected error for external db export failure")
	}

	// Import default targetName (empty -import-name), then export to "-" and encrypted without key
	if code := runCLIForTest(t, "-builder-db", db, "-import-file", validPipe, "-import-type", "pipeline"); code != 0 {
		t.Fatalf("import with default name returned %d", code)
	}
	if code := runCLIForTest(t, "-builder-db", db, "-export-file", "-", "-export-name", "pipe", "-export-type", "pipeline"); code != 0 {
		t.Fatalf("export to stdout returned %d", code)
	}
	if code := runCLIForTest(t, "-builder-db", db, "-export-file", filepath.Join(dir, "enc.xml"), "-export-name", "pipe", "-encrypted"); code == 0 {
		t.Fatal("expected error for encrypted export without key")
	}
	// Write export to directory path to trigger WriteFile error
	if code := runCLIForTest(t, "-builder-db", db, "-export-file", dir, "-export-name", "pipe"); code == 0 {
		t.Fatal("expected error writing export to directory")
	}

	// -import-file error cases
	if code := runCLIForTest(t, "-builder-db", db, "-import-file", filepath.Join(dir, "missing.xml")); code == 0 {
		t.Fatal("expected error for missing import file")
	}
	if code := runCLIForTest(t, "-builder-db", db, "-import-file", validPipe, "-import-type", "bogus"); code == 0 {
		t.Fatal("expected error for invalid -import-type")
	}
	if code := runCLIForTest(t, "-dsn", "sql://sqlite@"+filepath.Join(dir, "ext.db"), "-import-file", validPipe, "-encrypted"); code == 0 {
		t.Fatal("expected error for encrypted db import without key")
	}
	if code := runCLIForTest(t, "-dsn", "sql://no_driver@x", "-import-file", validPipe); code == 0 {
		t.Fatal("expected error for external db import failure")
	}
}

func TestRunCLIPipelineExecutionAndErrorBranches(t *testing.T) {
	dir := t.TempDir()
	validPipe := filepath.Join(dir, "pipe.xml")
	if err := os.WriteFile(validPipe, []byte(`<pipeline><preflight/><flow/></pipeline>`), 0600); err != nil {
		t.Fatal(err)
	}
	badXML := filepath.Join(dir, "bad.xml")
	if err := os.WriteFile(badXML, []byte(`<pipeline><unclosed>`), 0600); err != nil {
		t.Fatal(err)
	}

	// Missing file & invalid XML
	if code := runCLIForTest(t, "-file", filepath.Join(dir, "missing.xml")); code == 0 {
		t.Fatal("expected error for missing script file")
	}
	if code := runCLIForTest(t, "-file", badXML); code == 0 {
		t.Fatal("expected error for bad XML")
	}

	// Missing/bad -config
	if code := runCLIForTest(t, "-file", validPipe, "-config", filepath.Join(dir, "missing-cfg.xml")); code == 0 {
		t.Fatal("expected error for missing config")
	}
	if code := runCLIForTest(t, "-file", validPipe, "-config", badXML); code == 0 {
		t.Fatal("expected error for bad config XML")
	}

	// -xsd error (missing xsd)
	if code := runCLIForTest(t, "-file", validPipe, "-xsd", filepath.Join(dir, "missing.xsd")); code == 0 {
		t.Fatal("expected error for missing xsd")
	}

	// -xslt missing file
	if code := runCLIForTest(t, "-file", validPipe, "-xslt", filepath.Join(dir, "missing.xsl")); code == 0 {
		t.Fatal("expected error for missing xslt")
	}

	// -preflight + default unknown format fallback + -debug
	if code := runCLIForTest(t, "-file", validPipe, "-preflight", "-format", "unknownfmt", "-debug"); code != 0 {
		t.Fatalf("preflight returned %d", code)
	}

	// Pipeline that fails AST validation
	badASTPipe := filepath.Join(dir, "bad_ast.xml")
	if err := os.WriteFile(badASTPipe, []byte(`<pipeline><flow><assert id="a1"/></flow></pipeline>`), 0600); err != nil {
		t.Fatal(err)
	}
	if code := runCLIForTest(t, "-file", badASTPipe); code == 0 {
		t.Fatal("expected non-zero exit code for invalid AST")
	}

	// Pipeline that fails execution (assert failure) in both default and stream modes
	failPipe := filepath.Join(dir, "fail.xml")
	failXML := `<pipeline><variables><variable name="x" value="ok"/></variables><flow><assert id="a1" input_variable="x" equals="nope" message="boom"/></flow></pipeline>`
	if err := os.WriteFile(failPipe, []byte(failXML), 0600); err != nil {
		t.Fatal(err)
	}
	if code := runCLIForTest(t, "-file", failPipe, "-format", "text"); code == 0 {
		t.Fatal("expected non-zero exit code for failing pipeline")
	}
	if code := runCLIForTest(t, "-file", failPipe, "-format", "stream"); code == 0 {
		t.Fatal("expected non-zero exit code for failing stream pipeline")
	}

	// Pipeline with log_db failing execution + -node-output in stream and non-stream modes
	logDBPath := filepath.Join(dir, "log.db")
	logDB, err := sql.Open("sqlite", logDBPath)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = logDB.Exec(`CREATE TABLE pipeline_runs (run_id TEXT, file_path TEXT, config_path TEXT, status TEXT, started_at DATETIME, finished_at DATETIME, duration_ms INTEGER, task_count INTEGER, user_name TEXT, hostname TEXT, options_path TEXT, error_class TEXT, error_message TEXT)`)
	_, _ = logDB.Exec(`CREATE TABLE pipeline_events (run_id TEXT, execution_id TEXT, sequence_num INTEGER, occurred_at DATETIME, event_type TEXT, node_kind TEXT, node_id TEXT, status TEXT, user_name TEXT, hostname TEXT, options_path TEXT, error_message TEXT, rows_read INTEGER, rows_written INTEGER, rows_affected INTEGER, node_output TEXT)`)
	logDB.Close()

	failLogPipe := filepath.Join(dir, "fail_log.xml")
	failLogXML := `<pipeline>
		<variables><variable name="x" value="ok"/></variables>
		<databases><database name="log_db" driver="sqlite">` + logDBPath + `</database></databases>
		<preflight><assert id="p1" input_variable="x" equals="ok"/></preflight>
		<flow><assert id="a1" input_variable="x" equals="nope" message="boom"/></flow>
	</pipeline>`
	if err := os.WriteFile(failLogPipe, []byte(failLogXML), 0600); err != nil {
		t.Fatal(err)
	}
	if code := runCLIForTest(t, "-file", failLogPipe, "-format", "json", "-node-output", "-debug"); code == 0 {
		t.Fatal("expected non-zero for failing log_db pipeline")
	}
	if code := runCLIForTest(t, "-file", failLogPipe, "-format", "stream", "-node-output", "-debug"); code == 0 {
		t.Fatal("expected non-zero for failing log_db stream pipeline")
	}

	// Pipeline with bad log_db driver (open warning)
	badLogPipe := filepath.Join(dir, "bad_log.xml")
	badLogXML := `<pipeline>
		<databases><database name="log_db" driver="sqlite">` + filepath.Join(dir, "no_such_dir", "log.db") + `</database></databases>
		<flow/>
	</pipeline>`
	if err := os.WriteFile(badLogPipe, []byte(badLogXML), 0600); err != nil {
		t.Fatal(err)
	}
	_ = runCLIForTest(t, "-file", badLogPipe, "-format", "text")
}

func TestRecordRunSummaryToDBHelper(t *testing.T) {
	registerStubSQLDriver()
	db, err := sql.Open("flow_test_stub", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	stubState.mu.Lock()
	stubState.queryFunc = func(q string) ([]string, [][]driver.Value, error) {
		return []string{"run_id", "status", "error_class"}, nil, nil
	}
	stubState.execErr = nil
	stubState.mu.Unlock()

	// nil logDB returns nil
	if err := recordRunSummaryToDB(context.Background(), nil, "sqlite", nil, runSummaryParams{}); err != nil {
		t.Fatalf("expected nil for nil logDB, got %v", err)
	}

	sink := NewDatabaseSink(nil, "sqlite")
	sink.SetSessionIdentity(55, "sa", "app", "srv/db")
	err = recordRunSummaryToDB(context.Background(), db, "postgres", sink, runSummaryParams{
		FilePath:     "pipe.xml",
		Status:       "canceled",
		StartedAt:    time.Now().UTC(),
		TaskCount:    2,
		ErrorClass:   "canceled",
		ErrorMessage: "interrupted",
	})
	if err != nil {
		t.Fatalf("recordRunSummaryToDB failed: %v", err)
	}
}
