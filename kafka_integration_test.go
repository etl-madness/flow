package flowcore

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestKafkaBrokerIntegration(t *testing.T) {
	brokers := os.Getenv("FLOW_KAFKA_TEST_BROKERS")
	topic := os.Getenv("FLOW_KAFKA_TEST_TOPIC")
	if brokers == "" || topic == "" {
		t.Skip("set FLOW_KAFKA_TEST_BROKERS and FLOW_KAFKA_TEST_TOPIC to use a dedicated Kafka topic")
	}
	registry := NewRegistry()
	payload := fmt.Sprintf("flow-integration-%d", time.Now().UnixNano())
	input, err := json.Marshal([]kafkaEnvelope{{Key: []byte("integration"), Value: []byte(payload)}})
	if err != nil {
		t.Fatal(err)
	}
	registry.SetVar("input", string(input))
	base := KafkaElement{Brokers: brokers, Topic: topic, Timeout: "30s",
		MaxMessages: 1000, MaxMessageBytes: 1024, MaxBatchBytes: 4 << 20}
	write := base
	write.ID, write.Operation, write.InputVar = "write", "write", "input"
	read := base
	read.ID, read.Operation, read.OutputVar = "read", "read", "output"
	read.Group = topic + "-variable"
	read.StartOffset = "earliest"
	_, err = NewExecutor(registry).Execute(context.Background(), []PipelineNode{
		{Kind: NodeKafka, Kafka: &write}, {Kind: NodeKafka, Kafka: &read},
	})
	if err != nil {
		t.Fatal(err)
	}
	var messages []kafkaEnvelope
	if err := json.Unmarshal([]byte(registry.GetVarString("output")), &messages); err != nil {
		t.Fatal(err)
	}
	for _, message := range messages {
		if string(message.Key) == "integration" && string(message.Value) == payload {
			return
		}
	}
	t.Fatal("produced message was not found; use a dedicated empty test topic")
}

func TestKafkaBrokerReadWithoutCommitAndIdleTimeoutIntegration(t *testing.T) {
	brokers := os.Getenv("FLOW_KAFKA_TEST_BROKERS")
	topic := os.Getenv("FLOW_KAFKA_TEST_TOPIC")
	if brokers == "" || topic == "" {
		t.Skip("set FLOW_KAFKA_TEST_BROKERS and FLOW_KAFKA_TEST_TOPIC to use a dedicated Kafka topic")
	}

	registry := NewRegistry()
	payload := fmt.Sprintf("flow-nocommit-%d", time.Now().UnixNano())
	input, err := json.Marshal([]kafkaEnvelope{{Key: []byte("peek-key"), Value: []byte(payload)}})
	if err != nil {
		t.Fatal(err)
	}
	registry.SetVar("input", string(input))
	executor := NewExecutor(registry)

	base := KafkaElement{
		Brokers: brokers, Topic: topic, Timeout: "30s",
		MaxMessages: 1000, MaxMessageBytes: 1024, MaxBatchBytes: 4 << 20,
	}
	write := base
	write.ID, write.Operation, write.InputVar = "write_peek", "write", "input"
	if results, err := executor.Execute(context.Background(), []PipelineNode{{Kind: NodeKafka, Kafka: &write}}); err != nil {
		t.Fatalf("publish message: %v; results: %+v", err, results)
	}

	assertContainsPayload := func(varName string) {
		t.Helper()
		var messages []kafkaEnvelope
		if err := json.Unmarshal([]byte(registry.GetVarString(varName)), &messages); err != nil {
			t.Fatalf("unmarshal %s: %v", varName, err)
		}
		for _, m := range messages {
			if string(m.Key) == "peek-key" && string(m.Value) == payload {
				return
			}
		}
		t.Fatalf("expected payload %q in %s, got %d message(s)", payload, varName, len(messages))
	}

	noCommit := false

	// 1. Groupless direct read without commit.
	directRead := base
	directRead.ID, directRead.Operation = "direct_read", "read"
	directRead.StartOffset = "earliest"
	directRead.CommitOffsets = &noCommit
	directRead.OutputVar = "direct_out"
	if results, err := executor.Execute(context.Background(), []PipelineNode{{Kind: NodeKafka, Kafka: &directRead}}); err != nil {
		t.Fatalf("direct groupless read: %v; results: %+v", err, results)
	}
	assertContainsPayload("direct_out")

	// 2. Group peek twice without committing offsets; both reads must see the uncommitted message.
	groupName := fmt.Sprintf("%s-peek-%d", topic, time.Now().UnixNano())
	groupPeek := base
	groupPeek.ID, groupPeek.Operation = "group_peek", "read"
	groupPeek.Group, groupPeek.StartOffset = groupName, "earliest"
	groupPeek.CommitOffsets = &noCommit
	groupPeek.OutputVar = "peek_out"
	for attempt := 1; attempt <= 2; attempt++ {
		registry.SetVar("peek_out", "")
		if results, err := executor.Execute(context.Background(), []PipelineNode{{Kind: NodeKafka, Kafka: &groupPeek}}); err != nil {
			t.Fatalf("group peek #%d: %v; results: %+v", attempt, err, results)
		}
		assertContainsPayload("peek_out")
	}

	// 3. Read with commit_offsets enabled (default) to advance the group past all current messages.
	commitRead := base
	commitRead.ID, commitRead.Operation = "commit_read", "read"
	commitRead.Group, commitRead.StartOffset = groupName, "earliest"
	commitRead.OutputVar = "commit_out"
	if results, err := executor.Execute(context.Background(), []PipelineNode{{Kind: NodeKafka, Kafka: &commitRead}}); err != nil {
		t.Fatalf("committing group read: %v; results: %+v", err, results)
	}
	assertContainsPayload("commit_out")

	// 4. Subsequent read on the caught-up group with idle_timeout should cleanly return 0 messages.
	idleRead := base
	idleRead.ID, idleRead.Operation = "idle_read", "read"
	idleRead.Group, idleRead.StartOffset = groupName, "earliest"
	idleRead.IdleTimeout = "500ms"
	idleRead.OutputVar = "idle_out"
	results, err := executor.Execute(context.Background(), []PipelineNode{{Kind: NodeKafka, Kafka: &idleRead}})
	if err != nil {
		t.Fatalf("idle_timeout read on empty/caught-up group failed: %v; results: %+v", err, results)
	}
	if got := registry.GetVarString("idle_out"); got != "[]" {
		t.Fatalf("expected empty JSON array from idle_timeout read, got %s", got)
	}
}

