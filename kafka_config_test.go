package flow

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestKafkaNodeParsingAndValidation(t *testing.T) {
	cfg, err := ParseXMLConfig([]byte(`<pipeline><flow>
		<kafka id="read" operation="read" brokers="{{BROKERS}}" topic="events"
			group="workers" start_offset="latest" output_variable="MESSAGES" tls="true"
			sasl_mechanism="PLAIN" sasl_username="{{USER}}" sasl_password="{{PASSWORD}}"/>
		<kafka id="write" operation="write" brokers="localhost:9092"
			topic="events" db="source">SELECT key, value, headers, timestamp FROM events</kafka>
	</flow></pipeline>`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.FlowNodes) != 2 || cfg.FlowNodes[0].Kind != NodeKafka || cfg.FlowNodes[1].Kind != NodeKafka {
		t.Fatalf("unexpected parsed nodes: %+v", cfg.FlowNodes)
	}
	read := cfg.FlowNodes[0].Kafka
	if read.StartOffset != "latest" || !read.TLS || read.SASLPassword != "{{PASSWORD}}" {
		t.Fatalf("configuration not preserved: %+v", read)
	}
	if err := ValidateAST(nil, cfg.FlowNodes, []DatabaseConfig{{Name: "source"}}); err != nil {
		t.Fatal(err)
	}
}

func TestKafkaNodeValidationRejectsInvalidConfigurations(t *testing.T) {
	valid := KafkaElement{ID: "node", Operation: "read", Brokers: "localhost:9092", Topic: "events", Group: "group", OutputVar: "out"}
	tests := []struct {
		name string
		edit func(*KafkaElement)
		want string
	}{
		{"missing group", func(k *KafkaElement) { k.Group = "" }, "group is required"},
		{"both outputs", func(k *KafkaElement) { k.DBName = "db"; k.TargetTable = "events" }, "exactly one"},
		{"invalid offset", func(k *KafkaElement) { k.StartOffset = "middle" }, "start_offset"},
		{"invalid duration", func(k *KafkaElement) { k.Timeout = "soon" }, "timeout"},
		{"invalid limit", func(k *KafkaElement) { k.MaxMessages = -1 }, "max_messages"},
		{"write missing source", func(k *KafkaElement) { k.Operation = "write"; k.Group = ""; k.OutputVar = "" }, "exactly one"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			elem := valid
			tc.edit(&elem)
			err := ValidateAST(nil, []PipelineNode{{Kind: NodeKafka, Kafka: &elem}}, []DatabaseConfig{{Name: "db"}})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
		})
	}
}

func TestKafkaNodeSchema(t *testing.T) {
	if _, err := exec.LookPath("xmllint"); err != nil {
		t.Skip("xmllint is not available")
	}
	xmlPath := filepath.Join(t.TempDir(), "pipeline.xml")
	xml := `<pipeline><flow><group>
		<kafka operation="read" brokers="localhost:9092" topic="events" group="workers" output_variable="out"/>
		<if><kafka operation="write" brokers="localhost:9092" topic="events" input_variable="out"/></if>
		<foreach><kafka operation="read" brokers="localhost:9092" topic="events" group="workers" output_variable="out"/></foreach>
	</group></flow></pipeline>`
	if err := os.WriteFile(xmlPath, []byte(xml), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateXSD(xmlPath, filepath.Join("xsd", "pipeline.xsd")); err != nil {
		t.Fatal(err)
	}
}

func TestKafkaExamplePipelinesParse(t *testing.T) {
	for _, name := range []string{"variable-roundtrip.xml", "kafka-to-sqlite.xml", "sqlite-to-kafka.xml"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("docs", "examples", "kafka", name)
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := ParseXMLConfig(raw)
			if err != nil {
				t.Fatal(err)
			}
			if err := ValidateAST(cfg.PreflightNodes, cfg.FlowNodes, cfg.Databases); err != nil {
				t.Fatal(err)
			}
			if _, err := exec.LookPath("xmllint"); err == nil {
				if err := ValidateXSD(path, filepath.Join("xsd", "pipeline.xsd")); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
