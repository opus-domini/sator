package scaffold_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

func TestGenerateRefusesAdoptedTarget(t *testing.T) {
	target := filepath.Join(t.TempDir(), "once")
	cfg := spec.Default("once")
	cfg.GitInit = false
	if _, err := scaffold.Generate(t.Context(), cfg, scaffold.Options{TargetDir: target}); err != nil {
		t.Fatalf("first generation: %v", err)
	}

	edited := []byte("edited by the team\n")
	readme := filepath.Join(target, "README.md")
	if err := os.WriteFile(readme, edited, 0o600); err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(target, ".faber.json"))
	if err != nil {
		t.Fatal(err)
	}

	for name, opts := range map[string]scaffold.Options{
		"plain":   {TargetDir: target},
		"force":   {TargetDir: target, Force: true},
		"dry run": {TargetDir: target, Force: true, DryRun: true},
	} {
		if _, err := scaffold.Generate(t.Context(), cfg, opts); !errors.Is(err, scaffold.ErrTargetAdopted) {
			t.Fatalf("%s: got %v, want ErrTargetAdopted", name, err)
		}
	}
	if got, err := os.ReadFile(readme); err != nil || !bytes.Equal(got, edited) {
		t.Fatalf("a refused generation rewrote README.md: %v %q", err, got)
	}
	if got, err := os.ReadFile(filepath.Join(target, ".faber.json")); err != nil || !bytes.Equal(got, manifest) {
		t.Fatalf("a refused generation changed .faber.json: %v", err)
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
	symlinkTarget := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(symlinkTarget, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}

	if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: symlinkTarget, Force: true}); err == nil {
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
	if !res.DryRun || !res.FaberReady || res.FaberHint != "" || res.GitInited || len(res.Files) == 0 || len(res.Capabilities) == 0 {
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
		web            bool
		preexistingGit bool
		wantGitInited  bool
		wantTail       []string
	}{
		{
			name:     "web: ci-fast builds the SPA once",
			web:      true,
			wantTail: []string{ciStep},
		},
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
			cfg.Web = tc.web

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
				if strings.Contains(step, "git commit") || strings.Contains(step, "skills-link") || step == "make build-web" {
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

func TestFaberInEveryProject(t *testing.T) {
	for _, stack := range []string{spec.StackGo, spec.StackTypeScript} {
		for _, docsLang := range []string{"en", "pt-BR"} {
			t.Run(stack+"/"+docsLang, func(t *testing.T) {
				cfg := spec.ProjectConfig{Name: "orders", Stack: stack, DocsLang: docsLang, SpecsLang: "en"}
				dir := filepath.Join(t.TempDir(), "orders")
				result, err := scaffold.Generate(t.Context(), cfg, scaffold.Options{TargetDir: dir})
				if err != nil {
					t.Fatal(err)
				}
				if result.Workflow != "faber" || !result.FaberReady || result.FaberHint != "" || result.GitInited {
					t.Fatalf("unexpected workflow or Git initialization: %+v", result)
				}
				data, err := exec.CommandContext(t.Context(), "faber", "-C", dir, "config", "show", "--json").CombinedOutput()
				if err != nil {
					t.Fatalf("faber config show: %v\n%s", err, data)
				}
				var settings struct {
					DocsLang  string `json:"docs_lang"`
					SpecsLang string `json:"specs_lang"`
				}
				if err := json.Unmarshal(data, &settings); err != nil {
					t.Fatal(err)
				}
				if settings.DocsLang != cfg.DocsLang || settings.SpecsLang != cfg.SpecsLang {
					t.Fatalf("wrong Faber language settings: %+v", settings)
				}
				for _, name := range []string{
					".agents/skills/faber-requirements/SKILL.md",
					".agents/skills/faber-execution/SKILL.md",
					"specs/README.md", ".work/tmp", ".work/refs",
				} {
					if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
						t.Error(err)
					}
				}
				if _, err := os.Lstat(filepath.Join(dir, ".git")); !os.IsNotExist(err) {
					t.Fatalf("unexpected Git repository: %v", err)
				}
				adrCheck := exec.CommandContext(t.Context(), "faber", "-C", dir, "adr", "check", "0001")
				if out, err := adrCheck.CombinedOutput(); err != nil {
					t.Fatalf("faber adr check 0001 failed for %s/%s: %v\n%s", stack, docsLang, err, out)
				}
			})
		}
	}
}

func TestFaberPreflight(t *testing.T) {
	cfg := spec.Default("orders")
	cfg.GitInit = false
	for _, tc := range []struct {
		name   string
		script string
		want   string
	}{
		{"missing", "", "faber on PATH"},
		{"old schema", `echo '{"schema_version":1}'`, "schema 3"},
		{"broken JSON", "echo invalid", "schema 3"},
		{"unverified init", `if [ "$*" = "version --json" ]; then echo '{"schema_version":3}'; exit 0; fi
exit 64`, "cannot verify Faber"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "orders")
			tools := t.TempDir()
			t.Setenv("PATH", tools)
			script := filepath.Join(tools, "faber")
			if tc.script != "" {
				if err := os.WriteFile(script, []byte("#!/bin/sh\n"+tc.script+"\n"), 0o700); err != nil {
					t.Fatal(err)
				}
			}

			// Dry-run succeeds even without Faber, reporting faber_ready=false and an install hint.
			plan, err := scaffold.Generate(t.Context(), cfg, scaffold.Options{TargetDir: target, DryRun: true})
			if err != nil {
				t.Fatalf("dry-run should succeed without Faber, got: %v", err)
			}
			if !plan.DryRun || plan.FaberReady || !strings.Contains(plan.FaberHint, scaffold.FaberInstallURL) || len(plan.Files) == 0 {
				t.Fatalf("unexpected dry-run plan without Faber: %+v", plan)
			}
			if _, err := os.Stat(target); !os.IsNotExist(err) {
				t.Fatalf("dry-run created target dir: %v", err)
			}

			// Real generation still fails fast before writing anything to disk.
			_, err = scaffold.Generate(t.Context(), cfg, scaffold.Options{TargetDir: target, DryRun: false})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("real generation: expected %q, got %v", tc.want, err)
			}
			if _, err := os.Stat(target); !os.IsNotExist(err) {
				t.Fatalf("wrote before verifying Faber: %v", err)
			}
		})
	}
}

