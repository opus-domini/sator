package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/check"
)

func TestCheckExact(t *testing.T) {
	t.Chdir(t.TempDir())
	runCLIForDoc(t, exitOK, "new", "orders", "--api", "--storage")
	t.Chdir("orders")
	t.Setenv("PATH", "")
	original := string(stackRead(t, ".", overviewPath))
	edit := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	edit("mise.toml", "tools.go =")
	selected := []string{"check", "--exact=internal/health", "--only", "go.direct-import", ".", "--exact", "internal/api", "--json"}
	before, initial := checkJSON(t, exitOK, selected...)
	r := before.Checks[0]
	if len(before.Checks) != 1 || !slices.Equal(r.Exact, []string{"internal/api", "internal/health"}) || r.Checked != 7 || r.Status != check.Clean {
		t.Fatal(initial)
	}
	edit(overviewPath, strings.Replace(original, "API --> HEALTH", "", 1))
	ordinary, raw := checkJSON(t, exitOK, "check", "--only", "go.direct-import", "--json")
	if ordinary.Checks[0].Checked != 4 || strings.Contains(raw, "\"exact\"") {
		t.Fatal(raw)
	}
	checkJSON(t, exitOK, "check", "--exact", "internal/health", "--json")
	different, raw := checkJSON(t, exitGeneric, selected...)
	r = different.Checks[0]
	if r.Checked != 6 || r.Status != check.Findings || len(r.Findings) != 1 || !strings.HasPrefix(r.Findings[0].Path, "internal/api/") || r.Findings[0].To != "internal/health" {
		t.Fatal(raw)
	}
	got, stderr := runCLIForDoc(t, exitGeneric, "check", "--exact", "internal/health", "--exact=internal/api")
	if stderr != "" || !strings.Contains(got, "Exact outgoing imports: internal/api, internal/health") ||
		!strings.Contains(got, fmt.Sprintf("%s:%d  Undocumented direct import", r.Findings[0].Path, r.Findings[0].Line)) {
		t.Fatalf("wrong output %q %q", got, stderr)
	}
	edit(overviewPath, original)
	_, restored := checkJSON(t, exitOK, selected...)
	if restored != initial {
		t.Fatalf("restored report changed: %s", restored)
	}
	edit("mise.toml", "[tools]\ngo = \"1.99.0\"\n")
	if err := os.Remove(overviewPath); err != nil {
		t.Fatal(err)
	}
	missing, raw := checkJSON(t, exitGeneric, "check", "--exact", "internal/api", "--json")
	if len(missing.Checks) != 1 || missing.Status != check.NoCoverage || len(missing.Checks[0].Exact) != 1 || !strings.Contains(raw, "no_overview") {
		t.Fatal(raw)
	}
}

func TestCheckExactUsage(t *testing.T) {
	t.Chdir(t.TempDir())
	tooMany := []string{"check"}
	for i := range 257 {
		tooMany = append(tooMany, fmt.Sprintf("--exact=p%d", i))
	}
	invalid := [][]string{
		{"check", "--exact"}, {"check", "--exact="}, {"check", "--exact", "a", "--exact=a"},
		{"check", "--exact", "a", "--only", "go.toolchain"}, {"check", "--exact", "a,b"},
		{"check", "--exact", "a/../b"}, {"check", "--exact", "./a"}, {"check", "--exact", "/abs"},
		{"check", "--exact", "a\\b"}, {"check", "--exact", "-x"}, {"check", "--exact=.", "--only="},
		{"check", "--exact", strings.Repeat("a", 129)}, tooMany,
	}
	for _, args := range invalid {
		out, stderr := runCLIForDoc(t, exitUsage, append(args, "--json")...)
		var env cliErrorEnvelope
		if err := json.Unmarshal([]byte(out), &env); err != nil || stderr != "" || env.OK || env.Error.Code != "usage_error" || env.Error.ExitCode != 64 {
			t.Fatalf("%q: %s (stderr %q)", args, out, stderr)
		}
	}
}
