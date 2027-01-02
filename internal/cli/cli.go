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

	"github.com/opus-domini/sator/internal/scaffold"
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
	root.SetArgs(outputFlagsFirst(root, normalizeArgs(args)))

	if command, err := root.ExecuteContextC(ctx); err != nil {
		if errors.Is(err, errCheckReported) {
			return exitGeneric
		}
		code := ExitCode(err)
		errCode, hint := errorCodeAndHint(err, command)
		if asJSON(root) {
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

// Parse the output flag before other flags so even an early parser error has
// the requested format. Cobra remains the sole parser for boolean values.
func outputFlagsFirst(root *cobra.Command, args []string) []string {
	// Only the selected command can consume "--json" as a flag value.
	// For example, --dir takes a value on new and is an error on check.
	cmd, _, _ := root.Find(args)
	var flags, rest []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		if isOutputFlag(arg) {
			flags = append(flags, arg)
			continue
		}
		takes := takesValue(cmd, arg) && i+1 < len(args)
		// Inspection commands require --name=--literal or a path like ./--dir.
		// Keep adjacent options separate. New also accepts free-form flag values.
		if takes && cmd.Name() != "new" && strings.HasPrefix(args[i+1], "--") {
			rest = append(rest, arg+"=")
			continue
		}
		rest = append(rest, arg)
		if takes {
			i++
			rest = append(rest, args[i])
		}
	}
	return append(flags, rest...)
}

func isOutputFlag(arg string) bool {
	return arg == "--json" || strings.HasPrefix(arg, "--json=")
}

// takesValue reports whether this command declares arg as a flag that consumes
// the next argument, so a value spelled --json is never read as the flag.
func takesValue(cmd *cobra.Command, arg string) bool {
	local, inherited := cmd.Flags(), cmd.PersistentFlags()
	if name, ok := strings.CutPrefix(arg, "--"); ok {
		if f := local.Lookup(name); f != nil && f.NoOptDefVal == "" {
			return true
		}
		if f := inherited.Lookup(name); f != nil && f.NoOptDefVal == "" {
			return true
		}
	} else if len(arg) == 2 && arg[0] == '-' {
		if f := local.ShorthandLookup(arg[1:]); f != nil && f.NoOptDefVal == "" {
			return true
		}
		if f := inherited.ShorthandLookup(arg[1:]); f != nil && f.NoOptDefVal == "" {
			return true
		}
	}
	return false
}

func asJSON(cmd *cobra.Command) bool {
	enabled, _ := cmd.Root().PersistentFlags().GetBool("json")
	return enabled
}

func errorCodeAndHint(err error, cmd *cobra.Command) (code, hint string) {
	if errors.Is(err, sator.ErrUsage) {
		path := "sator"
		if cmd != nil {
			path = cmd.CommandPath()
		}
		return errCodeUsage, fmt.Sprintf("Run %q for valid arguments and flags", path+" --help")
	}
	switch {
	case errors.Is(err, scaffold.ErrFaberMissing):
		return errCodeOperational, "Install Faber from " + scaffold.FaberInstallURL + " and ensure it is on PATH"
	case errors.Is(err, scaffold.ErrFaberIncompatible):
		return errCodeOperational, "Install or upgrade Faber (schema 3+) from " + scaffold.FaberInstallURL
	case errors.Is(err, scaffold.ErrFaberInit):
		return errCodeOperational, "Resolve the reported error, enter the project directory, run the printed faber init command, then verify with `faber check`"
	case errors.Is(err, scaffold.ErrTargetAdopted):
		return errCodeOperational, "Choose another --dir: sator new creates a project once, and this one already exists"
	case errors.Is(err, scaffold.ErrTargetNotEmpty):
		return errCodeOperational, "Choose an empty --dir or pass --force to overwrite"
	case errors.Is(err, scaffold.ErrTargetNotDir):
		return errCodeOperational, "Pass a directory path for --dir instead of an existing file"
	case errors.Is(err, scaffold.ErrCrossStack):
		return errCodeOperational, "Choose a fresh --dir instead of overwriting a project from another stack"
	case errors.Is(err, errWizardAborted):
		return errCodeOperational, "Re-run `sator new` to start again or pass flags directly"
	default:
		return errCodeOperational, ""
	}
}

func newRoot(deps runtimeDeps) *cobra.Command {
	root := &cobra.Command{
		Use:   "sator",
		Short: "Scaffold Go and TypeScript projects and check Go architecture claims",
		Long: "Sator creates Go projects and TypeScript services with native checks.\n" +
			"Use sator inspect to list Go packages and see which imports a page shows.\n" +
			"Use sator map to preview an import diagram for selected Go packages.\n" +
			"Use sator check to review documented imports and the Go toolchain pin offline.\n" +
			"Use sator review --base ../before to compare two Go module directories.\n" +
			"Use sator affected --base ../before to find consumers of changed Go code.\n" +
			"Trace a Go import path with sator why and list importers with sator impact.\n\n" +
			"Preview any scaffold with --dry-run (even before installing Faber).\n" +
			"Real generation runs faber init and hands full ownership to your team.\n\n" +
			"Exit codes: 0 success, 1 non-clean review or operational error, 64 usage error.",
		Example: "  sator new orders --api --storage --dry-run\n  sator new orders --api --storage\n  sator map ./orders --from internal/api\n  sator check ./orders\n  sator new pulse --stack typescript --dry-run --json",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if asJSON(cmd) && cmd.Name() == "completion" {
				return fmt.Errorf("%w: %s produces native shell scripts only", sator.ErrUsage, cmd.CommandPath())
			}
			return nil
		},
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.PersistentFlags().Bool("json", false, "Emit machine-readable JSON on stdout (also for errors)")
	showVersion := root.Flags().BoolP("version", "v", false, "Print the Sator version and commit")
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

	addGrouped(root, groupCore, newNewCmd(deps.stdinIsTTY, deps.stdoutIsTTY),
		newCheckCmd(), newInspectCmd(), newMapCmd(), newReviewCmd(), newAffectedCmd(), newWhyCmd(), newImpactCmd())
	addGrouped(root, groupAdditional, newVersionCmd(), newCompletionCmd())

	root.SuggestionsMinimumDistance = 2
	root.Args = func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			hint := ""
			if matches := cmd.SuggestionsFor(args[0]); len(matches) > 0 {
				hint = ". Did you mean " + cmd.CommandPath() + " " + matches[0] + "?"
			}
			return fmt.Errorf("%w: unknown command %q for %s%s", sator.ErrUsage, args[0], cmd.CommandPath(), hint)
		}
		return nil
	}
	root.RunE = func(cmd *cobra.Command, _ []string) error {
		if *showVersion {
			return printVersion(cmd)
		}
		return cmd.Help()
	}
	root.SetHelpCommand(&cobra.Command{
		Use:     "help [command]",
		Short:   "Help about any command",
		GroupID: groupAdditional,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, rest, err := cmd.Root().Find(args)
			if err != nil || len(rest) > 0 {
				return fmt.Errorf("%w: unknown help topic %q", sator.ErrUsage, strings.Join(args, " "))
			}
			return target.Help()
		},
	})
	return root
}

