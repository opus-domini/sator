package check

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestImportMap(t *testing.T) {
	t.Run("selected scope and physical evidence", func(t *testing.T) {
		root := newModule(t)
		write(t, root, "lib.go", "package orders\nimport \"example.org/orders/cmd/a\"\n")
		write(t, root, "cmd/a/a_windows.go", `//go:build windows

package a
//line synthetic.go:999
import (
	_ "example.org/orders"
	"example.org/orders/group.v1/lib"
	"example.org/orders/other/lib"
	"example.org/ordersX/external"
	"net/http"
)
`)
		write(t, root, "cmd/a/z.go", "package a\nimport `example.org/orders`\n")
		for _, name := range []string{"a_test.go", "_ignored.go", ".hidden.go"} {
			write(t, root, "cmd/a/"+name, "invalid")
		}
		write(t, root, "leaf/unit.go", "package leaf")
		// The target, pin and existing page are outside the preview.
		write(t, root, "other/lib/go.mod", "module example.org/orders/other/lib")
		write(t, root, "other/lib/broken.go", "invalid")
		write(t, root, "mise.toml", "invalid")
		write(t, root, overview, "\xff")
		from := []string{"leaf", "cmd/a", "."}
		want := []Import{
			{From: ".", To: "cmd/a", Path: "lib.go", Line: 2},
			{From: "cmd/a", To: ".", Path: "cmd/a/a_windows.go", Line: 6},
			{From: "cmd/a", To: "group.v1/lib", Path: "cmd/a/a_windows.go", Line: 7},
			{From: "cmd/a", To: "other/lib", Path: "cmd/a/a_windows.go", Line: 8},
		}
		for _, pt := range []bool{false, true} {
			got, err := Preview(t.Context(), root, PreviewOptions{From: from, Portuguese: pt})
			if err != nil || got.Module != "example.org/orders" || !slices.Equal(got.Imports, want) ||
				!slices.Equal(got.From, []string{".", "cmd/a", "leaf"}) || from[0] != "leaf" {
				t.Fatalf("unexpected scope or evidence: %+v, %v", got, err)
			}
			again, err := Preview(t.Context(), root, PreviewOptions{From: got.From, Portuguese: pt})
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Fatalf("order affected the preview: %+v, %v", again, err)
			}
			if strings.Contains(got.Markdown, portugueseLiteral) != pt ||
				strings.Contains(got.Markdown, englishLiteral) == pt ||
				!strings.Contains(got.Markdown, "sator check --exact . --exact cmd/a --exact leaf") {
				t.Fatal(got.Markdown)
			}
			write(t, root, overview, got.Markdown)
			if r := requireExact(t, root, Clean, from...); r.Checked != 7 {
				t.Fatalf("expected three sources and four arrows: %+v", r)
			}
		}
	})
	t.Run("leaf", func(t *testing.T) {
		root := newModule(t)
		write(t, root, "version.go", "package lib\n")
		m, err := Preview(t.Context(), root, PreviewOptions{From: []string{"."}})
		if err != nil || m.Imports == nil || len(m.Imports) != 0 || strings.Contains(m.Markdown, "-->") ||
			!strings.Contains(m.Markdown, "flowchart TB\n") {
			t.Fatalf("invented imports: %+v, %v", m, err)
		}
		write(t, root, overview, m.Markdown)
		requireExact(t, root, Clean, ".")
		write(t, root, "version.go", "package lib\nimport \"example.org/orders/child\"\n")
		if r := requireExact(t, root, Findings, "."); len(r.Findings) != 1 || r.Findings[0].To != "child" {
			t.Fatal(r)
		}
	})
	t.Run("no partial proposals", testPreviewFailures)
	t.Run("node and arrow budgets", testPreviewSize)
}

