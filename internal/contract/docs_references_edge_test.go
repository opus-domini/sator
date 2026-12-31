package contract_test

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// docsifyCases are the edge cases of the two ports. testdata/docsify.json is
// the file of Faber 0.4.0, whose portal check compiles each case with the
// Docsify that the loader names and compares what it gives with the file.
type docsifyCases struct {
	Headings []struct {
		Name     string   `json:"name"`
		Headings []string `json:"headings"`
		Docsify  []string `json:"docsify"`
		GitHub   []string `json:"github"` // absent when the case is about Docsify alone
	} `json:"headings"`
	Links []struct {
		Name   string `json:"name"`
		Page   string `json:"page"`
		Link   string `json:"link"`
		Href   string `json:"href"` // what Docsify writes for a link, absent for an image
		File   string `json:"file"`
		Anchor string `json:"anchor"`
	} `json:"links"`
}

func readDocsifyCases(t *testing.T) docsifyCases {
	t.Helper()
	raw, err := os.ReadFile("testdata/docsify.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases docsifyCases
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cases); err != nil {
		t.Fatalf("testdata/docsify.json: %v", err)
	}
	if len(cases.Headings) == 0 || len(cases.Links) == 0 {
		t.Fatalf("testdata/docsify.json has %d heading cases and %d link cases", len(cases.Headings), len(cases.Links))
	}
	return cases
}

// TestDocsReferencesHeadingIDs pins both slug functions. The Docsify column is
// what the portal check reads in a browser.
func TestDocsReferencesHeadingIDs(t *testing.T) {
	for _, tc := range readDocsifyCases(t).Headings {
		t.Run(tc.Name, func(t *testing.T) {
			src := ""
			for _, h := range tc.Headings {
				src += "## " + h + "\n\n"
			}
			doc := parseMarkdown("case.md", src)
			if len(doc.headings) != len(tc.Headings) {
				t.Fatalf("parsed %d headings, want %d", len(doc.headings), len(tc.Headings))
			}
			for _, h := range doc.headings {
				if r, found := docsifyUnported(h.text); found {
					t.Fatalf("the port does not answer for %q in %q", r, h.text)
				}
			}
			if got := docsifyHeadingIDs(doc.headings); !slices.Equal(got, tc.Docsify) {
				t.Errorf("Docsify ids = %q, want %q", got, tc.Docsify)
			}
			if tc.GitHub == nil {
				return
			}
			if got := githubHeadingIDs(doc.headings); !slices.Equal(got, tc.GitHub) {
				t.Errorf("GitHub ids = %q, want %q", got, tc.GitHub)
			}
		})
	}
}

// TestDocsReferencesLinkTargets pins the file and the heading that a link or
// an image of a page reaches, and that the address Docsify writes for the
// link reaches the same ones.
func TestDocsReferencesLinkTargets(t *testing.T) {
	for _, tc := range readDocsifyCases(t).Links {
		t.Run(tc.Name, func(t *testing.T) {
			doc := parseMarkdown("docs/"+tc.Page, tc.Link+"\n")
			if len(doc.refs) != 1 || len(doc.problems) != 0 {
				t.Fatalf("parsed %d references with problems %q, want one reference", len(doc.refs), doc.problems)
			}
			want := refTarget{file: "docs/" + tc.File, anchor: tc.Anchor}
			if doc.refs[0].kind == refLink {
				want.flavor = docsifySlugs
			}
			got, err := resolveDocsifyRef(tc.Page, false, doc.refs[0])
			if err != nil || got != want {
				t.Errorf("%s on %s reaches %+v (%v), want %+v", tc.Link, tc.Page, got, err, want)
			}
			if (tc.Href == "") != (doc.refs[0].kind == refImage) {
				t.Fatalf("a link names the address Docsify writes for it and an image names none: %q", tc.Href)
			}
			if tc.Href == "" {
				return
			}
			route, found := strings.CutPrefix(tc.Href, "#")
			if !found {
				t.Fatalf("the address %q does not start with #", tc.Href)
			}
			if got, err := resolveDocsifyRoute(route); err != nil || got != want {
				t.Errorf("the address %s reaches %+v (%v), want %+v", tc.Href, got, err, want)
			}
		})
	}
}

