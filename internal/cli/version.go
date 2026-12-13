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
	var asJSON bool
	cmd := &cobra.Command{
		Use:     "version",
		Short:   "Print Sator build information",
		Example: "  sator version\n  sator version --json",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), versionOutput{
					Version:   sator.Version(),
					Commit:    sator.Commit(),
					GoVersion: runtime.Version(),
				})
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "sator version %s\n", versionText())
			return err
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Emit version metadata as JSON")
	return cmd
}

func versionText() string {
	if commit := sator.Commit(); commit != "" {
		return fmt.Sprintf("%s (commit %s)", sator.Version(), commit)
	}
	return sator.Version()
}
