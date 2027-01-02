package check

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestInspect(t *testing.T) {
	t.Setenv("PATH", "")
	root := newModule(t)
	writeImports(t, root, ".", "a", "b")
	writeImports(t, root, "a", "outside")
	writeImports(t, root, "b")
	writeImports(t, root, "leaf")
	write(t, root, "pkg_windows.go", "package pkg\nimport _ \"example.org/orders/b\"")
	for _, name := range []string{"x_test.go", "_skip.go", "testdata/x.go", "sub/x.go", "vendor/a.go", "node_modules/app.go", ".ignored/file.go"} {
		write(t, root, name, "not Go")
	}
	write(t, root, "sub/go.mod", "module example.org/orders/sub")
	got, err := Inspect(t.Context(), root, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []PackageCounts{{Path: ".", Imports: 2}, {Path: "a", Imports: 1, Importers: 1}, {Path: "b", Importers: 1}, {Path: "leaf"}}
	if got.Module != "example.org/orders" || got.Page != overview || got.Coverage != NoCoverage || got.Packages != 4 || got.Imports != 3 || !slices.Equal(got.Unresolved, []string{"outside"}) ||
		got.Shown != nil || !slices.Equal(got.Sources, want) || got.Findings == nil || got.PreviewSource() != "a" {
		t.Fatalf("no page: %+v", got)
	}
	const page = "docs/imports.md"
	const nodes = `ROOT(".")
 A("a")
 B("b")
 M("outside")
 `
	write(t, root, overview, "irrelevant")
	write(t, root, page, literalMap(nodes+"ROOT --> B\nROOT --> B\nA --> B"))
	got, err = Inspect(t.Context(), root, page)
	if err != nil {
		t.Fatal(err)
	}
	if got.Page != page || got.Coverage != Findings || got.Checked != 3 || got.Shown == nil || *got.Shown != 1 || len(got.Findings) != 1 || len(got.Gaps) != 0 {
		t.Fatalf("page: %+v", got)
	}
	if f := got.Findings[0]; f.From != "a" || f.To != "b" || f.Path != page || f.Line != 10 || f.Kind != staleArrow {
		t.Fatal(f)
	}
	for i, shown := range []int{1, 0, 0, 0} {
		want[i].Shown = &shown
	}
	if !reflect.DeepEqual(got.Sources, want) {
		t.Fatalf("overlap: %+v", got.Sources)
	}
	write(t, root, page, literalMap(nodes+"A --> M\nROOT --> A\nROOT --> B"))
	clean, err := Inspect(t.Context(), root, page)
	if err != nil || clean.Coverage != Clean || clean.Shown == nil || *clean.Shown != 3 || *clean.Sources[1].Shown != 1 || !slices.Equal(clean.Unresolved, got.Unresolved) {
		t.Fatalf("declared target: %+v %v", clean, err)
	}
}

func TestInspectBoundaries(t *testing.T) {
	root := newModule(t)
	if _, err := Inspect(t.Context(), filepath.Join(root, "missing"), "../x.md"); !errors.Is(err, ErrInvalidPage) {
		t.Fatal(err)
	}
	writeImports(t, root, ".")
	got, err := Inspect(t.Context(), root, "missing.md")
	if err != nil || got.Coverage != NoCoverage || got.PreviewSource() != "." || got.Shown != nil || len(got.Gaps) != 1 || got.Gaps[0].Code != "no_page" {
		t.Fatal(got, err)
	}
	write(t, root, overview, literalMap("A(\".\")\nB(\"b\")\nA --> B\nA --> UNKNOWN"))
	got, err = Inspect(t.Context(), root, "")
	if err != nil || got.Coverage != Incomplete || got.Shown != nil || got.Sources[0].Shown != nil || got.Checked != 1 || len(got.Findings) != 1 || len(got.Gaps) != 1 {
		t.Fatal(got, err)
	}
	if err := os.Symlink(filepath.Join(root, overview), filepath.Join(root, "linked.md")); err == nil {
		blocked, err := Inspect(t.Context(), root, "linked.md")
		if err != nil || blocked.Coverage != Incomplete || blocked.Checked != 0 || blocked.Shown != nil || blocked.Packages != 1 {
			t.Fatal(blocked, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if report, err := Inspect(ctx, root, ""); !errors.Is(err, context.Canceled) || report.Sources != nil {
		t.Fatal(report, err)
	}
	write(t, root, "unrelated/bad.go", "package broken\nfunc (")
	if report, err := Inspect(t.Context(), root, ""); err == nil || report.Sources != nil {
		t.Fatal(report, err)
	}
	tooLarge := Inspection{Imports: maxNodes, Sources: []PackageCounts{{Path: "large", Imports: maxNodes}, {Path: "leaf"}}}
	if example := tooLarge.PreviewSource(); example != "" {
		t.Fatal("unusable example", example)
	}
	tooLarge.Sources = append(tooLarge.Sources, PackageCounts{Path: "small", Imports: maxNodes - 1})
	if example := tooLarge.PreviewSource(); example != "small" {
		t.Fatal("missed fitting example", example)
	}
}
