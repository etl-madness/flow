package flow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kerr"
	"github.com/twmb/franz-go/pkg/kgo"
)

type fakeKafkaConsumer struct {
	records   []*kgo.Record
	fetchErr  error
	commitErr error
	onCommit  func()
	committed int
	closed    bool
	deadline  time.Time
}

func (c *fakeKafkaConsumer) PollRecords(context.Context, int) kgo.Fetches {
	return kgo.Fetches{{Topics: []kgo.FetchTopic{{Topic: "events", Partitions: []kgo.FetchPartition{{
		Partition: 0, Records: c.records, Err: c.fetchErr,
	}}}}}}
}

func (c *fakeKafkaConsumer) CommitRecords(ctx context.Context, records ...*kgo.Record) error {
	c.committed += len(records)
	c.deadline, _ = ctx.Deadline()
	if c.onCommit != nil {
		c.onCommit()
	}
	return c.commitErr
}

func (c *fakeKafkaConsumer) CloseAllowingRebalance() { c.closed = true }

func testKafkaRecord(value []byte) *kgo.Record {
	return &kgo.Record{Topic: "events", Partition: 0, Offset: 5, Key: nil, Value: value,
		Timestamp: time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)}
}

func testKafkaElement() KafkaElement {
	return KafkaElement{Operation: "read", Brokers: "localhost:9092", Topic: "events",
		Group: "group", MaxMessages: 10, MaxMessageBytes: 100, MaxBatchBytes: 1000}
}

func TestKafkaNodeUnresponsiveBrokerHonorsTimeout(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	elem := testKafkaElement()
	elem.Brokers, elem.OutputVar, elem.Timeout = listener.Addr().String(), "messages", "100ms"
	var results []ScriptResult
	start := time.Now()
	failed := NewExecutor(NewRegistry()).executeKafkaNode(context.Background(), elem, &results)
	if !failed || len(results) != 1 || !strings.Contains(fmt.Sprint(results[0].ReturnCode), "deadline") {
		t.Fatalf("unresponsive broker result: failed=%v results=%+v", failed, results)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("node did not stop promptly after timeout: %s", elapsed)
	}
}

func TestKafkaProducerUnresponsiveBrokerHonorsTimeout(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	registry := NewRegistry()
	registry.SetVar("messages", `[{"value":""}]`)
	elem := KafkaElement{ID: "write", Operation: "write", Brokers: listener.Addr().String(),
		Topic: "events", InputVar: "messages", Timeout: "100ms"}
	var results []ScriptResult
	start := time.Now()
	failed := NewExecutor(registry).executeKafkaNode(context.Background(), elem, &results)
	if !failed || len(results) != 1 || !strings.Contains(fmt.Sprint(results[0].ReturnCode), "deadline") {
		t.Fatalf("unresponsive broker result: failed=%v results=%+v", failed, results)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("node did not stop promptly after timeout: %s", elapsed)
	}
}

func TestKafkaReadVariableStoresBeforeCommit(t *testing.T) {
	registry := NewRegistry()
	executor := NewExecutor(registry)
	elem := testKafkaElement()
	elem.OutputVar = "messages"
	consumer := &fakeKafkaConsumer{records: []*kgo.Record{testKafkaRecord([]byte{0, 255})}}
	consumer.onCommit = func() {
		var messages []kafkaEnvelope
		if err := json.Unmarshal([]byte(registry.GetVarString("messages")), &messages); err != nil || len(messages) != 1 {
			t.Fatalf("output was not stored before offset commit: %v", err)
		}
		if messages[0].Key != nil || len(messages[0].Value) != 2 || messages[0].Value[1] != 255 {
			t.Fatalf("invalid message output: %+v", messages[0])
		}
	}
	count, err := executor.executeKafkaRead(context.Background(), elem, consumer)
	if err != nil || count != 1 || consumer.committed != 1 || !consumer.closed {
		t.Fatalf("count=%d err=%v consumer=%+v", count, err, consumer)
	}
	if registry.GetVarString("LAST_OUTPUT") != registry.GetVarString("messages") {
		t.Fatal("LAST_OUTPUT did not match named variable")
	}
}

func TestKafkaReadErrorsDoNotCommitOffsets(t *testing.T) {
	for _, tc := range []struct {
		name     string
		consumer fakeKafkaConsumer
	}{
		{"fetch", fakeKafkaConsumer{fetchErr: errors.New("fetch failed")}},
		{"group session lost", fakeKafkaConsumer{fetchErr: &kgo.ErrGroupSession{Err: errors.New("rebalance")}}},
		{"oversize", fakeKafkaConsumer{records: []*kgo.Record{testKafkaRecord(make([]byte, 101))}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			elem := testKafkaElement()
			elem.OutputVar = "messages"
			registry := NewRegistry()
			_, err := NewExecutor(registry).executeKafkaRead(context.Background(), elem, &tc.consumer)
			if err == nil || tc.consumer.committed != 0 || !tc.consumer.closed || registry.GetVar("messages") != nil {
				t.Fatalf("err=%v consumer=%+v", err, tc.consumer)
			}
		})
	}
}

