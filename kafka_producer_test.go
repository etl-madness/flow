package flowcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"
	_ "modernc.org/sqlite"
)

type kafkaProducerFunc func(context.Context, ...*kgo.Record) kgo.ProduceResults

func (f kafkaProducerFunc) ProduceSync(ctx context.Context, records ...*kgo.Record) kgo.ProduceResults {
	return f(ctx, records...)
}

func kafkaProduceTestElement() KafkaElement {
	return KafkaElement{
		Topic:           "configured-topic",
		MaxMessages:     10,
		MaxMessageBytes: 1024,
		MaxBatchBytes:   4096,
	}
}

func TestExecuteKafkaProduceInputVariable(t *testing.T) {
	registry := NewRegistry()
	registry.SetVar("messages", `[{"topic":"ignored","key":"aw==","value":"dg==","headers":[{"key":"x","value":"eQ=="},{"key":"x","value":"eg=="}]}]`)
	executor := NewExecutor(registry)
	elem := kafkaProduceTestElement()
	elem.InputVar = "messages"

	called := false
	count, err := executor.executeKafkaProduce(context.Background(), elem, kafkaProducerFunc(func(_ context.Context, records ...*kgo.Record) kgo.ProduceResults {
		called = true
		if len(records) != 1 || records[0].Topic != elem.Topic || string(records[0].Key) != "k" ||
			string(records[0].Value) != "v" || len(records[0].Headers) != 2 ||
			records[0].Headers[0].Key != "x" || string(records[0].Headers[1].Value) != "z" {
			t.Fatalf("unexpected produced records: %+v", records)
		}
		return kgo.ProduceResults{{Record: records[0]}}
	}))
	if err != nil || count != 1 || !called {
		t.Fatalf("executeKafkaProduce() = (%d, %v), called=%v", count, err, called)
	}
}

func TestExecuteKafkaProduceInputValidationAndLimits(t *testing.T) {
	tests := []struct {
		name  string
		input string
		edit  func(*KafkaElement)
	}{
		{name: "not array", input: `{"value":"x"}`},
		{name: "malformed", input: `[{"value":]`},
		{name: "message count", input: `[{"value":null},{"value":null}]`, edit: func(elem *KafkaElement) { elem.MaxMessages = 1 }},
		{name: "message size", input: `[{"value":"YWJj"}]`, edit: func(elem *KafkaElement) { elem.MaxMessageBytes = 2 }},
		{name: "batch size", input: `[{"value":"YWJj"}]`, edit: func(elem *KafkaElement) { elem.MaxBatchBytes = 2 }},
		{name: "input encoded size", input: `[{}] `, edit: func(elem *KafkaElement) { elem.MaxBatchBytes = 1 }},
		{name: "bad timestamp", input: `[{"value":null,"timestamp":"not-a-time"}]`},
		{name: "missing value", input: `[{}]`},
		{name: "null message", input: `[null]`},
		{name: "trailing data", input: `[{"value":null}] {}`},
		{name: "invalid limits", input: `[]`, edit: func(elem *KafkaElement) { elem.MaxMessages = 0 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registry := NewRegistry()
			registry.SetVar("messages", test.input)
			executor := NewExecutor(registry)
			elem := kafkaProduceTestElement()
			elem.InputVar = "messages"
			if test.edit != nil {
				test.edit(&elem)
			}
			called := false
			count, err := executor.executeKafkaProduce(context.Background(), elem, kafkaProducerFunc(func(context.Context, ...*kgo.Record) kgo.ProduceResults {
				called = true
				return nil
			}))
			if err == nil || count != 0 || called {
				t.Fatalf("expected pre-publish failure, got count=%d err=%v called=%v", count, err, called)
			}
		})
	}
}

