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

func compareTrees(t *testing.T, base, head string, opts Options, status string) Review {
	t.Helper()
	got, err := Compare(t.Context(), base, head, opts)
	if err != nil || got.Status != status || got.Module != "example.org/orders" {
		t.Fatalf("expected %s, got %+v, %v", status, got, err)
	}
	return got
}

func TestReviewSources(t *testing.T) {
	base, head := newModule(t), newModule(t)
	for _, dir := range []string{base, head} {
		write(t, dir, "pkg/app.go", "package pkg\n")
		write(t, dir, "leaf/leaf.go", "package leaf\n")
		write(t, dir, "app.go", "package app\nimport _ \"example.org/orders/pkg\"\n")
		write(t, dir, "mise.toml", "[invalid\n")
	}
	for _, p := range []string{"ignore_test.go", ".go", "_hidden.go", "_app/a.go", ".git/pkg.go", "vendor/a.go", "a/node_modules/b.go", "a/testdata/c.go", "separate/deep/broken.go"} {
		write(t, head, p, "not a Go file")
	}
	write(t, head, "separate/go.mod", "module example.org/orders/separate")
	write(t, base, "pkg/old.go", "package pkg\nimport _ \"example.org/orders/leaf\"\n")
	write(t, head, "app.go", "package app\n\nimport (\n _ \"example.org/orders/pkg\"\n _ \"example.org/orders2/nonlocal\"\n)\n")
	write(t, head, "leaf/b.go", "package leaf\nimport _ \"example.org/orders\"\n")
	write(t, head, "leaf/a_windows.go", "//go:build windows\n\npackage leaf\n//line made-up.go:88\nimport _ \"example.org/orders\"\n")
	t.Setenv("PATH", "")
	r := compareTrees(t, base, head, Options{}, NoRegressions)
	added := Import{"leaf", ".", "leaf/a_windows.go", 5}
	removed := Import{"pkg", "leaf", "pkg/old.go", 2}
	if r.Base.Packages != 3 || r.Head.Packages != 3 || r.Base.Imports != 2 || r.Head.Imports != 2 ||
		r.Base.Coverage != NoCoverage || r.Head.Coverage != NoCoverage || r.Page != overview ||
		!reflect.DeepEqual(r.Added, []Change{{Import: added, Other: Connection{Status: "no_path"}}}) ||
		!reflect.DeepEqual(r.Removed, []Change{{Import: removed, Other: Connection{Status: "no_path"}}}) {
		t.Fatalf("wrong source delta: %+v", r)
	}
	if swapped := compareTrees(t, head, base, Options{}, NoRegressions); !reflect.DeepEqual(swapped.Added, r.Removed) || !reflect.DeepEqual(swapped.Removed, r.Added) {
		t.Fatal(swapped)
	}
	write(t, head, "app.go", "package app\nimport (\n _ \"example.org/orders/new\"\n _ \"example.org/orders/separate\"\n _ \"example.org/orders/pkg\"\n)\n")
	r = compareTrees(t, base, head, Options{}, NoRegressions)
	if !slices.Equal(r.Head.Unresolved, []string{"new", "separate"}) || len(r.Added) != 3 || r.Added[0].From != "." || r.Added[0].To != "new" || r.Added[1].To != "separate" {
		t.Fatalf("declared targets outside inventory: %+v", r)
	}
}

