// Package cli builds the sator Cobra command tree, formats human and JSON
// output, and maps errors to stable process exit codes.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/sator/internal/spec"
	"github.com/opus-domini/sator/pkg/sator"
)

const (
	exitOK             = 0
	exitGeneric        = 1
	exitUsage          = 64
	errCodeUsage       = "usage_error"
	errCodeOperational = "operational_error"
)

const (
	groupCore       = "core"
	groupAdditional = "additional"
)

type runtimeDeps struct {
	stdinIsTTY  func() bool
	stdoutIsTTY func() bool
}

func defaultDeps() runtimeDeps {
	return runtimeDeps{
		stdinIsTTY:  func() bool { return isCharDevice(os.Stdin) },
		stdoutIsTTY: func() bool { return isCharDevice(os.Stdout) },
	}
}

func isCharDevice(f *os.File) bool {
	if f == nil {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// ExitCode maps an error to its stable process exit code.
func ExitCode(err error) int {
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, sator.ErrUsage):
		return exitUsage
	case strings.Contains(err.Error(), "unknown command"):
		return exitUsage
	default:
		return exitGeneric
	}
}

// Execute runs the root command against standard process streams.
func Execute(ctx context.Context) int {
	return execute(ctx, os.Stdin, os.Stdout, os.Stderr, os.Args[1:], defaultDeps())
}

type cliErrorDetail struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	ExitCode int    `json:"exit_code"`
	Hint     string `json:"hint,omitempty"`
}

type cliErrorEnvelope struct {
	OK    bool           `json:"ok"`
	Error cliErrorDetail `json:"error"`
}

func execute(ctx context.Context, stdin io.Reader, stdout, stderr io.Writer, args []string, deps runtimeDeps) int {
	if deps.stdinIsTTY == nil {
		deps.stdinIsTTY = func() bool { return false }
	}
	if deps.stdoutIsTTY == nil {
		deps.stdoutIsTTY = func() bool { return false }
	}
	root := newRoot(deps)
	root.SetIn(stdin)
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(normalizeArgs(args))

	if err := root.ExecuteContext(ctx); err != nil {
		code := ExitCode(err)
		errCode, hint := errorCodeAndHint(err, args)
		if wantsJSON(args) {
			_ = writeJSON(stdout, cliErrorEnvelope{
				OK: false,
				Error: cliErrorDetail{
					Code:     errCode,
					Message:  err.Error(),
					ExitCode: code,
					Hint:     hint,
				},
			})
		} else {
			_, _ = fmt.Fprintf(stderr, "Error: %v\n", err)
			if hint != "" {
				_, _ = fmt.Fprintf(stderr, "Hint: %s\n", hint)
			}
		}
		return code
	}
	return exitOK
}

func wantsJSON(args []string) bool {
	enabled := false
	for _, arg := range args {
		if arg == "--" {
			break
		}
		switch arg {
		case "--json", "--json=true":
			enabled = true
		case "--json=false":
			enabled = false
		}
	}
	return enabled
}

func errorCodeAndHint(err error, args []string) (code, hint string) {
	if ExitCode(err) == exitUsage {
		return errCodeUsage, fmt.Sprintf("Run %q for valid arguments and flags", helpCommandForArgs(args))
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "is not empty"):
		return errCodeOperational, "Choose an empty --dir or pass --force to overwrite"
	case strings.Contains(msg, "is not a directory"):
		return errCodeOperational, "Pass a repository directory path instead of a file"
	default:
		return errCodeOperational, ""
	}
}

func helpCommandForArgs(args []string) string {
	if len(args) > 0 {
		switch args[0] {
		case "new", "version", "completion":
			return "sator " + args[0] + " --help"
		}
	}
	return "sator --help"
}

