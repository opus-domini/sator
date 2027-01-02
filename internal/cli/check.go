package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/opus-domini/sator/internal/check"
	"github.com/opus-domini/sator/pkg/sator"
)

// A completed check already wrote its report. A second error envelope would
// break consumers that read one JSON document from stdout.
var errCheckReported = errors.New("check reported an outstanding issue")

var errOnly = fmt.Errorf("%w: --only expects one check ID (%s or %s)", sator.ErrUsage, check.DirectImportID, check.ToolchainID)

const exampleImportMap = "~~~mermaid\n" +
	"flowchart TB\n" +
	"  accTitle: Go imports\n" +
	"  accDescr: The orders command imports the CLI package.\n" +
	"  CMD([\"cmd/orders\"])\n" +
	"  CLI(\"cli\")\n" +
	"  CMD --> CLI\n" +
	"~~~\n" +
	"\n" +
	"Other packages below `cmd/orders` live under `internal/`.\n" +
	"Solid arrows represent direct Go package imports."

func newCheckCmd() *cobra.Command {
	var only, exact, pages []string
	cmd := &cobra.Command{
		Use:   "check [dir]",
		Short: "Review documented Go imports and the local Go toolchain pin",
		Long: "Check direct imports in docs/architecture/overview.md against Go source.\n" +
			"Compare the exact Go pin in mise.toml with the go.mod minimum.\n" +
			"Select one module root (default .). Inspection is read-only and offline.\n" +
			"Each check reports its own coverage. No project tools are required.\n" +
			"Use --only to require evidence from a single check. Other inputs are skipped.\n" +
			"Use --page to require one module-relative Markdown page instead of the overview.\n" +
			"If the diagram title includes a page path, it must match the selected page.\n" +
			"This checks only that import page. A missing page fails the review.\n" +
			"Use --exact to check all arrows and require complete outgoing module imports\n" +
			"from each named package. This runs only the Go import check.\n" +
			"A combined review can pass with just the pin or just the map. Read both rows.\n\n" +
			"PREVIEW YOUR OWN SOURCE\n" +
			"Run sator inspect to list packages and see which imports the overview shows.\n" +
			"Run sator map --from internal/cli to preview imports before copying a map.\n\n" +
			"START WITH ONE ARROW\n" +
			"If cmd/orders imports internal/cli, copy this block and its legend into\n" +
			"docs/architecture/overview.md. Adapt both paths and the description.\n\n" +
			exampleImportMap + "\n\n" +
			"EXIT CODES:\n" +
			"  0   At least one checked claim, no findings or incomplete checks\n" +
			"  1   Findings, incomplete review, no coverage or operational error\n" +
			"  64  Invalid arguments or flags",
		Example: "  sator check\n  sator check ./orders --json\n  sator check --only go.direct-import ./orders\n  sator check ./orders --exact internal/api\n" +
			"  sator check --page docs/architecture/api.md --exact internal/api",
		Args: atMostOneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCheck(cmd, args, only, exact, pages)
		},
	}
	addPageFlag(cmd, &pages, "Check only this module-relative .md `path` for Go imports")
	cmd.Flags().StringArrayVar(&exact, "exact", nil, "Require all module imports from this package (repeatable, . for root)")
	// An array flag would offer another --only. Validate the count at
	// execution time because Cobra can parse flags twice during completion.
	cmd.Flags().Func("only", "Run just one `id` ("+check.DirectImportID+" or "+check.ToolchainID+")", func(id string) error {
		only = append(only, id)
		return nil
	})
	_ = cmd.RegisterFlagCompletionFunc("only", cobra.FixedCompletions(
		[]string{check.DirectImportID, check.ToolchainID}, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

func addPageFlag(cmd *cobra.Command, pages *[]string, usage string) {
	cmd.Flags().Func("page", usage, func(value string) error {
		*pages = append(*pages, value)
		return nil
	})
	_ = cmd.MarkFlagFilename("page", "md")
}

func selectedPage(pages []string) (string, error) {
	if len(pages) == 0 {
		return "", nil
	}
	if len(pages) != 1 || pages[0] == "" {
		return "", fmt.Errorf("%w: pass --page once with a module-relative .md path", sator.ErrUsage)
	}
	return pages[0], nil
}

func runCheck(cmd *cobra.Command, args, only, exact, pages []string) error {
	var selected string
	if len(only) > 0 {
		if len(only) != 1 || only[0] == "" {
			return errOnly
		}
		selected = only[0]
	}
	page, err := selectedPage(pages)
	if err != nil {
		return err
	}
	dir, err := moduleDir(args)
	if err != nil {
		return err
	}
	report, err := check.Run(cmd.Context(), dir, check.Options{Only: selected, Exact: exact, Page: page})
	if errors.Is(err, check.ErrInvalidPackages) {
		return fmt.Errorf("%w: --exact: %w", sator.ErrUsage, err)
	}
	if errors.Is(err, check.ErrImportConflict) || errors.Is(err, check.ErrInvalidPage) {
		return fmt.Errorf("%w: %w", sator.ErrUsage, err)
	}
	if errors.Is(err, check.ErrUnknownCheck) {
		return errOnly
	}
	if err != nil {
		return err
	}
	if asJSON(cmd) {
		err = writeJSON(cmd.OutOrStdout(), report)
	} else {
		err = printCheck(cmd.OutOrStdout(), report)
	}
	if err != nil {
		return err
	}
	if report.Status != check.Clean {
		return errCheckReported
	}
	return nil
}

func printCheck(out io.Writer, report check.Report) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %s", report.Module, strings.ReplaceAll(report.Status, "_", " "))
	if report.Status == check.Clean && len(report.Checks) > 1 {
		var covered []string
		for _, result := range report.Checks {
			if result.Checked > 0 {
				covered = append(covered, result.ID)
			}
		}
		if len(covered) == 1 {
			fmt.Fprintf(&b, " · %s only", covered[0])
		}
	}
	b.WriteByte('\n')
	for _, result := range report.Checks {
		status := strings.ReplaceAll(result.Status, "_", " ")
		fmt.Fprintf(&b, "  %s · %s · %d checked · %s\n", result.ID, status, result.Checked, counted(len(result.Findings), "finding"))
		if result.Page != "" {
			fmt.Fprintf(&b, "    Import page: %s\n", result.Page)
		}
		if len(result.Exact) > 0 {
			fmt.Fprintf(&b, "    Exact outgoing imports: %s\n", strings.Join(result.Exact, ", "))
		}
		for _, finding := range result.Findings {
			fmt.Fprintf(&b, "    %s:%d  %s\n      %s\n", displayPath(finding.Path), finding.Line, finding.Message, finding.Hint)
		}
		for _, gap := range result.Gaps {
			location := displayPath(gap.Path)
			if gap.Line > 0 {
				location += ":" + strconv.Itoa(gap.Line)
			}
			fmt.Fprintf(&b, "    %s  %s\n", location, gap.Message)
		}
		if result.ID == check.DirectImportID && result.Status == check.NoCoverage {
			writeMapHint(&b, result)
		}
	}
	_, err := io.WriteString(out, b.String())
	return err
}

func writeMapHint(b *strings.Builder, result check.Result) {
	if len(result.Exact) == 0 {
		b.WriteString("    To find packages, run 'sator inspect")
	} else {
		b.WriteString("    Try 'sator map")
	}
	for _, dir := range result.Exact {
		fmt.Fprintf(b, " --from %s", dir)
	}
	if result.Page != "" {
		fmt.Fprintf(b, " --page %s", result.Page)
	}
	b.WriteString("' from the module root.\n")
	if len(result.Exact) == 0 {
		b.WriteString("    See 'sator check --help' for a one-arrow import map.\n")
	}
}

func counted(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return strconv.Itoa(n) + " " + noun
}

func displayPath(name string) string {
	if strings.IndexFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return strconv.QuoteToASCII(name)
	}
	return name
}