func TestKafkaReadCancellationAndEmptyBatch(t *testing.T) {
	elem := testKafkaElement()
	elem.OutputVar = "messages"
	registry := NewRegistry()
	executor := NewExecutor(registry)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	canceled := &fakeKafkaConsumer{records: []*kgo.Record{testKafkaRecord([]byte("event"))}}
	if _, err := executor.executeKafkaRead(ctx, elem, canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled read returned %v", err)
	}
	if canceled.committed != 0 || !canceled.closed || registry.GetVar("messages") != nil {
		t.Fatalf("canceled read had side effects: %+v", canceled)
	}
	empty := &fakeKafkaConsumer{}
	count, err := executor.executeKafkaRead(context.Background(), elem, empty)
	if err != nil || count != 0 || empty.committed != 0 || !empty.closed ||
		registry.GetVarString("messages") != "[]" {
		t.Fatalf("empty batch: count=%d err=%v consumer=%+v", count, err, empty)
	}
}

func TestKafkaReadSizeBoundaries(t *testing.T) {
	first := testKafkaRecord([]byte("123456"))
	second := testKafkaRecord([]byte("abcdef"))
	second.Offset++
	size := kafkaRecordSize(first)
	for _, tc := range []struct {
		name        string
		messageSize int
		batchSize   int
		wantError   bool
	}{
		{"at limits", size, 2 * size, false},
		{"message over limit", size - 1, 2 * size, true},
		{"batch over limit", size, 2*size - 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			elem := testKafkaElement()
			elem.OutputVar = "messages"
			elem.MaxMessageBytes, elem.MaxBatchBytes = tc.messageSize, tc.batchSize
			consumer := &fakeKafkaConsumer{records: []*kgo.Record{first, second}}
			count, err := NewExecutor(NewRegistry()).executeKafkaRead(context.Background(), elem, consumer)
			if (err != nil) != tc.wantError || !consumer.closed {
				t.Fatalf("count=%d err=%v consumer=%+v", count, err, consumer)
			}
			if tc.wantError && consumer.committed != 0 || !tc.wantError && consumer.committed != 2 {
				t.Fatalf("unexpected offset commits: %d", consumer.committed)
			}
		})
	}
}

