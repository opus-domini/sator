package check

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

const legend = "`pkg` stands for `pkg/orders`. Other packages below `cmd/orders` live under `internal/`. Solid arrows represent direct Go package imports."

func overviewWith(body string) string {
	return "```mermaid\nflowchart TB\n  accTitle: Go imports\n" + body + "\n```\n\n" + legend + "\n"
}

const simple = `  ENTRY(["cmd/orders"]):::entry
  PUB("pkg"):::data
  ENTRY --> PUB`

func write(t *testing.T, root, rel, text string) {
	t.Helper()
	name := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func newModule(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, "go.mod", "module example.org/orders\n\ngo 1.25\n")
	return root
}

func TestOpenModuleErrors(t *testing.T) {
	dir := newModule(t)
	check := func(t *testing.T, path string, cause error) {
		t.Helper()
		root, mod, err := openModule(t.Context(), path)
		if root != nil || mod != nil || !errors.Is(err, cause) {
			t.Fatalf("openModule(%q) = %v, %v, %v, want %v", path, root, mod, err, cause)
		}
	}
	check(t, filepath.Join(dir, "missing"), fs.ErrNotExist)
	check(t, filepath.Join(dir, "go.mod"), syscall.ENOTDIR)
	t.Run("permission denied", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("requires POSIX permission checks for a non-root user")
		}
		locked := filepath.Join(dir, "locked")
		if err := os.Mkdir(locked, 0o000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
		check(t, locked, fs.ErrPermission)
	})
}

func inspect(t *testing.T, root, status string) Result {
	t.Helper()
	report, err := Run(t.Context(), root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if report.Module != "example.org/orders" || report.Status != status || len(report.Checks) != 2 || report.Checks[1].Status != NoCoverage {
		t.Fatalf("expected %s report, got %+v", status, report)
	}
	got := report.Checks[0]
	if got.ID != "go.direct-import" || got.Status != status || got.Findings == nil || got.Gaps == nil {
		t.Fatalf("bad result: %+v", got)
	}
	return got
}

func TestStaleImports(t *testing.T) {
	root := newModule(t)
	write(t, root, overview, overviewWith(`  FRONT("app"):::entry
  FRONT --> SHARED
  WORK("worker"):::action
  SQL("storage/sqlite"):::data
  WORK --> SHARED
  SHARED("common"):::core
  FRONT -. "opens" .-> SQL
  SQL --> SHARED
  FRONT --> WORK`))
	write(t, root, "internal/app/run.go", `package app
import (
    "example.org/orders/internal/common/v2"
    "example.org/orders/internal/extra"
    _ "example.org/orders/internal/worker"
)
`)
	const onlyTest = "package app\nimport \"example.org/orders/internal/common\"\n"
	for _, name := range []string{"uses_test.go", "_ignored.go", ".hidden.go", "child/nested.go"} {
		write(t, root, "internal/app/"+name, onlyTest)
	}
	write(t, root, "internal/worker/worker.go", `package worker
// import "example.org/orders/internal/common"
import "example.org/orders2/internal/common"
`)
	write(t, root, "internal/storage/sqlite/open_windows.go", "//go:build windows\n\npackage sqlite\nimport alias `example.org/orders/internal/common`\n")
	got := inspect(t, root, Findings)
	if got.Checked != 4 || len(got.Findings) != 2 || len(got.Gaps) != 0 {
		t.Fatalf("expected exactly two stale claims among four: %+v", got)
	}
	for i, from := range []string{"internal/app", "internal/worker"} {
		f := got.Findings[i]
		if f.Path != overview || f.Line != []int{5, 8}[i] || f.From != from || f.To != "internal/common" ||
			!strings.Contains(f.Message, "No direct import") || f.Hint == "" {
			t.Errorf("finding %d: %+v", i, f)
		}
	}
	write(t, root, "internal/app/common.go", onlyTest)
	got = inspect(t, root, Findings)
	if got.Checked != 4 || len(got.Findings) != 1 || got.Findings[0].From != "internal/worker" {
		t.Fatalf("adding the exact production import repaired the wrong claim: %+v", got)
	}
	write(t, root, "internal/worker/common.go", strings.Replace(onlyTest, "app", "worker", 1))
	if got = inspect(t, root, Clean); got.Checked != 4 || len(got.Findings)+len(got.Gaps) != 0 {
		t.Fatalf("repaired claims: %+v", got)
	}
}

func TestIndependentEvidence(t *testing.T) {
	root := newModule(t)
	write(t, root, overview, overviewWith(simple+"\n  BAD(\"parse\")\n  BAD --> PUB\n  BAD --> ENTRY"))
	write(t, root, "cmd/orders/main.go", "package main\n")
	write(t, root, "internal/parse/valid.go", "package parse\n")
	write(t, root, "internal/parse/broken.go", "package parse\nfunc x( {\n")
	got := inspect(t, root, Incomplete)
	if got.Checked != 1 || len(got.Findings) != 1 || got.Findings[0].From != "cmd/orders" ||
		len(got.Gaps) != 1 || got.Gaps[0].Path != "internal/parse/broken.go" || got.Gaps[0].Code != "invalid_go" {
		t.Fatalf("ambiguous arrows must never erase a proven contradiction: %+v", got)
	}
}

func TestMissingAndUnsafeInput(t *testing.T) {
	for _, tc := range []struct {
		name, status, code string
		change             func(*testing.T, string)
	}{
		{"missing page", NoCoverage, "no_overview", func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, overview)); err != nil {
				t.Fatal(err)
			}
		}},
		{"unrelated page", NoCoverage, "no_diagram", func(t *testing.T, root string) { write(t, root, overview, "# Design") }},
		{"missing package", Incomplete, "unavailable_package", func(t *testing.T, root string) {
			write(t, root, overview, overviewWith(strings.ReplaceAll(simple, "cmd/orders", "absent")))
		}},
		{"nested module", Incomplete, "nested_module", func(t *testing.T, root string) { write(t, root, "cmd/go.mod", "module nested\n") }},
		{"test package", Incomplete, "empty_package", func(t *testing.T, root string) {
			if err := os.Rename(filepath.Join(root, "cmd/orders/main.go"), filepath.Join(root, "cmd/orders/main_test.go")); err != nil {
				t.Fatal(err)
			}
		}},
		{"too much source", Incomplete, "limit", func(t *testing.T, root string) {
			write(t, root, "cmd/orders/too.go", strings.Repeat("x", maxFileBytes+1))
		}},
		{"oversized page", Incomplete, "limit", func(t *testing.T, root string) { write(t, root, overview, strings.Repeat("x", maxFileBytes+1)) }},
		{"source symlink", Incomplete, "unreadable", func(t *testing.T, root string) {
			if err := os.Symlink("main.go", filepath.Join(root, "cmd/orders/extra.go")); err != nil {
				t.Fatal(err)
			}
		}},
		{"directory symlink", Incomplete, "unsafe_package", func(t *testing.T, root string) {
			write(t, root, overview, overviewWith(strings.ReplaceAll(simple, "cmd/orders", "other")))
			if err := os.Symlink(t.TempDir(), filepath.Join(root, "internal")); err != nil {
				t.Fatal(err)
			}
		}},
		{"overview symlink", Incomplete, "unreadable", func(t *testing.T, root string) {
			if err := os.Rename(filepath.Join(root, "docs"), filepath.Join(root, "hidden")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("hidden", filepath.Join(root, "docs")); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newModule(t)
			write(t, root, overview, overviewWith(simple))
			write(t, root, "cmd/orders/main.go", "package main\n")
			tc.change(t, root)
			got := inspect(t, root, tc.status)
			if got.Checked != 0 || len(got.Findings) != 0 || len(got.Gaps) != 1 || got.Gaps[0].Code != tc.code {
				t.Fatalf("want only %s gap, got %+v", tc.code, got)
			}
		})
	}
}

