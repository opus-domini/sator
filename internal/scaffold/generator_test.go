package scaffold_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/scaffold"
	"github.com/opus-domini/sator/internal/spec"
)

func TestGenerateProjectAndGitInit(t *testing.T) {
	target := filepath.Join(t.TempDir(), "beacon")
	cfg := spec.Default("beacon")
	cfg.CLI = true
	cfg.API = true
	cfg.Storage = spec.StorageSQLite

	res, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !res.GitInited {
		t.Fatal("expected GitInited=true")
	}
	if len(res.Files) == 0 {
		t.Fatal("expected generated files")
	}
	if _, err := os.Stat(filepath.Join(target, ".git")); err != nil {
		t.Fatalf("expected .git directory: %v", err)
	}
	info, err := os.Stat(filepath.Join(target, "scripts", "go-test-nonempty.sh"))
	if err != nil {
		t.Fatalf("stat script: %v", err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatal("expected scripts/go-test-nonempty.sh to be executable")
	}
}

func TestGenerateRefusesNonEmptyDirectoryWithoutForce(t *testing.T) {
	target := t.TempDir()
	existing := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(existing, []byte("precious"), 0o600); err != nil {
		t.Fatalf("write seed file: %v", err)
	}

	cfg := spec.Default("safe-app")
	cfg.GitInit = false

	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err == nil {
		t.Fatal("expected error when overwriting non-empty directory without --force")
	}

	data, err := os.ReadFile(existing)
	if err != nil || string(data) != "precious" {
		t.Fatalf("existing file must remain untouched: %v %q", err, string(data))
	}

	res, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target, Force: true})
	if err != nil {
		t.Fatalf("Generate with Force=true: %v", err)
	}
	if res.GitInited {
		t.Fatal("expected GitInited=false when cfg.GitInit=false")
	}
}

func TestGenerateRejectsInvalidConfig(t *testing.T) {
	cfg := spec.ProjectConfig{Name: "../bad"}
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: t.TempDir()}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestGenerateForceRestoresExecutableBitAndBlocksSymlink(t *testing.T) {
	target := t.TempDir()
	scriptDir := filepath.Join(target, "scripts")
	if err := os.MkdirAll(scriptDir, 0o750); err != nil {
		t.Fatal(err)
	}
	scriptPath := filepath.Join(scriptDir, "go-test-nonempty.sh")
	if err := os.WriteFile(scriptPath, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := spec.Default("force-app")
	cfg.GitInit = false
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target, Force: true}); err != nil {
		t.Fatalf("Generate(force): %v", err)
	}
	info, err := os.Stat(scriptPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatal("expected --force to restore executable bit on scripts/go-test-nonempty.sh")
	}

	// Symlink pointing outside target directory must be refused.
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	symlinkTarget := filepath.Join(target, "AGENTS.md")
	if err := os.Remove(symlinkTarget); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, symlinkTarget); err != nil {
		t.Fatal(err)
	}

	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target, Force: true}); err == nil {
		t.Fatal("expected Generate to reject overwriting symlink")
	}
	got, err := os.ReadFile(outside)
	if err != nil || string(got) != "untouched" {
		t.Fatalf("external file was modified through symlink: %v %q", err, string(got))
	}

	// Ancestor symlink directory pointing outside target directory must also be refused.
	ancestorTarget := t.TempDir()
	externalDir := t.TempDir()
	if err := os.Symlink(externalDir, filepath.Join(ancestorTarget, "scripts")); err != nil {
		t.Fatal(err)
	}
	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: ancestorTarget, Force: true}); err == nil {
		t.Fatal("expected Generate to reject ancestor symlink directory")
	}
	if entries, readErr := os.ReadDir(externalDir); readErr != nil || len(entries) != 0 {
		t.Fatalf("external directory modified via ancestor symlink: err=%v entries=%v", readErr, entries)
	}
}

func TestGenerateDryRunDoesNotWriteDisk(t *testing.T) {
	target := filepath.Join(t.TempDir(), "planned-app")
	cfg := spec.Default("planned-app")
	cfg.Web = true
	cfg.Storage = spec.StoragePostgres

	res, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target, DryRun: true})
	if err != nil {
		t.Fatalf("Generate(dry-run): %v", err)
	}
	if !res.DryRun || res.GitInited || len(res.Files) == 0 || len(res.Capabilities) == 0 {
		t.Fatalf("unexpected dry-run result: %+v", res)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("expected dry-run not to create %s, err=%v", target, err)
	}
}