func TestReviewRoutes(t *testing.T) {
	left, right := newModule(t), newModule(t)
	for _, root := range []string{left, right} {
		writeImports(t, root, ".", "z", "a")
		writeImports(t, root, "a", "join")
		writeImports(t, root, "z", "join")
		writeImports(t, root, "join", "sink")
		writeImports(t, root, "sink", ".")
		writeImports(t, root, "island")
	}
	writeImports(t, right, ".", "a", "z", "join", "sink", "island", "gone", ".")
	writeImports(t, right, "fresh", "sink", "unknown", "fresh")
	writeImports(t, right, "island", "a")
	write(t, right, overview, literalMap("A(\"a\")\nA --> UNKNOWN"))
	r := compareTrees(t, left, right, Options{}, Incomplete)
	want := []Change{
		{Import{".", ".", "pkg.go", 8}, Connection{Status: "self"}},
		{Import{".", "gone", "pkg.go", 7}, Connection{Status: "absent", Absent: []string{"gone"}}},
		{Import{".", "island", "pkg.go", 6}, Connection{Status: "no_path"}},
		{Import{".", "join", "pkg.go", 4}, Connection{Status: "indirect", Distance: 2, Via: "a"}},
		{Import{".", "sink", "pkg.go", 5}, Connection{Status: "indirect", Distance: 3, Via: "a"}},
		{Import{"fresh", "fresh", "fresh/pkg.go", 4}, Connection{Status: "absent", Absent: []string{"fresh"}}},
		{Import{"fresh", "sink", "fresh/pkg.go", 2}, Connection{Status: "absent", Absent: []string{"fresh"}}},
		{Import{"fresh", "unknown", "fresh/pkg.go", 3}, Connection{Status: "absent", Absent: []string{"fresh", "unknown"}}},
		{Import{"island", "a", "island/pkg.go", 2}, Connection{Status: "no_path"}},
	}
	if !reflect.DeepEqual(r.Added, want) || len(r.Removed) != 0 || !slices.Equal(r.Head.Unresolved, []string{"gone", "unknown"}) {
		t.Fatalf("unexpected additions: %+v", r)
	}
	back := compareTrees(t, right, left, Options{}, Incomplete)
	if !reflect.DeepEqual(back.Removed, want) || len(back.Added) != 0 {
		t.Fatalf("unexpected removals: %+v", back)
	}
	for _, c := range r.Added {
		if c.Other.Status != "indirect" {
			continue
		}
		why, err := Why(t.Context(), right, PathQuery{From: c.From, To: c.To, Base: left})
		if err != nil || why.Head.Status != "direct" || why.Base.Status != "indirect" ||
			len(why.Base.Steps) != c.Other.Distance || why.Base.Steps[0].To != c.Other.Via {
			t.Fatalf("inconsistent path: %+v %v", why, err)
		}
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	e := evidence{imports: []Import{{From: ".", To: "a"}}}
	if changes := e.changesFrom(canceled, evidence{}); changes != nil {
		t.Fatal("canceled changes", changes)
	}
}

func TestReviewBoundaries(t *testing.T) {
	base := newModule(t)
	write(t, base, "root.go", "package root\n")
	refuse := func(ctx context.Context, a, b string, opts Options, part string) {
		t.Helper()
		report, err := Compare(ctx, a, b, opts)
		if err == nil || !strings.Contains(err.Error(), part) || strings.Contains(err.Error(), "private-value") || !reflect.DeepEqual(report, Review{}) {
			t.Fatalf("expected %q without partial report, got %+v %v", part, report, err)
		}
	}
	ctx := t.Context()
	empty := newModule(t)
	refuse(ctx, "", base, Options{}, "directories")
	refuse(ctx, base, base, Options{}, "same directory")
	refuse(ctx, base, empty, Options{}, "no production")
	refuse(ctx, t.TempDir(), base, Options{}, "base:")
	refuse(ctx, base, t.TempDir(), Options{}, "head:")
	refuse(ctx, "", "", Options{Only: ToolchainID}, ErrImportConflict.Error())
	refuse(ctx, "", "", Options{Page: "../outside.md"}, ErrInvalidPage.Error())
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err := Compare(canceled, base, empty, Options{})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, path, contents, part string }{
		{"different", "go.mod", "module another.example/team", "different Go modules"},
		{"invalid", "a/b.go", "package a\nfunc private-value", "Cannot parse"},
		{"large", "root.go", strings.Repeat("x", maxFileBytes+1), "budget"},
		{"depth", strings.Repeat("a/", maxDepth+1) + "a.go", "package a", "levels"},
		{"unsupported source", "not portable/pkg.go", "package p", "unsupported package"},
		{"unsupported target", "a.go", "package p\nimport \"example.org/orders/../private-value\"", "unsupported module import"},
		{"invalid marker", "a/go.mod/hidden", "ignored", "boundary"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newModule(t)
			write(t, dir, tc.path, tc.contents)
			refuse(ctx, base, dir, Options{}, tc.part)
			refuse(ctx, dir, base, Options{}, tc.part)
		})
	}
	t.Run("links", func(t *testing.T) {
		alias := filepath.Join(t.TempDir(), "alias")
		if err := os.Symlink(base, alias); err != nil {
			t.Skip(err)
		}
		refuse(ctx, alias, base, Options{}, "same directory")
		for _, p := range []string{"b.go", "d/go.mod"} {
			root := newModule(t)
			write(t, root, "d/source.go", "package d")
			if err := os.Symlink(filepath.Join(base, "root.go"), filepath.Join(root, p)); err != nil {
				t.Fatal(err)
			}
			refuse(ctx, base, root, Options{}, p)
		}
	})
	t.Run("exact entry limit followed by an empty directory", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "empty"), 0o700); err != nil {
			t.Fatal(err)
		}
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		b := readBudget{entries: 1}
		if items, gap := b.list(root, "."); len(items) != 1 || gap != nil {
			t.Fatal(items, gap)
		}
		if _, gap := b.list(root, "empty"); gap != nil {
			t.Fatal(gap)
		}
		write(t, dir, "empty/one", "")
		if items, gap := b.list(root, "empty"); items != nil || gap == nil || gap.Code != "limit" {
			t.Fatal(items, gap)
		}
	})
	t.Run("graph limits", func(t *testing.T) {
		total := 0
		inv := make(inventory)
		for i := range maxGraphPackages {
			if err := inv.add(fmt.Sprintf("x%d", i), &source{}, &total); err != nil {
				t.Fatal(err)
			}
		}
		if err := inv.add("extra", &source{}, &total); err == nil {
			t.Fatal("accepted one package too many")
		}
		total = maxGraphImports - 1
		inv = make(inventory)
		src := &source{imports: map[string]location{"other": {}}}
		if err := inv.add("a", src, &total); err != nil {
			t.Fatal(err)
		}
		if err := inv.add("b", src, &total); err == nil {
			t.Fatal("accepted one import too many")
		}
	})
}

