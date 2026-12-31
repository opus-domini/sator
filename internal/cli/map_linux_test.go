package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/check"
)

// Linux permits both names. JSON would encode the invalid byte as U+FFFD,
// directing a reader to a real file with a different import on the same line.
func TestMapFilenameEvidence(t *testing.T) {
	t.Chdir(t.TempDir())
	const valid = "bad\ufffd.go"
	const invalid = "bad\xff.go"
	for path, body := range map[string]string{
		"go.mod": "module example.org/lib\n",
		valid:    "package lib\nimport \"example.org/lib/a\"\n",
		invalid:  "package lib\nimport \"example.org/lib/b\"\n",
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, stderr := runCLIForDoc(t, exitGeneric, "map", "--from", ".", "--json")
	var env cliErrorEnvelope
	if err := json.Unmarshal([]byte(out), &env); err != nil || stderr != "" || env.Error.Code != "operational_error" ||
		!strings.Contains(env.Error.Message, "UTF-8") || strings.Contains(out, "markdown") || strings.Contains(out, valid) {
		t.Fatalf("ambiguous evidence escaped: %q %q", out, stderr)
	}
	if err := os.Remove(invalid); err != nil {
		t.Fatal(err)
	}
	out, stderr = runCLIForDoc(t, exitOK, "map", "--from", ".", "--json")
	var preview check.ImportMap
	if err := json.Unmarshal([]byte(out), &preview); err != nil || stderr != "" || len(preview.Imports) != 1 ||
		preview.Imports[0].Path != valid || preview.Imports[0].To != "a" || preview.Imports[0].Line != 2 {
		t.Fatalf("lost a valid path: %q %q", out, stderr)
	}
}
