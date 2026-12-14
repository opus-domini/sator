// Package scaffold writes a project, initializes Git when requested and installs
// the Faber workflow in the project root.
package scaffold

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/opus-domini/sator/internal/safefs"
	"github.com/opus-domini/sator/internal/spec"
	"github.com/opus-domini/sator/internal/templates"
)

// FaberInstallURL is the installation guide for the companion Faber CLI.
const FaberInstallURL = "https://opus-domini.github.io/faber/#/getting-started/installation"

// Operational sentinel errors returned by Generate so CLI callers can attach
// structured hints without string-matching error text.
var (
	ErrFaberMissing      = errors.New("sator new requires faber on PATH")
	ErrFaberIncompatible = errors.New("incompatible faber installation")
	ErrFaberInit         = errors.New("faber initialization failed")
	ErrTargetNotEmpty    = errors.New("target directory is not empty")
	ErrTargetAdopted     = errors.New("target directory already uses Faber")
	ErrTargetNotDir      = errors.New("target path is not a directory")
	ErrCrossStack        = errors.New("target directory belongs to another stack")
)

// Options controls disk output behavior for Generate.
type Options struct {
	TargetDir string
	Force     bool
	DryRun    bool
}

// Result summarizes the generated (or planned, when DryRun is true) project.
type Result struct {
	Workflow     string             `json:"workflow"`
	FaberReady   bool               `json:"faber_ready"`
	FaberHint    string             `json:"faber_hint,omitempty"`
	TargetDir    string             `json:"target_dir"`
	DryRun       bool               `json:"dry_run,omitempty"`
	Project      spec.ProjectConfig `json:"project"`
	Capabilities []string           `json:"capabilities"`
	Files        []string           `json:"files"`
	GitInited    bool               `json:"git_inited"`
	NextSteps    []string           `json:"next_steps,omitempty"`
}

// Generate renders and writes a complete project according to cfg and opts.
func Generate(ctx context.Context, cfg spec.ProjectConfig, opts Options) (Result, error) {
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return Result{}, err
	}

	targetDir := strings.TrimSpace(opts.TargetDir)
	if targetDir == "" {
		targetDir = cfg.Name
	}
	absTarget, err := filepath.Abs(targetDir)
	if err != nil {
		return Result{}, fmt.Errorf("resolve target directory: %w", err)
	}

	if err := ensureTargetReady(absTarget, cfg.Stack, opts.Force); err != nil {
		return Result{}, err
	}

	files, err := templates.RenderProject(cfg)
	if err != nil {
		return Result{}, fmt.Errorf("render templates: %w", err)
	}

	caps := append([]string{}, cfg.Capabilities()...)
	planned := make([]string, 0, len(files))
	for _, f := range files {
		planned = append(planned, f.Path)
	}

	faberErr := checkFaber(ctx)
	result := Result{
		Workflow:     "faber",
		FaberReady:   faberErr == nil,
		TargetDir:    absTarget,
		DryRun:       opts.DryRun,
		Project:      cfg,
		Capabilities: caps,
		Files:        planned,
	}
	if opts.DryRun {
		populateDryRun(&result, faberErr)
		return result, nil
	}
	if faberErr != nil {
		return Result{}, faberErr
	}

	if err := writeProject(absTarget, files); err != nil {
		return Result{}, err
	}
	if cfg.GitInit {
		result.GitInited, err = initGitRepo(ctx, absTarget)
		if err != nil {
			return Result{}, err
		}
	}

	adoption := exec.CommandContext(ctx, "faber", "init")
	adoption.Dir = absTarget
	adoption.Args = append(adoption.Args, "--docs-lang", cfg.DocsLang, "--specs-lang", cfg.SpecsLang)
	if err := initFaber(adoption); err != nil {
		return Result{}, fmt.Errorf("%w: incomplete scaffold in %s: %w. Retry from that directory with %s", ErrFaberInit, absTarget, err, strings.Join(adoption.Args, " "))
	}

	result.NextSteps = buildNextSteps(absTarget, cfg, result.GitInited)
	return result, nil
}

func populateDryRun(res *Result, faberErr error) {
	if faberErr == nil {
		res.NextSteps = []string{"Re-run without --dry-run to write files and initialize Faber"}
		return
	}
	if errors.Is(faberErr, ErrFaberMissing) {
		res.FaberHint = "Install Faber from " + FaberInstallURL + " before running without --dry-run"
	} else {
		res.FaberHint = "Install or upgrade Faber (schema 3+) from " + FaberInstallURL + " before running without --dry-run"
	}
	res.NextSteps = []string{
		"Install Faber: " + FaberInstallURL,
		"Re-run without --dry-run to write files and initialize Faber",
	}
}

