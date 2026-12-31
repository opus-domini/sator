package check

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestImportPage(t *testing.T) {
	root := newModule(t)
	const page = "notes/cli.md"
	const source = "cmd/orders/main.go"
	const caller = "cmd/orders"
	write(t, root, overview, overviewWith(simple))
	write(t, root, source, "package main\nimport _ \"example.org/orders/pkg/orders\"\n")
	write(t, root, "mise.toml", "[tools]\ngo = '1.25.0'\n")
	review := func(status string, exact ...string) Result {
		t.Helper()
		report, err := Run(t.Context(), root, Options{Page: page, Exact: exact})
		if err != nil || report.Status != status || len(report.Checks) != 1 {
			t.Fatalf("expected one %s result: %+v, %v", status, report, err)
		}
		got := report.Checks[0]
		if got.ID != DirectImportID || got.Status != status || got.Page != page {
			t.Fatal(got)
		}
		return got
	}
	for _, code := range []string{"no_page", "no_diagram"} {
		if code == "no_diagram" {
			write(t, root, page, "# Notes")
		}
		got := review(NoCoverage)
		if got.Checked != 0 || len(got.Gaps) != 1 || got.Gaps[0].Code != code || got.Gaps[0].Path != page {
			t.Fatal(got)
		}
	}

	const intro = "# Details\n\n"
	text := intro + overviewWith(simple)
	write(t, root, page, text)
	write(t, root, "mise.toml", "[invalid")
	write(t, root, overview, "\xff")
	if review(Clean).Checked != 1 || review(Clean, caller).Checked != 2 {
		t.Fatal("unselected inputs affected review")
	}
	write(t, root, source, "package main\n//line generated.go:900\nimport _ \"example.org/orders/next\"\n")
	got := review(Findings, caller)
	if got.Checked != 2 || len(got.Findings) != 2 ||
		got.Findings[0].Path != page || got.Findings[0].Line != 8 ||
		got.Findings[1].Path != source || got.Findings[1].Line != 3 {
		t.Fatal(got)
	}
	write(t, root, page, intro+overviewWith(simple+"\nPUB --> UNKNOWN"))
	got = review(Incomplete, caller, "missing")
	if len(got.Gaps) != 2 || got.Gaps[0].Code != "unknown_node" || got.Gaps[0].Line != 9 ||
		got.Gaps[1].Code != "exact_node" || got.Gaps[0].Path != page || got.Gaps[1].Path != page ||
		len(got.Findings) != 2 {
		t.Fatal(got)
	}
	write(t, root, page, text+text)
	if got = review(Incomplete); len(got.Gaps) != 1 || got.Gaps[0].Code != "ambiguous_diagram" || got.Gaps[0].Path != page {
		t.Fatal(got)
	}
	write(t, root, page, text)
	write(t, root, source, "broken")
	if got = review(Incomplete, caller); len(got.Gaps) != 1 || got.Gaps[0].Path != source || len(got.Findings) != 0 {
		t.Fatal(got)
	}
}

func TestImportPageTitles(t *testing.T) {
	root := newModule(t)
	write(t, root, "unit.go", "package orders\nimport _ \"example.org/orders/internal/api\"\n")
	for _, lang := range []struct {
		pt    bool
		title string
	}{{false, "Go imports"}, {true, "Dependências em Go"}} {
		for _, page := range []string{"", "sales/api.md", "support/api.md", overview, strings.Repeat("a", 125) + ".md"} {
			opts := PreviewOptions{From: []string{"."}, Page: page, Portuguese: lang.pt}
			m, err := Preview(t.Context(), root, opts)
			want := lang.title
			dst := page
			if page == "" {
				dst = overview
			} else {
				want += " — " + page
			}
			if err != nil || strings.Count(m.Markdown, "accTitle:") != 1 ||
				!strings.Contains(m.Markdown, "  accTitle: "+want+"\n") {
				t.Fatalf("want title %q: %s, %v", want, m.Markdown, err)
			}
			write(t, root, dst, m.Markdown)
			for _, exact := range [][]string{nil, {"."}} {
				report, err := Run(t.Context(), root, Options{Only: DirectImportID, Page: page, Exact: exact})
				if err != nil || report.Status != Clean || report.Checks[0].Checked != 1+len(exact) {
					t.Fatalf("cannot check %q: %+v, %v", want, report, err)
				}
			}
		}
	}
}