func TestKafkaReadDatabaseCommitAndFailure(t *testing.T) {
	registry := NewRegistry()
	err := registry.InitDatabases([]DatabaseConfig{{
		Name: "db", Driver: "sqlite", ConnectionString: filepath.Join(t.TempDir(), "kafka.db"),
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer registry.CloseDatabases()
	db, err := registry.GetDB("db")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE events (
		"topic" TEXT, "partition" INTEGER, "offset" INTEGER, "timestamp" TEXT,
		"key" BLOB, "value" BLOB, "headers" TEXT, UNIQUE("topic", "partition", "offset"))`)
	if err != nil {
		t.Fatal(err)
	}
	elem := testKafkaElement()
	elem.DBName, elem.TargetTable = "db", "events"
	consumer := &fakeKafkaConsumer{records: []*kgo.Record{testKafkaRecord([]byte("event"))}}
	consumer.onCommit = func() {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM events").Scan(&count); err != nil || count != 1 {
			t.Fatalf("database was not committed before offsets: count=%d err=%v", count, err)
		}
	}
	executor := NewExecutor(registry)
	count, err := executor.executeKafkaRead(context.Background(), elem, consumer)
	if err != nil || count != 1 || consumer.committed != 1 || !consumer.closed {
		t.Fatalf("count=%d err=%v consumer=%+v", count, err, consumer)
	}
	duplicate := &fakeKafkaConsumer{records: consumer.records}
	_, err = executor.executeKafkaRead(context.Background(), elem, duplicate)
	if err == nil || duplicate.committed != 0 || !duplicate.closed {
		t.Fatalf("duplicate insert: err=%v consumer=%+v", err, duplicate)
	}
}

func TestKafkaDatabasePreservesNullAndEmptyPayloads(t *testing.T) {
	registry := NewRegistry()
	if err := registry.InitDatabases([]DatabaseConfig{{Name: "db", Driver: "sqlite", ConnectionString: filepath.Join(t.TempDir(), "kafka.db")}}); err != nil {
		t.Fatal(err)
	}
	defer registry.CloseDatabases()
	db, err := registry.GetDB("db")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE events ("topic" TEXT, "partition" INTEGER, "offset" INTEGER, "timestamp" TEXT, "key" BLOB, "value" BLOB, "headers" TEXT)`); err != nil {
		t.Fatal(err)
	}
	first := testKafkaRecord([]byte{})
	second := testKafkaRecord(nil)
	second.Offset++
	second.Key = []byte{}
	elem := testKafkaElement()
	elem.DBName, elem.TargetTable = "db", "events"
	consumer := &fakeKafkaConsumer{records: []*kgo.Record{first, second}}
	if _, err := NewExecutor(registry).executeKafkaRead(context.Background(), elem, consumer); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(`SELECT "key" IS NULL, "value" IS NULL FROM events ORDER BY "offset"`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	expected := [][2]int{{1, 0}, {0, 1}}
	for i := range expected {
		if !rows.Next() {
			t.Fatal("missing message row")
		}
		var keyNull, valueNull int
		if err := rows.Scan(&keyNull, &valueNull); err != nil {
			t.Fatal(err)
		}
		if keyNull != expected[i][0] || valueNull != expected[i][1] {
			t.Fatalf("row %d: null flags = %d, %d", i, keyNull, valueNull)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestKafkaReadDatabaseOffsetCommitFailure(t *testing.T) {
	registry := NewRegistry()
	if err := registry.InitDatabases([]DatabaseConfig{{Name: "db", Driver: "sqlite", ConnectionString: filepath.Join(t.TempDir(), "kafka.db")}}); err != nil {
		t.Fatal(err)
	}

	defer registry.CloseDatabases()
	db, _ := registry.GetDB("db")
	if _, err := db.Exec(`CREATE TABLE events ("topic" TEXT, "partition" INTEGER, "offset" INTEGER, "timestamp" TEXT, "key" BLOB, "value" BLOB, "headers" TEXT)`); err != nil {
		t.Fatal(err)
	}
	elem := testKafkaElement()
	elem.DBName, elem.TargetTable = "db", "events"
	consumer := &fakeKafkaConsumer{records: []*kgo.Record{testKafkaRecord([]byte("event"))}, commitErr: kerr.RebalanceInProgress}
	_, err := NewExecutor(registry).executeKafkaRead(context.Background(), elem, consumer)
	if err == nil || !strings.Contains(err.Error(), "commit Kafka offsets") || !consumer.closed {
		t.Fatalf("err=%v consumer=%+v", err, consumer)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM events").Scan(&count); err != nil || count != 1 {
		t.Fatalf("committed row count=%d err=%v", count, err)
	}
}

func TestKafkaReadDefersOffsetsUntilEnclosingTransaction(t *testing.T) {
	for _, commit := range []bool{true, false} {
		name := "rollback"
		if commit {
			name = "commit"
		}
		t.Run(name, func(t *testing.T) {
			registry := NewRegistry()
			if err := registry.InitDatabases([]DatabaseConfig{{Name: "db", Driver: "sqlite", ConnectionString: filepath.Join(t.TempDir(), "kafka.db")}}); err != nil {
				t.Fatal(err)
			}
			defer registry.CloseDatabases()
			db, err := registry.GetDB("db")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`CREATE TABLE events ("topic" TEXT, "partition" INTEGER, "offset" INTEGER, "timestamp" TEXT, "key" BLOB, "value" BLOB, "headers" TEXT)`); err != nil {
				t.Fatal(err)
			}
			tx, err := db.BeginTx(context.Background(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			executor := NewExecutor(registry)
			executor.pushTx("db", tx)
			defer executor.popTx("db")
			ctx, frame := newTransactionFrame(context.Background(), "db")
			elem := testKafkaElement()
			elem.DBName, elem.TargetTable = "db", "events"
			elem.Timeout = "2s"
			consumer := &fakeKafkaConsumer{records: []*kgo.Record{testKafkaRecord([]byte("event"))}}
			if _, err := executor.executeKafkaRead(ctx, elem, consumer); err != nil {
				t.Fatal(err)
			}
			if consumer.committed != 0 || consumer.closed {
				t.Fatal("consumer was committed or closed before the transaction finished")
			}
			if commit {
				if err := tx.Commit(); err != nil {
					t.Fatal(err)
				}
				if err := frame.commit(ctx); err != nil {
					t.Fatal(err)
				}
				if consumer.committed != 1 {
					t.Fatal("offset not committed after transaction commit")
				}
				if consumer.deadline.IsZero() || time.Until(consumer.deadline) > 2*time.Second {
					t.Fatal("deferred offset commit did not use the node timeout")
				}
			} else {
				if err := tx.Rollback(); err != nil {
					t.Fatal(err)
				}
				frame.cleanup()
				if consumer.committed != 0 {
					t.Fatal("offset committed after rollback")
				}
			}
			if !consumer.closed {
				t.Fatal("consumer was not closed")
			}
		})
	}
}
