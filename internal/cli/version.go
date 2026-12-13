package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/opus-domini/sator/pkg/sator"
)

type versionOutput struct {
	Version   string `json:"version"`
	Commit    string `json:"commit,omitempty"`
	GoVersion string `json:"go_version"`
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print Sator build information",
		Long: "Print the Sator release version, commit, and Go toolchain.\n" +
			"Pass --json for machine-readable build metadata.\n\n" +
			"EXIT CODES:\n" +
			"  0   Version printed\n" +
			"  64  Unexpected arguments or flags",
		Example: "  sator version\n  sator version --json",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return printVersion(cmd)
		},
	}
}

func printVersion(cmd *cobra.Command) error {
	if asJSON(cmd) {
		return writeJSON(cmd.OutOrStdout(), versionOutput{
			Version:   sator.Version(),
			Commit:    sator.Commit(),
			GoVersion: runtime.Version(),
		})
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "sator version %s\n", versionText())
	return err
}

func versionText() string {
	if commit := sator.Commit(); commit != "" {
		return fmt.Sprintf("%s (commit %s)", sator.Version(), commit)
	}
	return sator.Version()
}