func TestImportTitleReview(t *testing.T) {
	root := newModule(t)
	const file = "notes/api.md"
	const title = "accTitle: Go imports — " + file
	const source = "cmd/orders"
	write(t, root, source+"/main.go", "package main\nimport _ \"example.org/orders/pkg/orders\"\n")
	plain := "# API\n\n" + overviewWith(simple)
	named := strings.Replace(plain, englishTitle, title, 1)
	inspectPage := func(text, status string, exact []string) Result {
		t.Helper()
		write(t, root, file, strings.ReplaceAll(text, "\n", "\r\n"))
		report, err := Run(t.Context(), root, Options{Page: file, Exact: exact})
		if err != nil || report.Status != status || len(report.Checks) != 1 {
			t.Fatalf("want %s, got %+v, %v", status, report, err)
		}
		return report.Checks[0]
	}
	for _, exact := range [][]string{nil, {source}} {
		inspectPage(plain, Clean, exact)
		inspectPage(named, Clean, exact)
		for _, suffix := range []string{"elsewhere/api.md", "../PRIVATE.md", file + "; PRIVATE"} {
			moved := strings.Replace(named, title, englishTitle+" — "+suffix, 1)
			got := inspectPage(strings.Replace(moved, "ENTRY --> PUB", "ENTRY --> ENTRY", 1), Incomplete, exact)
			if len(got.Gaps) != 1 || got.Gaps[0].Code != "title_page" || got.Gaps[0].Line != 5 ||
				got.Gaps[0].Path != file || strings.Contains(got.Gaps[0].Message, suffix) ||
				got.Checked != 1+len(exact) || len(got.Findings) != 1+len(exact) ||
				got.Findings[0].Path != file || got.Findings[0].Line != 8 {
				t.Fatalf("wrong evidence for %q: %+v", suffix, got)
			}
		}
		inspectPage(named, Clean, exact)
	}
	for _, tc := range []struct{ text, status, code string }{
		{strings.Replace(named, title, "accTitle: Go imports by layer", 1), NoCoverage, "no_diagram"},
		{strings.Replace(named, title, "accTitle: Dependências em Go — "+file, 1), Incomplete, "unknown_mapping"},
		{named + "\n" + plain, Incomplete, "ambiguous_diagram"},
		{strings.Replace(named, title, title+"\n  accTitle: More", 1), Incomplete, "ambiguous_diagram"},
		{"> " + strings.ReplaceAll(named, "\n", "\n> "), Incomplete, "ambiguous_diagram"},
	} {
		got := inspectPage(tc.text, tc.status, nil)
		if got.Checked != 0 || len(got.Gaps) != 1 || got.Gaps[0].Code != tc.code {
			t.Fatalf("want %s, got %+v", tc.code, got)
		}
	}
	// Removing the path while moving a map must not turn a broken title
	// into a passing toolchain-only review.
	write(t, root, "mise.toml", "[tools]\ngo = '1.25.0'\n")
	write(t, root, overview, strings.Replace(named, title, "accTitle: Go imports — ", 1))
	report, err := Run(t.Context(), root, Options{})
	if err != nil || report.Status != Incomplete || report.Checks[1].Status != Clean ||
		len(report.Checks[0].Gaps) != 1 || report.Checks[0].Gaps[0].Code != "title_page" ||
		report.Checks[0].Gaps[0].Path != overview || report.Checks[0].Checked != 1 {
		t.Fatalf("empty qualifier: %+v, %v", report, err)
	}
}