func newRoot(deps runtimeDeps) *cobra.Command {
	root := &cobra.Command{
		Use:           "sator",
		Short:         "Create runnable projects from tested starters",
		Long:          "Sator generates Go projects and TypeScript services. Use --with-faber to adopt the engineering workflow after generation.",
		Example:       "  sator new orders --api --storage\n  sator new pulse --stack typescript --dry-run --json",
		Version:       versionText(),
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.SetVersionTemplate("sator version {{.Version}}\n")
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return fmt.Errorf("%w: invalid flag for %q: %w", sator.ErrUsage, cmd.CommandPath(), err)
	})

	root.AddGroup(
		&cobra.Group{ID: groupCore, Title: "CORE COMMANDS"},
		&cobra.Group{ID: groupAdditional, Title: "ADDITIONAL COMMANDS"},
	)
	root.SetHelpCommandGroupID(groupAdditional)
	root.SetCompletionCommandGroupID(groupAdditional)
	applyHelpStyle(root)

	addGrouped(root, groupCore, newNewCmd(deps.stdinIsTTY, deps.stdoutIsTTY))
	addGrouped(root, groupAdditional, newVersionCmd(), newCompletionCmd())
	return root
}

func addGrouped(root *cobra.Command, groupID string, cmds ...*cobra.Command) {
	for _, cmd := range cmds {
		cmd.GroupID = groupID
		root.AddCommand(cmd)
	}
}

func normalizeArgs(args []string) []string {
	if len(args) == 0 {
		return args
	}
	if args[0] != "new" {
		return args
	}
	out := make([]string, len(args))
	copy(out, args)
	for i := 1; i < len(out); i++ {
		if out[i] == "--" {
			break
		}
		if out[i] == "--storage" && shouldDefaultBareStorage(out, i) {
			out[i] = "--storage=" + string(spec.StorageSQLite)
		}
	}
	return out
}

func shouldDefaultBareStorage(args []string, idx int) bool {
	if idx+1 == len(args) {
		return true
	}
	next := args[idx+1]
	return strings.HasPrefix(next, "-")
}

func writeJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func atMostOneArg(cmd *cobra.Command, args []string) error {
	if len(args) > 1 {
		return fmt.Errorf("%w: %s accepts at most 1 argument(s), got %d", sator.ErrUsage, cmd.CommandPath(), len(args))
	}
	return nil
}

func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("%w: %s accepts no positional arguments", sator.ErrUsage, cmd.CommandPath())
	}
	return nil
}

type langFlagInputs struct {
	lang          string
	langSet       bool
	docsLang      string
	docsLangSet   bool
	specsLang     string
	specsLangSet  bool
	defaultToBase bool
}

func resolveLanguageFlags(in langFlagInputs) (docsLang, specsLang string, err error) {
	if in.langSet {
		norm := spec.NormalizeLang(in.lang)
		if err := spec.ValidateLang(norm); err != nil {
			return "", "", err
		}
		in.lang = norm
	}

	envLang := strings.TrimSpace(os.Getenv("SATOR_LANG"))
	envDocsLang := strings.TrimSpace(os.Getenv("SATOR_DOCS_LANG"))
	envSpecsLang := strings.TrimSpace(os.Getenv("SATOR_SPECS_LANG"))

	docsLang, err = resolveAxisLang(in.docsLang, in.docsLangSet, envDocsLang, in.lang, in.langSet, envLang, in.defaultToBase)
	if err != nil {
		return "", "", err
	}
	specsLang, err = resolveAxisLang(in.specsLang, in.specsLangSet, envSpecsLang, in.lang, in.langSet, envLang, in.defaultToBase)
	if err != nil {
		return "", "", err
	}
	return docsLang, specsLang, nil
}

func resolveAxisLang(flagVal string, flagSet bool, envSpecific, langFlag string, langSet bool, envGeneral string, defaultToBase bool) (string, error) {
	var raw string
	switch {
	case flagSet:
		raw = flagVal
	case envSpecific != "":
		raw = envSpecific
	case langSet:
		raw = langFlag
	case envGeneral != "":
		raw = envGeneral
	default:
		if defaultToBase {
			return spec.DefaultLang, nil
		}
		return "", nil
	}
	norm := spec.NormalizeLang(raw)
	if err := spec.ValidateLang(norm); err != nil {
		return "", err
	}
	return norm, nil
}

func formatLanguages(docsLang, specsLang string) string {
	if docsLang == specsLang {
		return docsLang
	}
	return fmt.Sprintf("docs=%s, specs=%s", docsLang, specsLang)
}
