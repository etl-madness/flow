package flowcore

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGetSchemaXSD(t *testing.T) {
	xsdBytes := GetSchemaXSD()
	if len(xsdBytes) == 0 {
		t.Fatal("expected embedded XSD schema to be non-empty, but got 0 bytes")
	}

	// Verify it contains basic XML and schema elements
	if !bytes.Contains(xsdBytes, []byte("<xs:schema")) {
		t.Error("expected embedded XSD schema to contain '<xs:schema' element declaration")
	}

	if !bytes.Contains(xsdBytes, []byte("<xs:element name=\"pipeline\"")) {
		t.Error("expected embedded XSD schema to contain pipeline element definition")
	}

	if !bytes.Contains(xsdBytes, []byte("<xs:enumeration value=\"lua\" />")) {
		t.Error("expected embedded XSD schema to contain lua enumeration in ScriptType")
	}

	if !bytes.Contains(xsdBytes, []byte("<xs:attribute name=\"file_path\"")) {
		t.Error("expected embedded XSD schema to contain file_path attribute in ScriptType")
	}
}

func TestValidateXSD_AcceptsHttpAndHttpsXsiAndSchemaLocation(t *testing.T) {
	if _, err := exec.LookPath("xmllint"); err != nil {
		t.Skip("xmllint is not available")
	}
	xsdPath := filepath.Join("xsd", "pipeline.xsd")
	dir := t.TempDir()

	validVariants := []struct {
		name string
		xml  string
	}{
		{
			"http_xsi_http_loc",
			`<pipeline xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="http://raw.githubusercontent.com/etl-madness/flowcore/main/xsd/pipeline.xsd"><flow/></pipeline>`,
		},
		{
			"http_xsi_https_loc",
			`<pipeline xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="https://raw.githubusercontent.com/etl-madness/flowcore/main/xsd/pipeline.xsd"><flow/></pipeline>`,
		},
		{
			"https_xsi_http_loc",
			`<pipeline xmlns:xsi="https://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="http://raw.githubusercontent.com/etl-madness/flowcore/main/xsd/pipeline.xsd"><flow/></pipeline>`,
		},
		{
			"https_xsi_https_loc",
			`<pipeline xmlns:xsi="https://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="https://raw.githubusercontent.com/etl-madness/flowcore/main/xsd/pipeline.xsd"><flow/></pipeline>`,
		},
	}

	for _, tc := range validVariants {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(dir, tc.name+".xml")
			if err := os.WriteFile(p, []byte(tc.xml), 0600); err != nil {
				t.Fatal(err)
			}
			if err := ValidateXSD(p, xsdPath); err != nil {
				t.Fatalf("expected %s to pass ValidateXSD, got: %v", tc.name, err)
			}
		})
	}

	for _, invalid := range []struct {
		name string
		xml  string
	}{
		{"unknown_root_attr", `<pipeline bogus="1"><flow/></pipeline>`},
		{"unknown_namespace_attr", `<pipeline xmlns:foo="https://example.com" foo:bar="1"><flow/></pipeline>`},
	} {
		t.Run(invalid.name, func(t *testing.T) {
			p := filepath.Join(dir, invalid.name+".xml")
			if err := os.WriteFile(p, []byte(invalid.xml), 0600); err != nil {
				t.Fatal(err)
			}
			if err := ValidateXSD(p, xsdPath); err == nil {
				t.Fatalf("expected %s to fail ValidateXSD", invalid.name)
			}
		})
	}
}
