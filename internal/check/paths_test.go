package check

import (
	"context"
	"errors"
	"fmt"
	"path"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func writeImports(t *testing.T, dir, from string, targets ...string) {
	t.Helper()
	var b strings.Builder
	b.WriteString("package pkg\n")
	for _, target := range targets {
		fmt.Fprintf(&b, "import _ %q\n", path.Join("example.org/orders", target))
	}
	write(t, dir, path.Join(from, "pkg.go"), b.String())
}

func pathsModule(t *testing.T) string {
	t.Helper()
	root := newModule(t)
	writeImports(t, root, ".", "b", "a", "external")
	writeImports(t, root, "b", "sink")
	writeImports(t, root, "a", "sink")
	writeImports(t, root, "sink", ".")
	writeImports(t, root, "upstream", ".")
	writeImports(t, root, "alone")
	write(t, root, "alone/only_test.go", "package pkg\nimport _ \"example.org/orders/a\"")
	write(t, root, overview, "unrelated to the queries")
	return root
}

func TestWhy(t *testing.T) {
	before, after := pathsModule(t), pathsModule(t)
	t.Setenv("PATH", "")
	write(t, after, "first_windows.go", "//go:build windows\n\npackage pkg\n//line forged.go:98\nimport _ \"example.org/orders/sink\"")
	q := PathQuery{From: ".", To: "sink", Base: before}
	direct := Route{Status: "direct", Steps: []Import{{".", "sink", "first_windows.go", 5}}}
	indirect := Route{Status: "indirect", Steps: []Import{{".", "a", "pkg.go", 3}, {"a", "sink", "a/pkg.go", 2}}}
	for range 5 {
		got, err := Why(t.Context(), after, q)
		want := Explanation{Module: "example.org/orders", From: ".", To: "sink", Base: &indirect, Head: direct}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("shortest witnesses: %+v %v", got, err)
		}
	}
	q.Base = after
	got, err := Why(t.Context(), before, q)
	if err != nil || !reflect.DeepEqual(got.Base, &direct) || !reflect.DeepEqual(got.Head, indirect) {
		t.Fatalf("lost shortcut: %+v, %v", got, err)
	}
	got, err = Why(t.Context(), before, PathQuery{From: "alone", To: "sink"})
	if err != nil || got.Base != nil || !reflect.DeepEqual(got.Head, Route{Status: "no_path", Steps: []Import{}}) {
		t.Fatalf("disconnected endpoints: %+v %v", got, err)
	}
	writeImports(t, after, "new", "sink")
	q = PathQuery{From: "new", To: "sink", Base: before}
	got, err = Why(t.Context(), after, q)
	absent := Route{Status: "absent", Steps: []Import{}, Absent: []string{"new"}}
	if err != nil || !reflect.DeepEqual(got.Base, &absent) || got.Head.Status != "direct" {
		t.Fatalf("package introduced: %+v %v", got, err)
	}
	q.Base = after
	got, err = Why(t.Context(), before, q)
	if err != nil || !reflect.DeepEqual(got.Head, absent) || got.Base == nil || got.Base.Status != "direct" {
		t.Fatalf("package deleted: %+v %v", got, err)
	}
}

func TestImpact(t *testing.T) {
	root := pathsModule(t)
	writeImports(t, root, "aa", "b")
	writeImports(t, root, "zz", "a")
	writeImports(t, root, "self", "self")
	want := []Importer{
		{Import{"a", "sink", "a/pkg.go", 2}, 1},
		{Import{"b", "sink", "b/pkg.go", 2}, 1},
		{Import{".", "a", "pkg.go", 3}, 2},
		{Import{"aa", "b", "aa/pkg.go", 2}, 2},
		{Import{"zz", "a", "zz/pkg.go", 2}, 2},
		{Import{"upstream", ".", "upstream/pkg.go", 2}, 3},
	}
	t.Setenv("PATH", "")
	got, err := ImpactOf(t.Context(), root, "sink")
	if err != nil || got.Module != "example.org/orders" || got.Package != "sink" || got.Direct != 2 || got.Indirect != 4 ||
		!slices.Equal(got.Importers, want) {
		t.Fatalf("expected unique nearest importers, got %+v, %v", got, err)
	}
	distance := map[string]int{"sink": 0}
	for _, step := range got.Importers {
		if d, ok := distance[step.To]; !ok || d+1 != step.Distance {
			t.Fatalf("broken path at %+v", step)
		}
		distance[step.From] = step.Distance
	}
	for _, name := range []string{"self", "alone", "upstream"} {
		empty, err := ImpactOf(t.Context(), root, name)
		if err != nil || empty.Importers == nil || len(empty.Importers) != 0 || empty.Direct+empty.Indirect != 0 {
			t.Fatal(empty, err)
		}
	}
}