func TestSourceBudget(t *testing.T) {
	dir := t.TempDir()
	const body = "package demo\n"
	write(t, dir, "internal/demo/a.go", body)
	write(t, dir, "internal/demo/b.go", body)
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for _, limits := range []readBudget{{2 * int64(len(body)), 2}, {2*int64(len(body)) - 1, 2}, {1024, 1}} {
		exact := limits.bytes == 2*int64(len(body)) && limits.entries == 2
		got, gap := limits.readPackage(t.Context(), root, "internal/demo", "example.org/orders")
		if exact {
			if gap != nil || got == nil || len(got.files) != 2 {
				t.Fatalf("exact budget: %v, %+v", got, gap)
			}
		} else if got != nil || gap == nil || gap.Code != "limit" {
			t.Fatalf("budget did not stop a partial read: %v, %+v", got, gap)
		}
	}
}

func TestOperationalErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Run(ctx, t.TempDir(), Options{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
	for _, content := range []string{"", "go 1.25", "module ../../escape", "module example.org/ok\nSECRET_VALUE", strings.Repeat("x", maxFileBytes+1)} {
		dir := t.TempDir()
		if content != "" {
			write(t, dir, "go.mod", content)
		}
		r, err := Run(t.Context(), dir, Options{})
		if err == nil || strings.Contains(err.Error(), "SECRET_VALUE") || !reflect.DeepEqual(r, Report{}) {
			t.Fatalf("invalid module returned %+v, %v", r, err)
		}
	}
}

func TestSharedEntryLimit(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "internal/a/a.go", "package a\n")
	write(t, dir, "internal/b/b.go", "package b\n")
	write(t, dir, "internal/b/notes", "also counts")
	write(t, dir, "internal/c/c.go", "package c\n")
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for _, limit := range []int{2, 3, 4} {
		budget := readBudget{entries: limit, bytes: 1024}
		for i, name := range []string{"internal/a", "internal/b", "internal/c"} {
			got, gap := budget.readPackage(t.Context(), root, name, "example.org/orders")
			wantOK := limit >= []int{1, 3, 4}[i]
			if wantOK && (got == nil || gap != nil) {
				t.Fatalf("limit %d, failed before exhaustion at %s: %+v", limit, name, gap)
			}
			if !wantOK && (got != nil || gap == nil || gap.Code != "limit") {
				t.Fatalf("limit %d, continued past exhaustion at %s: %+v, %+v", limit, name, got, gap)
			}
		}
	}
}
