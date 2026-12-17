package flowcore

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildKafkaConnectionOptionsDefaults(t *testing.T) {
	opts, err := buildKafkaConnectionOptions(KafkaConnectionConfig{Brokers: "localhost:9092"})
	if err != nil {
		t.Fatalf("buildKafkaConnectionOptions() error = %v", err)
	}
	if len(opts) != 1 {
		t.Fatalf("got %d options, want seed broker only", len(opts))
	}
}

func TestBuildKafkaConnectionOptionsTLSAndSASL(t *testing.T) {
	for _, mechanism := range []string{"PLAIN", "SCRAM-SHA-256", "SCRAM-SHA-512"} {
		t.Run(mechanism, func(t *testing.T) {
			opts, err := buildKafkaConnectionOptions(KafkaConnectionConfig{
				Brokers:       "kafka_1:9092, [::1]:9093",
				TLS:           true,
				SASLMechanism: mechanism,
				SASLUsername:  "client",
				SASLPassword:  "secret",
			})
			if err != nil {
				t.Fatalf("buildKafkaConnectionOptions() error = %v", err)
			}
			if len(opts) != 3 {
				t.Fatalf("got %d options, want seed broker, TLS, and SASL", len(opts))
			}
		})
	}
}

func TestBuildKafkaConnectionOptionsRejectsInvalidBrokers(t *testing.T) {
	for _, brokers := range []string{
		"",
		"localhost",
		"localhost:0",
		"localhost:65536",
		"localhost:abc",
		"localhost:+9092",
		"localhost:9092,",
		"bad host:9092",
		"bad@host:9092",
		"bad%zone:9092",
		"bad..host:9092",
		"999.999.999.999:9092",
	} {
		t.Run(strings.ReplaceAll(brokers, ":", "_"), func(t *testing.T) {
			_, err := buildKafkaConnectionOptions(KafkaConnectionConfig{Brokers: brokers})
			if err == nil {
				t.Fatalf("buildKafkaConnectionOptions(%q) succeeded, want error", brokers)
			}
		})
	}
}

func TestBuildKafkaConnectionOptionsRejectsIncompatibleSASL(t *testing.T) {
	tests := []struct {
		name   string
		config KafkaConnectionConfig
	}{
		{
			name:   "mechanism without TLS",
			config: KafkaConnectionConfig{Brokers: "localhost:9092", SASLMechanism: "PLAIN", SASLUsername: "user", SASLPassword: "secret"},
		},
		{
			name:   "credentials without mechanism",
			config: KafkaConnectionConfig{Brokers: "localhost:9092", SASLUsername: "user", SASLPassword: "secret"},
		},
		{
			name:   "missing password",
			config: KafkaConnectionConfig{Brokers: "localhost:9092", TLS: true, SASLMechanism: "PLAIN", SASLUsername: "user"},
		},
		{
			name:   "unsupported mechanism",
			config: KafkaConnectionConfig{Brokers: "localhost:9092", TLS: true, SASLMechanism: "GSSAPI", SASLUsername: "user", SASLPassword: "secret"},
		},
		{
			name:   "TLS options without TLS",
			config: KafkaConnectionConfig{Brokers: "localhost:9092", TLSServerName: "kafka.example.com"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := buildKafkaConnectionOptions(test.config)
			if err == nil {
				t.Fatal("buildKafkaConnectionOptions() succeeded, want error")
			}
			if strings.Contains(err.Error(), test.config.SASLPassword) && test.config.SASLPassword != "" {
				t.Fatalf("error exposed SASL password: %v", err)
			}
		})
	}
}

func TestBuildKafkaConnectionOptionsValidatesTLSFiles(t *testing.T) {
	_, err := buildKafkaConnectionOptions(KafkaConnectionConfig{
		Brokers:   "localhost:9092",
		TLS:       true,
		TLSCAFile: "missing-kafka-ca.pem",
	})
	if err == nil || !strings.Contains(err.Error(), "read TLS CA") {
		t.Fatalf("missing CA error = %v, want generic file read error", err)
	}

	_, err = buildKafkaConnectionOptions(KafkaConnectionConfig{
		Brokers:     "localhost:9092",
		TLS:         true,
		TLSCertFile: "missing-client.crt",
	})
	if err == nil || !strings.Contains(err.Error(), "both TLS client") {
		t.Fatalf("incomplete client certificate error = %v, want incomplete pair error", err)
	}
}

func TestBuildKafkaConnectionOptionsErrorsDoNotExposePassword(t *testing.T) {
	password := "private-password"
	_, err := buildKafkaConnectionOptions(KafkaConnectionConfig{
		Brokers:       "localhost:9092",
		TLS:           true,
		SASLMechanism: "UNKNOWN",
		SASLUsername:  "client",
		SASLPassword:  password,
	})
	if err == nil {
		t.Fatal("buildKafkaConnectionOptions() succeeded, want error")
	}
	if strings.Contains(err.Error(), password) {
		t.Fatalf("error exposed SASL password: %v", err)
	}
}

func TestKafkaTLSCertificateFiles(t *testing.T) {
	dir := t.TempDir()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certFile := filepath.Join(dir, "client.crt")
	keyFile := filepath.Join(dir, "client.key")
	invalidFile := filepath.Join(dir, "invalid.pem")
	for path, content := range map[string][]byte{
		certFile:    pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER}),
		keyFile:     pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}),
		invalidFile: []byte("not a certificate"),
	} {
		if err := os.WriteFile(path, content, 0600); err != nil {
			t.Fatal(err)
		}
	}

	cfg, err := buildKafkaTLSConfig(KafkaConnectionConfig{
		TLSServerName: "broker.example", TLSCAFile: certFile, TLSCertFile: certFile, TLSKeyFile: keyFile,
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MinVersion != tls.VersionTLS12 || cfg.ServerName != "broker.example" ||
		cfg.RootCAs == nil || len(cfg.Certificates) != 1 || len(cfg.Certificates[0].Certificate) != 1 {
		t.Fatalf("unexpected TLS configuration: %+v", cfg)
	}
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cert.Verify(x509.VerifyOptions{Roots: cfg.RootCAs, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny}}); err != nil {
		t.Fatalf("configured CA did not trust certificate: %v", err)
	}
	for _, tc := range []struct {
		name   string
		config KafkaConnectionConfig
		want   string
	}{
		{"invalid server name", KafkaConnectionConfig{TLSServerName: "bad host"}, "server name"},
		{"invalid CA", KafkaConnectionConfig{TLSCAFile: invalidFile}, "no valid certificates"},
		{"invalid client key", KafkaConnectionConfig{TLSCertFile: certFile, TLSKeyFile: invalidFile}, "client certificate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := buildKafkaTLSConfig(tc.config)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("TLS configuration error = %v, want %q", err, tc.want)
			}
		})
	}
}
