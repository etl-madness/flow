package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunPipeline(t *testing.T) {
	originalArgs := os.Args
	t.Cleanup(func() { os.Args = originalArgs })
	dir := t.TempDir()
	pipeline := filepath.Join(dir, "pipeline.xml")
	writePipeline := func(content string) {
		t.Helper()
		if err := os.WriteFile(pipeline, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name, xml, wantError string
		args                 []string
	}{
		{name: "missing argument", args: []string{"runner"}, wantError: "usage:"},
		{name: "missing file", args: []string{"runner", filepath.Join(dir, "missing.xml")}, wantError: "missing.xml"},
		{name: "malformed XML", xml: "<pipeline>", wantError: "EOF"},
		{name: "invalid node", xml: `<pipeline><flow><kafka operation="read" /></flow></pipeline>`, wantError: "kafka"},
		{name: "invalid variable", xml: `<pipeline><variables><variable name="n" type="int" value="bad" /></variables><flow /></pipeline>`, wantError: "bad"},
		{name: "database error", xml: `<pipeline><databases><database name="db" driver="invalid" connection_string="data" /></databases><flow /></pipeline>`, wantError: "invalid"},
		{name: "script failure", xml: `<pipeline><flow><script id="bad" language="go">not Go code</script></flow></pipeline>`, wantError: "pipeline execution encountered errors"},
		{name: "successful pipeline", xml: `<pipeline><flow><script id="hello" language="go">package main
import "fmt"
func main() { fmt.Println("hello") }</script></flow></pipeline>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.args != nil {
				os.Args = tc.args
			} else {
				writePipeline(tc.xml)
				os.Args = []string{"runner", pipeline}
			}
			err := run()
			if tc.wantError == "" {
				if err != nil {
					t.Fatalf("run failed: %v", err)
				}
			} else if err == nil || !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.wantError)) {
				t.Fatalf("run error = %v, want %q", err, tc.wantError)
			}
		})
	}
}
