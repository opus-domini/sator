package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/sator/internal/check"
)

func newAffectedCmd() *cobra.Command {
	var bases []string
	cmd := &cobra.Command{
		Use:   "affected --base <directory> [dir]",
		Short: "Find changed Go packages and the packages that import them",
		Long: "Compare two stable directories for one module. The head defaults to .\n" +
			"Detect non-test Go edits by path and contents, including renames and comments.\n" +
			"For each unchanged importer show one shortest path's first hop and tree.\n" +
			"Paths combine build variants. Tests, configuration and assets are outside the scan.\n" +
			"Use this list to plan a review. It cannot determine all tests to run.\n" +
			"No diagrams, Git commands, builds, network access or writes are needed.\n\n" +
			"EXIT CODES:\n" +
			"  0   Completed comparison, with or without changes\n" +
			"  1   Operational error\n" +
			"  64  Invalid arguments or flags",
		Example: "  sator affected --base ../before\n" +
			"  sator affected --base ../before ./orders --json",
		Args: atMostOneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			base, err := selectedBase(bases)
			if err != nil {
				return err
			}
			dir, err := moduleDir(args)
			if err != nil {
				return err
			}
			report, err := check.AffectedBy(cmd.Context(), base, dir)
			if err != nil {
				// A filesystem error can repeat a path with terminal controls.
				return errors.New(displayPath(strings.ToValidUTF8(err.Error(), "\uFFFD")))
			}
			if asJSON(cmd) {
				return writeJSON(cmd.OutOrStdout(), report)
			}
			return printAffected(cmd.OutOrStdout(), report, base, dir)
		},
	}
	addBaseFlag(cmd, &bases)
	return cmd
}

func printAffected(out io.Writer, r check.Affected, base, dir string) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · production Go changes\n", r.Module)
	fmt.Fprintf(&b, "  base %s → head %s\n", displayPath(base), displayPath(dir))
	if len(r.Changed) == 0 {
		b.WriteString("  No production Go source changes.\n")
	} else {
		fmt.Fprintf(&b, "  %s · %s\n", counted(len(r.Changed), "changed package"), counted(len(r.Importers), "unchanged importer"))
		for _, p := range r.Changed {
			fmt.Fprintf(&b, "    %-8s  %s  %q", p.Status, p.Path, p.Files[0].Path)
			if len(p.Files) > 1 {
				fmt.Fprintf(&b, " (+%d more)", len(p.Files)-1)
			}
			b.WriteByte('\n')
		}
	}
	for _, w := range r.Importers {
		fmt.Fprintf(&b, "    %s  %s  %s → %s  %s:%d", w.Tree, counted(w.Distance, "hop"), w.From, w.To, displayPath(w.Path), w.Line)
		if w.Distance > 1 {
			fmt.Fprintf(&b, "  · reaches %s", w.Target)
		}
		b.WriteByte('\n')
	}
	if len(r.BaseUnresolved) > 0 {
		fmt.Fprintf(&b, "  Base targets without scanned source: %s\n", strings.Join(r.BaseUnresolved, ", "))
	}
	if len(r.HeadUnresolved) > 0 {
		fmt.Fprintf(&b, "  Head targets without scanned source: %s\n", strings.Join(r.HeadUnresolved, ", "))
	}
	b.WriteString("  Declared imports across build variants. Tests, configuration and assets are outside this scan.\n")
	_, err := io.WriteString(out, b.String())
	return err
}
