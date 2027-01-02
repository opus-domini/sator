// Package check compares explicit project claims with local source evidence.
// It never invokes a tool or writes to the module being inspected.
package check

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"

	"github.com/opus-domini/sator/internal/safefs"
)

// Check IDs are used in both the report and the optional selection.
const (
	DirectImportID = "go.direct-import"
	ToolchainID    = "go.toolchain"
)

// Selection errors are reported before opening the module.
var (
	ErrUnknownCheck   = errors.New("unknown check")
	ErrImportConflict = errors.New("--page and --exact require the Go import check")
	ErrInvalidPage    = errors.New("--page expects a module-relative .md path like docs/api.md (up to 128 ASCII bytes, letters, digits, _, -, . and /)")
)

// Only Clean represents a nonempty review without outstanding problems.
const (
	Clean      = "clean"
	Findings   = "findings"
	Incomplete = "incomplete"
	NoCoverage = "no_coverage"
)

// Report describes one Go module. Paths in the evidence are module-relative.
type Report struct {
	Module string   `json:"module"`
	Status string   `json:"status"`
	Checks []Result `json:"checks"`
}

// Result counts all evaluated claims, including contradictions.
type Result struct {
	ID       string    `json:"id"`
	Status   string    `json:"status"`
	Page     string    `json:"page,omitempty"`
	Exact    []string  `json:"exact,omitempty"`
	Checked  int       `json:"checked"`
	Findings []Finding `json:"findings"`
	Gaps     []Gap     `json:"gaps"`
}

// Finding identifies a contradicted claim with the evidence for its check.
type Finding struct {
	kind    string
	Path    string `json:"path"`
	Line    int    `json:"line"`
	From    string `json:"from,omitempty"`
	To      string `json:"to,omitempty"`
	Pinned  string `json:"pinned,omitempty"`
	Minimum string `json:"minimum,omitempty"`
	Message string `json:"message"`
	Hint    string `json:"hint"`
}

// Gap explains why an input was absent or could not be assessed.
type Gap struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
}

const maxFileBytes = 2 << 20

func newResult(id string) Result {
	return Result{ID: id, Status: Clean, Findings: []Finding{}, Gaps: []Gap{}}
}

func (r Result) withGap(status string, gap Gap) Result {
	r.Status = status
	r.Gaps = append(r.Gaps, gap)
	return r
}

// A skipped check neither supplies evidence nor invalidates another check.
func overallStatus(checks []Result) string {
	status := NoCoverage
	for _, r := range checks {
		switch r.Status {
		case Incomplete:
			return Incomplete
		case Findings:
			status = Findings
		case Clean:
			if status == NoCoverage && r.Checked > 0 {
				status = Clean
			}
		}
	}
	return status
}

// Options selects the evidence required by a single review.
type Options struct {
	Only  string
	Page  string
	Exact []string
}

func (opts Options) selection() (string, error) {
	if opts.Page != "" || len(opts.Exact) > 0 {
		if opts.Only != "" && opts.Only != DirectImportID {
			return "", ErrImportConflict
		}
		if err := validatePage(opts.Page); err != nil {
			return "", err
		}
		if len(opts.Exact) > 0 {
			return DirectImportID, validatePackages(opts.Exact)
		}
		return DirectImportID, nil
	}
	switch opts.Only {
	case "", DirectImportID, ToolchainID:
		return opts.Only, nil
	default:
		return "", ErrUnknownCheck
	}
}

// Run checks a single module root. An empty selection runs both checks.
func Run(ctx context.Context, dir string, opts Options) (Report, error) {
	only, err := opts.selection()
	if err != nil {
		return Report{}, err
	}
	root, mod, err := openModule(ctx, dir)
	if err != nil {
		return Report{}, err
	}
	defer func() { _ = root.Close() }()

	name := mod.Module.Mod.Path
	var checks []Result
	if only == "" || only == DirectImportID {
		checks = append(checks, checkImports(ctx, root, name, opts))
	}
	if only == "" || only == ToolchainID {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}
		checks = append(checks, checkToolchain(root, mod.Go))
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	return Report{Module: name, Status: overallStatus(checks), Checks: checks}, nil
}

// The caller owns the root after a successful open.
func openModule(ctx context.Context, dir string) (*os.Root, *modfile.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	_, root, err := safefs.OpenDir(dir)
	if err != nil {
		// PathError prints the absolute path without escaping control characters.
		// Name the selected directory once and retain the underlying cause.
		if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
			err = pathErr.Err
		}
		return nil, nil, fmt.Errorf("open module directory %q: %w", dir, err)
	}
	mod, err := readModule(root)
	if err != nil {
		_ = root.Close()
		return nil, nil, err
	}
	return root, mod, nil
}

func readModule(root *os.Root) (*modfile.File, error) {
	data, err := safefs.ReadRegularNoSymlink(root, "go.mod", maxFileBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("no go.mod found: choose the root of a Go module")
	}
	if err != nil {
		return nil, fmt.Errorf("read go.mod: %w", err)
	}
	mod, err := modfile.Parse("go.mod", data, nil)
	if err != nil || mod.Module == nil || module.CheckImportPath(mod.Module.Mod.Path) != nil {
		// A parser error can echo arbitrary lines (including private replace URLs).
		return nil, errors.New("invalid go.mod: check the module directive and file syntax")
	}
	return mod, nil
}