func TestExecuteKafkaProduceEncodedInputAllowance(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"metadata overhead", `[{"topic":"source","partition":0,"offset":0,"timestamp":"2026-12-11T12:00:00Z","key":null,"value":"YQ==","headers":[]}]`, false},
		{"decoded batch too large", `[{"value":"` + strings.Repeat("YWFh", 23) + `"}]`, true},
		{"encoded input too large", `[` + strings.Repeat(" ", 1200) + `]`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := NewRegistry()
			registry.SetVar("messages", tt.input)
			elem := kafkaProduceTestElement()
			elem.InputVar = "messages"
			elem.MaxBatchBytes = 100
			elem.MaxMessageBytes = 100
			called := false
			count, err := NewExecutor(registry).executeKafkaProduce(context.Background(), elem, kafkaProducerFunc(func(_ context.Context, records ...*kgo.Record) kgo.ProduceResults {
				called = true
				return kgo.ProduceResults{{Record: records[0]}}
			}))
			if (err != nil) != tt.wantErr || called == tt.wantErr || (!tt.wantErr && count != 1) {
				t.Fatalf("count=%d error=%v called=%v", count, err, called)
			}
		})
	}
}

func TestKafkaProduceAcceptsEscapedReadOutput(t *testing.T) {
	record := &kgo.Record{Topic: strings.Repeat("a", 249), Value: []byte("value"),
		Headers: []kgo.RecordHeader{{Key: strings.Repeat("\x00", 100), Value: nil}}}
	input, err := json.Marshal([]kafkaEnvelope{kafkaEnvelopeFromRecord(record)})
	if err != nil {
		t.Fatal(err)
	}
	registry := NewRegistry()
	registry.SetVar("messages", string(input))
	elem := kafkaProduceTestElement()
	elem.InputVar = "messages"
	elem.MaxBatchBytes, elem.MaxMessageBytes = 300, 300
	count, err := NewExecutor(registry).executeKafkaProduce(context.Background(), elem, kafkaProducerFunc(func(_ context.Context, records ...*kgo.Record) kgo.ProduceResults {
		return kgo.ProduceResults{{Record: records[0]}}
	}))
	if err != nil || count != 1 {
		t.Fatalf("read output was rejected: count=%d err=%v", count, err)
	}
}

func TestExecuteKafkaProduceSQLiteQuery(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	registry := NewRegistry()
	registry.dbRegistry["source"] = DBHandle{Conn: db, Driver: "sqlite"}
	executor := NewExecutor(registry)
	elem := kafkaProduceTestElement()
	elem.DBName = "source"
	elem.Query = `SELECT '[{"key":"same","value":"YQ=="},{"key":"same","value":""}]' AS headers,
		'2026-12-11T12:00:00Z' AS timestamp, X'' AS value, NULL AS key`

	count, err := executor.executeKafkaProduce(context.Background(), elem, kafkaProducerFunc(func(_ context.Context, records ...*kgo.Record) kgo.ProduceResults {
		if len(records) != 1 {
			t.Fatalf("got %d produced records", len(records))
		}
		record := records[0]
		if record.Topic != elem.Topic || record.Key != nil || record.Value == nil || len(record.Value) != 0 {
			t.Fatalf("null and empty payloads were not preserved: %+v", record)
		}
		if len(record.Headers) != 2 || record.Headers[0].Key != "same" ||
			string(record.Headers[0].Value) != "a" || record.Headers[1].Key != "same" ||
			record.Headers[1].Value == nil || len(record.Headers[1].Value) != 0 {
			t.Fatalf("duplicate or empty headers were not preserved: %+v", record.Headers)
		}
		if record.Timestamp.IsZero() {
			t.Fatal("RFC3339 timestamp was not parsed")
		}
		return kgo.ProduceResults{{Record: record}}
	}))
	if err != nil || count != 1 {
		t.Fatalf("executeKafkaProduce() = (%d, %v)", count, err)
	}
}

func TestExecuteKafkaProducePartialFailure(t *testing.T) {
	registry := NewRegistry()
	registry.SetVar("messages", `[{"value":null},{"value":null}]`)
	elem := kafkaProduceTestElement()
	elem.InputVar = "messages"
	brokerErr := errors.New("broker rejected record")
	count, err := NewExecutor(registry).executeKafkaProduce(context.Background(), elem, kafkaProducerFunc(func(_ context.Context, records ...*kgo.Record) kgo.ProduceResults {
		return kgo.ProduceResults{
			{Record: records[0]},
			{Record: records[1], Err: brokerErr},
		}
	}))
	if count != 1 || !errors.Is(err, brokerErr) {
		t.Fatalf("executeKafkaProduce() = (%d, %v), want one ack and broker error", count, err)
	}
}

