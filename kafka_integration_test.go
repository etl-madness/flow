package flow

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