func TestKafkaBrokerDatabaseIntegration(t *testing.T) {
	brokers := os.Getenv("FLOW_KAFKA_TEST_BROKERS")
	topic := os.Getenv("FLOW_KAFKA_TEST_TOPIC")
	if brokers == "" || topic == "" {
		t.Skip("set FLOW_KAFKA_TEST_BROKERS and FLOW_KAFKA_TEST_TOPIC to use a dedicated Kafka topic")
	}

	registry := NewRegistry()
	if err := registry.InitDatabases([]DatabaseConfig{{
		Name: "db", Driver: "sqlite", ConnectionString: filepath.Join(t.TempDir(), "kafka.db"),
	}}); err != nil {
		t.Fatal(err)
	}
	defer registry.CloseDatabases()
	db, err := registry.GetDB("db")
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		`CREATE TABLE source ("key" BLOB, "value" BLOB, "headers" TEXT, "timestamp" TEXT)`,
		`CREATE TABLE received ("topic" TEXT, "partition" INTEGER, "offset" INTEGER, "timestamp" TEXT, "key" BLOB, "value" BLOB, "headers" TEXT)`,
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	payload := fmt.Sprintf("database-%d", time.Now().UnixNano())
	if _, err := db.Exec(`INSERT INTO source VALUES (?, ?, ?, ?)`, []byte("sql"), []byte(payload),
		`[{"key":"origin","value":"c3Fs"}]`, "2026-12-11T12:00:00Z"); err != nil {
		t.Fatal(err)
	}
	executor := NewExecutor(registry)
	base := KafkaElement{Brokers: brokers, Topic: topic, Timeout: "30s",
		MaxMessages: 1000, MaxMessageBytes: 1024, MaxBatchBytes: 4 << 20}
	write := base
	write.ID, write.Operation, write.DBName = "publish_db", "write", "db"
	write.Query = `SELECT "key", "value", "headers", "timestamp" FROM source`
	if results, err := executor.Execute(context.Background(), []PipelineNode{{Kind: NodeKafka, Kafka: &write}}); err != nil {
		t.Fatalf("publish database row: %v; results: %+v", err, results)
	}

	read := base
	read.ID, read.Operation, read.DBName, read.TargetTable = "read_db", "read", "db", "received"
	read.Group, read.StartOffset = topic+"-database", "earliest"
	consumer := PipelineNode{Kind: NodeKafka, Kafka: &read}
	group := PipelineNode{Kind: NodeGroup, GroupID: "transaction", DBName: "db", Transaction: true}
	group.Children = []PipelineNode{consumer, {
		Kind: NodeAssert, Assert: &AssertElement{ID: "rollback", Var: "unset", Equals: "expected", Message: "intentional rollback"},
	}}
	results, err := executor.Execute(context.Background(), []PipelineNode{group})
	if err == nil || len(results) == 0 || results[len(results)-1].ReturnCode != "intentional rollback" {
		t.Fatalf("expected intentional rollback: error=%v results=%+v", err, results)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM received`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rollback left %d database rows: %v", count, err)
	}

	group.Children = []PipelineNode{consumer}
	if results, err := executor.Execute(context.Background(), []PipelineNode{group}); err != nil {
		t.Fatalf("consume after rollback: %v; results: %+v", err, results)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM received WHERE "key" = ? AND "value" = ?`,
		[]byte("sql"), []byte(payload)).Scan(&count); err != nil || count != 1 {
		t.Fatalf("database message not redelivered after rollback: count=%d error=%v", count, err)
	}

	write = base
	write.ID, write.Operation, write.InputVar = "publish_next", "write", "next_input"
	read = base
	read.ID, read.Operation, read.OutputVar = "read_next", "read", "next_output"
	read.Group, read.StartOffset = topic+"-database", "earliest"
	previous := payload
	for _, suffix := range []string{"-next", "-after-variable-commit"} {
		nextPayload := payload + suffix
		input, err := json.Marshal([]kafkaEnvelope{{Key: []byte("next"), Value: []byte(nextPayload)}})
		if err != nil {
			t.Fatal(err)
		}
		registry.SetVar("next_input", string(input))
		if results, err := executor.Execute(context.Background(), []PipelineNode{{Kind: NodeKafka, Kafka: &write}}); err != nil {
			t.Fatalf("publish follow-up message: %v; results: %+v", err, results)
		}
		if results, err := executor.Execute(context.Background(), []PipelineNode{{Kind: NodeKafka, Kafka: &read}}); err != nil {
			t.Fatalf("read committed offset: %v; results: %+v", err, results)
		}
		var messages []kafkaEnvelope
		if err := json.Unmarshal([]byte(registry.GetVarString("next_output")), &messages); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, message := range messages {
			if string(message.Value) == previous {
				t.Fatal("previously committed message was replayed")
			}
			if string(message.Value) == nextPayload {
				found = true
			}
		}
		if !found {
			t.Fatal("follow-up message was not consumed")
		}
		previous = nextPayload
	}
}

