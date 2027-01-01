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

const pathScope = "Use module-relative package paths or . for the root. The directory defaults to .\n" +
	"Follow declared imports in this module's non-test files across build variants.\n" +
	"A path does not prove a runtime call. No diagram, Git or build tools are needed.\n\n" +
	"EXIT CODES:\n" +
	"  0   Query answered, including an empty result\n" +
	"  1   Unavailable packages or failed inspection\n" +
	"  64  Invalid arguments or flags"

func newWhyCmd() *cobra.Command {
	var bases []string
	cmd := &cobra.Command{
		Use:   "why <from> <to> [dir]",
		Short: "Explain a shortest Go import path between two packages",
		Long: "Show one shortest path with a source location for every import.\n" +
			"Use --base to compare two directories. At least one must contain both packages.\n" +
			"A missing endpoint is distinct from two packages with no path between them.\n" + pathScope,
		Example: "  sator why cmd/orders internal/ledger\n" +
			"  sator why cmd/orders internal/ledger ./orders --base ../before --json",
		Args:              packageArgs(2),
		ValidArgsFunction: cobra.FixedCompletions(nil, cobra.ShellCompDirectiveFilterDirs),
		RunE: func(cmd *cobra.Command, args []string) error {
			q := check.PathQuery{From: args[0], To: args[1]}
			dir, err := moduleDir(args[2:])
			if err != nil {
				return err
			}
			if len(bases) > 0 {
				q.Base, err = selectedBase(bases)
				if err != nil {
					return err
				}
			}
			report, err := check.Why(cmd.Context(), dir, q)
			if errors.Is(err, check.ErrInvalidPackages) {
				return fmt.Errorf("%w: name two distinct module-relative package paths or . for the root", sator.ErrUsage)
			}
			if err != nil {
				return err
			}
			if asJSON(cmd) {
				return writeJSON(cmd.OutOrStdout(), report)
			}
			return printExplanation(cmd.OutOrStdout(), report, q.Base, dir)
		},
	}
	addBaseFlag(cmd, &bases)
	return cmd
}

func newImpactCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "impact <package> [dir]",
		Short: "List direct and indirect Go importers of a package",
		Long: "List each importer once, nearest first, with the number of imports to the target.\n" +
			"Each row shows the first import on one shortest path to the target.\n" + pathScope,
		Example: "  sator impact internal/ledger\n" +
			"  sator impact internal/health ./orders --json",
		Args:              packageArgs(1),
		ValidArgsFunction: cobra.FixedCompletions(nil, cobra.ShellCompDirectiveFilterDirs),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := moduleDir(args[1:])
			if err != nil {
				return err
			}
			report, err := check.ImpactOf(cmd.Context(), dir, args[0])
			if errors.Is(err, check.ErrInvalidPackages) {
				return fmt.Errorf("%w: name a module-relative package path or . for the root", sator.ErrUsage)
			}
			if err != nil {
				return err
			}
			if asJSON(cmd) {
				return writeJSON(cmd.OutOrStdout(), report)
			}
			return printImpact(cmd.OutOrStdout(), report)
		},
	}
}

func packageArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) < n || len(args) > n+1 {
			return fmt.Errorf("%w: expected %s", sator.ErrUsage, cmd.UseLine())
		}
		return nil
	}
}

func printExplanation(out io.Writer, r check.Explanation, base, dir string) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %s to %s · declared Go imports\n", r.Module, r.From, r.To)
	if r.Base != nil {
		writeRoute(&b, "base", base, *r.Base)
	}
	writeRoute(&b, "head", dir, r.Head)
	_, err := io.WriteString(out, b.String())
	return err
}

func writeRoute(b *strings.Builder, label, dir string, r check.Route) {
	fmt.Fprintf(b, "  %s %s · %s", label, displayPath(dir), strings.ReplaceAll(r.Status, "_", " "))
	if len(r.Absent) > 0 {
		fmt.Fprintf(b, " (%s)", strings.Join(r.Absent, ", "))
	}
	b.WriteByte('\n')
	for i, step := range r.Steps {
		writeImport(b, strconv.Itoa(i+1), step)
	}
}

func printImpact(out io.Writer, r check.Impact) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · importers of %s · declared Go imports\n", r.Module, r.Package)
	fmt.Fprintf(&b, "  %d direct · %d indirect\n", r.Direct, r.Indirect)
	for _, hop := range r.Importers {
		unit := " hops"
		if hop.Distance == 1 {
			unit = " hop"
		}
		writeImport(&b, strconv.Itoa(hop.Distance)+unit, hop.Import)
	}
	_, err := io.WriteString(out, b.String())
	return err
}