func TestKafkaProduceAcknowledgmentValidation(t *testing.T) {
	registry := NewRegistry()
	registry.SetVar("messages", `[{"value":null},{"value":null}]`)
	elem := kafkaProduceTestElement()
	elem.InputVar = "messages"
	for _, tc := range []struct {
		name      string
		results   func([]*kgo.Record) kgo.ProduceResults
		wantCount int
		wantError string
	}{
		{"missing acknowledgment", func(records []*kgo.Record) kgo.ProduceResults {
			return kgo.ProduceResults{{Record: records[0]}}
		}, 1, "returned 1 results for 2 messages"},
		{"nil record", func(records []*kgo.Record) kgo.ProduceResults {
			return kgo.ProduceResults{{Record: nil}, {Record: records[1]}}
		}, 1, "no record"},
		{"extra acknowledgment", func(records []*kgo.Record) kgo.ProduceResults {
			return kgo.ProduceResults{{Record: records[0]}, {Record: records[1]}, {Record: records[0]}}
		}, 2, "more results than messages"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			count, err := NewExecutor(registry).executeKafkaProduce(context.Background(), elem,
				kafkaProducerFunc(func(_ context.Context, records ...*kgo.Record) kgo.ProduceResults {
					return tc.results(records)
				}))
			if count != tc.wantCount || err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("count=%d error=%v; want count=%d error containing %q", count, err, tc.wantCount, tc.wantError)
			}
		})
	}
}

func TestKafkaProduceInputTypesAndEmptyBatch(t *testing.T) {
	elem := kafkaProduceTestElement()
	elem.InputVar = "messages"
	registry := NewRegistry()
	for _, tc := range []struct {
		name  string
		value any
		want  string
	}{
		{"bytes", []byte(`[]`), ""},
		{"raw JSON", json.RawMessage(`[]`), ""},
		{"unsupported", 42, "must contain JSON"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registry.SetVar("messages", tc.value)
			count, err := NewExecutor(registry).executeKafkaProduce(context.Background(), elem,
				kafkaProducerFunc(func(context.Context, ...*kgo.Record) kgo.ProduceResults {
					t.Fatal("producer called for empty or invalid input")
					return nil
				}))
			if count != 0 || (tc.want == "" && err != nil) || (tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want))) {
				t.Fatalf("count=%d error=%v, want %q", count, err, tc.want)
			}
		})
	}
}

func TestExecuteKafkaProduceQueryFailures(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()
	registry := NewRegistry()
	registry.dbRegistry["source"] = DBHandle{Conn: db, Driver: "sqlite"}
	elem := kafkaProduceTestElement()
	elem.DBName = "source"
	elem.Query = `SELECT 1`

	called := false
	count, err := NewExecutor(registry).executeKafkaProduce(context.Background(), elem, kafkaProducerFunc(func(context.Context, ...*kgo.Record) kgo.ProduceResults {
		called = true
		return nil
	}))
	if err == nil || count != 0 || called || !strings.Contains(err.Error(), "column") {
		t.Fatalf("invalid query columns were not rejected: count=%d err=%v called=%v", count, err, called)
	}

	for _, query := range []string{
		`SELECT * FROM missing_table`,
		`SELECT NULL AS key, X'' AS value, 'not-json' AS headers, NULL AS timestamp`,
		`SELECT NULL AS key, X'' AS value, '[]' AS headers, 'not-a-time' AS timestamp`,
	} {
		elem.Query = query
		count, err = NewExecutor(registry).executeKafkaProduce(context.Background(), elem, kafkaProducerFunc(func(context.Context, ...*kgo.Record) kgo.ProduceResults {
			called = true
			return nil
		}))
		if err == nil || count != 0 || called {
			t.Fatalf("query failure was not rejected for %q: count=%d err=%v called=%v", query, count, err, called)
		}
	}
}

