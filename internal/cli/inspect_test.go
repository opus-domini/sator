package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/check"
)

func TestInspectCommand(t *testing.T) {
	t.Run("no preview fits and no local target", func(t *testing.T) {
		t.Chdir(t.TempDir())
		t.Setenv("PATH", "")
		putModuleFile(t, "go.mod", "module example.org/orders\n")
		var src strings.Builder
		src.WriteString("package root\n")
		for i := range 256 {
			fmt.Fprintf(&src, "import _ \"example.org/orders/p%d\"\n", i)
		}
		putModuleFile(t, "root.go", src.String())
		out, stderr := runCLIForDoc(t, exitOK, "inspect")
		if stderr != "" || !strings.Contains(out, "1 package · 256 direct imports") ||
			strings.Contains(out, "sator map") || strings.Contains(out, "sator impact") ||
			!strings.Contains(out, "sator check --help") {
			t.Fatalf("expected the small diagram example, got %q %q", out, stderr)
		}
		putModuleFile(t, "root.go", "package root\nimport _ \"example.org/orders/p0\"\n")
		out, _ = runCLIForDoc(t, exitOK, "inspect")
		if !strings.Contains(out, "1 package · 1 direct import ·") || !strings.Contains(out, "sator map --from .") {
			t.Fatal(out)
		}
	})

	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	const dir = "example $(ignored)"
	putModuleFile(t, dir+"/go.mod", "module example.org/orders\n")
	putModuleFile(t, dir+"/root.go", "package main\nimport _ \"example.org/orders/a\"\nimport _ \"example.org/orders/absent\"")
	putModuleFile(t, dir+"/a/a.go", "package a\nimport _ \"example.org/orders/b\"\n")
	putModuleFile(t, dir+"/b/b.go", "package b\n")
	const page = "docs/detail.md"
	for _, args := range [][]string{{"inspect", "missing", "--page", "../bad.md"}, {"inspect", "missing", "--page", "--json"}, {"inspect", "--page", ""}, {"inspect", "--page", page, "--page", page}, {"inspect", " "}, {"inspect", dir, "."}, {"inspect", "--exact", "a"}, {"inspect", "--only", "go.toolchain"}} {
		var env cliErrorEnvelope
		stackCLI(t, exitUsage, &env, args...)
		if env.Error.Code != errCodeUsage || env.Error.ExitCode != 64 {
			t.Fatal(args, env)
		}
	}
	hint, _ := runCLIForDoc(t, exitGeneric, "check", dir)
	if !strings.Contains(hint, "'sator inspect' from the module root") {
		t.Fatal(hint)
	}
	text, stderr := runCLIForDoc(t, exitOK, "inspect", dir)
	if stderr != "" || strings.Contains(text, dir) {
		t.Fatal(text, stderr)
	}
	for _, s := range []string{
		"3 packages · 3 direct imports · diagram coverage unknown (–)", "Targets without scanned source: absent",
		"      2          0      –  .\n", "      1          1      –  a\n", "      0          1      –  b\n",
		"sator map --from a\n", "sator impact a\n",
	} {
		if !strings.Contains(text, s) {
			t.Fatalf("missing %q in %s", s, text)
		}
	}
	t.Chdir(dir)
	raw, stderr := runCLIForDoc(t, exitOK, "--json", "inspect")
	if stderr != "" || strings.Count(raw, `"shown": null`) != 4 || !strings.Contains(raw, `"findings": []`) {
		t.Fatal(raw, stderr)
	}
	var r check.Inspection
	stackCLI(t, exitGeneric, &r, "inspect", "--page", page)
	if r.Page != page || r.Coverage != check.NoCoverage || r.Shown != nil || len(r.Sources) != 3 || len(r.Gaps) != 1 || r.Gaps[0].Code != "no_page" {
		t.Fatal(r)
	}
	out, _ := runCLIForDoc(t, exitGeneric, "inspect", "--page", page)
	if !strings.Contains(out, "sator map --from a --page "+page) {
		t.Fatal(out)
	}
	runCLIForDoc(t, exitOK, "impact", "a")
	md, _ := runCLIForDoc(t, exitOK, "map", "--from", "a", "--page", page)
	if strings.Count(md, "P1 --> P2") != 1 {
		t.Fatal(md)
	}
	putModuleFile(t, page, strings.Replace(md, "P1 --> P2", "P1 --> P2\n  P1 --> P2\n  P2 --> P1", 1))
	stackCLI(t, exitOK, &r, "inspect", "--page="+page)
	if r.Coverage != check.Findings || r.Checked != 3 || r.Shown == nil || *r.Shown != 1 || len(r.Findings) != 1 || r.Findings[0].From != "b" {
		t.Fatal(r)
	}
	out, _ = runCLIForDoc(t, exitOK, "inspect", "--page", page)
	for _, s := range []string{"1 shown on this page", "3 checked", "stale arrow  b → a  " + page + ":", "sator check --only go.direct-import --page " + page} {
		if !strings.Contains(out, s) {
			t.Fatalf("missing %q in %s", s, out)
		}
	}
	runCLIForDoc(t, exitGeneric, "check", "--only", "go.direct-import", "--page", page)
	if err := printInspection(failingReviewWriter{}, r, true); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	putModuleFile(t, page, md+md)
	out, _ = runCLIForDoc(t, exitGeneric, "inspect", "--page", page)
	if !strings.Contains(out, "incomplete") || !strings.Contains(out, "diagram coverage unknown") {
		t.Fatal(out)
	}
	putModuleFile(t, "unrelated/bad.go", "invalid")
	var env cliErrorEnvelope
	stackCLI(t, exitGeneric, &env, "inspect")
	if env.Error.Code != errCodeOperational || env.Error.ExitCode != 1 {
		t.Fatal(env)
	}
	runCLIForDoc(t, exitOK, "map", "--from", "a")
}
