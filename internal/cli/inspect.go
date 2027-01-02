package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/sator/internal/check"
	"github.com/opus-domini/sator/pkg/sator"
)

func newInspectCmd() *cobra.Command {
	var pages []string
	cmd := &cobra.Command{
		Use:   "inspect [dir]",
		Short: "List Go packages and see which direct imports a page shows",
		Long: "Discover packages in one Go module (default .), even without a diagram.\n" +
			"Count direct module imports and importers across non-test build variants.\n" +
			"Shown counts distinct imports also drawn on the overview or the selected page.\n" +
			"A summary may omit imports. Use sator check to enforce claims.\n" +
			"Inspection runs offline, reads the whole module within limits and writes nothing.\n\n" +
			"EXIT CODES:\n" +
			"  0   Completed inventory, including findings or no default diagram\n" +
			"  1   Incomplete evidence, missing requested coverage or operational error\n" +
			"  64  Invalid arguments or flags",
		Example: "  sator inspect\n" +
			"  sator inspect ./orders --json\n" +
			"  sator inspect --page docs/architecture/api.md",
		Args: atMostOneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			page, err := selectedPage(pages)
			if err != nil {
				return err
			}
			dir, err := moduleDir(args)
			if err != nil {
				return err
			}
			report, err := check.Inspect(cmd.Context(), dir, page)
			if errors.Is(err, check.ErrInvalidPage) {
				return fmt.Errorf("%w: %w", sator.ErrUsage, err)
			}
			if err != nil {
				return err
			}
			if asJSON(cmd) {
				err = writeJSON(cmd.OutOrStdout(), report)
			} else {
				err = printInspection(cmd.OutOrStdout(), report, page != "")
			}
			if err != nil {
				return err
			}
			if report.Coverage == check.Incomplete || (page != "" && report.Coverage == check.NoCoverage) {
				return errCheckReported
			}
			return nil
		},
	}
	addPageFlag(cmd, &pages, "Inspect and require coverage on this module-relative .md `path`")
	return cmd
}

func printInspection(out io.Writer, r check.Inspection, named bool) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · declared Go imports\n", r.Module)
	fmt.Fprintf(&b, "  %s · %s", counted(r.Packages, "package"), counted(r.Imports, "direct import"))
	if r.Shown == nil {
		b.WriteString(" · diagram coverage unknown (–)\n")
	} else {
		fmt.Fprintf(&b, " · %d shown on this page\n", *r.Shown)
	}
	writeSnapshot(&b, r.Page, r.Snapshot)
	writeIssues(&b, "page", r.Findings)
	b.WriteString("\n  Imports  Importers  Shown  Package\n")
	var target check.PackageCounts
	for _, row := range r.Sources {
		shown := "–"
		if row.Shown != nil {
			shown = strconv.Itoa(*row.Shown)
		}
		fmt.Fprintf(&b, "  %7d  %9d  %5s  %s\n", row.Imports, row.Importers, shown, row.Path)
		if row.Importers > target.Importers {
			target = row
		}
	}
	pageFlag := ""
	if named {
		pageFlag = " --page " + r.Page
	}
	b.WriteString("\n  From the module root\n")
	if src := r.PreviewSource(); src != "" {
		fmt.Fprintf(&b, "    Preview a map     sator map --from %s%s\n", src, pageFlag)
	} else {
		b.WriteString("    See a small map   sator check --help\n")
	}
	if target.Importers > 0 {
		fmt.Fprintf(&b, "    Trace importers   sator impact %s\n", target.Path)
	}
	if r.Coverage != check.NoCoverage {
		fmt.Fprintf(&b, "    Check claims      sator check --only go.direct-import%s\n", pageFlag)
	}
	_, err := io.WriteString(out, b.String())
	return err
}
