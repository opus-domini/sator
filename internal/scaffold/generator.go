// Package scaffold writes rendered Golden Path projects safely to disk and
// optionally initializes a local Git repository.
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

// Options controls disk output behavior for Generate.
type Options struct {
	WithFaber bool
	TargetDir string
	Force     bool
	DryRun    bool
}

// Result summarizes the generated (or planned, when DryRun is true) project.
type Result struct {
	WithFaber    bool               `json:"with_faber"`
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

	var adoption *exec.Cmd
	if opts.WithFaber {
		adoption = exec.CommandContext(ctx, "faber", "init")
		adoption.Args = append(adoption.Args, "--docs-lang", cfg.DocsLang, "--specs-lang", cfg.SpecsLang)
		if err := checkFaber(ctx, adoption); err != nil {
			return Result{}, err
		}
		adoption.Dir = absTarget
	}
	if opts.DryRun {
		return Result{
			WithFaber:    opts.WithFaber,
			TargetDir:    absTarget,
			DryRun:       true,
			Project:      cfg,
			Capabilities: caps,
			Files:        planned,
			GitInited:    false,
			NextSteps:    []string{"Re-run without --dry-run to write files to disk"},
		}, nil
	}

	if err := writeProject(absTarget, files); err != nil {
		return Result{}, err
	}
	gitInited := false
	if cfg.GitInit {
		inited, gitErr := initGitRepo(ctx, absTarget)
		if gitErr != nil {
			return Result{}, gitErr
		}
		gitInited = inited
	}

	if adoption != nil {
		if output, err := adoption.CombinedOutput(); err != nil {
			return Result{}, fmt.Errorf("project created in %s, Faber adoption failed: %w (%s). Retry from that directory with faber init --docs-lang %s --specs-lang %s", absTarget, err, strings.TrimSpace(string(output)), cfg.DocsLang, cfg.SpecsLang)
		}
	}
	return Result{
		WithFaber:    opts.WithFaber,
		TargetDir:    absTarget,
		Project:      cfg,
		Capabilities: caps,
		Files:        planned,
		GitInited:    gitInited,
		NextSteps:    buildNextSteps(absTarget, cfg, gitInited),
	}, nil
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
		return fmt.Errorf("target path %s exists and is not a directory", targetDir)
	}
	if force {
		marker := "package.json"
		if stack == spec.StackTypeScript {
			marker = "go.mod"
		}
		if _, err := os.Lstat(filepath.Join(targetDir, marker)); err == nil {
			return fmt.Errorf("refusing to overwrite another stack in %s", targetDir)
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
		return fmt.Errorf("target directory %s is not empty (pass --force to overwrite)", targetDir)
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
func checkFaber(ctx context.Context, adoption *exec.Cmd) error {
	if adoption.Err != nil {
		return fmt.Errorf("--with-faber requires faber on PATH: %w", adoption.Err)
	}
	// Earlier builds also report schema 3 but lack the verified init contract.
	data, err := exec.CommandContext(ctx, "faber", "-C", ".", "version", "--json").Output()
	if err != nil {
		return fmt.Errorf("--with-faber requires verified adoption (faber -C . version --json): %w", err)
	}
	var version struct {
		Schema int `json:"schema_version"`
	}
	if json.Unmarshal(data, &version) != nil || version.Schema < 3 {
		return errors.New("--with-faber requires the independent Faber harness (schema 3 or newer)")
	}
	return nil
}
