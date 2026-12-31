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

func newCheckCmd() *cobra.Command {
	var only []string
	cmd := &cobra.Command{
		Use:   "check [dir]",
		Short: "Review documented Go imports and the local Go toolchain pin",
		Long: "Check direct imports in docs/architecture/overview.md against Go source.\n" +
			"Compare the exact Go pin in mise.toml with the go.mod minimum.\n" +
			"Select one module root (default .). Inspection is read-only and offline.\n" +
			"Each check reports its own coverage. No project tools are required.\n" +
			"Use --only to require evidence from a single check. Other inputs are skipped.\n\n" +
			"EXIT CODES:\n" +
			"  0   At least one checked claim, no findings or incomplete checks\n" +
			"  1   Findings, incomplete review, no coverage or operational error\n" +
			"  64  Invalid arguments or flags",
		Example: "  sator check\n  sator check ./orders --json\n  sator check --only go.direct-import ./orders",
		Args:    atMostOneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCheck(cmd, args, only)
		},
	}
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

func runCheck(cmd *cobra.Command, args, only []string) error {
	var selected string
	if len(only) > 0 {
		if len(only) != 1 || only[0] == "" {
			return errOnly
		}
		selected = only[0]
	}
	dir := "."
	if len(args) == 1 {
		dir = args[0]
		if strings.TrimSpace(dir) == "" {
			return fmt.Errorf("%w: expected a nonempty module directory", sator.ErrUsage)
		}
	}
	report, err := check.Run(cmd.Context(), dir, selected)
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
	fmt.Fprintf(&b, "%s · %s\n", report.Module, strings.ReplaceAll(report.Status, "_", " "))
	for _, result := range report.Checks {
		noun := "findings"
		if len(result.Findings) == 1 {
			noun = "finding"
		}
		status := strings.ReplaceAll(result.Status, "_", " ")
		fmt.Fprintf(&b, "  %s · %s · %d checked · %d %s\n", result.ID, status, result.Checked, len(result.Findings), noun)
		for _, finding := range result.Findings {
			fmt.Fprintf(&b, "    %s:%d  %s\n      %s\n", finding.Path, finding.Line, finding.Message, finding.Hint)
		}
		for _, gap := range result.Gaps {
			location := gap.Path
			if strings.IndexFunc(location, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
				location = strconv.QuoteToASCII(location)
			}
			if gap.Line > 0 {
				location += ":" + strconv.Itoa(gap.Line)
			}
			fmt.Fprintf(&b, "    %s  %s\n", location, gap.Message)
		}
	}
	_, err := io.WriteString(out, b.String())
	return err
}
