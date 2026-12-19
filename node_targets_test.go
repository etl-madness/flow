package main

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/etl-madness/flowcore"
)

func TestNodeIdentityForPayloads(t *testing.T) {
	tests := []struct {
		node flowcore.PipelineNode
		kind string
	}{
		{flowcore.PipelineNode{Kind: flowcore.NodeKV, KV: &flowcore.KVElement{ID: "node"}}, "kv"},
		{flowcore.PipelineNode{Kind: flowcore.NodeKVBulk, KVBulk: &flowcore.KVBulkElement{ID: "node"}}, "kv_bulk"},
		{flowcore.PipelineNode{Kind: flowcore.NodeAssert, Assert: &flowcore.AssertElement{ID: "node"}}, "assert"},
		{flowcore.PipelineNode{Kind: flowcore.NodeSQL, SQL: &flowcore.SQLElement{ID: "node"}}, "sql"},
		{flowcore.PipelineNode{Kind: flowcore.NodeSQLBulk, SQLBulk: &flowcore.SQLBulkElement{ID: "node"}}, "sql_bulk"},
		{flowcore.PipelineNode{Kind: flowcore.NodeScript, Script: &flowcore.ScriptItem{ID: "node"}}, "script"},
		{flowcore.PipelineNode{Kind: flowcore.NodeHTTPClient, HTTPClient: &flowcore.HTTPClientElement{ID: "node"}}, "http_client"},
		{flowcore.PipelineNode{Kind: flowcore.NodeTemplate, Template: &flowcore.TemplateElement{ID: "node"}}, "template"},
		{flowcore.PipelineNode{Kind: flowcore.NodeHtmlTemplate, HtmlTemplate: &flowcore.HtmlTemplateElement{ID: "node"}}, "template_html"},
		{flowcore.PipelineNode{Kind: flowcore.NodeFileSave, FileSave: &flowcore.FileSaveElement{ID: "node"}}, "file_save"},
		{flowcore.PipelineNode{Kind: flowcore.NodeFileRead, FileRead: &flowcore.FileReadElement{ID: "node"}}, "file_read"},
		{flowcore.PipelineNode{Kind: flowcore.NodeExcelRead, ExcelRead: &flowcore.ExcelReadElement{ID: "node"}}, "excel_read"},
		{flowcore.PipelineNode{Kind: flowcore.NodeExcelWrite, ExcelWrite: &flowcore.ExcelWriteElement{ID: "node"}}, "excel_write"},
		{flowcore.PipelineNode{Kind: flowcore.NodeXMLXPath, XmlXPath: &flowcore.XmlXPathElement{ID: "node"}}, "xml_xpath"},
		{flowcore.PipelineNode{Kind: flowcore.NodeJSONPath, JsonPath: &flowcore.JsonPathElement{ID: "node"}}, "json_path"},
		{flowcore.PipelineNode{Kind: flowcore.NodeYAMLPath, YamlPath: &flowcore.YamlPathElement{ID: "node"}}, "yaml_path"},
		{flowcore.PipelineNode{Kind: flowcore.NodeKafka, Kafka: &flowcore.KafkaElement{ID: "node"}}, "kafka"},
	}
	for _, tc := range tests {
		t.Run(tc.kind, func(t *testing.T) {
			kind, id := nodeIdentityFromAST(tc.node)
			if kind != tc.kind || id != "node" {
				t.Fatalf("identity = %q, %q", kind, id)
			}
		})
	}
}

func TestDatabaseSinkResolvesRegisteredDatabase(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "log.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	sink := NewDatabaseSink(db, "sqlite")
	registry := flowcore.NewRegistry()
	if err := registry.InitDatabases([]flowcore.DatabaseConfig{{Name: "source", Driver: "sqlite", ConnectionString: ":memory:"}}); err != nil {
		t.Fatal(err)
	}
	defer registry.CloseDatabases()
	registry.SetVar("db", "source")
	sink.SetRegistry(registry)
	sink.RegisterNodeTarget("step", NodeDBTarget{NodeKind: "sql", DBName: "{{db}}"})
	if got := sink.resolveDBName("{{db}}"); got != "source" {
		t.Fatalf("resolved database = %q", got)
	}
	identity, err := sink.getOrFetchSessionIdentity(context.Background(), "source")
	if err != nil || identity.SPID == 0 || identity.ApplicationName == "" {
		t.Fatalf("identity = %+v, %v", identity, err)
	}
	cached, err := sink.getOrFetchSessionIdentity(context.Background(), "source")
	if err != nil || cached != identity {
		t.Fatalf("cached identity = %+v, %v", cached, err)
	}
	spid, _, app, _, _ := sink.resolveEventIdentity(context.Background(), flowcore.ExecutionEvent{NodeID: "step"})
	if spid != identity.SPID || app != identity.ApplicationName {
		t.Fatalf("event identity = %v, %q; want %+v", spid, app, identity)
	}
	if _, err := sink.getOrFetchSessionIdentity(context.Background(), "missing"); err == nil {
		t.Fatal("expected missing database error")
	}
}