func addGrouped(root *cobra.Command, groupID string, cmds ...*cobra.Command) {
	for _, cmd := range cmds {
		cmd.GroupID = groupID
		root.AddCommand(cmd)
	}
}

func normalizeArgs(args []string) []string {
	cmdIdx := newCommandIndex(args)
	if cmdIdx < 0 {
		return args
	}
	out := make([]string, len(args))
	copy(out, args)
	for i := cmdIdx + 1; i < len(out); i++ {
		if out[i] == "--" {
			break
		}
		if newValueFlag(out[i]) {
			i++
			continue
		}
		if out[i] == "--storage" && shouldDefaultBareStorage(out, cmdIdx, i) {
			out[i] = "--storage=" + string(spec.StorageSQLite)
		}
	}
	return out
}

func newCommandIndex(args []string) int {
	for i, arg := range args {
		if arg == "--" {
			return -1
		}
		if isOutputFlag(arg) {
			continue
		}
		if arg == "new" {
			return i
		}
		return -1
	}
	return -1
}

func shouldDefaultBareStorage(args []string, cmdIdx, idx int) bool {
	if idx+1 == len(args) {
		return true
	}
	next := args[idx+1]
	if strings.HasPrefix(next, "-") {
		return true
	}
	if _, err := spec.ParseStorage(next); err == nil {
		return false
	}
	// If no other positional project name is present, treat next as <name>
	// rather than swallowing it as an invalid storage engine.
	return !hasOtherPositional(args, cmdIdx, idx)
}

func hasOtherPositional(args []string, cmdIdx, storageIdx int) bool {
	for i := cmdIdx + 1; i < len(args); i++ {
		if args[i] == "--" {
			return i+1 < len(args)
		}
		if i == storageIdx {
			i++ // skip storageIdx's candidate next arg
			continue
		}
		if newValueFlag(args[i]) || args[i] == "--storage" {
			i++
			continue
		}
		if strings.HasPrefix(args[i], "-") {
			continue
		}
		return true
	}
	return false
}

func newValueFlag(arg string) bool {
	switch arg {
	case "--stack", "--dir", "--module", "--author", "--description",
		"--go-version", "--lang", "--docs-lang", "--specs-lang":
		return true
	default:
		return false
	}
}

func writeJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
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

// resolveAxisLang resolves a single language axis with Faber-aligned precedence:
// specific flag > --lang > specific env var > $SATOR_LANG > default ("en").
func resolveAxisLang(flagVal string, flagSet bool, envSpecific, langFlag string, langSet bool, envGeneral string, defaultToBase bool) (string, error) {
	var raw string
	switch {
	case flagSet:
		raw = flagVal
	case langSet:
		raw = langFlag
	case envSpecific != "":
		raw = envSpecific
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
