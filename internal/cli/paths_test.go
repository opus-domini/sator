package cli

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/check"
)

func TestPathCommands(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	for _, dir := range []string{"before", "after"} {
		putModuleFile(t, dir+"/go.mod", "module example.org/orders\n")
		putModuleFile(t, dir+"/cmd/orders/main.go", "package main\nimport _ \"example.org/orders/internal/cli\"\n")
		putModuleFile(t, dir+"/internal/cli/pkg.go", "package cli\n")
		putModuleFile(t, dir+"/internal/ledger/pkg.go", "package ledger\n")
	}
	putModuleFile(t, "after/internal/cli/pkg.go", "package cli\nimport _ \"example.org/orders/internal/ledger\"\n")
	putModuleFile(t, "after/new/pkg.go", "package new\n")
	t.Chdir("after")
	text := func(args []string, parts ...string) {
		t.Helper()
		out, stderr := runCLIForDoc(t, exitOK, args...)
		if stderr != "" {
			t.Fatalf("%q stderr: %s", args, stderr)
		}
		for _, part := range parts {
			if !strings.Contains(out, part) {
				t.Fatalf("%q missing %q in %s", args, part, out)
			}
		}
	}
	why := []string{"why", "cmd/orders", "internal/ledger", "--base", "../before"}
	impact := []string{"impact", "internal/ledger"}
	text(why, "declared Go imports", "base ../before · no path", "head . · indirect",
		"1  cmd/orders → internal/cli  cmd/orders/main.go:2",
		"2  internal/cli → internal/ledger  internal/cli/pkg.go:2")
	text([]string{"why", "--base=../before", "new", "internal/cli", "."}, "absent (new)", "head . · no path")
	text(impact, "1 direct · 1 indirect", "1 hop  internal/cli → internal/ledger", "2 hops  cmd/orders → internal/cli")
	text([]string{"impact", "internal/ledger", "../before"}, "0 direct · 0 indirect")
	text([]string{"--help"}, "sator why", "sator impact")
	for _, cmd := range []string{"why", "impact"} {
		text([]string{cmd, "--help"}, "across build variants", "runtime call", "EXIT CODES", "internal/ledger")
	}
	out, _ := runCLIForDoc(t, exitOK, "__complete", "why", "cmd/orders", "--ba")
	if !strings.HasPrefix(out, "--base") || !strings.HasSuffix(out, ":4\n") {
		t.Fatalf("missing --base completion: %s", out)
	}

	var explanation check.Explanation
	stackCLI(t, exitOK, &explanation, why...)
	if explanation.Base == nil || explanation.Base.Status != "no_path" || explanation.Base.Steps == nil ||
		explanation.Head.Status != "indirect" || len(explanation.Head.Steps) != 2 || explanation.Head.Steps[1].Line != 2 {
		t.Fatal(explanation)
	}
	raw, stderr := runCLIForDoc(t, exitOK, "--json", "why", "cmd/orders", "internal/ledger", "../before")
	if stderr != "" || !json.Valid([]byte(raw)) || strings.Contains(raw, "\"base\"") || !strings.Contains(raw, "\"steps\": []") {
		t.Fatal(raw, stderr)
	}
	var result check.Impact
	stackCLI(t, exitOK, &result, impact...)
	if len(result.Importers) != 2 || result.Importers[1].Distance != 2 || result.Importers[1].To != "internal/cli" {
		t.Fatal(result)
	}

	t.Run("adjacent base flags", func(t *testing.T) {
		for _, name := range []string{"--base", "--base=before", "--unknown"} {
			for _, exists := range []bool{false, true} {
				if exists {
					putModuleFile(t, name+"/go.mod", "module example.org/orders\n")
					putModuleFile(t, name+"/old.go", "package old\n")
					text([]string{"why", "cmd/orders", "internal/ledger", "--base=./" + name}, "base ./"+name+" · absent")
					text([]string{"review", "--base", "./" + name}, "base ./"+name+" → head .")
				}
				for _, command := range [][]string{{"why", "cmd/orders", "internal/ledger"}, {"review"}} {
					var env cliErrorEnvelope
					stackCLI(t, exitUsage, &env, append(command, "--base", name, "../before")...)
					if env.Error.Code != errCodeUsage {
						t.Fatal(name, env)
					}
				}
			}
		}
	})

	for _, args := range [][]string{
		{"why"}, {"why", "a"}, {"why", "a", "b", "c", "d"}, {"why", ".", "."}, {"why", "../x", "."},
		{"why", ".", "b", " "}, {"why", "a", "b", "--base"}, {"why", "a", "b", "--base="},
		{"why", "a", "b", "--base", "before", "--base=before"}, {"why", "a", "b", "--page=p.md"},
		{"impact"}, {"impact", ".."}, {"impact", "a", " "}, {"impact", "a", "b", "c"}, {"impact", "a", "--base=."},
	} {
		var env cliErrorEnvelope
		stackCLI(t, exitUsage, &env, args...)
		if env.Error.Code != errCodeUsage || env.Error.ExitCode != 64 {
			t.Fatal(args, env)
		}
	}
	for _, args := range [][]string{{"why", "cmd/orders", "bad"}, {"impact", "bad"}, {"why", "cmd/orders", "new", "--base=."}} {
		var env cliErrorEnvelope
		stackCLI(t, exitGeneric, &env, args...)
		if env.Error.Code != errCodeOperational || env.Error.ExitCode != 1 {
			t.Fatal(args, env)
		}
	}
	if err := printExplanation(failingReviewWriter{}, explanation, "base", "head"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := printImpact(failingReviewWriter{}, result); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}