func TestGenerateNextStepsBaselineCommit(t *testing.T) {
	const (
		ciStep = "make tidy && make ci-fast"
	)
	gitInitRepo := func(t *testing.T, dir string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(context.Background(), "git", "init", "-q", "-b", "main")
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
		if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("unrelated work"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cases := []struct {
		name           string
		gitInit        bool
		preexistingGit bool
		wantGitInited  bool
		wantTail       []string
	}{
		{
			name:          "sator runs git init: baseline commit",
			gitInit:       true,
			wantGitInited: true,
			wantTail:      []string{ciStep, `git add -A && git commit -m "chore: scaffold steps-app with sator"`},
		},
		{
			name:     "git init disabled: no commit step",
			gitInit:  false,
			wantTail: []string{ciStep},
		},
		{
			name:           "pre-existing repository: sator skips git init and never suggests sweeping it into a commit",
			gitInit:        true,
			preexistingGit: true,
			wantTail:       []string{ciStep},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "steps-app")
			if tc.preexistingGit {
				gitInitRepo(t, target)
			}
			cfg := spec.Default("steps-app")
			cfg.GitInit = tc.gitInit

			res, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target, Force: tc.preexistingGit})
			if err != nil {
				t.Fatalf("Generate: %v", err)
			}
			if res.GitInited != tc.wantGitInited {
				t.Fatalf("GitInited = %v, want %v", res.GitInited, tc.wantGitInited)
			}
			if len(res.NextSteps) < len(tc.wantTail) {
				t.Fatalf("NextSteps = %v, want tail %v", res.NextSteps, tc.wantTail)
			}
			if got := res.NextSteps[len(res.NextSteps)-len(tc.wantTail):]; !slices.Equal(got, tc.wantTail) {
				t.Fatalf("NextSteps tail = %q, want %q (all: %q)", got, tc.wantTail, res.NextSteps)
			}
			for _, step := range res.NextSteps[:len(res.NextSteps)-len(tc.wantTail)] {
				if strings.Contains(step, "git commit") || strings.Contains(step, "skills-link") {
					t.Fatalf("unexpected step %q before the tail: %q", step, res.NextSteps)
				}
			}
			// The sator binary writes nothing under vendor paths; linking is user-invoked.
			if _, err := os.Lstat(filepath.Join(target, ".claude")); !os.IsNotExist(err) {
				t.Fatalf("sator new must not create .claude/, lstat err=%v", err)
			}
		})
	}
}

func TestOptionalFaber(t *testing.T) {
	tools := t.TempDir()
	t.Setenv("PATH", tools)
	for _, stack := range []string{spec.StackGo, spec.StackTypeScript} {
		cfg := spec.ProjectConfig{Name: "orders", Stack: stack, DocsLang: "pt-BR", SpecsLang: "en"}
		dir := filepath.Join(t.TempDir(), "orders")
		result, err := scaffold.Generate(t.Context(), cfg, scaffold.Options{TargetDir: dir})
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range result.Files {
			if strings.HasPrefix(name, ".agents/") || strings.HasPrefix(name, "specs/") || name == ".faber.json" || name == "docs/index.html" {
				t.Fatalf("unexpected harness file %s", name)
			}
		}
	}
	cfg := spec.Default("orders")
	cfg.GitInit = false
	cfg.SpecsLang = "pt-BR"
	target := filepath.Join(t.TempDir(), "orders")
	opts := scaffold.Options{TargetDir: target, WithFaber: true}
	if _, err := scaffold.Generate(t.Context(), cfg, opts); err == nil || !strings.Contains(err.Error(), "PATH") {
		t.Fatalf("missing executable: %v", err)
	}
	script := filepath.Join(tools, "faber")
	if err := os.WriteFile(script, []byte(`#!/bin/sh
echo '{"schema_version":1}'
`), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := scaffold.Generate(t.Context(), cfg, opts); err == nil || !strings.Contains(err.Error(), "schema 3") {
		t.Fatalf("legacy faber: %v", err)
	}
	const previous = `#!/bin/sh
if [ "$*" = "version --json" ]; then echo '{"schema_version":3}'; exit 0; fi
exit 64
`
	if err := os.WriteFile(script, []byte(previous), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := scaffold.Generate(t.Context(), cfg, opts); err == nil || !strings.Contains(err.Error(), "verified adoption") {
		t.Fatalf("accepted a pre-verification build: %v", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("wrote before verifying compatibility: %v", err)
	}
	const version = `#!/bin/sh
if [ "$*" = "-C . version --json" ]; then echo '{"schema_version":3}'; exit 0; fi
`
	if err := os.WriteFile(script, []byte(version+"exit 29\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	opts.DryRun = true
	if _, err := scaffold.Generate(t.Context(), cfg, opts); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("unexpected writes: %v", err)
	}
	opts.DryRun = false
	if _, err := scaffold.Generate(t.Context(), cfg, opts); err == nil || !strings.Contains(err.Error(), "faber init --docs-lang en --specs-lang pt-BR") {
		t.Fatalf("missing recovery guidance: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, []byte(version+"test -f go.mod && test \"$*\" = 'init --docs-lang en --specs-lang pt-BR'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	opts.TargetDir = target + "2"
	if _, err := scaffold.Generate(t.Context(), cfg, opts); err != nil {
		t.Fatal(err)
	}
}