func TestPathBoundaries(t *testing.T) {
	root, other := pathsModule(t), pathsModule(t)
	q := PathQuery{From: ".", To: "a"}
	for _, bad := range []string{"", "..", "./a", "/a", "a/.", "a//a", "a b"} {
		if _, err := Why(t.Context(), "", PathQuery{From: bad, To: "a"}); !errors.Is(err, ErrInvalidPackages) {
			t.Fatal(bad, err)
		}
		if _, err := ImpactOf(t.Context(), "", bad); !errors.Is(err, ErrInvalidPackages) {
			t.Fatal(bad, err)
		}
	}
	if _, err := Why(t.Context(), "", PathQuery{From: ".", To: "."}); !errors.Is(err, ErrInvalidPackages) {
		t.Fatal(err)
	}
	refuse := func(ctx context.Context, dir string, q PathQuery, reason string) {
		t.Helper()
		got, err := Why(ctx, dir, q)
		if err == nil || !strings.Contains(err.Error(), reason) || !reflect.DeepEqual(got, Explanation{}) {
			t.Fatalf("expected %q without a partial answer, got %+v %v", reason, got, err)
		}
		if q.Base == "" {
			impact, err := ImpactOf(ctx, dir, q.To)
			if err == nil || !strings.Contains(err.Error(), reason) || !reflect.DeepEqual(impact, Impact{}) {
				t.Fatalf("expected %q without partial impact, got %+v %v", reason, impact, err)
			}
		}
	}
	ctx := t.Context()
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	refuse(canceled, root, q, "canceled")
	refuse(ctx, t.TempDir(), q, "go.mod")
	refuse(ctx, root, PathQuery{From: ".", To: "external"}, "external")
	refuse(ctx, root, PathQuery{From: ".", To: "external", Base: other}, "neither tree")
	writeImports(t, root, "added")
	writeImports(t, other, "removed")
	refuse(ctx, root, PathQuery{From: "added", To: "removed", Base: other}, "neither tree")
	refuse(ctx, root, PathQuery{From: ".", To: "a", Base: root}, "same directory")
	write(t, other, "broken.go", "not Go")
	refuse(ctx, other, q, "broken.go")
	refuse(ctx, other, PathQuery{From: ".", To: "a", Base: root}, "head:")
	refuse(ctx, root, PathQuery{From: ".", To: "a", Base: other}, "base:")
}

// Each byte describes one row of an eight-package adjacency matrix.
func FuzzImportWalk(f *testing.F) {
	f.Add([]byte{6, 8, 8, 1})
	f.Add([]byte{1, 2, 4, 8})
	f.Add([]byte{2, 4, 8, 16, 32, 64, 128, 1})
	f.Fuzz(func(t *testing.T, data []byte) {
		names := []string{".", "a", "b", "c", "d", "e", "f", "g"}
		inv := make(inventory)
		for i, name := range names {
			src := &source{imports: make(map[string]location)}
			for j, target := range names {
				if i < len(data) && data[i]&(1<<j) != 0 {
					src.imports[target] = location{name + ".go", j + 1}
				}
			}
			inv[name] = src
		}
		forward := inv.walk(".", false)
		if _, ok := forward["."]; ok {
			t.Fatal("cycle returned the starting package")
		}
		// Complete the first row and check every newly declared shortcut.
		// Existing direct imports must never appear in the delta.
		var added evidence
		for _, name := range names[1:] {
			added.imports = append(added.imports, Import{From: ".", To: name})
		}
		changes := added.changesFrom(t.Context(), evidence{packages: inv, imports: inv.imports()})
		seen := make(map[string]bool)
		for _, c := range changes {
			hop := forward[c.To]
			if seen[c.To] || hop.Distance == 1 || hop.Distance != c.Other.Distance {
				t.Fatalf("wrong delta: %+v", c)
			}
			seen[c.To] = true
			for hop.Distance > 1 {
				hop = forward[hop.From]
			}
			if hop.To != c.Other.Via || (hop.Distance == 0 && c.Other.Status != "no_path") ||
				(hop.Distance == 1 && c.Other.Status != "indirect") {
				t.Fatalf("wrong opposite path: %+v", c)
			}
		}
		for _, name := range names[1:] {
			got := forward[name]
			if seen[name] != (got.Distance != 1) {
				t.Fatalf("wrong membership for %s: %+v", name, changes)
			}
			back := inv.walk(name, true)
			if got.Distance != back["."].Distance {
				t.Fatalf("different distances to %s: %+v, %+v", name, got, back["."])
			}
			if got.Distance > 0 {
				_, exists := inv[got.From].imports[name]
				if !exists || got.To != name || got.Distance != forward[got.From].Distance+1 {
					t.Fatalf("no witness for %s: %+v", name, got)
				}
			}
			for _, src := range names {
				if _, edge := inv[src].imports[name]; edge && (src == "." || forward[src].Distance > 0) &&
					(got.Distance == 0 || got.Distance > forward[src].Distance+1) {
					t.Fatalf("missed shorter path via %s to %s", src, name)
				}
			}
		}
	})
}
