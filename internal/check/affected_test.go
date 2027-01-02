package check

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func affectedTrees(t *testing.T, base, head string) Affected {
	t.Helper()
	result, err := AffectedBy(t.Context(), base, head)
	if err != nil || result.Module != "example.org/orders" || result.Changed == nil || result.Importers == nil || result.BaseUnresolved == nil || result.HeadUnresolved == nil {
		t.Fatal(result, err)
	}
	return result
}

func TestAffectedFiles(t *testing.T) {
	t.Setenv("PATH", "")
	base, head := newModule(t), newModule(t)
	for _, dir := range []string{base, head} {
		writeImports(t, dir, ".")
		writeImports(t, dir, "unchanged")
		writeImports(t, dir, "feature")
		write(t, dir, "nested/go.mod", "module example.org/other")
	}
	old := time.Unix(1000, 0)
	if err := os.Chtimes(filepath.Join(base, "unchanged/pkg.go"), old, old); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"pkg_test.go", "_ignore.go", "testdata/example.go", "nested/broken.go", "vendor/private.go", "node_modules/app.go", ".file.go", "mise.toml", overview, "data.txt"} {
		write(t, head, name, "broken test or other input")
	}
	empty := affectedTrees(t, base, head)
	if len(empty.Changed)+len(empty.Importers) != 0 {
		t.Fatal(empty)
	}
	write(t, base, "pkg.go", "package pkg\nconst X = 1\n")
	write(t, head, "pkg.go", "package pkg\nconst X = 2\n")
	write(t, base, "feature/file_windows.go", "//go:build windows\n\npackage pkg\n// old\n")
	write(t, head, "feature/file_windows.go", "//go:build windows\n\npackage pkg\n// new\n")
	write(t, base, "feature/a.go", "package pkg\n")
	write(t, head, "feature/b.go", "package pkg\n")
	writeImports(t, head, "added")
	writeImports(t, base, "gone")
	forward := affectedTrees(t, base, head)
	want := []PackageChange{
		{Path: ".", Status: "modified", Files: []FileChange{{"pkg.go", "modified"}}},
		{Path: "added", Status: "added", Files: []FileChange{{"added/pkg.go", "added"}}},
		{Path: "feature", Status: "modified", Files: []FileChange{{"feature/a.go", "removed"}, {"feature/b.go", "added"}, {"feature/file_windows.go", "modified"}}},
		{Path: "gone", Status: "removed", Files: []FileChange{{"gone/pkg.go", "removed"}}},
	}
	if !reflect.DeepEqual(forward.Changed, want) || len(forward.Importers) != 0 {
		t.Fatal(forward)
	}
	swap := map[string]string{"removed": "added", "added": "removed", "modified": "modified"}
	for i := range want {
		want[i].Status = swap[want[i].Status]
		for j := range want[i].Files {
			want[i].Files[j].Status = swap[want[i].Files[j].Status]
		}
	}
	if back := affectedTrees(t, head, base); !reflect.DeepEqual(back.Changed, want) {
		t.Fatal(back)
	}
}

func TestAffectedPaths(t *testing.T) {
	base, head := newModule(t), newModule(t)
	for _, dir := range []string{base, head} {
		writeImports(t, dir, ".", "via", "gone")
		write(t, dir, "via/pkg.go", "package pkg\n//line fake.go:999\nimport _ \"example.org/orders/new\"\n")
		writeImports(t, dir, "tie", "new", "gone")
		writeImports(t, dir, "top", "tie", "via")
		writeImports(t, dir, "loop", "root")
		writeImports(t, dir, "root", "loop", "a", "b")
		writeImports(t, dir, "unused")
		writeImports(t, dir, "a")
		writeImports(t, dir, "b")
	}
	writeImports(t, base, "gone")
	writeImports(t, head, "new", "via")
	writeImports(t, head, "a", "root")
	writeImports(t, head, "b", "a")
	got := affectedTrees(t, base, head)
	if !slices.Equal(got.BaseUnresolved, []string{"new"}) || !slices.Equal(got.HeadUnresolved, []string{"gone"}) || len(got.Changed) != 4 {
		t.Fatal(got)
	}
	want := []AffectedImporter{
		{Importer{Import{".", "gone", "pkg.go", 3}, 1}, "base", "gone"},
		{Importer{Import{"root", "a", "root/pkg.go", 3}, 1}, "head", "a"},
		{Importer{Import{"tie", "new", "tie/pkg.go", 2}, 1}, "head", "new"},
		{Importer{Import{"via", "new", "via/pkg.go", 3}, 1}, "head", "new"},
		{Importer{Import{"loop", "root", "loop/pkg.go", 2}, 2}, "head", "a"},
		{Importer{Import{"top", "tie", "top/pkg.go", 2}, 2}, "head", "new"},
	}
	if !slices.Equal(got.Importers, want) {
		t.Fatalf("%+v", got.Importers)
	}
	if again := affectedTrees(t, base, head); !reflect.DeepEqual(again, got) {
		t.Fatal("unstable", again)
	}
	swapped := affectedTrees(t, head, base)
	if swapped.Importers[0].Tree != "head" || swapped.Importers[2].Target != "gone" || swapped.Importers[3].Tree != "base" {
		t.Fatal(swapped)
	}
}

func TestAffectedBoundaries(t *testing.T) {
	left, right := newModule(t), newModule(t)
	writeImports(t, left, ".")
	writeImports(t, right, ".")
	refuse := func(a, b, reason string) {
		t.Helper()
		got, err := AffectedBy(t.Context(), a, b)
		if err == nil || !strings.Contains(err.Error(), reason) || !reflect.DeepEqual(got, Affected{}) {
			t.Fatal(reason, err, got)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got, err := AffectedBy(ctx, left, right); !errors.Is(err, context.Canceled) || !reflect.DeepEqual(got, Affected{}) {
		t.Fatal(got, err)
	}
	refuse(left, left, "same directory")
	write(t, right, "go.mod", "module example.org/other\n")
	refuse(left, right, "different Go modules")
	write(t, right, "go.mod", "module example.org/orders\n")
	if err := os.Symlink(filepath.Join(left, "pkg.go"), filepath.Join(right, "linked.go")); err == nil {
		refuse(left, right, "head:")
		if err := os.Remove(filepath.Join(right, "linked.go")); err != nil {
			t.Fatal(err)
		}
	}
	write(t, right, "broken.go", "package broken\nfunc (")
	refuse(right, left, "base:")
	write(t, right, "broken.go", strings.Repeat(" ", maxFileBytes+1))
	refuse(left, right, "head:")
}
