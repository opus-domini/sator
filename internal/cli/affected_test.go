package cli

import (
	"encoding/json"
	"errors"
	"io"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/opus-domini/sator/internal/check"
)

func TestAffectedCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	for _, dir := range []string{"before", "after"} {
		putModuleFile(t, dir+"/go.mod", "module example.org/orders\n")
		putModuleFile(t, dir+"/cmd/orders/main.go", "package main\nimport _ \"example.org/orders/internal/cli\"\n")
		putModuleFile(t, dir+"/internal/cli/pkg.go", "package cli\nimport _ \"example.org/orders/internal/ledger\"\n")
		putModuleFile(t, dir+"/internal/ledger/pkg.go", "package ledger\n")
		putModuleFile(t, dir+"/docs/architecture/overview.md", "no diagram here\n")
	}
	putModuleFile(t, "after/internal/ledger/pkg_test.go", "broken test\n")
	t.Chdir("after")
	args := []string{"affected", "--base", "../before"}
	text := func(cmd []string, parts ...string) {
		t.Helper()
		out, stderr := runCLIForDoc(t, exitOK, cmd...)
		if stderr != "" || strings.Contains(out, "secret") {
			t.Fatal(out, stderr)
		}
		for _, part := range parts {
			if !strings.Contains(out, part) {
				t.Fatalf("missing %q in %s", part, out)
			}
		}
	}
	text(args, "No production Go source changes.", "Tests, configuration and assets")
	raw, stderr := runCLIForDoc(t, exitOK, "--json", "affected", ".", "--base=../before")
	if stderr != "" || !json.Valid([]byte(raw)) || strings.Count(raw, "[]") != 4 {
		t.Fatal(raw, stderr)
	}
	putModuleFile(t, "extra/pkg.go", "package extra\nimport _ \"example.org/orders/missing\"\n")
	text(args, "1 changed package · 0 unchanged importers", "Head targets without scanned source: missing")
	putModuleFile(t, "internal/ledger/pkg.go", "package ledger\n// secret\n")
	putModuleFile(t, "internal/ledger/x.go", "package ledger\n")
	text(args, "base ../before → head .", "2 changed packages · 2 unchanged importers",
		`modified  internal/ledger  "internal/ledger/pkg.go" (+1 more)`,
		"head  1 hop  internal/cli → internal/ledger  internal/cli/pkg.go:2",
		"head  2 hops  cmd/orders → internal/cli  cmd/orders/main.go:2  · reaches internal/ledger")
	text([]string{"affected", "../before", "--base=."}, "Base targets without scanned source: missing")
	var result check.Affected
	stackCLI(t, exitOK, &result, args...)
	if result.Module != "example.org/orders" || len(result.Changed) != 2 || len(result.Changed[1].Files) != 2 ||
		result.Changed[1].Files[1].Status != "added" || len(result.Importers) != 2 || result.Importers[1].Tree != "head" ||
		result.Importers[1].Target != "internal/ledger" || result.Importers[1].Distance != 2 || result.Importers[1].Line != 2 {
		t.Fatal(result)
	}
	raw, _ = runCLIForDoc(t, exitOK, "--json", "affected", "--base", "../before")
	for _, forbidden := range []string{"secret", "sha256", "digest", "../before", "pkg_test.go"} {
		if strings.Contains(raw, forbidden) {
			t.Fatal(raw)
		}
	}
	result.Changed[0].Files[0].Path = "extra/a\nb.go"
	result.Importers[0].Path = "internal/cli/a\tb.go"
	var b strings.Builder
	if err := printAffected(&b, result, "base", "head"); err != nil ||
		!strings.Contains(b.String(), `"extra/a\nb.go"`) || !strings.Contains(b.String(), `"internal/cli/a\tb.go":2`) {
		t.Fatal(err, b.String())
	}
	if err := printAffected(failingReviewWriter{}, result, "before", "."); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	text([]string{"--help"}, "sator affected")
	text([]string{"affected", "--help"}, "--base", "build variants", "cannot determine all tests", "EXIT CODES")
	out, _ := runCLIForDoc(t, exitOK, "__complete", "affected", "--ba")
	if !strings.HasPrefix(out, "--base") || !strings.HasSuffix(out, ":4\n") {
		t.Fatal(out)
	}
	for _, flags := range [][]string{
		{}, {"--base"}, {"--base="}, {"--base", " "}, {"--base", "--unknown"},
		{"--base=a", "--base=b"}, {"--base=a", "b", "c"}, {"--base=a", " "},
		{"--base=a", "--page=p.md"}, {"--base=a", "--exact=."},
	} {
		var env cliErrorEnvelope
		stackCLI(t, exitUsage, &env, append([]string{"affected"}, flags...)...)
		if env.Error.Code != errCodeUsage || env.Error.ExitCode != 64 {
			t.Fatal(flags, env)
		}
	}
	for _, flags := range [][]string{{"--base=."}, {"--base=missing"}, {"--base=../before", "missing"}} {
		var env cliErrorEnvelope
		stackCLI(t, exitGeneric, &env, append([]string{"affected"}, flags...)...)
		if env.Error.Code != errCodeOperational || env.Error.ExitCode != 1 {
			t.Fatal(flags, env)
		}
	}
}

func TestAffectedDirectoryErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	putModuleFile(t, "go.mod", "module example.org/orders\n")
	putModuleFile(t, "main.go", "package main\n")
	for _, control := range []string{"\n", "\r", "\t", "\x1b", "\u2028", "\xff"} {
		name := "bad" + control + "dir"
		paths := []string{name + "-missing"}
		if runtime.GOOS != "windows" {
			putModuleFile(t, name, "regular file")
			paths = append(paths, name, name+"/child")
		}
		for _, bad := range paths {
			for _, args := range [][]string{{"affected", "--base", bad}, {"affected", "--base", ".", bad}} {
				out, stderr := runCLIForDoc(t, exitGeneric, args...)
				var env cliErrorEnvelope
				stackCLI(t, exitGeneric, &env, args...)
				msg := env.Error.Message
				if out != "" || env.Error.Code != errCodeOperational || stderr != "Error: "+msg+"\n" ||
					!utf8.ValidString(msg) || strings.ContainsAny(msg, "\n\r\t\x1b\u2028") ||
					!strings.Contains(msg, strings.Trim(strconv.Quote(bad), `"`)) {
					t.Errorf("unsafe diagnostic for %q: stdout %q, stderr %q, JSON message %q", args, out, stderr, msg)
				}
			}
		}
	}
}
