package main

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/etl-madness/flowcore"
)

func TestNodeIdentityForKinds(t *testing.T) {
	for _, tc := range []struct {
		kind flowcore.NodeKind
		want string
	}{
		{flowcore.NodeKV, "kv"}, {flowcore.NodeKVBulk, "kv_bulk"}, {flowcore.NodeAssert, "assert"},
		{flowcore.NodeSQL, "sql"}, {flowcore.NodeSQLBulk, "sql_bulk"}, {flowcore.NodeScript, "script"},
		{flowcore.NodeHTTPClient, "http_client"}, {flowcore.NodeTemplate, "template"}, {flowcore.NodeHtmlTemplate, "template_html"},
		{flowcore.NodeFileSave, "file_save"}, {flowcore.NodeFileRead, "file_read"}, {flowcore.NodeExcelRead, "excel_read"},
		{flowcore.NodeExcelWrite, "excel_write"}, {flowcore.NodeXMLXPath, "xml_xpath"}, {flowcore.NodeJSONPath, "json_path"},
		{flowcore.NodeYAMLPath, "yaml_path"}, {flowcore.NodeGroup, "group"}, {flowcore.NodeParallel, "parallel"},
		{flowcore.NodeIf, "if"}, {flowcore.NodeForEach, "foreach"}, {flowcore.NodeWhile, "while"},
		{flowcore.NodeKafka, "kafka"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			got, id := nodeIdentityFromAST(flowcore.PipelineNode{Kind: tc.kind})
			if got != tc.want || id != "" {
				t.Fatalf("identity = %q, %q, want %q and empty id", got, id, tc.want)
			}
		})
	}
}

func TestSessionIdentityDriverErrors(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, driver := range []string{"sqlserver", "postgres", "mysql", "oracle"} {
		t.Run(driver, func(t *testing.T) {
			spid, _, app, err := FetchDatabaseSessionIdentity(context.Background(), db, driver)
			if err != nil || spid == 0 || app == "" {
				t.Fatalf("fallback identity: spid=%d app=%q err=%v", spid, app, err)
			}
		})
	}
	if _, _, app, err := FetchDatabaseSessionIdentity(context.Background(), nil, "sqlite"); err == nil || app == "" {
		t.Fatalf("nil querier: app=%q err=%v", app, err)
	}
}

func TestResolveConnectionStringOverrides(t *testing.T) {
	variables := []flowcore.VariableConfig{{Name: "server", Value: "host"}, {Name: "dsn", Value: "{{server}}/database"}}
	got := resolveConnectionString("{{dsn}}/{{missing}}", variables, "server=override,invalid")
	if got != "override/database/{{missing}}" {
		t.Fatalf("resolved = %q", got)
	}
}

func TestEventColumnFilteringAndNormalization(t *testing.T) {
	got := filterAvailableEventCols([]string{" RUN_ID ", "bad", "STATUS"})
	if strings.Join(got, ",") != "run_id,status" {
		t.Fatalf("filtered = %v", got)
	}
	if got := filterAvailableEventCols([]string{"bad"}); len(got) != len(defaultEventCols) {
		t.Fatalf("expected default columns, got %v", got)
	}
	if got := formatLineReturns("a\r\nb\\r\\nc\r"); got != "a\nb\nc" {
		t.Fatalf("normalized = %q", got)
	}
}
