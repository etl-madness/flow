package flowcore

import (
	"fmt"
	"strings"
	"time"
)

const kafkaDefaultTimeout = 30 * time.Second

// KafkaElement configures one bounded Kafka read or write operation.
type KafkaElement struct {
	ID              string `xml:"id,attr"`
	Operation       string `xml:"operation,attr"`
	Brokers         string `xml:"brokers,attr"`
	Topic           string `xml:"topic,attr"`
	Group           string `xml:"group,attr"`
	StartOffset     string `xml:"start_offset,attr"`
	CommitOffsets   *bool  `xml:"commit_offsets,attr"`
	InputVar        string `xml:"input_variable,attr"`
	OutputVar       string `xml:"output_variable,attr"`
	DBName          string `xml:"db,attr"`
	TargetTable     string `xml:"target_table,attr"`
	Timeout         string `xml:"timeout,attr"`
	IdleTimeout     string `xml:"idle_timeout,attr"`
	MaxMessages     int    `xml:"max_messages,attr"`
	MaxMessageBytes int    `xml:"max_message_bytes,attr"`
	MaxBatchBytes   int    `xml:"max_batch_bytes,attr"`
	TLS             bool   `xml:"tls,attr"`
	TLSCAFile       string `xml:"tls_ca_file,attr"`
	TLSCertFile     string `xml:"tls_cert_file,attr"`
	TLSKeyFile      string `xml:"tls_key_file,attr"`
	TLSServerName   string `xml:"tls_server_name,attr"`
	SASLMechanism   string `xml:"sasl_mechanism,attr"`
	SASLUsername    string `xml:"sasl_username,attr"`
	SASLPassword    string `xml:"sasl_password,attr"`
	Query           string `xml:",chardata"`
}

func (elem KafkaElement) commitOffsetsEnabled() bool {
	return elem.CommitOffsets == nil || *elem.CommitOffsets
}

func validateKafkaElement(elem KafkaElement) []string {
	var errs []string
	if strings.TrimSpace(elem.Brokers) == "" {
		errs = append(errs, "brokers is required")
	}
	if strings.TrimSpace(elem.Topic) == "" {
		errs = append(errs, "topic is required")
	}
	effectiveTimeout := kafkaDefaultTimeout
	timeoutValid := true
	if elem.Timeout != "" {
		d, err := time.ParseDuration(elem.Timeout)
		if err != nil || d <= 0 {
			errs = append(errs, "timeout must be a positive duration")
			timeoutValid = false
		} else {
			effectiveTimeout = d
		}
	}
	if elem.IdleTimeout != "" {
		idleDuration, err := time.ParseDuration(elem.IdleTimeout)
		if err != nil || idleDuration <= 0 {
			errs = append(errs, "idle_timeout must be a positive duration")
		} else if timeoutValid && idleDuration > effectiveTimeout {
			errs = append(errs, "idle_timeout must not exceed timeout")
		}
	}
	for name, value := range map[string]int{
		"max_messages": elem.MaxMessages, "max_message_bytes": elem.MaxMessageBytes,
		"max_batch_bytes": elem.MaxBatchBytes,
	} {
		if value < 0 {
			errs = append(errs, fmt.Sprintf("%s must not be negative", name))
		}
	}
	switch strings.ToLower(strings.TrimSpace(elem.Operation)) {
	case "read":
		if elem.commitOffsetsEnabled() && strings.TrimSpace(elem.Group) == "" {
			errs = append(errs, "group is required for read when commit_offsets is enabled")
		}
		switch strings.ToLower(strings.TrimSpace(elem.StartOffset)) {
		case "", "earliest", "latest":
		default:
			errs = append(errs, "start_offset must be earliest or latest")
		}
		if (elem.OutputVar != "") == (elem.DBName != "") {
			errs = append(errs, "read requires exactly one of output_variable or db")
		}
		if elem.DBName != "" && elem.TargetTable == "" {
			errs = append(errs, "database read output requires target_table")
		}
		if elem.DBName == "" && elem.TargetTable != "" {
			errs = append(errs, "target_table requires db")
		}
		if elem.InputVar != "" || strings.TrimSpace(elem.Query) != "" {
			errs = append(errs, "read does not accept input_variable or a query")
		}
	case "write":
		if (elem.InputVar != "") == (elem.DBName != "") {
			errs = append(errs, "write requires exactly one of input_variable or db")
		}
		if elem.DBName != "" && strings.TrimSpace(elem.Query) == "" {
			errs = append(errs, "database write input requires a SELECT query")
		}
		if elem.InputVar != "" && strings.TrimSpace(elem.Query) != "" {
			errs = append(errs, "input_variable cannot be combined with a query")
		}
		if elem.OutputVar != "" || elem.TargetTable != "" || elem.Group != "" || elem.StartOffset != "" ||
			elem.CommitOffsets != nil || elem.IdleTimeout != "" {
			errs = append(errs, "write does not accept read output or consumer options")
		}
	default:
		errs = append(errs, "operation must be read or write")
	}
	return errs
}
