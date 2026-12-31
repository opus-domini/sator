package check

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func literalMap(body string) string {
	return strings.Replace(overviewWith(body), legend, englishLiteral, 1)
}

func requireExact(t *testing.T, root, status string, dirs ...string) Result {
	t.Helper()
	run, err := Run(t.Context(), root, Options{Exact: dirs})
	if err != nil || run.Status != status || len(run.Checks) != 1 || run.Checks[0].Status != status ||
		run.Checks[0].ID != DirectImportID || !slices.Equal(run.Checks[0].Exact, slices.Sorted(slices.Values(dirs))) {
		t.Fatalf("want %s for %q, got %+v, %v", status, dirs, run, err)
	}
	return run.Checks[0]
}

func TestExactImports(t *testing.T) {
	t.Run("physical locations and literal names", func(t *testing.T) {
		root := newModule(t)
		write(t, root, "root.go", "package lib\nimport \"example.org/orders/pkg\"\n")
		write(t, root, "cmd/a/a_windows.go", `//go:build windows

package main
//line pretend.go:100
import (
	_ "example.org/orders"
	"example.org/orders2/pkg"
	"example.org/orders/tools/data.v2"
	"example.org/orders/pkg"
)
`)
		write(t, root, "cmd/a/z.go", "package main\nimport `example.org/orders`\n")
		for _, n := range []string{"foo_test.go", "_skip.go", ".skip.go"} {
			write(t, root, "cmd/a/"+n, "package main\nimport \"example.org/orders/test\"\n")
		}
		write(t, root, "cmd/b/b.go", "package main\nimport \"example.org/orders/pkg\"\n")
		page := literalMap(`ROOT(".")
A("cmd/a")
B("cmd/b")
DATA("tools/data.v2")
P("pkg")
A --> DATA
B --> P
ROOT --> P`)
		for _, text := range []string{page, strings.NewReplacer(englishTitle, portugueseTitle, englishLiteral, portugueseLiteral).Replace(page)} {
			write(t, root, overview, text)
			if r := inspect(t, root, Clean); r.Checked != 3 {
				t.Fatalf("summary: %+v", r)
			}
			r := requireExact(t, root, Findings, "cmd/a", ".")
			if r.Checked != 5 || len(r.Findings) != 2 || len(r.Gaps) != 0 {
				t.Fatalf("expected two omissions: %+v", r)
			}
			for i, to := range []string{".", "pkg"} {
				f := r.Findings[i]
				if f.From != "cmd/a" || f.To != to || f.Path != "cmd/a/a_windows.go" || f.Line != []int{6, 9}[i] || f.Hint == "" {
					t.Fatalf("wrong source attribution: %+v", f)
				}
			}
			write(t, root, overview, strings.Replace(text, "A --> DATA", "A --> DATA\nA --> ROOT\nA --> P", 1))
			requireExact(t, root, Clean, ".", "cmd/a", "cmd/b")
		}
	})

	t.Run("describe the root without changing paths", func(t *testing.T) {
		root := newModule(t)
		write(t, root, "root.go", "package lib\nimport \"example.org/orders/c\"\n")
		write(t, root, "c/c.go", "package c\n")
		write(t, root, overview, literalMap("A(\".\")\nC(\"c\")\nC --> A"))
		r := requireExact(t, root, Findings, ".")
		if len(r.Findings) != 2 || r.Findings[0].To != "." || !strings.Contains(r.Findings[0].Message, "of the module root in c") ||
			r.Findings[1].From != "." || r.Findings[1].Message != "Undocumented direct import of c in the module root." {
			t.Fatalf("ambiguous module root: %+v", r.Findings)
		}
		write(t, root, overview, literalMap(`C("c")`))
		r = requireExact(t, root, Incomplete, ".")
		if len(r.Gaps) != 1 || !strings.Contains(r.Gaps[0].Message, "the module root") {
			t.Fatal(r.Gaps)
		}
	})

	t.Run("leaf or absent node", func(t *testing.T) {
		root := newModule(t)
		write(t, root, overview, overviewWith(`LEAF("leaf")`))
		write(t, root, "internal/leaf/a.go", "package leaf\n")
		if r := requireExact(t, root, Clean, "internal/leaf"); r.Checked != 1 {
			t.Fatal(r)
		}
		if r := inspect(t, root, Incomplete); r.Gaps[0].Code != "empty_diagram" {
			t.Fatal(r)
		}
		write(t, root, "internal/leaf/a.go", "package leaf\nimport \"example.org/orders/new\"\n")
		if r := requireExact(t, root, Findings, "internal/leaf"); len(r.Findings) != 1 || r.Findings[0].To != "new" {
			t.Fatal(r)
		}
		for _, body := range []string{`A("other")`, "A(\"leaf\")\nB(\"leaf\")"} {
			write(t, root, overview, overviewWith(body))
			r := requireExact(t, root, Incomplete, "internal/leaf")
			if r.Checked != 0 || len(r.Gaps) != 1 || r.Gaps[0].Code != "exact_node" {
				t.Fatal(r)
			}
		}
	})

	t.Run("one read and independent evidence", func(t *testing.T) {
		root := newModule(t)
		write(t, root, overview, overviewWith("A(\"app\")\nB(\"broken\")\nC(\"other\")\nA --> C\nB --> C"))
		write(t, root, "internal/app/a.go", "package app\nimport \"example.org/orders/extra\"\n")
		write(t, root, "internal/broken/a.go", "package broken\nimport \"example.org/orders/first\"\n")
		write(t, root, "internal/broken/b.go", "broken\n")
		r := requireExact(t, root, Incomplete, "internal/broken", "internal/app")
		if len(r.Gaps) != 1 || r.Gaps[0].Code != "invalid_go" || r.Checked != 2 || len(r.Findings) != 2 ||
			r.Findings[0].Path != overview || r.Findings[0].Line != 7 || r.Findings[1].To != "extra" {
			t.Fatalf("misleading partial evidence: %+v", r)
		}
	})

	t.Run("unresolved endpoints only affect their own claims", func(t *testing.T) {
		root := newModule(t)
		write(t, root, "a/a.go", "package a\nimport \"example.org/orders/c\"\n")
		write(t, root, "b/b.go", "package b\n")
		const base = "B(\"b\")\nC(\"c\")\nB --> C\n"
		for _, edit := range []string{
			"A --> C",
			"A --> C\nA(\"a\")\nA(\"a\")",
			"A(\"a\")\nA --> UNKNOWN",
			"A(\"a\")\nA --> X\nX(\"c\")\nX(\"other\")",
		} {
			page := literalMap(base + edit)
			for _, text := range []string{page, strings.NewReplacer(englishTitle, portugueseTitle, englishLiteral, portugueseLiteral).Replace(page)} {
				write(t, root, overview, text)
				r := requireExact(t, root, Incomplete, "a", "b")
				if r.Checked != 2 || len(r.Gaps) == 0 || len(r.Findings) != 1 ||
					r.Findings[0].Path != overview || r.Findings[0].Line != 6 || r.Findings[0].From != "b" {
					t.Errorf("lost an independent claim or inferred a missing import for %q: %+v", edit, r)
				}
				ordinary := inspect(t, root, Incomplete)
				if ordinary.Checked != 1 || len(ordinary.Gaps) == 0 || !slices.Equal(ordinary.Findings, r.Findings) {
					t.Errorf("ordinary review lost an independent claim for %q: %+v", edit, ordinary)
				}
			}
		}
	})

	t.Run("retain omissions on either side of an unsupported target", func(t *testing.T) {
		root := newModule(t)
		write(t, root, overview, literalMap(`A("a")`))
		write(t, root, "a/a.go", "package a\nimport \"example.org/orders/c\"\n")
		for _, letter := range []string{"a", "z"} {
			write(t, root, "a/b.go", "package a\nimport \"example.org/orders/"+strings.Repeat(letter, 129)+"\"\n")
			r := requireExact(t, root, Incomplete, "a")
			if r.Checked != 0 || len(r.Gaps) != 1 || r.Gaps[0].Code != "unsupported_import" || r.Gaps[0].Path != "a/b.go" ||
				len(r.Findings) != 1 || r.Findings[0].Path != "a/a.go" || r.Findings[0].Line != 2 || r.Findings[0].To != "c" {
				t.Errorf("missing a representable omission: %+v", r)
			}
		}
	})

	t.Run("incomplete sets share the omission limit", func(t *testing.T) {
		root := newModule(t)
		write(t, root, overview, literalMap("A(\"a\")\nB(\"b\")"))
		write(t, root, "a/a.go", "package a\nimport \"example.org/orders/c\"\nimport \"example.org/orders/"+strings.Repeat("z", 129)+"\"\n")
		write(t, root, "b/b.go", fullImportSet("b"))
		r := requireExact(t, root, Incomplete, "b", "a")
		if r.Checked != 0 || len(r.Findings) != maxClaims || r.Findings[0].From != "a" ||
			len(r.Gaps) != 2 || r.Gaps[0].Code != "unsupported_import" || r.Gaps[1].Code != "limit" {
			t.Fatalf("wrong shared budget: %d checked, %d findings, %+v", r.Checked, len(r.Findings), r.Gaps)
		}
	})

	t.Run("reject ambiguous or unsafe names", func(t *testing.T) {
		for _, body := range []string{"../elsewhere", "foo/../b", "a//b", "./foo", "a/.", ".hidden", "a%2fb", "a\\b", strings.Repeat("p", 129)} {
			page := literalMap("A(\"" + body + "\")")
			if _, gap := readDiagram([]byte(page), overview, true); gap == nil {
				t.Fatalf("accepted %q", body)
			}
		}
		for _, extra := range []string{legend, englishLiteral, portugueseLiteral, internalLegendPT, "Package labels are relative to another root.", "Os rótulos dos pacotes são relativos a outra pasta."} {
			if _, gap := readDiagram([]byte(literalMap(simple)+"\n"+extra), overview, false); gap == nil || gap.Code != "unknown_mapping" {
				t.Fatal(extra, gap)
			}
		}
	})

	t.Run("module boundaries and cancellation", func(t *testing.T) {
		root := newModule(t)
		write(t, root, overview, literalMap("A(\"sub/inner\")\nB(\"link\")"))
		write(t, root, "sub/go.mod", "module example.org/orders/sub\n")
		write(t, root, "sub/inner/a.go", "package inner\n")
		if err := os.Symlink(filepath.Join(root, "sub/inner"), filepath.Join(root, "link")); err != nil {
			t.Fatal(err)
		}
		r := requireExact(t, root, Incomplete, "sub/inner", "link")
		if r.Checked != 0 || len(r.Gaps) != 2 || r.Gaps[0].Code != "unsafe_package" || r.Gaps[1].Code != "nested_module" {
			t.Fatal(r)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := Run(ctx, root, Options{Exact: []string{"."}}); !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	})

	t.Run("one shared budget for arrows and selection", func(t *testing.T) {
		root := newModule(t)
		write(t, root, overview, literalMap("A(\"a\")\nB(\"b\")\nA --> B"))
		const prefix = "package a\nimport \"example.org/orders/b\"\n//"
		file := prefix + strings.Repeat("x", maxFileBytes-len(prefix))
		for i := range maxSourceBytes / maxFileBytes {
			write(t, root, fmt.Sprintf("a/unit%d.go", i), file)
		}
		write(t, root, "b/b.go", "package b\n")
		r := requireExact(t, root, Incomplete, "a", "b")
		if r.Checked != 2 || len(r.Gaps) != 1 || r.Gaps[0].Code != "limit" || r.Gaps[0].Path != "b/b.go" {
			t.Fatalf("expected cached a and exhausted budget at b: %+v", r)
		}
	})

	t.Run("bound missing edges across packages", func(t *testing.T) {
		root := newModule(t)
		write(t, root, overview, literalMap("A(\"a\")\nB(\"b\")"))
		write(t, root, "a/main.go", fullImportSet("a"))
		write(t, root, "b/b.go", "package b\nimport \"example.org/orders/one\"\n")
		r := requireExact(t, root, Incomplete, "a", "b")
		if r.Checked != 1 || len(r.Findings) != maxClaims || len(r.Gaps) != 1 || r.Gaps[0].Code != "limit" {
			t.Fatalf("wrong bound: %+v", r.Gaps)
		}
	})
}

func fullImportSet(name string) string {
	var body strings.Builder
	fmt.Fprintf(&body, "package %s\nimport (\n", name)
	for i := range maxClaims {
		fmt.Fprintf(&body, "\"example.org/orders/item%d\"\n", i)
	}
	body.WriteString(")\n")
	return body.String()
}
