package contract_test

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// TestDocsReferencesHeadingIDs pins both Docsify 4.13.1 and GitHub heading sluggers.
func TestDocsReferencesHeadingIDs(t *testing.T) {
	cases := []struct {
		name     string
		headings []string
		docsify  []string
		github   []string
	}{
		{
			name:     "code spans lose their punctuation",
			headings: []string{"ADR 0003: Confined Writes (`os.OpenRoot`)"},
			docsify:  []string{"adr-0003-confined-writes-osopenroot"},
			github:   []string{"adr-0003-confined-writes-osopenroot"},
		},
		{
			name:     "leading digit gets an underscore in Docsify only",
			headings: []string{"1. Context"},
			docsify:  []string{"_1-context"},
			github:   []string{"1-context"},
		},
		{
			name:     "ampersand becomes amp in Docsify",
			headings: []string{"Reference & Inside Sator"},
			docsify:  []string{"reference-amp-inside-sator"},
			github:   []string{"reference--inside-sator"},
		},
		{
			name:     "Docsify collapses hyphen runs and GitHub does not",
			headings: []string{"Using `sator new --dry-run`"},
			docsify:  []string{"using-sator-new-dry-run"},
			github:   []string{"using-sator-new---dry-run"},
		},
		{
			name:     "intraword underscores are text",
			headings: []string{"faber_ready Field"},
			docsify:  []string{"faber_ready-field"},
			github:   []string{"faber_ready-field"},
		},
		{
			name:     "Docsify id option and ignore marker",
			headings: []string{"Custom Anchor :id=my-anchor", "Ignored Heading {docsify-ignore}"},
			docsify:  []string{"my-anchor", "ignored-heading"},
			github:   []string{"custom-anchor-idmy-anchor", "ignored-heading-docsify-ignore"},
		},
		{
			name:     "duplicate counters differ",
			headings: []string{"Setup", "Setup", "Setup-1", "Setup"},
			docsify:  []string{"setup", "setup-1", "setup-1", "setup-2"},
			github:   []string{"setup", "setup-1", "setup-1-1", "setup-2"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := ""
			for _, h := range tc.headings {
				src += "## " + h + "\n\n"
			}
			doc := parseMarkdown("case.md", src)
			if len(doc.headings) != len(tc.headings) {
				t.Fatalf("parsed %d headings, want %d", len(doc.headings), len(tc.headings))
			}
			if got := docsifyHeadingIDs(doc.headings); !slices.Equal(got, tc.docsify) {
				t.Errorf("Docsify ids = %q, want %q", got, tc.docsify)
			}
			if got := githubHeadingIDs(doc.headings); !slices.Equal(got, tc.github) {
				t.Errorf("GitHub ids = %q, want %q", got, tc.github)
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
		"docs/assets/faber/portal.js": "const DOCSIFY = { src: 'https://cdn.jsdelivr.net/npm/docsify@4.13.1/lib/docsify.min.js' };\nconst settings = { relativePath: true };\n",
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
			"  - [ADRs](/internals/adr/) <!-- adr -->",
			"",
		}, "\n"),
		"docs/getting-started/install.md": "# Install\n",
		"docs/stacks/go.md":               "# Go\n",
		"docs/reference/cli.md":           "# CLI\n",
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
				return strings.NewReplacer("relativePath: true", "relativePath: false", "docsify@4.13.1/lib", "docsify@5.0.0/dist").Replace(s)
			},
			want: []string{
				`docs/assets/faber/portal.js: "/docsify@4.13.1/" not found`,
				`docs/assets/faber/portal.js: "relativePath: true" not found`,
			},
		},
		{
			name: "setext heading",
			file: "docs/guides/setup.md",
			edit: func(s string) string { return s + "\n\nUnderlined\n---\n" },
			want: []string{"setext heading underline"},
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
