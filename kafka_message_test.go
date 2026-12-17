package flowcore

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

func TestKafkaEnvelopeRoundTrip(t *testing.T) {
	record := &kgo.Record{
		Topic: "source", Partition: 2, Offset: 42,
		Timestamp: time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC),
		Key:       nil,
		Value:     []byte{0, 0xff, 1},
		Headers: []kgo.RecordHeader{
			{Key: "repeated", Value: []byte{}},
			{Key: "repeated", Value: nil},
		},
	}
	encoded, err := json.Marshal(kafkaEnvelopeFromRecord(record))
	if err != nil {
		t.Fatal(err)
	}
	var decoded kafkaEnvelope
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Topic != record.Topic || decoded.Partition != record.Partition ||
		decoded.Offset != record.Offset || !decoded.Timestamp.Equal(record.Timestamp) {
		t.Fatalf("metadata not preserved: %+v", decoded)
	}
	if decoded.Key != nil || !bytes.Equal(decoded.Value, record.Value) {
		t.Fatalf("payload not preserved: key=%v value=%v", decoded.Key, decoded.Value)
	}
	output := decoded.recordForTopic("destination")
	if output.Topic != "destination" || len(output.Headers) != 2 ||
		output.Headers[0].Key != "repeated" || output.Headers[0].Value == nil ||
		len(output.Headers[0].Value) != 0 || output.Headers[1].Value != nil {
		t.Fatalf("headers or destination not preserved: %+v", output)
	}
}
