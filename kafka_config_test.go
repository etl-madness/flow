package flowcore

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
			group="workers" start_offset="latest" commit_offsets="false" idle_timeout="2s"
			output_variable="MESSAGES" tls="true"
			sasl_mechanism="PLAIN" sasl_username="{{USER}}" sasl_password="{{PASSWORD}}"/>
		<kafka id="peek_direct" operation="read" brokers="localhost:9092" topic="events"
			start_offset="earliest" commit_offsets="false" idle_timeout="500ms"
			output_variable="PEEKED"/>
		<kafka id="write" operation="write" brokers="localhost:9092"
			topic="events" db="source">SELECT key, value, headers, timestamp FROM events</kafka>
	</flow></pipeline>`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.FlowNodes) != 3 || cfg.FlowNodes[0].Kind != NodeKafka || cfg.FlowNodes[1].Kind != NodeKafka || cfg.FlowNodes[2].Kind != NodeKafka {
		t.Fatalf("unexpected parsed nodes: %+v", cfg.FlowNodes)
	}
	read := cfg.FlowNodes[0].Kafka
	if read.StartOffset != "latest" || !read.TLS || read.SASLPassword != "{{PASSWORD}}" ||
		read.CommitOffsets == nil || *read.CommitOffsets || read.IdleTimeout != "2s" {
		t.Fatalf("configuration not preserved: %+v", read)
	}
	direct := cfg.FlowNodes[1].Kafka
	if direct.Group != "" || direct.commitOffsetsEnabled() || direct.IdleTimeout != "500ms" {
		t.Fatalf("direct read configuration not preserved: %+v", direct)
	}
	if err := ValidateAST(nil, cfg.FlowNodes, []DatabaseConfig{{Name: "source"}}); err != nil {
		t.Fatal(err)
	}
}

func TestKafkaNodeValidationRejectsInvalidConfigurations(t *testing.T) {
	valid := KafkaElement{ID: "node", Operation: "read", Brokers: "localhost:9092", Topic: "events", Group: "group", OutputVar: "out"}
	boolPtr := func(v bool) *bool { return &v }
	tests := []struct {
		name string
		edit func(*KafkaElement)
		want string
	}{
		{"missing group", func(k *KafkaElement) { k.Group = "" }, "group is required"},
		{"missing group explicit commit", func(k *KafkaElement) { k.Group = ""; k.CommitOffsets = boolPtr(true) }, "group is required"},
		{"both outputs", func(k *KafkaElement) { k.DBName = "db"; k.TargetTable = "events" }, "exactly one"},
		{"invalid offset", func(k *KafkaElement) { k.StartOffset = "middle" }, "start_offset"},
		{"invalid duration", func(k *KafkaElement) { k.Timeout = "soon" }, "timeout"},
		{"invalid idle duration", func(k *KafkaElement) { k.IdleTimeout = "soon" }, "idle_timeout must be a positive duration"},
		{"zero idle duration", func(k *KafkaElement) { k.IdleTimeout = "0s" }, "idle_timeout must be a positive duration"},
		{"idle exceeds default timeout", func(k *KafkaElement) { k.IdleTimeout = "45s" }, "idle_timeout must not exceed timeout"},
		{"idle exceeds explicit timeout", func(k *KafkaElement) { k.Timeout = "2s"; k.IdleTimeout = "5s" }, "idle_timeout must not exceed timeout"},
		{"invalid limit", func(k *KafkaElement) { k.MaxMessages = -1 }, "max_messages"},
		{"write missing source", func(k *KafkaElement) { k.Operation = "write"; k.Group = ""; k.OutputVar = "" }, "exactly one"},
		{"write rejects commit_offsets", func(k *KafkaElement) {
			k.Operation, k.Group, k.OutputVar, k.InputVar = "write", "", "", "in"
			k.CommitOffsets = boolPtr(false)
		}, "consumer options"},
		{"write rejects idle_timeout", func(k *KafkaElement) {
			k.Operation, k.Group, k.OutputVar, k.InputVar = "write", "", "", "in"
			k.IdleTimeout = "1s"
		}, "consumer options"},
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
		<kafka operation="read" brokers="localhost:9092" topic="events" group="workers" idle_timeout="2s" output_variable="out"/>
		<kafka operation="read" brokers="localhost:9092" topic="events" commit_offsets="false" idle_timeout="500ms" output_variable="peek"/>
		<if><kafka operation="write" brokers="localhost:9092" topic="events" input_variable="out"/></if>
		<foreach><kafka operation="read" brokers="localhost:9092" topic="events" group="workers" commit_offsets="true" output_variable="out"/></foreach>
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
