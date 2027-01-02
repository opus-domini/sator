package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/check"
)

func putModuleFile(t *testing.T, name, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReviewCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	const original = "package api\n"
	const dependency = "package api\nimport _ \"example.org/orders/store\"\n"
	for _, dir := range []string{"before", "after"} {
		putModuleFile(t, dir+"/go.mod", "module example.org/orders\n")
		putModuleFile(t, dir+"/api/api.go", original)
		putModuleFile(t, dir+"/store/store.go", "package store\n")
	}
	putModuleFile(t, "after/api/api.go", dependency)
	const page = "docs/service.md"
	args := []string{"review", "--base", "before", "after"}
	requireText := func(t *testing.T, code int, args []string, parts ...string) {
		t.Helper()
		raw, stderr := runCLIForDoc(t, code, args...)
		if stderr != "" {
			t.Fatal(stderr)
		}
		for _, part := range parts {
			if !strings.Contains(raw, part) {
				t.Fatalf("missing %q in %s", part, raw)
			}
		}
	}
	requireText(t, exitOK, args, "base before → head after", "+  api → store  api/api.go:2  · base no path", "Imports only")
	var r check.Review
	stackCLI(t, exitOK, &r, args...)
	if r.Status != check.NoRegressions || len(r.Added) != 1 || r.Added[0].To != "store" || r.Base.Coverage != check.NoCoverage || r.Head.Coverage != check.NoCoverage || r.Inherited == nil || r.Removed == nil || r.Head.Unresolved == nil {
		t.Fatal(r)
	}
	if r.Added[0].Other.Status != "no_path" {
		t.Fatal(r.Added)
	}
	t.Run("other tree", func(t *testing.T) {
		t.Chdir(t.TempDir())
		for _, dir := range []string{"before", "after"} {
			putModuleFile(t, dir+"/go.mod", "module example.org/orders\n")
			putModuleFile(t, dir+"/api/api.go", "package api\nimport _ \"example.org/orders/broker\"\n")
			putModuleFile(t, dir+"/broker/broker.go", "package broker\nimport _ \"example.org/orders/store\"\n")
			putModuleFile(t, dir+"/store/store.go", "package store\n")
		}
		putModuleFile(t, "after/api/extra.go", dependency)
		putModuleFile(t, "after/worker/new.go", "package worker\nimport _ \"example.org/orders/remote\"\n")
		putModuleFile(t, "before/loop.go", "package root\nimport _ \"example.org/orders\"\n")
		putModuleFile(t, "after/loop.go", "package root\n")
		requireText(t, exitOK, args, "+  api → store  api/extra.go:2  · base indirect via broker (2 hops)",
			"base absent (worker, remote)", "−  . → .  loop.go:2  · head same package", "Targets without scanned source: remote")
		swapped := []string{"review", "--base", "after", "before"}
		requireText(t, exitOK, swapped, "−  api → store  api/extra.go:2  · head indirect via broker (2 hops)",
			"head absent (worker, remote)", "base same package")
		var back check.Review
		stackCLI(t, exitOK, &back, swapped...)
		if len(back.Removed) != 2 || len(back.Added) != 1 || back.Added[0].Other.Status != "self" ||
			back.Removed[0].Other.Status != "indirect" || back.Removed[0].Other.Via != "broker" ||
			back.Removed[0].Other.Distance != 2 || back.Removed[1].Other.Status != "absent" ||
			!slices.Equal(back.Removed[1].Other.Absent, []string{"worker", "remote"}) {
			t.Fatal(back)
		}
	})
	opts := []string{"review", "--base=before", "after", "--page", page, "--exact=store", "--exact", "api"}
	requireText(t, exitGeneric, opts, "incomplete", "Cannot classify", "No import page")
	md, _ := runCLIForDoc(t, exitOK, "map", "before", "--from", "api", "--from", "store", "--page", page)
	putModuleFile(t, "after/"+page, md)
	var regression check.Review
	stackCLI(t, exitGeneric, &regression, opts...)
	if regression.Status != check.Regressions || len(regression.New) != 1 || regression.New[0].Kind != "missing_arrow" || regression.New[0].From != "api" ||
		regression.New[0].To != "store" || !slices.Equal(regression.Exact, []string{"api", "store"}) {
		t.Fatal(regression)
	}
	requireText(t, exitGeneric, opts, "1 new · 0 inherited", "new missing arrow  api → store", "exact: api, store")
	putModuleFile(t, "before/"+page, md)
	putModuleFile(t, "before/api/api.go", dependency)
	requireText(t, exitOK, opts, "0 new · 1 inherited", "--json for inherited")
	raw, stderr := runCLIForDoc(t, exitOK, append([]string{"--json"}, opts...)...)
	if err := json.Unmarshal([]byte(raw), &r); err != nil || stderr != "" || len(r.Inherited) != 1 || r.Inherited[0].Kind != "missing_arrow" || len(r.Added)+len(r.Removed) != 0 {
		t.Fatalf("unexpected report %q %q", raw, stderr)
	}
	putModuleFile(t, "after/api/api.go", original)
	requireText(t, exitOK, opts, "1 resolved", "resolved missing arrow", "−  api → store")
	putModuleFile(t, "after/api/api.go", "broken")
	var env cliErrorEnvelope
	stackCLI(t, exitGeneric, &env, opts...)
	if env.Error.Code != errCodeOperational || !strings.Contains(env.Error.Message, "head:") || !strings.Contains(env.Error.Message, "api/api.go") {
		t.Fatal(env)
	}
	putModuleFile(t, "after/api/api.go", dependency)
	t.Run("default head", func(t *testing.T) {
		t.Chdir("after")
		requireText(t, exitOK, []string{"review", "--base=../before"}, "base ../before → head .", "no regressions")
	})
	t.Run("usage before opening roots", func(t *testing.T) {
		putModuleFile(t, "--json/go.mod", "module example.org/orders\n")
		putModuleFile(t, "--json/a.go", "package a\n")
		requireText(t, exitOK, []string{"review", "after", "--base=./--json"}, "base ./--json → head after")
		for _, flags := range [][]string{
			{"after", "--base"}, {"after", "--base=before", "--page"}, {"after", "--base=before", "--exact"},
			{}, {"--base="}, {"--base", " "}, {"--base", "before", "--base=after"},
			{"--base=a", "--page", "p.md", "--page=p.md"}, {"--base=a", "--page="}, {"--base=a", "--page=../bad.md"},
			{"--base=a", "--exact=.", "--exact", "."}, {"--base=a", "--exact=/tmp"}, {"--base=a", "--only", "go.toolchain"},
			{"--base=a", "h", "h"}, {"--base=b", " "}, {"--unknown"},
		} {
			var envelope cliErrorEnvelope
			stackCLI(t, exitUsage, &envelope, append([]string{"review"}, flags...)...)
			if envelope.Error.Code != errCodeUsage || envelope.Error.ExitCode != 64 {
				t.Fatal(flags, envelope)
			}
		}
	})
	t.Run("help and completions", func(t *testing.T) {
		requireText(t, exitOK, []string{"--help"}, "sator review")
		requireText(t, exitOK, []string{"review", "--help"}, "--base", "--exact", "--page", "No new contradictions")
		for _, tc := range []struct {
			flags []string
			want  string
		}{
			{[]string{"--ba"}, "--base"},
			{[]string{"--base", "before", "--ba"}, ""},
			{[]string{"--exact=api", "--ex"}, "--exact"},
		} {
			out, _ := runCLIForDoc(t, exitOK, append([]string{"__complete", "review"}, tc.flags...)...)
			if !strings.HasPrefix(out, tc.want) || !strings.HasSuffix(out, ":4\n") || tc.want == "" && strings.Contains(out, "--base") {
				t.Fatalf("unexpected completions for %q: %s", tc.flags, out)
			}
		}
	})
	t.Run("write failure", func(t *testing.T) {
		if err := printReview(failingReviewWriter{}, r, "before", "after"); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(err)
		}
		var diag bytes.Buffer
		if exit := execute(context.Background(), strings.NewReader(""), failingReviewWriter{}, &diag, args, defaultDeps()); exit != exitGeneric || !strings.Contains(diag.String(), io.ErrClosedPipe.Error()) {
			t.Fatal(exit, diag.String())
		}
	})
}

type failingReviewWriter struct{}

func (failingReviewWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
