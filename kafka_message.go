package flowcore

import (
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

type kafkaHeader struct {
	Key   string `json:"key"`
	Value []byte `json:"value"`
}

type kafkaEnvelope struct {
	Topic     string        `json:"topic"`
	Partition int32         `json:"partition"`
	Offset    int64         `json:"offset"`
	Timestamp time.Time     `json:"timestamp"`
	Key       []byte        `json:"key"`
	Value     []byte        `json:"value"`
	Headers   []kafkaHeader `json:"headers"`
}

func kafkaEnvelopeFromRecord(record *kgo.Record) kafkaEnvelope {
	headers := make([]kafkaHeader, len(record.Headers))
	for i, header := range record.Headers {
		headers[i] = kafkaHeader{Key: header.Key, Value: header.Value}
	}
	return kafkaEnvelope{
		Topic:     record.Topic,
		Partition: record.Partition,
		Offset:    record.Offset,
		Timestamp: record.Timestamp,
		Key:       record.Key,
		Value:     record.Value,
		Headers:   headers,
	}
}

func (message kafkaEnvelope) recordForTopic(topic string) *kgo.Record {
	headers := make([]kgo.RecordHeader, len(message.Headers))
	for i, header := range message.Headers {
		headers[i] = kgo.RecordHeader{Key: header.Key, Value: header.Value}
	}
	return &kgo.Record{
		Topic:     topic,
		Timestamp: message.Timestamp,
		Key:       message.Key,
		Value:     message.Value,
		Headers:   headers,
	}
}
