package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDocsSidebarEdgeCases(t *testing.T) {
	t.Run("pages listed directly alongside a directory index", func(t *testing.T) {
		root := writeDocsFixture(t, map[string]string{
			"README.md":           "# Home\n",
			"_sidebar.md":         "- [Home](/)\n- [Guide](/guide.md)\n- [Notes](/notes/)\n- [First note](/notes/0001-init.md)\n",
			"guide.md":            "# Guide\n",
			"notes/README.md":     "# Notes\n",
			"notes/0001-init.md":  "# First note\n",
			"assets/ignored/a.md": "# Ignored inside assets\n",
		})

		errs, err := validateDocsSidebar(root)
		if err != nil {
			t.Fatalf("unexpected fatal error: %v", err)
		}
		if len(errs) != 0 {
			t.Fatalf("expected no validation errors, got: %v", errs)
		}
	})

	t.Run("two-level /engineering/decisions/ index with relative links and inline code in link text", func(t *testing.T) {
		root := writeDocsFixture(t, map[string]string{
			"README.md":                 "# Home\n",
			"_sidebar.md":               "- [Home](/)\n- [Architecture](/internals/architecture.md)\n- [Decisions (ADRs)](/engineering/decisions/) <!-- adr -->\n",
			"internals/architecture.md": "# Architecture\n",
			"engineering/decisions/README.md": strings.Join([]string{
				"# ADRs",
				"",
				"| ID | Decision | Status | Date | Relationships |",
				"|---|---|---|---|---|",
				"| 0001 | [Golden Path](0001-golden.md) | Accepted | 2026-12-06 | Foundation |",
				"| 0002 | [Project metadata (`project.json`)](0002-manifest.md#section) | Accepted | 2026-12-06 | Extends [0001](/engineering/decisions/0001-golden.md); see [Architecture](../../internals/architecture.md) |",
				"",
				"External reference: [Go](https://go.dev), [Contact](mailto:dev@example.com), [Top](#adrs)",
			}, "\n"),
			"engineering/decisions/0001-golden.md":   "# ADR 0001\n",
			"engineering/decisions/0002-manifest.md": "# ADR 0002\n",
		})

		errs, err := validateDocsSidebar(root)
		if err != nil {
			t.Fatalf("unexpected fatal error: %v", err)
		}
		if len(errs) != 0 {
			t.Fatalf("expected no validation errors, got: %v", errs)
		}
	})

	t.Run("orphaned ADR fails with actionable message", func(t *testing.T) {
		root := writeDocsFixture(t, map[string]string{
			"README.md":                            "# Home\n",
			"_sidebar.md":                          "- [Home](/)\n- [Decisions (ADRs)](/engineering/decisions/) <!-- adr -->\n",
			"engineering/decisions/README.md":      "| 0001 | [Init](0001-init.md) | Accepted | 2026-12-06 | - |\n",
			"engineering/decisions/0001-init.md":   "# ADR 0001\n",
			"engineering/decisions/0002-orphan.md": "# ADR 0002\n",
		})

		errs, err := validateDocsSidebar(root)
		if err != nil {
			t.Fatalf("unexpected fatal error: %v", err)
		}
		assertContainsError(t, errs, "engineering/decisions/0002-orphan.md")
		assertContainsError(t, errs, "not linked in docs/_sidebar.md or its directory index")
	})

	t.Run("broken link in engineering/decisions/README.md fails", func(t *testing.T) {
		root := writeDocsFixture(t, map[string]string{
			"README.md":                          "# Home\n",
			"_sidebar.md":                        "- [Home](/)\n- [Decisions (ADRs)](/engineering/decisions/) <!-- adr -->\n",
			"engineering/decisions/README.md":    "| 0001 | [Init](0001-init.md) | Accepted | 2026-12-06 | See [0002](0002-missing.md) |\n",
			"engineering/decisions/0001-init.md": "# ADR 0001\n",
		})

		errs, err := validateDocsSidebar(root)
		if err != nil {
			t.Fatalf("unexpected fatal error: %v", err)
		}
		assertContainsError(t, errs, "0002-missing.md")
		assertContainsError(t, errs, "missing file")
	})

	t.Run("fenced code blocks and inline code spans are ignored", func(t *testing.T) {
		root := writeDocsFixture(t, map[string]string{
			"README.md":   "# Home\n",
			"_sidebar.md": "- [Home](/)\n- [Decisions (ADRs)](/engineering/decisions/) <!-- adr -->\n",
			"engineering/decisions/README.md": strings.Join([]string{
				"# ADRs",
				"",
				"| 0001 | [Init](0001-init.md) | Accepted | 2026-12-06 | - |",
				"",
				"Inline code example: `[Fake Inline](9999-inline.md)` and ``[Double Inline](9998-double.md)``.",
				"",
				"```markdown",
				"| 9999 | [Fake Fenced](9999-fenced.md) | Proposed | 2026-12-06 | - |",
				"```",
				"",
				"~~~~markdown",
				"[Fake Tilde](9997-tilde.md)",
				"~~~~",
			}, "\n"),
			"engineering/decisions/0001-init.md": "# ADR 0001\n",
		})

		errs, err := validateDocsSidebar(root)
		if err != nil {
			t.Fatalf("unexpected fatal error: %v", err)
		}
		if len(errs) != 0 {
			t.Fatalf("expected fenced/inline code links to be ignored, got: %v", errs)
		}
	})

	t.Run("image links are ignored", func(t *testing.T) {
		root := writeDocsFixture(t, map[string]string{
			"README.md":   "# Home\n",
			"_sidebar.md": "- [Home](/)\n- [Decisions (ADRs)](/engineering/decisions/) <!-- adr -->\n",
			"engineering/decisions/README.md": strings.Join([]string{
				"# ADRs",
				"",
				"![Architecture Diagram](../../assets/images/not-checked.png)",
				"",
				"| 0001 | [Init](0001-init.md) | Accepted | 2026-12-06 | - |",
			}, "\n"),
			"engineering/decisions/0001-init.md": "# ADR 0001\n",
		})

		errs, err := validateDocsSidebar(root)
		if err != nil {
			t.Fatalf("unexpected fatal error: %v", err)
		}
		if len(errs) != 0 {
			t.Fatalf("expected image links to be ignored, got: %v", errs)
		}
	})

	t.Run("dot-dot traversal outside docs root is rejected", func(t *testing.T) {
		parent := t.TempDir()
		outside := filepath.Join(parent, "secret.md")
		if err := os.WriteFile(outside, []byte("# Secret\n"), 0o600); err != nil {
			t.Fatalf("write outside file: %v", err)
		}

		root := filepath.Join(parent, "docs")
		writeDocsFixtureAt(t, root, map[string]string{
			"README.md":   "# Home\n",
			"_sidebar.md": "- [Home](/)\n- [Escape Sidebar](../secret.md)\n- [Decisions (ADRs)](/engineering/decisions/) <!-- adr -->\n",
			"engineering/decisions/README.md": strings.Join([]string{
				"| 0001 | [Init](0001-init.md) | Accepted | 2026-12-06 | - |",
				"[Escape Relative](../../../secret.md)",
				"[Escape Root](/../secret.md)",
			}, "\n"),
			"engineering/decisions/0001-init.md": "# ADR 0001\n",
		})

		errs, err := validateDocsSidebar(root)
		if err != nil {
			t.Fatalf("unexpected fatal error: %v", err)
		}
		assertContainsError(t, errs, "../secret.md")
		assertContainsError(t, errs, "../../../secret.md")
		assertContainsError(t, errs, "/../secret.md")
	})

	t.Run("dot-slash self-link expands trailing slash before clean", func(t *testing.T) {
		root := writeDocsFixture(t, map[string]string{
			"README.md":   "# Home\n",
			"_sidebar.md": "- [Home](/)\n- [Decisions (ADRs)](/engineering/decisions/) <!-- adr -->\n",
			"engineering/decisions/README.md": strings.Join([]string{
				"| 0001 | [Init](0001-init.md) | Accepted | 2026-12-06 | [ADR Index](./) |",
			}, "\n"),
			"engineering/decisions/0001-init.md": "# ADR 0001\n",
		})

		errs, err := validateDocsSidebar(root)
		if err != nil {
			t.Fatalf("unexpected fatal error: %v", err)
		}
		if len(errs) != 0 {
			t.Fatalf("expected ./ self-link to resolve to engineering/decisions/README.md, got: %v", errs)
		}
	})

	t.Run("directory index and root README cannot bypass sidebar for other directories", func(t *testing.T) {
		root := writeDocsFixture(t, map[string]string{
			"README.md":                          "# Home\n\n[Unlisted Guide](/guides/unlisted.md)\n",
			"_sidebar.md":                        "- [Home](/)\n- [Decisions (ADRs)](/engineering/decisions/) <!-- adr -->\n",
			"engineering/decisions/README.md":    "[ADR 0001](0001-init.md)\n[Cross Dir](../../guides/other.md)\n",
			"engineering/decisions/0001-init.md": "# ADR 0001\n",
			"guides/unlisted.md":                 "# Unlisted\n",
			"guides/other.md":                    "# Other\n",
		})

		errs, err := validateDocsSidebar(root)
		if err != nil {
			t.Fatalf("unexpected fatal error: %v", err)
		}
		assertContainsError(t, errs, "guides/unlisted.md")
		assertContainsError(t, errs, "guides/other.md")
	})
}

func writeDocsFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	writeDocsFixtureAt(t, root, files)
	return root
}

func writeDocsFixtureAt(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
}

func assertContainsError(t *testing.T, errs []string, substr string) {
	t.Helper()
	for _, msg := range errs {
		if strings.Contains(msg, substr) {
			return
		}
	}
	t.Errorf("expected an error containing %q, got: %v", substr, errs)
}
