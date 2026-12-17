package flowcore

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sasl/plain"
	"github.com/twmb/franz-go/pkg/sasl/scram"
)

// KafkaConnectionConfig configures broker endpoints and optional TLS and SASL authentication.
type KafkaConnectionConfig struct {
	Brokers       string
	TLS           bool
	TLSCAFile     string
	TLSCertFile   string
	TLSKeyFile    string
	TLSServerName string
	SASLMechanism string
	SASLUsername  string
	SASLPassword  string
}

// buildKafkaConnectionOptions validates a Kafka connection configuration and builds Franz-Go options.
func buildKafkaConnectionOptions(config KafkaConnectionConfig) ([]kgo.Opt, error) {
	brokers, err := parseKafkaBrokers(config.Brokers)
	if err != nil {
		return nil, err
	}

	tlsConfigured := config.TLSCAFile != "" ||
		config.TLSCertFile != "" ||
		config.TLSKeyFile != "" ||
		config.TLSServerName != ""
	if tlsConfigured && !config.TLS {
		return nil, errors.New("TLS settings require TLS to be enabled")
	}

	if (config.TLSCertFile == "") != (config.TLSKeyFile == "") {
		return nil, errors.New("both TLS client certificate and key files are required")
	}

	opts := []kgo.Opt{kgo.SeedBrokers(brokers...)}
	if config.TLS {
		tlsConfig, err := buildKafkaTLSConfig(config)
		if err != nil {
			return nil, err
		}
		opts = append(opts, kgo.DialTLSConfig(tlsConfig))
	}

	mechanism := strings.ToUpper(strings.TrimSpace(config.SASLMechanism))
	hasCredentials := config.SASLUsername != "" || config.SASLPassword != ""
	if mechanism == "" {
		if hasCredentials {
			return nil, errors.New("SASL credentials require a SASL mechanism")
		}
		return opts, nil
	}
	if !config.TLS {
		return nil, errors.New("SASL authentication requires TLS")
	}
	if strings.TrimSpace(config.SASLUsername) == "" || config.SASLPassword == "" {
		return nil, errors.New("SASL username and password are required")
	}

	switch mechanism {
	case "PLAIN":
		opts = append(opts, kgo.SASL(plain.Auth{
			User: config.SASLUsername,
			Pass: config.SASLPassword,
		}.AsMechanism()))
	case "SCRAM-SHA-256":
		opts = append(opts, kgo.SASL(scram.Auth{
			User: config.SASLUsername,
			Pass: config.SASLPassword,
		}.AsSha256Mechanism()))
	case "SCRAM-SHA-512":
		opts = append(opts, kgo.SASL(scram.Auth{
			User: config.SASLUsername,
			Pass: config.SASLPassword,
		}.AsSha512Mechanism()))
	default:
		return nil, errors.New("unsupported SASL mechanism")
	}
	return opts, nil
}

func parseKafkaBrokers(value string) ([]string, error) {
	parts := strings.Split(value, ",")
	brokers := make([]string, 0, len(parts))
	for _, part := range parts {
		broker := strings.TrimSpace(part)
		if broker == "" {
			return nil, errors.New("broker list contains an empty broker")
		}

		host, portText, err := net.SplitHostPort(broker)
		if err != nil || host == "" {
			return nil, errors.New("each broker must use host:port format")
		}
		if portText == "" {
			return nil, errors.New("broker port must be between 1 and 65535")
		}
		for i := 0; i < len(portText); i++ {
			if portText[i] < '0' || portText[i] > '9' {
				return nil, errors.New("broker port must be between 1 and 65535")
			}
		}
		port, err := strconv.Atoi(portText)
		if err != nil || port < 1 || port > 65535 {
			return nil, errors.New("broker port must be between 1 and 65535")
		}
		if !validKafkaHost(host, true) {
			return nil, errors.New("broker host is invalid")
		}
		brokers = append(brokers, broker)
	}
	return brokers, nil
}

func validKafkaHost(host string, allowZone bool) bool {
	ipHost := host
	if zoneIndex := strings.LastIndexByte(host, '%'); zoneIndex >= 0 {
		if !allowZone || zoneIndex == 0 || zoneIndex == len(host)-1 {
			return false
		}
		for _, char := range host[zoneIndex+1:] {
			if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' ||
				char >= '0' && char <= '9' || char == '_' || char == '-' || char == '.') {
				return false
			}
		}
		ipHost = host[:zoneIndex]
		if net.ParseIP(ipHost) == nil {
			return false
		}
		return true
	}
	if net.ParseIP(ipHost) != nil {
		return true
	}
	if strings.Contains(ipHost, ":") || len(ipHost) > 253 {
		return false
	}

	dnsHost := strings.TrimSuffix(ipHost, ".")
	if dnsHost == "" {
		return false
	}
	if strings.Contains(dnsHost, ".") {
		numericAddress := true
		for i := 0; i < len(dnsHost); i++ {
			if (dnsHost[i] < '0' || dnsHost[i] > '9') && dnsHost[i] != '.' {
				numericAddress = false
				break
			}
		}
		if numericAddress {
			return false
		}
	}
	for _, label := range strings.Split(dnsHost, ".") {
		if len(label) == 0 || len(label) > 63 ||
			!(isASCIIAlphaNumeric(label[0]) || label[0] == '_') ||
			!(isASCIIAlphaNumeric(label[len(label)-1]) || label[len(label)-1] == '_') {
			return false
		}
		for i := 0; i < len(label); i++ {
			if !isASCIIAlphaNumeric(label[i]) && label[i] != '-' && label[i] != '_' {
				return false
			}
		}
	}
	return true
}

func isASCIIAlphaNumeric(char byte) bool {
	return char >= 'a' && char <= 'z' ||
		char >= 'A' && char <= 'Z' ||
		char >= '0' && char <= '9'
}

func buildKafkaTLSConfig(config KafkaConnectionConfig) (*tls.Config, error) {
	if config.TLSServerName != "" && !validKafkaHost(config.TLSServerName, false) {
		return nil, errors.New("TLS server name is invalid")
	}
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: config.TLSServerName,
	}

	if config.TLSCAFile != "" {
		caPEM, err := os.ReadFile(config.TLSCAFile)
		if err != nil {
			return nil, errors.New("failed to read TLS CA file")
		}
		roots, err := x509.SystemCertPool()
		if err != nil || roots == nil {
			return nil, errors.New("failed to load system TLS certificates")
		}
		if !roots.AppendCertsFromPEM(caPEM) {
			return nil, errors.New("TLS CA file contains no valid certificates")
		}
		tlsConfig.RootCAs = roots
	}

	if config.TLSCertFile != "" {
		certificate, err := tls.LoadX509KeyPair(config.TLSCertFile, config.TLSKeyFile)
		if err != nil {
			return nil, errors.New("failed to load TLS client certificate and key")
		}
		tlsConfig.Certificates = []tls.Certificate{certificate}
	}
	return tlsConfig, nil
}