func TestKafkaExamplePipelinesLive(t *testing.T) {
	brokers := os.Getenv("FLOW_KAFKA_TEST_BROKERS")
	topicPrefix := os.Getenv("FLOW_KAFKA_EXAMPLE_TEST_TOPIC_PREFIX")
	if brokers == "" || topicPrefix == "" {
		t.Skip("set FLOW_KAFKA_TEST_BROKERS and FLOW_KAFKA_EXAMPLE_TEST_TOPIC_PREFIX to use dedicated Kafka topics")
	}
	cases := []struct {
		file, suffix, key, value string
		databaseOutput           bool
	}{
		{"variable-roundtrip.xml", "variable", "user:1", "hello from Flow", false},
		{"kafka-to-sqlite.xml", "to-sqlite", "order-1", "order created", true},
		{"sqlite-to-kafka.xml", "from-sqlite", "order-1", "order created", false},
	}
	for _, tc := range cases {
		t.Run(tc.suffix, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("docs", "examples", "kafka", tc.file))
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
			registry := NewRegistry()
			if err := registry.InitVariables(cfg.Variables); err != nil {
				t.Fatal(err)
			}
			registry.SetVar("KAFKA_BROKERS", brokers)
			registry.SetVar("KAFKA_TOPIC", topicPrefix+"-"+tc.suffix)
			registry.SetVar("KAFKA_GROUP", topicPrefix+"-"+tc.suffix+"-reader")
			if err := registry.InitDatabases(cfg.Databases); err != nil {
				t.Fatal(err)
			}
			defer registry.CloseDatabases()
			results, err := NewExecutor(registry).Execute(context.Background(), cfg.FlowNodes)
			if err != nil {
				t.Fatalf("run example: %v; results: %+v", err, results)
			}
			if tc.databaseOutput {
				db, err := registry.GetDB("local")
				if err != nil {
					t.Fatal(err)
				}
				var count int
				if err := db.QueryRow(`SELECT COUNT(*) FROM kafka_events WHERE "key" = ? AND "value" = ?`,
					[]byte(tc.key), []byte(tc.value)).Scan(&count); err != nil || count == 0 {
					t.Fatalf("expected message in SQLite: count=%d error=%v", count, err)
				}
				return
			}
			var messages []kafkaEnvelope
			if err := json.Unmarshal([]byte(registry.GetVarString("RECEIVED_MESSAGES")), &messages); err != nil {
				t.Fatal(err)
			}
			for _, message := range messages {
				if string(message.Key) == tc.key && string(message.Value) == tc.value {
					return
				}
			}
			t.Fatal("expected message not found in output variable")
		})
	}
}
