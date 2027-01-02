package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/sator/internal/check"
	"github.com/opus-domini/sator/pkg/sator"
)

func newReviewCmd() *cobra.Command {
	var bases, pages, exact []string
	cmd := &cobra.Command{
		Use:   "review --base <directory> [dir]",
		Short: "Compare Go imports and diagram findings between two directories",
		Long: "Compare stable copies of the same Go module. The head defaults to .\n" +
			"Give --base a directory. Sator never runs Git, builds code or edits files.\n" +
			"Changes cover direct module imports in non-test files across build variants.\n" +
			"Each change describes the other tree (base for +, head for −).\n" +
			"Use sator why with --base for the full declared path.\n" +
			"The overview is optional. Losing a previously checked diagram prevents comparison.\n" +
			"--page and --exact require coverage in the head. Use --json for inherited details.\n\n" +
			"EXIT CODES:\n" +
			"  0   No new contradictions, even if imports changed or older findings remain\n" +
			"  1   New contradictions, incomplete evidence or operational error\n" +
			"  64  Invalid arguments or flags",
		Example: "  sator review --base ../before\n" +
			"  sator review --base ../before ./after --json\n" +
			"  sator review --base ../before --page docs/architecture/api.md --exact internal/api",
		Args: atMostOneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, err := selectedBase(bases)
			if err != nil {
				return err
			}
			page, err := selectedPage(pages)
			if err != nil {
				return err
			}
			dir, err := moduleDir(args)
			if err != nil {
				return err
			}
			report, err := check.Compare(cmd.Context(), base, dir, check.Options{Page: page, Exact: exact})
			if errors.Is(err, check.ErrInvalidPackages) {
				return fmt.Errorf("%w: --exact: %w", sator.ErrUsage, err)
			}
			if errors.Is(err, check.ErrInvalidPage) {
				return fmt.Errorf("%w: %w", sator.ErrUsage, err)
			}
			if err != nil {
				return err
			}
			if asJSON(cmd) {
				err = writeJSON(cmd.OutOrStdout(), report)
			} else {
				err = printReview(cmd.OutOrStdout(), report, base, dir)
			}
			if err != nil {
				return err
			}
			if report.Status != check.NoRegressions {
				return errCheckReported
			}
			return nil
		},
	}
	addBaseFlag(cmd, &bases)
	addPageFlag(cmd, &pages, "Require this module-relative .md `path` in the head")
	cmd.Flags().StringArrayVar(&exact, "exact", nil, "Require complete outgoing imports for this package (repeatable, . for root)")
	return cmd
}

func addBaseFlag(cmd *cobra.Command, bases *[]string) {
	cmd.Flags().Func("base", "Base module `directory` to compare against", func(value string) error {
		*bases = append(*bases, value)
		return nil
	})
	_ = cmd.MarkFlagDirname("base")
}

func selectedBase(bases []string) (string, error) {
	if len(bases) != 1 || strings.TrimSpace(bases[0]) == "" {
		return "", fmt.Errorf("%w: pass --base once with a module directory", sator.ErrUsage)
	}
	return bases[0], nil
}

func printReview(out io.Writer, r check.Review, base, dir string) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %s\n", r.Module, strings.ReplaceAll(r.Status, "_", " "))
	fmt.Fprintf(&b, "  base %s → head %s\n", displayPath(base), displayPath(dir))
	fmt.Fprintf(&b, "  %d → %d packages · %d → %d direct imports\n", r.Base.Packages, r.Head.Packages, r.Base.Imports, r.Head.Imports)
	for _, e := range r.Added {
		writeChange(&b, "+", "base", e)
	}
	for _, e := range r.Removed {
		writeChange(&b, "−", "head", e)
	}
	fmt.Fprintf(&b, "\n  %s", r.Page)
	if len(r.Exact) > 0 {
		fmt.Fprintf(&b, " · exact: %s", strings.Join(r.Exact, ", "))
	}
	b.WriteByte('\n')
	writeSnapshot(&b, "base", r.Base)
	writeSnapshot(&b, "head", r.Head)
	switch {
	case r.Status == check.Incomplete:
		b.WriteString("  Cannot classify diagram changes. Check the evidence on both sides.\n")
	case r.Head.Coverage == check.NoCoverage:
		b.WriteString("  Imports only. No diagram checked.\n")
	default:
		fmt.Fprintf(&b, "  %d new · %d inherited · %d resolved · %d withdrawn\n", len(r.New), len(r.Inherited), len(r.Resolved), len(r.Withdrawn))
		writeIssues(&b, "new", r.New)
		writeIssues(&b, "resolved", r.Resolved)
		for _, e := range r.Withdrawn {
			writeImport(&b, "withdrawn", e)
		}
		if len(r.Inherited) > 0 {
			b.WriteString("  Use --json for inherited findings.\n")
		}
	}
	_, err := io.WriteString(out, b.String())
	return err
}

func writeChange(b *strings.Builder, sign, other string, c check.Change) {
	fmt.Fprintf(b, "    %s  %s → %s  %s:%d  · %s ", sign, c.From, c.To, displayPath(c.Path), c.Line, other)
	switch c.Other.Status {
	case "indirect":
		fmt.Fprintf(b, "indirect via %s (%d hops)", c.Other.Via, c.Other.Distance)
	case "absent":
		fmt.Fprintf(b, "absent (%s)", strings.Join(c.Other.Absent, ", "))
	case "self":
		b.WriteString("same package")
	case "no_path":
		b.WriteString("no path")
	}
	b.WriteByte('\n')
}

func writeSnapshot(b *strings.Builder, label string, s check.Snapshot) {
	fmt.Fprintf(b, "  %s · %s · %d checked\n", label, strings.ReplaceAll(s.Coverage, "_", " "), s.Checked)
	if len(s.Unresolved) > 0 {
		fmt.Fprintf(b, "    Targets without scanned source: %s\n", strings.Join(s.Unresolved, ", "))
	}
	for _, gap := range s.Gaps {
		fmt.Fprintf(b, "    %s", displayPath(gap.Path))
		if gap.Line > 0 {
			fmt.Fprintf(b, ":%d", gap.Line)
		}
		fmt.Fprintf(b, "  %s\n", gap.Message)
	}
	writeIssues(b, "unclassified", s.Unclassified)
}

func writeIssues(b *strings.Builder, label string, issues []check.Issue) {
	for _, issue := range issues {
		writeImport(b, label+" "+strings.ReplaceAll(issue.Kind, "_", " "), issue.Import)
	}
}

func writeImport(b *strings.Builder, label string, e check.Import) {
	fmt.Fprintf(b, "    %s  %s → %s  %s:%d\n", label, e.From, e.To, displayPath(e.Path), e.Line)
}