func TestKafkaProduceQueryValidation(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	registry := NewRegistry()
	registry.dbRegistry["source"] = DBHandle{Conn: db, Driver: "sqlite"}
	for _, tc := range []struct {
		name, query, want string
		edit              func(*KafkaElement)
	}{
		{"duplicate column", `SELECT NULL AS key, NULL AS key, NULL AS headers, NULL AS timestamp`, "duplicate", nil},
		{"unexpected column", `SELECT NULL AS other, NULL AS value, NULL AS headers, NULL AS timestamp`, "unexpected", nil},
		{"invalid key", `SELECT 1 AS key, NULL AS value, NULL AS headers, NULL AS timestamp`, "key column", nil},
		{"invalid value", `SELECT NULL AS key, 1 AS value, NULL AS headers, NULL AS timestamp`, "value column", nil},
		{"invalid headers", `SELECT NULL AS key, NULL AS value, 1 AS headers, NULL AS timestamp`, "headers column", nil},
		{"invalid timestamp", `SELECT NULL AS key, NULL AS value, NULL AS headers, 1 AS timestamp`, "timestamp column", nil},
		{"too many rows", `SELECT NULL AS key, NULL AS value, NULL AS headers, NULL AS timestamp UNION ALL SELECT NULL, NULL, NULL, NULL`, "max_messages", func(e *KafkaElement) { e.MaxMessages = 1 }},
		{"oversize message", `SELECT NULL AS key, '0123456789' AS value, NULL AS headers, NULL AS timestamp`, "max_message_bytes", func(e *KafkaElement) { e.MaxMessageBytes = 64 }},
		{"oversize batch", `SELECT NULL AS key, '0123456789' AS value, NULL AS headers, NULL AS timestamp UNION ALL SELECT NULL, '0123456789', NULL, NULL`, "max_batch_bytes", func(e *KafkaElement) { e.MaxBatchBytes, e.MaxMessageBytes = 130, 100 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			elem := kafkaProduceTestElement()
			elem.DBName, elem.Query = "source", tc.query
			if tc.edit != nil {
				tc.edit(&elem)
			}
			count, err := NewExecutor(registry).executeKafkaProduce(context.Background(), elem,
				kafkaProducerFunc(func(context.Context, ...*kgo.Record) kgo.ProduceResults {
					t.Fatal("producer called for invalid query output")
					return nil
				}))
			if count != 0 || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("count=%d error=%v, want %q", count, err, tc.want)
			}
		})
	}
}

func TestExecuteKafkaProduceRejectsNonSelect(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE items (value TEXT); INSERT INTO items VALUES ('original')`); err != nil {
		t.Fatal(err)
	}
	registry := NewRegistry()
	registry.dbRegistry["source"] = DBHandle{Conn: db, Driver: "sqlite"}
	elem := kafkaProduceTestElement()
	elem.DBName = "source"
	for _, query := range []string{
		`UPDATE items SET value = 'changed' RETURNING NULL AS key, value, NULL AS headers, NULL AS timestamp`,
		`WITH selected AS (SELECT 1) DELETE FROM items RETURNING NULL AS key, value, NULL AS headers, NULL AS timestamp`,
		`SELECT NULL AS key, value, NULL AS headers, NULL AS timestamp FROM items; DELETE FROM items`,
	} {
		elem.Query = query
		count, err := NewExecutor(registry).executeKafkaProduce(context.Background(), elem, kafkaProducerFunc(func(context.Context, ...*kgo.Record) kgo.ProduceResults {
			t.Fatal("producer called for non-SELECT query")
			return nil
		}))
		if err == nil || !strings.Contains(err.Error(), "SELECT") || count != 0 {
			t.Fatalf("query %q: count=%d, error=%v", query, count, err)
		}
		var value string
		if err := db.QueryRow(`SELECT value FROM items`).Scan(&value); err != nil || value != "original" {
			t.Fatalf("query %q modified database: value=%q, error=%v", query, value, err)
		}
	}

	elem.Query = `/* SELECT */ WITH selected AS (SELECT ';' AS value)
		SELECT NULL AS key, value, NULL AS headers, NULL AS timestamp FROM selected; -- end`
	count, err := NewExecutor(registry).executeKafkaProduce(context.Background(), elem, kafkaProducerFunc(func(_ context.Context, records ...*kgo.Record) kgo.ProduceResults {
		return kgo.ProduceResults{{Record: records[0]}}
	}))
	if count != 1 || err != nil {
		t.Fatalf("valid SELECT rejected: count=%d, error=%v", count, err)
	}
}