func TestReviewClaims(t *testing.T) {
	const page = "docs/detail.md"
	const nodes = "A(\"a\")\nB(\"b\")\nC(\"c\")\nD(\"d\")\n"
	pairOfTrees := func(t *testing.T) (string, string) {
		t.Helper()
		left, right := newModule(t), newModule(t)
		for _, dir := range []string{left, right} {
			write(t, dir, "a/file.go", "package a\nimport _ \"example.org/orders/b\"\n")
			write(t, dir, "c/file.go", "package c\n")
			write(t, dir, overview, "invalid \xff")
		}
		return left, right
	}
	opts := Options{Page: page, Exact: []string{"c", "a"}}
	t.Run("new inherited repaired and withdrawn", func(t *testing.T) {
		a, b := pairOfTrees(t)
		write(t, a, page, literalMap(nodes+"A --> B\nA --> D\nC --> A\nC --> A\nC --> D"))
		write(t, b, page, literalMap(nodes+"\nC --> A\nA --> D"))
		write(t, b, "c/another.go", "package c\nimport _ \"example.org/orders/b\"")
		write(t, b, "a/file.go", "package a\nimport (\n _ \"example.org/orders/b\"\n _ \"example.org/orders/d\"\n)")
		got := compareTrees(t, a, b, opts, Regressions)
		if len(got.New) != 2 || got.New[0].Kind != missingArrow || got.New[0].Path != "a/file.go" || got.New[0].Line != 3 ||
			got.New[1].From != "c" || got.New[1].To != "b" || len(got.Inherited) != 1 || got.Inherited[0].Kind != staleArrow ||
			got.Inherited[0].From != "c" || got.Inherited[0].Path != page || got.Inherited[0].Line != 9 ||
			len(got.Resolved) != 1 || got.Resolved[0].To != "d" || got.Resolved[0].From != "a" ||
			len(got.Withdrawn) != 2 || got.Withdrawn[1].To != "d" || got.Withdrawn[1].From != "c" || got.Withdrawn[1].Line != 12 ||
			!slices.Equal(got.Exact, []string{"a", "c"}) || opts.Exact[0] != "c" {
			t.Fatalf("unexpected evidence: %+v", got)
		}
		for range 6 {
			if again := compareTrees(t, a, b, opts, Regressions); !reflect.DeepEqual(again, got) {
				t.Fatal(again)
			}
		}
	})
	t.Run("pair changes meaning", func(t *testing.T) {
		a, b := pairOfTrees(t)
		write(t, a, page, literalMap(nodes+"A --> B\nC --> A"))
		write(t, b, page, literalMap(nodes+"A --> B"))
		write(t, b, "c/file.go", "package c\nimport _ \"example.org/orders/a\"")
		r := compareTrees(t, a, b, opts, Regressions)
		if len(r.New) != 1 || r.New[0].Kind != missingArrow || len(r.Inherited)+len(r.Resolved) != 0 || len(r.Withdrawn) != 1 {
			t.Fatal(r)
		}
		r = compareTrees(t, b, a, opts, Regressions)
		if len(r.New) != 1 || r.New[0].Kind != staleArrow || len(r.Resolved) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("selective withdrawal and exact repair", func(t *testing.T) {
		a, b := pairOfTrees(t)
		write(t, a, page, literalMap(nodes+"C --> A"))
		write(t, b, page, literalMap(nodes+"A --> B"))
		r := compareTrees(t, a, b, opts, NoRegressions)
		if len(r.Withdrawn) != 1 || len(r.Resolved) != 1 || r.Resolved[0].Kind != missingArrow || r.Resolved[0].Line != 2 {
			t.Fatal(r)
		}
	})
	t.Run("adoption absence and loss", func(t *testing.T) {
		a, b := pairOfTrees(t)
		r := compareTrees(t, a, b, opts, Incomplete)
		if r.Head.Coverage != NoCoverage || r.Head.Gaps[0].Code != "no_page" {
			t.Fatal(r)
		}
		write(t, b, page, literalMap(nodes+"A --> B"))
		r = compareTrees(t, a, b, opts, NoRegressions)
		if r.Base.Coverage != NoCoverage || r.Head.Checked != 3 || r.Head.Coverage != Clean {
			t.Fatal(r)
		}
		write(t, a, overview, literalMap(nodes+"A --> B\nC --> B"))
		write(t, b, overview, "# Removed\n")
		r = compareTrees(t, a, b, Options{}, Incomplete)
		if r.Head.Coverage != NoCoverage || r.Head.Gaps[0].Code != "no_diagram" || len(r.Resolved)+len(r.Withdrawn) != 0 || len(r.Base.Unclassified) != 1 {
			t.Fatal(r)
		}
	})
	t.Run("incomplete claims preserve independent evidence", func(t *testing.T) {
		a, b := pairOfTrees(t)
		write(t, a, page, literalMap(nodes+"A --> B"))
		write(t, b, "a/file.go", "package a")
		for _, malformed := range []string{nodes + "A --> B\nA --> X", "A(\"a\")\nB(\"b\")\nA --> B", nodes + "A --> B\nD --> C"} {
			write(t, b, page, literalMap(malformed))
			r := compareTrees(t, a, b, opts, Incomplete)
			if r.Head.Coverage != Incomplete || len(r.Head.Gaps) == 0 || len(r.Head.Unclassified) != 1 || len(r.Removed) != 1 || len(r.New)+len(r.Resolved) != 0 {
				t.Fatal(r)
			}
			r = compareTrees(t, b, a, opts, Incomplete)
			if len(r.Base.Unclassified) != 1 || len(r.Added) != 1 || len(r.Resolved) != 0 {
				t.Fatal(r)
			}
		}
	})
}