func TestImportMapLayout(t *testing.T) {
	root := newModule(t)
	const prefix = "package p\n"
	imports := ""
	for i := range 5 {
		imports += fmt.Sprintf("import _ \"example.org/orders/d%d\"\n", i)
	}
	write(t, root, "b/b.go", prefix+imports)
	from := []string{"b", "a"}
	for _, direction := range []string{"TB", "LR"} {
		a := prefix + "import _ \"example.org/orders/b\"\n" + imports
		arrows := 11 // One selected destination and five shared targets.
		if direction == "LR" {
			a += "import _ \"example.org/orders/d5\"\n"
			arrows++
		}
		for _, pt := range []bool{false, true} {
			write(t, root, "a/a.go", a)
			got, err := Preview(t.Context(), root, PreviewOptions{From: from, Portuguese: pt})
			if err != nil || !strings.Contains(got.Markdown, "flowchart "+direction+"\n") ||
				len(got.Imports) != arrows || !strings.Contains(got.Markdown, "  P1 --> P2\n  P1 --> P3\n") {
				t.Fatalf("want %s with %d arrows, got %+v, %v", direction, arrows, got, err)
			}
			again, err := Preview(t.Context(), root, PreviewOptions{From: []string{"a", "b"}, Portuguese: pt})
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Fatalf("unstable %s preview: %+v, %v", direction, again, err)
			}
			write(t, root, overview, got.Markdown)
			if inspect(t, root, Clean).Checked != arrows || requireExact(t, root, Clean, from...).Checked != arrows+2 {
				t.Fatal("missing claims")
			}
			write(t, root, "a/a.go", strings.Replace(a, "/d0", "/new", 1))
			ordinary := inspect(t, root, Findings)
			exact := requireExact(t, root, Findings, from...)
			if len(ordinary.Findings) != 1 || len(exact.Findings) != 2 {
				t.Fatalf("expected one stale and one new import: %+v, %+v", ordinary, exact)
			}
			other := strings.NewReplacer("flowchart TB", "flowchart LR", "flowchart LR", "flowchart TB")
			write(t, root, overview, other.Replace(got.Markdown))
			if !reflect.DeepEqual(inspect(t, root, Findings), ordinary) ||
				!reflect.DeepEqual(requireExact(t, root, Findings, from...), exact) {
				t.Fatal("orientation changed findings")
			}
		}
	}
}

func testPreviewFailures(t *testing.T) {
	root := newModule(t)
	write(t, root, "a/a.go", "package a\nimport \"example.org/orders/c\"")
	write(t, root, "b/b.go", "invalid Go data")
	write(t, root, "c/test_test.go", "package c")
	write(t, root, "nested/go.mod", "module example.org/other")
	write(t, root, "nested/lib/data.go", "package lib")
	write(t, root, "large/file.go", strings.Repeat("x", maxFileBytes+1))
	write(t, root, "badpath/lib.go", "package lib\nimport \"example.org/orders/"+strings.Repeat("p", 129)+"\"")
	if err := os.Symlink(filepath.Join(root, "a"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"b", "c", "nested/lib", "missing", "link", "badpath", "large"} {
		got, err := Preview(t.Context(), root, PreviewOptions{From: []string{"a", bad}})
		if err == nil || !strings.Contains(err.Error(), "\""+strings.Split(bad, "/")[0]) || !reflect.DeepEqual(got, ImportMap{}) {
			t.Errorf("wanted just an error for %q, got %+v, %v", bad, got, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Preview(ctx, root, PreviewOptions{From: []string{"a"}}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	for _, dirs := range [][]string{nil, {"a", "a"}, {"./a"}, {".."}, {"a/../b"}, {strings.Repeat("a", 129)}} {
		if _, err := Preview(t.Context(), root, PreviewOptions{From: dirs}); !errors.Is(err, ErrInvalidPackages) {
			t.Fatal(dirs, err)
		}
	}
}

func testPreviewSize(t *testing.T) {
	root := newModule(t)
	// 128 selected packages and 128 distinct targets, four edges per source.
	pathFor := func(i int) string { return fmt.Sprintf("p%03d%s", i, strings.Repeat("x", 124)) }
	var from []string
	for i := range maxNodes / 2 {
		dir := pathFor(i)
		from = append(from, dir)
		body := "package p\n"
		for j := range 4 {
			target := maxNodes/2 + (i*4+j)%(maxNodes/2)
			body += fmt.Sprintf("import _ \"example.org/orders/%s\"\n", pathFor(target))
		}
		write(t, root, dir+"/p.go", body)
	}
	m, err := Preview(t.Context(), root, PreviewOptions{From: from, Portuguese: true})
	if err != nil || len(m.Imports) != maxClaims {
		t.Fatalf("at limit: %v, %d", err, len(m.Imports))
	}
	chart, _, closed := strings.Cut(strings.TrimPrefix(m.Markdown, "```mermaid\n"), "```")
	if !closed || len(chart) >= 50000 {
		t.Fatalf("diagram length: %d", len(chart))
	}
	write(t, root, overview, m.Markdown)
	if r := requireExact(t, root, Clean, from...); r.Checked != maxClaims+len(from) {
		t.Fatal(r.Checked)
	}
	write(t, root, from[0]+"/extra.go", "package p\nimport \"example.org/orders/"+pathFor(maxNodes-1)+"\"\n")
	if m, err = Preview(t.Context(), root, PreviewOptions{From: from}); !errors.Is(err, errMapSize) || m.Markdown != "" {
		t.Fatalf("extra arrow: %v", err)
	}
	write(t, root, from[0]+"/extra.go", "package p\n")
	write(t, root, "one/leaf.go", "package one")
	if m, err = Preview(t.Context(), root, PreviewOptions{From: append(from, "one")}); !errors.Is(err, errMapSize) || m.Markdown != "" {
		t.Fatalf("extra node: %v", err)
	}
}
