package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/etl-madness/flowcore/flowcrypto"
)

func TestResourceSourceLabelVariants(t *testing.T) {
	if got := resourceSourceLabel("   "); got != "" {
		t.Fatalf("expected empty label, got %q", got)
	}
	gotHTTP := resourceSourceLabel("http://user:secretpass@example.com/pipeline.xml")
	if strings.Contains(gotHTTP, "secretpass") || !strings.Contains(gotHTTP, "user:******") {
		t.Fatalf("expected masked HTTP label, got %q", gotHTTP)
	}
	gotSQL := resourceSourceLabel("sql://postgres@postgres://u:secretpass@localhost:5432/db#table=t&column=c")
	if strings.Contains(gotSQL, "secretpass") {
		t.Fatalf("expected masked SQL label, got %q", gotSQL)
	}
	gotFile := resourceSourceLabel("pipeline.xml")
	if !filepath.IsAbs(gotFile) {
		t.Fatalf("expected absolute path for file label, got %q", gotFile)
	}
}

func TestLoadResourceVerifiedErrorBranches(t *testing.T) {
	tmpDir := t.TempDir()
	xmlFile := filepath.Join(tmpDir, "pipeline.xml")
	rawXML := "<pipeline><flow/></pipeline>"
	if err := os.WriteFile(xmlFile, []byte(rawXML), 0600); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	missing := filepath.Join(tmpDir, "does-not-exist")

	// Missing key/cert/keyring/CA files
	if _, _, err := LoadResourceVerified(ctx, xmlFile, SecurityOptions{PublicKeyPath: missing}); err == nil || !strings.Contains(err.Error(), "failed reading public key") {
		t.Fatalf("expected public key read error, got %v", err)
	}
	if _, _, err := LoadResourceVerified(ctx, xmlFile, SecurityOptions{CertPath: missing}); err == nil || !strings.Contains(err.Error(), "failed reading certificate") {
		t.Fatalf("expected cert read error, got %v", err)
	}
	if _, _, err := LoadResourceVerified(ctx, xmlFile, SecurityOptions{KeyringPath: missing}); err == nil || !strings.Contains(err.Error(), "failed reading keyring") {
		t.Fatalf("expected keyring read error, got %v", err)
	}
	if _, _, err := LoadResourceVerified(ctx, xmlFile, SecurityOptions{CACertPath: missing}); err == nil || !strings.Contains(err.Error(), "failed reading CA certificate") {
		t.Fatalf("expected CA cert read error, got %v", err)
	}

	// Readable cert / keyring / CA files on unsigned file without VerifySignature
	dummyFile := filepath.Join(tmpDir, "dummy.pem")
	if err := os.WriteFile(dummyFile, []byte("dummy"), 0600); err != nil {
		t.Fatal(err)
	}
	if data, _, err := LoadResourceVerified(ctx, xmlFile, SecurityOptions{CertPath: dummyFile, CACertPath: dummyFile}); err != nil || string(data) != rawXML {
		t.Fatalf("expected unsigned load with cert+CA to succeed, got %q, %v", data, err)
	}
	if data, _, err := LoadResourceVerified(ctx, xmlFile, SecurityOptions{KeyringPath: dummyFile}); err != nil || string(data) != rawXML {
		t.Fatalf("expected unsigned load with keyring to succeed, got %q, %v", data, err)
	}

	// VerifySignature enforced on unsigned file
	if _, _, err := LoadResourceVerified(ctx, xmlFile, SecurityOptions{VerifySignature: true, PublicKeyPath: dummyFile}); err == nil || !strings.Contains(err.Error(), "is not signed") {
		t.Fatalf("expected unsigned error when VerifySignature=true, got %v", err)
	}

	// Missing detached signature file
	if _, _, err := LoadResourceVerified(ctx, xmlFile, SecurityOptions{PublicKeyPath: dummyFile, SignaturePath: missing}); err == nil || !strings.Contains(err.Error(), "failed reading signature file") {
		t.Fatalf("expected missing signature file error, got %v", err)
	}

	// Signed envelope without any public key/cert provided
	privPEM, pubPEM, err := flowcrypto.GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatal(err)
	}
	_, otherPubPEM, err := flowcrypto.GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatal(err)
	}
	otherPubFile := filepath.Join(tmpDir, "other.pub")
	if err := os.WriteFile(otherPubFile, otherPubPEM, 0600); err != nil {
		t.Fatal(err)
	}
	pubFile := filepath.Join(tmpDir, "pub.pem")
	if err := os.WriteFile(pubFile, pubPEM, 0600); err != nil {
		t.Fatal(err)
	}

	sigBytes, format, err := flowcrypto.SignData([]byte(rawXML), "openssl", privPEM, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	wrapped := flowcrypto.WrapSignedPayload(format, sigBytes, []byte(rawXML))
	envFile := filepath.Join(tmpDir, "signed.xml")
	if err := os.WriteFile(envFile, []byte(wrapped), 0600); err != nil {
		t.Fatal(err)
	}

	if _, _, err := LoadResourceVerified(ctx, envFile, SecurityOptions{}); err == nil || !strings.Contains(err.Error(), "no public key") {
		t.Fatalf("expected missing key error for signed envelope, got %v", err)
	}
	if _, _, err := LoadResourceVerified(ctx, envFile, SecurityOptions{PublicKeyPath: otherPubFile}); err == nil || !strings.Contains(err.Error(), "verification failed") {
		t.Fatalf("expected verification failure with wrong key, got %v", err)
	}

	// Sign-then-Encrypt missing key and wrong key
	armored, err := flowcrypto.EncryptArmored([]byte(wrapped), "pass123")
	if err != nil {
		t.Fatal(err)
	}
	steFile := filepath.Join(tmpDir, "ste.xml.enc")
	if err := os.WriteFile(steFile, []byte(armored), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadResourceVerified(ctx, steFile, SecurityOptions{Encrypted: true, SecureKey: "pass123"}); err == nil || !strings.Contains(err.Error(), "decrypted payload") {
		t.Fatalf("expected missing key error for decrypted signed payload, got %v", err)
	}
	if _, _, err := LoadResourceVerified(ctx, steFile, SecurityOptions{Encrypted: true, SecureKey: "pass123", PublicKeyPath: otherPubFile}); err == nil || !strings.Contains(err.Error(), "verification failed for decrypted payload") {
		t.Fatalf("expected verification failure for decrypted signed payload, got %v", err)
	}

	// SECURE_KEY env fallback in LoadResourceVerified
	t.Setenv("FLOW_SECURE_KEY", "")
	t.Setenv("SECURE_KEY", "pass123")
	if data, ver, err := LoadResourceVerified(ctx, steFile, SecurityOptions{PublicKeyPath: pubFile}); err != nil || string(data) != rawXML || ver == nil || !ver.Valid {
		t.Fatalf("expected SECURE_KEY fallback to succeed, got %q, %v, %v", data, ver, err)
	}
}

func TestSanitizeSQLResourceIdentLength(t *testing.T) {
	if _, err := sanitizeSQLResourceIdent(""); err == nil {
		t.Fatal("expected error for empty ident")
	}
	if _, err := sanitizeSQLResourceIdent(strings.Repeat("a", 129)); err == nil {
		t.Fatal("expected error for >128 char ident")
	}
}

func TestLoadFromDatabaseDriverAliasesAndErrors(t *testing.T) {
	// Already-canceled context so driver open/query fails immediately without network wait
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	for _, uri := range []string{
		"sql://mssql@server=localhost#table=t&column=c",
		"sql://postgresql@host=localhost#table=t&column=c",
		"sql://azuread@server=localhost#table=t&column=c",
		"sql://ora@oracle://localhost/orcl#table=t&column=c",
		"sql://sqlserver@server=localhost;fedauth=ActiveDirectoryDefault#table=t&column=c",
		"sql://unknown_driver_xyz@dsn#table=t&column=c",
	} {
		if _, err := loadFromDatabase(ctx, uri); err == nil {
			t.Fatalf("expected error for %s", uri)
		}
	}
}

func TestIsCloudMetadataOrLinkLocalIPs(t *testing.T) {
	cases := map[string]bool{
		"169.254.169.254":          true,
		"169.254.10.20":            true,
		"fe80::1":                  true,
		"[fe80::1]":                true,
		"ff02::1":                  true,
		"instance-data":            true,
		"metadata.google.internal": true,
		"127.0.0.1":                false,
		"example.com":              false,
	}
	for host, want := range cases {
		if got := isCloudMetadataOrLinkLocal(host); got != want {
			t.Fatalf("isCloudMetadataOrLinkLocal(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestLoadFromHTTPEdgeCases(t *testing.T) {
	ctx := context.Background()

	// Invalid URL parse
	if _, err := loadFromHTTP(ctx, "http://example.com/\x7f"); err == nil {
		t.Fatal("expected url.Parse error")
	}

	// Pre-formatted Basic auth header in URL username
	var gotAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<pipeline/>"))
	}))
	defer ts.Close()

	basicURL := strings.Replace(ts.URL, "http://", "http://Basic%20dXNlcjpwYXNz@", 1)
	body, err := loadFromHTTP(ctx, basicURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != "<pipeline/>" {
		t.Fatalf("body = %q", body)
	}
	if gotAuth != "Basic dXNlcjpwYXNz" {
		t.Fatalf("Authorization header = %q, want %q", gotAuth, "Basic dXNlcjpwYXNz")
	}

	// Cancelled context triggers client.Do error
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := loadFromHTTP(canceledCtx, ts.URL); err == nil {
		t.Fatal("expected error with canceled context")
	}

	// Response exceeding maxHTTPResourceBytes
	tsBig := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chunk := make([]byte, 1024*1024)
		for i := 0; i < 51; i++ {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	defer tsBig.Close()
	if _, err := loadFromHTTP(ctx, tsBig.URL); err == nil || !strings.Contains(err.Error(), "exceeded maximum allowed size") {
		t.Fatalf("expected size limit error, got %v", err)
	}
}