// docsReferencesFixture is a minimal Sator repository that passes every check.
func docsReferencesFixture() map[string]string {
	return map[string]string{
		"docs/README.md": strings.Join([]string{
			"# Home",
			"",
			"## Start Here",
			"",
			`<img src="assets/logo.svg" alt="logo" />`,
			"",
			"Read the [Guide](/guides/setup.md#setup-1), the [ADRs](/internals/adr/), and [this section](#start-here).",
			"Cites `TestAlpha` and `FuzzBeta`; `Fuzz*` and `go test -run TestTypo` are not names.",
			"",
			"```markdown",
			"[fenced](/missing-in-fence.md) `TestFencedNotChecked`",
			"```",
			"",
			"<!-- [commented](/missing-in-comment.md) -->",
			"Inline code `[code](/missing-in-code.md)` and escaped \\[bracket](/missing-escaped.md).",
			"Portal: https://opus-domini.github.io/sator/#/guides/setup?id=setup and [repo](https://github.com/opus-domini/sator/blob/main/CONTRIBUTING.md#tracks--checks).",
			"External: [Go](https://go.dev) and [mail](mailto:dev@example.com).",
		}, "\n"),
		"docs/assets/faber/portal.js": "const DOCSIFY = { src: 'https://cdn.jsdelivr.net/npm/docsify@5.1.0/dist/docsify.min.js' };\nconst settings = { relativePath: true };\n",
		"docs/_sidebar.md": strings.Join([]string{
			"- Get started",
			"  - [Home](/)",
			"  - [Install](/getting-started/install.md)",
			"- Stacks",
			"  - [Go](/stacks/go.md)",
			"- Guides",
			"  - [Guide](/guides/setup.md)",
			"- Reference & Inside Sator",
			"  - [CLI](/reference/cli.md)",
			"  - [Architecture](/internals/architecture.md)",
			"  - [Import map](/architecture/overview.md)",
			"  - [ADRs](/internals/adr/) <!-- adr -->",
			"",
		}, "\n"),
		"docs/getting-started/install.md": "# Install\n",
		"docs/stacks/go.md":               "# Go\n",
		"docs/reference/cli.md":           "# CLI\n",
		"docs/architecture/overview.md":   "# Import map\n",
		"docs/_404.md":                    "# Page Not Found\n\nStart from the [Overview](/).\n",
		"docs/assets/logo.svg":            "<svg/>",
		"docs/guides/setup.md": strings.Join([]string{
			"# Setup Guide",
			"",
			"## Setup",
			"",
			"## Setup",
			"",
			"![diagram](../assets/logo.svg) Back to [ADR 0001](../internals/adr/0001-first.md#_1-context).",
		}, "\n"),
		"docs/internals/adr/README.md":     "# ADRs\n\n| ID | Decision |\n|---|---|\n| 0001 | [First](0001-first.md) |\n",
		"docs/internals/adr/0001-first.md": "# ADR 0001 — First\n\n## 1. Context\n\nBack to [ADR Index](./)\n",
		"docs/internals/architecture.md": strings.Join([]string{
			"# Internals",
			"",
			"## Claims and their proofs",
			"",
			"| Claim | Proof |",
			"|---|---|",
			"| Alpha works | `TestAlpha` and `FuzzBeta` (`internal/alpha`) |",
		}, "\n"),
		"README.md": strings.Join([]string{
			"# Fixture",
			"",
			"## Try It",
			"",
			`<a href="#try-it">Try</a> <img src="docs/assets/logo.svg" alt="logo" />`,
			"See [Contributing](CONTRIBUTING.md#tracks--checks) and the [portal](https://opus-domini.github.io/sator/#/internals/adr/0001-first?id=_1-context).",
		}, "\n"),
		"CONTRIBUTING.md":              "# Contributing\n\n## Tracks & Checks\n",
		"AGENTS.md":                    "# Agents\n",
		"SECURITY.md":                  "# Security\n",
		"internal/alpha/alpha_test.go": "package alpha\n\nfunc TestAlpha(t *testing.T) {}\n\nfunc FuzzBeta(f *testing.F) {}\n",
		"internal/gamma/gamma_test.go": "package gamma\n\nfunc TestGamma(t *testing.T) {}\n",
	}
}

func runDocsReferencesFixture(t *testing.T, files map[string]string) docsReferenceReport {
	t.Helper()
	root := writeDocsFixture(t, files)
	repo, err := os.OpenRoot(root)
	if err != nil {
		t.Fatalf("open fixture root: %v", err)
	}
	defer func() { _ = repo.Close() }()
	report, err := checkDocsReferences(repo.FS())
	if err != nil {
		t.Fatalf("checkDocsReferences: %v", err)
	}
	return report
}

func TestDocsReferencesFixtureIsClean(t *testing.T) {
	report := runDocsReferencesFixture(t, docsReferencesFixture())
	if len(report.problems) != 0 {
		t.Fatalf("expected no problems, got:\n%s", strings.Join(report.problems, "\n"))
	}
	if report.links < 12 || report.anchors < 7 || report.citedTests != 4 {
		t.Fatalf("fixture under-counted: %d links, %d anchors, %d cited tests", report.links, report.anchors, report.citedTests)
	}
}