func TestPageBoundaries(t *testing.T) {
	root := newModule(t)
	write(t, root, "unit.go", "package orders\n")
	write(t, root, "doc/main.md", literalMap("ROOT(\".\")"))
	write(t, root, "nested/go.mod", "module nested")
	write(t, root, "nested/doc/x.md", "\xff")
	write(t, root, "big.md", strings.Repeat("x", maxFileBytes+1))
	write(t, root, "bad.md", "\xff")
	write(t, root, overview, literalMap("ROOT(\".\")"))
	write(t, root, "docs/go.mod", "module docs")
	if err := os.Symlink("doc", filepath.Join(root, "sym")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("doc/main.md", filepath.Join(root, "link.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "folder.md"), 0o700); err != nil {
		t.Fatal(err)
	}
	from := []string{"."}
	for _, tc := range []struct{ page, code, path string }{
		{"sym/main.md", "unreadable", "sym/main.md"},
		{"link.md", "unreadable", "link.md"},
		{"folder.md", "unreadable", "folder.md"},
		{"big.md", "limit", "big.md"},
		{"bad.md", "invalid_document", "bad.md"},
		{"nested/doc/x.md", "nested_module", "nested/go.mod"},
		{"nested/absent.md", "nested_module", "nested/go.mod"},
		{overview, "nested_module", "docs/go.mod"},
		{"", "nested_module", "docs/go.mod"},
	} {
		m, err := Preview(t.Context(), root, PreviewOptions{From: from, Page: tc.page})
		if err != nil || m.Page != tc.page || len(m.Imports) != 0 || !strings.Contains(m.Markdown, "--exact .") {
			t.Fatalf("preview depends on page: %+v, %v", m, err)
		}
		report, err := Run(t.Context(), root, Options{Page: tc.page, Exact: from})
		if err != nil || report.Status != Incomplete || len(report.Checks) != 1 {
			t.Fatalf("%q: %+v, %v", tc.page, report, err)
		}
		got := report.Checks[0]
		if got.Checked != 0 || len(got.Gaps) != 1 || got.Gaps[0].Code != tc.code || got.Gaps[0].Path != tc.path {
			t.Fatalf("%q: %+v", tc.page, got)
		}
	}
	for _, bad := range []string{
		".", ".md", "./a.md", "../a.md", "/a.md", "//host/a.md", "C:/a.md", "docs\\a.md",
		"docs/./a.md", "a//b.md", "a/../b.md", ".git/a.md", "a/.b.md", "review", "a.MD", "-f.md",
		"CON.md", "file.md/", "b/.md", " a.md", "a b.md", "a\n.md", "a\x00.md", "é.md",
		"a$.md", "a*.md", "a`.md", "a;.md", "a'.md", "a[0].md", strings.Repeat("a", 126) + ".md",
	} {
		report, err := Run(t.Context(), "", Options{Page: bad})
		if !errors.Is(err, ErrInvalidPage) || !reflect.DeepEqual(report, Report{}) {
			t.Errorf("invalid check page %q: %+v, %v", bad, report, err)
		}
		m, err := Preview(t.Context(), "", PreviewOptions{From: from, Page: bad})
		if !errors.Is(err, ErrInvalidPage) || !reflect.DeepEqual(m, ImportMap{}) {
			t.Errorf("invalid map page %q: %+v, %v", bad, m, err)
		}
	}
	for _, page := range []string{"doc/main.md", "ARCHITECTURE.md", "Docs_v2/sub-area/q.1.md", strings.Repeat("a", 125) + ".md"} {
		write(t, root, page, literalMap("ROOT(\".\")"))
		report, err := Run(t.Context(), root, Options{Page: page, Exact: from})
		if err != nil || report.Status != Clean || report.Checks[0].Page != page {
			t.Errorf("valid page %q: %+v, %v", page, report, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Run(ctx, root, Options{Page: "doc/main.md"}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
