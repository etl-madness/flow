package main

import (
	"encoding/xml"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/etl-madness/flowcore"
)

func TestV150ExamplesParseAndAvoidLegacyVariableAttrs(t *testing.T) {
	patterns := []string{
		filepath.Join("examples", "*.xml"),
		filepath.Join("db_importer", "*.xml"),
	}
	legacyDisallowed := map[string]bool{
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

	checked := 0
	for _, pat := range patterns {
		files, err := filepath.Glob(pat)
		if err != nil {
			t.Fatalf("glob %s: %v", pat, err)
		}
		for _, f := range files {
			raw, _, err := LoadResourceVerified(t.Context(), f, SecurityOptions{})
			if err != nil {
				t.Fatalf("read %s: %v", f, err)
			}
			// Check root element tag
			dec := xml.NewDecoder(strings.NewReader(string(raw)))
			var rootTag string
			for {
				tok, err := dec.Token()
				if err != nil {
					break
				}
				if se, ok := tok.(xml.StartElement); ok {
					rootTag = strings.ToLower(se.Name.Local)
					break
				}
			}
			if rootTag != "pipeline" {
				continue
			}

			checked++
			if _, err := flowcore.ParseXMLConfig(raw); err != nil {
				t.Errorf("%s failed flowcore.ParseXMLConfig: %v", f, err)
			}

			// Walk all XML elements to ensure no legacy variable attributes remain on execution nodes
			dec2 := xml.NewDecoder(strings.NewReader(string(raw)))
			for {
				tok, err := dec2.Token()
				if err != nil {
					break
				}
				se, ok := tok.(xml.StartElement)
				if !ok {
					continue
				}
				tag := strings.ToLower(se.Name.Local)
				if tag == "pipeline" || tag == "variables" || tag == "variable" || tag == "databases" || tag == "database" {
					continue
				}
				for _, attr := range se.Attr {
					name := strings.ToLower(attr.Name.Local)
					if legacyDisallowed[name] {
						t.Errorf("%s: <%s> still uses legacy attribute %q", f, tag, attr.Name.Local)
					}
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("expected at least one pipeline XML example to be checked")
	}
}

func TestV150XSDValidationAndLegacyRejection(t *testing.T) {
	absXSD, err := filepath.Abs(filepath.Join("xsd", "pipeline.xsd"))
	if err != nil {
		t.Fatalf("abs xsd path: %v", err)
	}

	validV150XML := `<?xml version="1.0" encoding="UTF-8"?>
<pipeline name="v150_canonical">
    <variables>
        <variable name="ENV" type="string" value="prod" />
        <variable name="QUERY_SQL" type="string" value="SELECT 1" />
    </variables>
    <databases>
        <database name="main_db" driver="sqlite" connection_string=":memory:" />
        <database name="kv_db" driver="bbolt" connection_string="kv.db" />
        <database name="hdfs_web" driver="webhdfs" connection_string="http://namenode:9870/webhdfs/v1" />
    </databases>
    <preflight>
        <assert id="chk_env" input_variable="ENV" equals="prod" on_failure="set_var" output_variable="ASSERT_FAILED" fail_val="true" />
    </preflight>
    <flow>
        <group id="grp" input_variable="ENV" equals="prod" transaction="true" db="main_db">
            <sql id="s1" db="main_db" input_variable="QUERY_SQL" output_variable="SQL_OUT">SELECT 1</sql>
            <sql_bulk id="sb1" db="main_db" target_table="dest" input_variable="QUERY_SQL" output_variable="BULK_OUT">SELECT 1</sql_bulk>
        </group>
        <if id="branch" input_variable="ENV" equals="prod">
            <then>
                <script id="sc1" language="go" input_variable="QUERY_SQL" output_variable="SCRIPT_OUT">package main; func main() {}</script>
                <template id="t1" output_variable="TMPL_OUT">Hello {{.ENV}}</template>
                <html_template id="ht1" output_variable="HTML_OUT">&lt;b&gt;{{.ENV}}&lt;/b&gt;</html_template>
                <file_save id="fs1" path="out.txt" input_variable="TMPL_OUT" append="false" />
                <file_read id="fr1" path="out.txt" output_variable="FILE_CONTENT" />
                <excel_write id="ew1" file="out.xlsx" db="main_db" input_variable="QUERY_SQL" />
                <excel_read id="er1" file="out.xlsx" output_variable="EXCEL_ROWS" />
                <json_path id="jp1" input_variable="FILE_CONTENT" path="$.id" output_variable="JP_OUT" />
                <yaml_path id="yp1" input_variable="FILE_CONTENT" path="$.id" output_variable="YP_OUT" />
                <xml_xpath id="xp1" input_variable="FILE_CONTENT" xpath="//id" output_variable="XP_OUT" />
                <kv id="kv1" db="kv_db" op="get" key="k1" input_variable="FILE_CONTENT" output_variable="KV_OUT" />
                <kv_bulk id="kvb1" db="main_db" target_db="kv_db" bucket="b1" input_variable="QUERY_SQL" output_variable="KVB_OUT" />
                <http_client id="hc1" uri="https://example.com/api" method="GET" output_variable="HTTP_BODY" status_code_var="HTTP_CODE" />
                <hdfs id="hd1" db="hdfs_web" op="list" remote_path="/data" output_variable="HDFS_LIST" />
                <hadoop_job id="hj1" engine="livy" url="http://livy:8998" file="hdfs:///app.jar" job_id_var="JID" output_variable="JSTATUS" />
                <kafka id="kr1" operation="read" brokers="broker:9092" topic="events" group="flow" idle_timeout="1s" output_variable="KafkaPayload" />
                <kafka id="kr_peek" operation="read" brokers="broker:9092" topic="events" commit_offsets="false" idle_timeout="500ms" output_variable="KafkaPeek" />
                <kafka id="kw1" operation="write" brokers="broker:9092" topic="events" input_variable="KafkaPayload" />
            </then>
        </if>
        <foreach id="fe1" db="main_db" input_variable="QUERY_SQL">
            <sql id="fe_sql" db="main_db">SELECT 1</sql>
        </foreach>
        <while id="wh1" input_variable="ENV" equals="prod" max_iterations="1">
            <sql id="wh_sql" db="main_db">SELECT 1</sql>
        </while>
    </flow>
</pipeline>`

	tmpDir := t.TempDir()
	validPath := filepath.Join(tmpDir, "valid_v150.xml")
	if err := os.WriteFile(validPath, []byte(validV150XML), 0600); err != nil {
		t.Fatal(err)
	}
	if err := flowcore.ValidateXSD(validPath, absXSD); err != nil {
		t.Fatalf("expected canonical v1.5.0 pipeline to pass XSD validation, got: %v", err)
	}

	cfg, err := flowcore.ParseXMLConfig([]byte(validV150XML))
	if err != nil {
		t.Fatalf("ParseXMLConfig failed: %v", err)
	}
	if err := flowcore.ValidateAST(cfg.PreflightNodes, cfg.FlowNodes, cfg.Databases); err != nil {
		t.Fatalf("ValidateAST failed: %v", err)
	}

	// Legacy attribute 'output_var' must be rejected by v1.5.0 XSD
	legacyPath := filepath.Join(tmpDir, "legacy_invalid.xml")
	legacyXML := `<?xml version="1.0" encoding="UTF-8"?>
<pipeline>
    <databases><database name="main_db" driver="sqlite" connection_string=":memory:" /></databases>
    <flow><sql id="s1" db="main_db" output_var="OLD">SELECT 1</sql></flow>
</pipeline>`
	if err := os.WriteFile(legacyPath, []byte(legacyXML), 0600); err != nil {
		t.Fatal(err)
	}
	if err := flowcore.ValidateXSD(legacyPath, absXSD); err == nil {
		t.Fatal("expected legacy output_var attribute to be rejected by v1.5.0 pipeline.xsd")
	}
}

func TestV150MermaidAndXSLTInputVariable(t *testing.T) {
	pipelineXML := `<?xml version="1.0" encoding="UTF-8"?>
<pipeline>
    <flow>
        <if id="check_ready" input_variable="READY_FLAG" equals="yes">
            <then><sql id="run_sql" db="main_db">SELECT 1</sql></then>
        </if>
        <while id="poll_job" input_variable="JOB_STATE" equals="RUNNING">
            <script id="step_poll" language="go">package main; func main() {}</script>
        </while>
    </flow>
</pipeline>`

	diagram, err := generateMermaid([]byte(pipelineXML))
	if err != nil {
		t.Fatalf("generateMermaid failed: %v", err)
	}
	for _, want := range []string{"READY_FLAG == yes", "poll_job (JOB_STATE)"} {
		if !strings.Contains(*diagram, want) {
			t.Errorf("Mermaid diagram missing %q:\n%s", want, *diagram)
		}
	}
}

func TestOptionsXSD_AcceptsHttpAndHttpsXsiAndSchemaLocation(t *testing.T) {
	if _, err := exec.LookPath("xmllint"); err != nil {
		t.Skip("xmllint not available")
	}
	absXSD, err := filepath.Abs(filepath.Join("xsd", "options.xsd"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for i, xmlDoc := range []string{
		`<flow_cli_options xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="http://raw.githubusercontent.com/etl-madness/flow/main/xsd/options.xsd"><options><format>stream</format></options></flow_cli_options>`,
		`<flow_cli_options xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="https://raw.githubusercontent.com/etl-madness/flow/main/xsd/options.xsd"><options><format>stream</format></options></flow_cli_options>`,
		`<flow_cli_options xmlns:xsi="https://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="http://raw.githubusercontent.com/etl-madness/flow/main/xsd/options.xsd"><options><format>stream</format></options></flow_cli_options>`,
		`<flow_cli_options xmlns:xsi="https://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="https://raw.githubusercontent.com/etl-madness/flow/main/xsd/options.xsd"><options><format>stream</format></options></flow_cli_options>`,
	} {
		p := filepath.Join(dir, filepath.Base(t.Name())+string(rune('a'+i))+".xml")
		if err := os.WriteFile(p, []byte(xmlDoc), 0600); err != nil {
			t.Fatal(err)
		}
		if err := flowcore.ValidateXSD(p, absXSD); err != nil {
			t.Fatalf("variant %d failed options.xsd validation: %v", i, err)
		}
	}

	badPath := filepath.Join(dir, "bad_options.xml")
	if err := os.WriteFile(badPath, []byte(`<flow_cli_options bogus="1"><options><format>stream</format></options></flow_cli_options>`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := flowcore.ValidateXSD(badPath, absXSD); err == nil {
		t.Fatal("expected unknown root attribute on flow_cli_options to fail options.xsd validation")
	}
}