// buildNextSteps lists the commands to run after a real (non dry-run) scaffold.
// The baseline commit step appears only when sator itself ran `git init`, so it
// never sweeps unrelated files of a pre-existing repository into the commit.
func buildNextSteps(targetDir string, cfg spec.ProjectConfig, gitInited bool) []string {
	steps := []string{
		fmt.Sprintf("cd %s", targetDir),
		"mise install",
	}
	if cfg.Stack == spec.StackTypeScript {
		steps = append(steps, "npm ci", "make ci-fast")
	} else {
		if cfg.Web {
			steps = append(steps, "make build-web")
		}
		steps = append(steps, "make tidy && make ci-fast")
	}
	if gitInited {
		steps = append(steps, fmt.Sprintf("git add -A && git commit -m \"chore: scaffold %s with sator\"", cfg.Name))
	}
	if cfg.Stack == spec.StackTypeScript {
		steps = append(steps, "npm start")
	}
	return steps
}

func ensureTargetReady(targetDir, stack string, force bool) error {
	info, err := os.Lstat(targetDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("stat target directory %s: %w", targetDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: target path %s exists and is not a directory", ErrTargetNotDir, targetDir)
	}
	// A project is generated once: Faber adopts it at the end of that run.
	if _, err := os.Lstat(filepath.Join(targetDir, ".faber.json")); err == nil {
		return fmt.Errorf("%w: %s holds .faber.json", ErrTargetAdopted, targetDir)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("stat %s: %w", filepath.Join(targetDir, ".faber.json"), err)
	}
	if force {
		marker := "package.json"
		if stack == spec.StackTypeScript {
			marker = "go.mod"
		}
		if _, err := os.Lstat(filepath.Join(targetDir, marker)); err == nil {
			return fmt.Errorf("%w: refusing to overwrite another stack in %s", ErrCrossStack, targetDir)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return fmt.Errorf("read target directory %s: %w", targetDir, err)
	}
	if len(entries) > 0 {
		return fmt.Errorf("%w: target directory %s is not empty (pass --force to overwrite)", ErrTargetNotEmpty, targetDir)
	}
	return nil
}

func writeRenderedFile(root *os.Root, f templates.File) error {
	perm := os.FileMode(0o644)
	if f.Executable {
		perm = 0o755
	}
	return safefs.WriteFileAtomic(root, f.Path, f.Content, perm)
}

func initGitRepo(ctx context.Context, targetDir string) (bool, error) {
	if _, err := os.Stat(filepath.Join(targetDir, ".git")); err == nil {
		return false, nil
	}
	cmd := exec.CommandContext(ctx, "git", "init", "-b", "main")
	cmd.Dir = targetDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return false, fmt.Errorf("git init failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return true, nil
}

func writeProject(absTarget string, files []templates.File) error {
	if err := os.MkdirAll(absTarget, 0o750); err != nil {
		return fmt.Errorf("create target directory %s: %w", absTarget, err)
	}

	rootFS, err := os.OpenRoot(absTarget)
	if err != nil {
		return fmt.Errorf("open confined target root %s: %w", absTarget, err)
	}
	defer func() { _ = rootFS.Close() }()

	for _, f := range files {
		if err := writeRenderedFile(rootFS, f); err != nil {
			return err
		}
	}
	return nil
}

// Pre-split releases also expose init, but take ownership of application files.
func checkFaber(ctx context.Context) error {
	probe := exec.CommandContext(ctx, "faber", "-C", ".", "version", "--json")
	if probe.Err != nil {
		return fmt.Errorf("%w: %w", ErrFaberMissing, probe.Err)
	}
	// Earlier builds also report schema 3 but lack the verified init contract.
	data, err := probe.Output()
	if err != nil {
		return fmt.Errorf("%w: cannot verify Faber (faber -C . version --json): %w", ErrFaberIncompatible, err)
	}
	var version struct {
		Schema int `json:"schema_version"`
	}
	if json.Unmarshal(data, &version) != nil || version.Schema < 3 {
		return fmt.Errorf("%w: sator new requires Faber with schema 3 or newer", ErrFaberIncompatible)
	}
	return nil
}

func initFaber(cmd *exec.Cmd) error {
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("faber init failed: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	info, err := os.Lstat(filepath.Join(cmd.Dir, ".faber.json"))
	if err != nil {
		return fmt.Errorf("faber init did not produce a manifest: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return errors.New("faber init did not produce a regular, nonempty .faber.json")
	}
	return nil
}
