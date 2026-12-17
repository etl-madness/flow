package flowcore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

type kafkaProducer interface {
	ProduceSync(context.Context, ...*kgo.Record) kgo.ProduceResults
}

func (e *Executor) executeKafkaProduce(ctx context.Context, elem KafkaElement, producer kafkaProducer) (int, error) {
	if elem.MaxMessages <= 0 || elem.MaxMessages > kafkaMaximumMessages ||
		elem.MaxMessageBytes <= 0 || elem.MaxBatchBytes <= 0 ||
		elem.MaxBatchBytes > kafkaMaximumBatchBytes || elem.MaxMessageBytes > elem.MaxBatchBytes {
		return 0, errors.New("Kafka produce limits are invalid")
	}
	if producer == nil {
		return 0, errors.New("Kafka producer is nil")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	useInput := strings.TrimSpace(elem.InputVar) != ""
	useQuery := strings.TrimSpace(elem.DBName) != "" || strings.TrimSpace(elem.Query) != ""
	if useInput == useQuery {
		return 0, errors.New("Kafka produce requires exactly one input variable or database query")
	}

	var records []*kgo.Record
	if useInput {
		if e == nil || e.registry == nil {
			return 0, errors.New("Kafka input variable is unavailable")
		}
		input := e.registry.GetVar(elem.InputVar)
		var inputSize int
		var inputJSON io.Reader
		switch value := input.(type) {
		case string:
			inputSize = len(value)
			inputJSON = strings.NewReader(value)
		case []byte:
			inputSize = len(value)
			inputJSON = bytes.NewReader(value)
		case json.RawMessage:
			inputSize = len(value)
			inputJSON = bytes.NewReader(value)
		default:
			return 0, fmt.Errorf("Kafka input variable %q must contain JSON text or bytes", elem.InputVar)
		}
		maxRecords := elem.MaxBatchBytes / 64
		if maxRecords > elem.MaxMessages {
			maxRecords = elem.MaxMessages
		}
		encodedLimit := int64(elem.MaxBatchBytes)*8 + int64(maxRecords)*256
		if int64(inputSize) > encodedLimit {
			return 0, errors.New("Kafka input JSON exceeds the encoded batch size limit")
		}
		var err error
		records, err = kafkaRecordsFromJSON(ctx, inputJSON, elem)
		if err != nil {
			return 0, err
		}
	} else {
		if strings.TrimSpace(elem.DBName) == "" || strings.TrimSpace(elem.Query) == "" {
			return 0, errors.New("Kafka database input requires both db and query")
		}
		if e == nil || e.registry == nil {
			return 0, errors.New("Kafka database registry is unavailable")
		}
		var err error
		records, err = e.kafkaRecordsFromQuery(ctx, elem)
		if err != nil {
			return 0, err
		}
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(records) == 0 {
		return 0, nil
	}

	results := producer.ProduceSync(ctx, records...)
	acknowledged := 0
	var produceErrs []error
	for i, result := range results {
		if result.Err != nil {
			produceErrs = append(produceErrs, fmt.Errorf("Kafka message %d: %w", i, result.Err))
		} else if i < len(records) {
			if result.Record == nil {
				produceErrs = append(produceErrs, fmt.Errorf("Kafka producer returned no record for message %d", i))
			} else {
				acknowledged++
			}
		} else {
			produceErrs = append(produceErrs, errors.New("Kafka producer returned more results than messages"))
		}
	}
	if len(results) < len(records) {
		produceErrs = append(produceErrs, fmt.Errorf("Kafka producer returned %d results for %d messages", len(results), len(records)))
	}
	if len(produceErrs) > 0 {
		return acknowledged, errors.Join(produceErrs...)
	}
	return acknowledged, nil
}

func kafkaRecordsFromJSON(ctx context.Context, input io.Reader, elem KafkaElement) ([]*kgo.Record, error) {
	decoder := json.NewDecoder(input)
	token, err := decoder.Token()
	if err != nil || token != json.Delim('[') {
		return nil, errors.New("Kafka input must be a JSON array")
	}
	records := make([]*kgo.Record, 0)
	totalBytes := 0
	for decoder.More() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(records) >= elem.MaxMessages {
			return nil, fmt.Errorf("Kafka message count exceeds max_messages (%d)", elem.MaxMessages)
		}
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return nil, fmt.Errorf("decode Kafka input array: %w", err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
			return nil, errors.New("Kafka message must be a JSON object")
		}
		if _, ok := fields["value"]; !ok {
			return nil, errors.New("Kafka message must explicitly include value (use null for a tombstone)")
		}
		var envelope kafkaEnvelope
		if err := json.Unmarshal(raw, &envelope); err != nil {
			return nil, fmt.Errorf("decode Kafka message: %w", err)
		}
		record := envelope.recordForTopic(elem.Topic)
		messageBytes := kafkaRecordSize(record)
		if messageBytes > elem.MaxMessageBytes {
			return nil, fmt.Errorf("Kafka message %d exceeds max_message_bytes (%d)", len(records), elem.MaxMessageBytes)
		}
		totalBytes += messageBytes
		if totalBytes > elem.MaxBatchBytes {
			return nil, fmt.Errorf("Kafka batch exceeds max_batch_bytes (%d)", elem.MaxBatchBytes)
		}
		records = append(records, record)
	}
	if _, err := decoder.Token(); err != nil {
		return nil, fmt.Errorf("decode Kafka input array: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, errors.New("Kafka input contains trailing data")
	}
	return records, nil
}

func (e *Executor) kafkaRecordsFromQuery(ctx context.Context, elem KafkaElement) ([]*kgo.Record, error) {
	keyword, _, _ := scanSQLStatement(elem.Query)
	if keyword != "SELECT" || !kafkaSingleSQLStatement(elem.Query) {
		return nil, errors.New("Kafka database input requires a single SELECT query")
	}
	rows, err := e.querySQLContext(ctx, elem.DBName, elem.Query)
	if err != nil {
		return nil, fmt.Errorf("query Kafka messages: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("read Kafka query columns: %w", err)
	}
	columnIndex := make(map[string]int, len(columns))
	for i, name := range columns {
		switch name {
		case "key", "value", "headers", "timestamp":
			if _, exists := columnIndex[name]; exists {
				return nil, fmt.Errorf("Kafka query has duplicate %q column", name)
			}
			columnIndex[name] = i
		default:
			return nil, fmt.Errorf("Kafka query has unexpected column %q", name)
		}
	}
	if len(columns) != 4 || len(columnIndex) != 4 {
		return nil, errors.New("Kafka query must return exactly key, value, headers, and timestamp columns")
	}

	scanValues := make([]any, len(columns))
	scanTargets := make([]any, len(columns))
	for i := range scanValues {
		scanTargets[i] = &scanValues[i]
	}
	records := make([]*kgo.Record, 0)
	totalBytes := 0
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(records) >= elem.MaxMessages {
			return nil, fmt.Errorf("Kafka message count exceeds max_messages (%d)", elem.MaxMessages)
		}
		if err := rows.Scan(scanTargets...); err != nil {
			return nil, fmt.Errorf("scan Kafka query row: %w", err)
		}
		key, err := kafkaNullableBytes(scanValues[columnIndex["key"]], "key")
		if err != nil {
			return nil, err
		}
		value, err := kafkaNullableBytes(scanValues[columnIndex["value"]], "value")
		if err != nil {
			return nil, err
		}
		headers, err := kafkaNullableHeaders(scanValues[columnIndex["headers"]], elem.MaxBatchBytes)
		if err != nil {
			return nil, err
		}
		timestamp, err := kafkaNullableTimestamp(scanValues[columnIndex["timestamp"]])
		if err != nil {
			return nil, err
		}
		record := (&kafkaEnvelope{
			Key:       key,
			Value:     value,
			Headers:   headers,
			Timestamp: timestamp,
		}).recordForTopic(elem.Topic)
		messageBytes := kafkaRecordSize(record)
		if messageBytes > elem.MaxMessageBytes {
			return nil, fmt.Errorf("Kafka message %d exceeds max_message_bytes (%d)", len(records), elem.MaxMessageBytes)
		}
		totalBytes += messageBytes
		if totalBytes > elem.MaxBatchBytes {
			return nil, fmt.Errorf("Kafka batch exceeds max_batch_bytes (%d)", elem.MaxBatchBytes)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read Kafka query rows: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close Kafka query rows: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

// A SELECT followed by another statement must not execute a side effect before
// the resulting columns are checked.
func kafkaSingleSQLStatement(query string) bool {
	ended := false
	for i := 0; i < len(query); {
		switch {
		case query[i] == ' ' || query[i] == '\t' || query[i] == '\r' || query[i] == '\n':
			i++
		case i+1 < len(query) && query[i:i+2] == "--":
			i += 2
			for i < len(query) && query[i] != '\n' {
				i++
			}
		case i+1 < len(query) && query[i:i+2] == "/*":
			end := strings.Index(query[i+2:], "*/")
			if end < 0 {
				return false
			}
			i += end + 4
		case ended:
			return false
		case query[i] == ';':
			ended = true
			i++
		case query[i] == '\'' || query[i] == '"' || query[i] == '`' || query[i] == '[':
			quote := query[i]
			if quote == '[' {
				quote = ']'
			}
			i++
			closed := false
			for i < len(query) {
				if query[i] == quote {
					i++
					if i < len(query) && query[i] == quote {
						i++
						continue
					}
					closed = true
					break
				}
				i++
			}
			if !closed {
				return false
			}
		default:
			i++
		}
	}
	return true
}

func kafkaNullableBytes(value any, column string) ([]byte, error) {
	switch value := value.(type) {
	case nil:
		return nil, nil
	case []byte:
		return append([]byte{}, value...), nil
	case string:
		return []byte(value), nil
	default:
		return nil, fmt.Errorf("Kafka query %s column must be nullable binary or text, got %T", column, value)
	}
}

func kafkaNullableHeaders(value any, maxEncodedBytes int) ([]kafkaHeader, error) {
	if value == nil {
		return nil, nil
	}
	var encoded []byte
	switch value := value.(type) {
	case []byte:
		encoded = value
	case string:
		encoded = []byte(value)
	default:
		return nil, fmt.Errorf("Kafka query headers column must be nullable JSON text, got %T", value)
	}
	if len(encoded) > maxEncodedBytes {
		return nil, fmt.Errorf("Kafka query headers JSON exceeds max_batch_bytes (%d)", maxEncodedBytes)
	}
	trimmed := strings.TrimSpace(string(encoded))
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, errors.New("Kafka query headers must be a JSON array")
	}
	var headers []kafkaHeader
	if err := json.Unmarshal(encoded, &headers); err != nil {
		return nil, fmt.Errorf("decode Kafka query headers: %w", err)
	}
	return headers, nil
}

func kafkaNullableTimestamp(value any) (time.Time, error) {
	switch value := value.(type) {
	case nil:
		return time.Time{}, nil
	case time.Time:
		return value, nil
	case []byte:
		return kafkaParseTimestamp(string(value))
	case string:
		return kafkaParseTimestamp(value)
	default:
		return time.Time{}, fmt.Errorf("Kafka query timestamp column must be nullable time or RFC3339 text, got %T", value)
	}
}

func kafkaParseTimestamp(value string) (time.Time, error) {
	timestamp, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse Kafka query timestamp: %w", err)
	}
	return timestamp, nil
}