func TestDocsReferencesDetectsBreakage(t *testing.T) {
	cases := []struct {
		name string
		file string
		edit func(string) string
		want []string
	}{
		{
			name: "missing page",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\nSee [Gone](/guides/gone.md).\n" },
			want: []string{"docs/guides/setup.md:8: link \"/guides/gone.md\": target docs/guides/gone.md does not exist"},
		},
		{
			name: "missing anchor",
			file: "docs/README.md",
			edit: func(s string) string { return s + "\n[x](/guides/setup.md#install)\n" },
			want: []string{"docs/guides/setup.md has no heading with Docsify id \"install\""},
		},
		{
			name: "Docsify and GitHub slugs differ",
			file: "README.md",
			edit: func(s string) string { return s + "\n[x](CONTRIBUTING.md#tracks-amp-checks)\n" },
			want: []string{"CONTRIBUTING.md has no heading with GitHub id \"tracks-amp-checks\""},
		},
		{
			name: "portal route and repository path",
			file: "README.md",
			edit: func(s string) string {
				return s + "\n[a](https://opus-domini.github.io/sator/#/guides/gone) [b](https://github.com/opus-domini/sator/tree/main/missing-dir)\n"
			},
			want: []string{"target docs/guides/gone.md does not exist", "target missing-dir does not exist"},
		},
		{
			name: "non-canonical portal URLs",
			file: "README.md",
			edit: func(s string) string {
				return s + "\n[a](https://opus-domini.github.io/sator#/guides/gone) [b](http://opus-domini.github.io/sator/#/guides/gone)\n"
			},
			want: []string{
				`link "https://opus-domini.github.io/sator#/guides/gone": portal URLs take the form`,
				`link "http://opus-domini.github.io/sator/#/guides/gone": portal URLs take the form`,
			},
		},
		{
			name: "unknown test name",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\nAlso `TestUnknown`.\n" },
			want: []string{"docs/guides/setup.md:8: `TestUnknown` names no Test or Fuzz function"},
		},
		{
			name: "test in the wrong package",
			file: "docs/internals/architecture.md",
			edit: func(s string) string { return s + "\n| Gamma works | `TestGamma` (`internal/alpha`) |\n" },
			want: []string{"`TestGamma` is cited for package internal/alpha but is defined in internal/gamma"},
		},
		{
			name: "claims row without a package",
			file: "docs/internals/architecture.md",
			edit: func(s string) string { return s + "\n| Alpha again | `TestAlpha` |\n" },
			want: []string{"row must name one or more tests and exactly one package"},
		},
		{
			name: "existing pages swapped between sections",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return strings.NewReplacer(
					"/stacks/go.md", "/guides/setup.md",
					"/guides/setup.md", "/stacks/go.md",
				).Replace(s)
			},
			want: []string{
				`"Stacks" expects /stacks/<page>.md`,
				`"Guides" expects /guides/<page>.md`,
			},
		},
		{
			name: "import map moved under starter stacks",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				const link = "  - [Import map](/architecture/overview.md)\n"
				s = strings.Replace(s, link, "", 1)
				return strings.Replace(s, "- Stacks\n", "- Stacks\n"+link, 1)
			},
			want: []string{`"Stacks" expects /stacks/<page>.md, got /architecture/overview.md`},
		},
		{
			name: "unmarked ADR index would disable the catalog",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return strings.Replace(s, " <!-- adr -->", "", 1)
			},
			want: []string{"mark only the decision index with <!-- adr -->"},
		},
		{
			name: "duplicate section hides a missing group",
			file: "docs/_sidebar.md",
			edit: func(s string) string {
				return strings.Replace(s, "- Stacks", "- Guides", 1)
			},
			want: []string{`duplicate sidebar section "Guides"`, `missing sidebar section "Stacks"`},
		},
		{
			name: "Docsify configuration drift",
			file: "docs/assets/faber/portal.js",
			edit: func(s string) string {
				return strings.NewReplacer("relativePath: true", "relativePath: false", "docsify@5.1.0/", "docsify@5.2.0/").Replace(s)
			},
			want: []string{
				`docs/assets/faber/portal.js: "/docsify@5.1.0/" not found`,
				`docs/assets/faber/portal.js: "relativePath: true" not found`,
			},
		},
		{
			name: "setext heading",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\n\nUnderlined\n---\n" },
			want: []string{"setext heading underline"},
		},
		{
			name: "a line that is a heading only once its comment is blanked",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\n\n#<!-- note -->Tight\n\n[tight](#tight)\n" },
			want: []string{`docs/guides/setup.md has no heading with Docsify id "tight"`},
		},
		{
			name: "a comment in a heading leaves a hyphen at the end of its id",
			file: "docs/guides/setup.md",
			edit: func(s string) string {
				return s + "\n\n## Quiet <!-- {docsify-ignore} -->\n\n[quiet](#quiet)\n"
			},
			want: []string{`docs/guides/setup.md has no heading with Docsify id "quiet"`},
		},
		{
			name: "a heading with a character the port does not answer for",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\n\n## Launch 🚀 Day\n\n## From A → B\n\n## Café com Ação\n" },
			want: []string{
				`docs/guides/setup.md:`,
				`the heading has '🚀', whose place in an anchor depends on Unicode tables`,
				`the heading has '→', whose place in an anchor depends on Unicode tables`,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := docsReferencesFixture()
			files[tc.file] = tc.edit(files[tc.file])
			report := runDocsReferencesFixture(t, files)
			for _, want := range tc.want {
				assertContainsError(t, report.problems, want)
			}
		})
	}
}
