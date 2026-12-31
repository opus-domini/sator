package cli

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/check"
)

func TestMapCommand(t *testing.T) {
	t.Run("copy and verify", func(t *testing.T) {
		t.Chdir(t.TempDir())
		runCLIForDoc(t, exitOK, "new", "orders", "--api", "--storage")
		t.Setenv("PATH", "")
		t.Setenv("SATOR_LANG", "pt-BR")
		const api = "internal/api"
		const health = "internal/health"
		before := string(stackRead(t, "orders", overviewPath))
		md, stderr := runCLIForDoc(t, exitOK, "map", "--from", health, "orders", "--from="+api)
		if stderr != "" || !strings.HasPrefix(md, "```mermaid\nflowchart TB\n  accTitle: Go imports\n") ||
			!strings.Contains(md, "`sator check --exact internal/api --exact internal/health`") {
			t.Fatalf("expected copyable Markdown: %q %q", md, stderr)
		}
		t.Chdir("orders")
		out, stderr := runCLIForDoc(t, exitOK, "--json", "map", "--from", api, "--from", health)
		var m check.ImportMap
		wantImports := []check.Import{
			{From: api, To: health, Path: "internal/api/dto.go", Line: 4},
			{From: api, To: "pkg/orders", Path: "internal/api/server.go", Line: 13},
		}
		if err := json.Unmarshal([]byte(out), &m); err != nil || stderr != "" || m.Module != "example.com/orders" ||
			!slices.Equal(m.From, []string{api, health}) || m.Markdown != md || !slices.Equal(m.Imports, wantImports) {
			t.Fatalf("unexpected preview: %q %q, %v", out, stderr, err)
		}
		if string(stackRead(t, ".", overviewPath)) != before {
			t.Fatal("preview changed the overview")
		}
		if err := os.WriteFile(overviewPath, []byte(md), 0o600); err != nil {
			t.Fatal(err)
		}
		// Use the emitted arguments, including the package without any imports.
		_, rest, found := strings.Cut(md, "`sator ")
		command, _, closed := strings.Cut(rest, "`")
		if !found || !closed {
			t.Fatal(md)
		}
		args := append(strings.Fields(command), "--json")
		clean, raw := checkJSON(t, exitOK, args...)
		if clean.Checks[0].Checked != 4 {
			t.Fatal(raw)
		}
		if err := os.WriteFile(health+"/bridge.go", []byte("package health\nimport \"example.com/orders/work\"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		changed, raw := checkJSON(t, exitGeneric, args...)
		result := changed.Checks[0]
		if len(result.Findings) != 1 || result.Findings[0].Path != health+"/bridge.go" || result.Findings[0].To != "work" {
			t.Fatal(raw)
		}
	})
	t.Run("isolated root in Portuguese", func(t *testing.T) {
		t.Chdir(t.TempDir())
		for name, body := range map[string]string{"go.mod": "module example.org/lib\n", "lib.go": "package lib\n"} {
			if err := os.WriteFile(name, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("PATH", "")
		md, stderr := runCLIForDoc(t, exitOK, "map", "--from", ".", "--lang", "pt")
		raw, errout := runCLIForDoc(t, exitOK, "map", ".", "--lang=pt-BR", "--from=.", "--json")
		var preview check.ImportMap
		if err := json.Unmarshal([]byte(raw), &preview); err != nil || stderr != "" || errout != "" || md != preview.Markdown ||
			preview.Imports == nil || len(preview.Imports) != 0 || !strings.Contains(md, "accTitle: Dependências em Go") ||
			!strings.Contains(md, "`sator check --exact .`") {
			t.Fatalf("%q, %q, %v", md, raw, err)
		}
		if entries, err := os.ReadDir("."); err != nil || len(entries) != 2 {
			t.Fatal("preview wrote to disk", entries, err)
		}
	})
	t.Run("errors", testMapErrors)
	t.Run("help", func(t *testing.T) {
		for _, command := range [][]string{{"--help"}, {"map", "--help"}, {"check", "--help"}} {
			out, err := runCLIForDoc(t, exitOK, command...)
			if err != "" || !strings.Contains(out, "sator map") || !strings.Contains(out, "--from") {
				t.Fatalf("no map example: %q %q", out, err)
			}
		}
	})
}

func testMapErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{
		{"map"}, {"map", "invalid", "--from", ".."}, {"map", "--from", "foo,bar"}, {"map", "--from"},
		{"map", "--from=a", "--from", "a"}, {"map", "--from", "b", "--lang", "fr"},
		{"map", "--from", "b", "--lang"}, {"map", "--from", "b", "--lang="},
		{"map", "missing", "--from=.", "--lang", "fr", "--lang=en"},
		{"map", "missing", "--from=.", "--lang=", "--lang", "en"},
		{"map", "missing", "--from=.", "--lang", "--json", "--lang=en"},
		{"map", "missing", "--from=.", "--lang=pt", "--lang=en"},
		{"map", "--only", "go.direct-import"}, {"map", "--from=.", "one", "two"}, {"map", "--from=.", " "},
	} {
		raw, stderr := runCLIForDoc(t, exitUsage, append(args, "--json")...)
		var env cliErrorEnvelope
		if err := json.Unmarshal([]byte(raw), &env); err != nil || stderr != "" || env.OK || env.Error.Code != "usage_error" || env.Error.ExitCode != 64 {
			t.Fatalf("%q: %q %q", args, raw, stderr)
		}
	}
	if err := os.WriteFile("go.mod", []byte("module local\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("root.go", []byte("package root\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"map", "--from", ".", "--from", "missing"}
	out, stderr := runCLIForDoc(t, exitGeneric, args...)
	if out != "" || !strings.Contains(stderr, "missing") {
		t.Fatalf("partial preview: %q %q", out, stderr)
	}
	raw, stderr := runCLIForDoc(t, exitGeneric, append(args, "--json")...)
	var env cliErrorEnvelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil || stderr != "" || env.Error.Code != "operational_error" || env.Error.ExitCode != 1 ||
		strings.Contains(raw, "markdown") || strings.Contains(raw, "flowchart") {
		t.Fatalf("partial preview: %q %q", raw, stderr)
	}
}
