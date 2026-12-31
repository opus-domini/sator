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

// ErrUnknownCheck means the requested check cannot be run.
var ErrUnknownCheck = errors.New("unknown check")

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
	Checked  int       `json:"checked"`
	Findings []Finding `json:"findings"`
	Gaps     []Gap     `json:"gaps"`
}

// Finding identifies a contradicted claim with the evidence for its check.
type Finding struct {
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

// Run checks a single module root. An empty selection runs both checks.
// Missing or unreadable evidence belongs in the report.
func Run(ctx context.Context, dir, only string) (Report, error) {
	if only != "" && only != DirectImportID && only != ToolchainID {
		return Report{}, ErrUnknownCheck
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	_, root, err := safefs.OpenDir(dir)
	if err != nil {
		return Report{}, fmt.Errorf("open module directory %q: %w", dir, err)
	}
	defer func() { _ = root.Close() }()

	mod, err := readModule(root)
	if err != nil {
		return Report{}, err
	}

	name := mod.Module.Mod.Path
	var checks []Result
	if only == "" || only == DirectImportID {
		checks = append(checks, checkImports(ctx, root, name))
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
