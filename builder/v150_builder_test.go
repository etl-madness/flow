package builder

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/etl-madness/flowcore"
)

func TestV150CatalogUsesCanonicalVariableFieldsAndValidDefaultXML(t *testing.T) {
	cat := GetCatalog()
	disallowedFieldNames := map[string]bool{
		"var":         true,
		"variable":    true,
		"if_var":      true,
		"output_var":  true,
		"out_var":     true,
		"fail_var":    true,
		"into":        true,
		"source":      true,
		"status_into": true,
	}

	absXSD, err := filepath.Abs(filepath.Join("..", "xsd", "pipeline.xsd"))
	if err != nil {
		t.Fatalf("abs xsd: %v", err)
	}
	tmpDir := t.TempDir()

	for _, comp := range cat.Components {
		for _, f := range comp.Fields {
			if disallowedFieldNames[f.Name] {
				t.Errorf("component %q still exposes legacy field %q", comp.Type, f.Name)
			}
		}

		// Validate DefaultXML wrapped in a minimal pipeline against flowcore.ParseXMLConfig and xsd/pipeline.xsd
		var wrapped string
		switch comp.Section {
		case "variables":
			wrapped = fmt.Sprintf("<pipeline><variables>%s</variables></pipeline>", comp.DefaultXML)
		case "databases":
			wrapped = fmt.Sprintf("<pipeline><databases>%s</databases></pipeline>", comp.DefaultXML)
		case "preflight":
			if comp.Tag == "preflight" {
				wrapped = fmt.Sprintf("<pipeline>%s</pipeline>", comp.DefaultXML)
			} else {
				wrapped = fmt.Sprintf("<pipeline><preflight>%s</preflight></pipeline>", comp.DefaultXML)
			}
		default:
			wrapped = fmt.Sprintf("<pipeline><flow>%s</flow></pipeline>", comp.DefaultXML)
		}

		if _, err := flowcore.ParseXMLConfig([]byte(wrapped)); err != nil {
			t.Errorf("component %q DefaultXML failed ParseXMLConfig: %v\nXML:\n%s", comp.Type, err, wrapped)
		}

		xmlPath := filepath.Join(tmpDir, comp.Type+".xml")
		if err := os.WriteFile(xmlPath, []byte(wrapped), 0600); err != nil {
			t.Fatal(err)
		}
		if err := flowcore.ValidateXSD(xmlPath, absXSD); err != nil {
			t.Errorf("component %q DefaultXML failed XSD validation: %v\nXML:\n%s", comp.Type, err, wrapped)
		}
	}
}

func TestV150ImporterMigratesLegacyVariableAttributes(t *testing.T) {
	storage, err := NewStorage(filepath.Join(t.TempDir(), "migrate.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()

	legacyXML := `<pipeline name="legacy_migration">
    <variables>
        <variable name="ENV" value="prod" />
    </variables>
    <databases>
        <database name="db1" driver="sqlite" connection_string=":memory:" />
    </databases>
    <preflight>
        <assert id="a1" var="ENV" equals="prod" fail_var="FAILED_FLAG" />
    </preflight>
    <flow>
        <group id="g1" if_var="ENV" equals="prod">
            <sql id="s1" db="db1" var="SQL_SRC" output_var="SQL_OUT">SELECT 1</sql>
            <template id="t1" into="RENDERED">Hi</template>
            <file_read id="fr1" path="in.txt" var="READ_OUT" />
            <file_save id="fs1" path="out.txt" source="RENDERED" />
            <http_client id="hc1" uri="https://example.com" into="BODY_OUT" status_into="CODE_OUT" />
            <hdfs id="h1" db="db1" op="list" remote_path="/" out_var="HDFS_OUT" />
        </group>
        <if id="if1" var="ENV" equals="prod">
            <then><script id="sc1" language="go" variable="CODE_VAR" out_var="SC_OUT">package main; func main() {}</script></then>
        </if>
    </flow>
</pipeline>`

	sc, err := ImportPipelineFromBytes([]byte(legacyXML), "legacy_migration", "legacy_migration", "legacy.xml", storage)
	if err != nil {
		t.Fatalf("ImportPipelineFromBytes failed: %v", err)
	}

	exported, err := storage.ExportPipelineXML(sc.Name)
	if err != nil {
		t.Fatalf("ExportPipelineXML failed: %v", err)
	}

	for _, mustHave := range []string{
		`<assert id="a1" input_variable="ENV" equals="prod" output_variable="FAILED_FLAG"`,
		`<group id="g1" input_variable="ENV" equals="prod">`,
		`<sql id="s1" db="db1" input_variable="SQL_SRC" output_variable="SQL_OUT">`,
		`<template id="t1" output_variable="RENDERED">`,
		`<file_read id="fr1" path="in.txt" output_variable="READ_OUT"`,
		`<file_save id="fs1" path="out.txt" input_variable="RENDERED"`,
		`<http_client id="hc1" output_variable="BODY_OUT" status_code_var="CODE_OUT" uri="https://example.com"`,
		`<hdfs id="h1" db="db1" output_variable="HDFS_OUT" op="list" remote_path="/"`,
		`<if id="if1" input_variable="ENV" equals="prod">`,
		`<script id="sc1" input_variable="CODE_VAR" output_variable="SC_OUT" language="go">`,
	} {
		if !strings.Contains(exported, mustHave) {
			t.Errorf("exported XML missing migrated snippet %q:\n%s", mustHave, exported)
		}
	}

	absXSD, err := filepath.Abs(filepath.Join("..", "xsd", "pipeline.xsd"))
	if err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(t.TempDir(), "migrated.xml")
	if err := os.WriteFile(outPath, []byte(exported), 0600); err != nil {
		t.Fatal(err)
	}
	if err := flowcore.ValidateXSD(outPath, absXSD); err != nil {
		t.Fatalf("migrated exported XML failed XSD validation: %v\n%s", err, exported)
	}
}