func TestFaberInitializationFailure(t *testing.T) {
	tools := t.TempDir()
	t.Setenv("PATH", tools)
	cfg := spec.Default("orders")
	cfg.GitInit = false
	cfg.SpecsLang = "pt-BR"
	target := filepath.Join(t.TempDir(), "orders")
	opts := scaffold.Options{TargetDir: target, DryRun: true}
	const version = `#!/bin/sh
if [ "$*" = "-C . version --json" ]; then echo '{"schema_version":3}'; exit 0; fi
`
	script := filepath.Join(tools, "faber")
	if err := os.WriteFile(script, []byte(version+"echo conflict >&2; exit 29\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	plan, err := scaffold.Generate(t.Context(), cfg, opts)
	if err != nil || plan.Workflow != "faber" {
		t.Fatalf("dry run: %v, workflow %q", err, plan.Workflow)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("unexpected writes: %v", err)
	}
	opts.DryRun = false
	_, err = scaffold.Generate(t.Context(), cfg, opts)
	if err == nil || !strings.Contains(err.Error(), "conflict") || !strings.Contains(err.Error(), "faber init --docs-lang en --specs-lang pt-BR") {
		t.Fatalf("missing failure details or recovery guidance: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "go.mod")); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{"exit 0", ": > .faber.json"} {
		if err := os.WriteFile(script, []byte(version+invalid+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		opts.TargetDir = filepath.Join(t.TempDir(), "orders")
		if _, err := scaffold.Generate(t.Context(), cfg, opts); err == nil || !strings.Contains(err.Error(), "faber init did not produce") {
			t.Fatalf("accepted an incomplete scaffold: %v", err)
		}
	}
}
