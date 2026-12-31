package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/scaffold"
)

func TestCLINewInteractiveWizardAndAutoTTY(t *testing.T) {
	t.Setenv("CI", "")
	t.Setenv("SATOR_NON_INTERACTIVE", "")
	t.Setenv("SATOR_LANG", "")
	t.Setenv("SATOR_DOCS_LANG", "")
	t.Setenv("SATOR_SPECS_LANG", "")
	t.Setenv("TERM", "xterm-256color")

	// 1. 0-arg `sator new` on interactive TTY (both stdin + stdout) auto-triggers the wizard.
	target := filepath.Join(t.TempDir(), "wizard-app")
	answers := strings.Join([]string{
		"go", "wizard-app",
		"github.com/acme/wizard-app",
		"Wizard generated service",
		"",  // Docs & specs language (defaults to en)
		"y", // CLI
		"y", // API
		"y", // Storage
		"",  // Storage engine (defaults to sqlite)
		"n", // Web
		"n", // Daemon
		"n", // Omarchy
		"y", // Proceed?
	}, "\n") + "\n"

	var out, errBuf bytes.Buffer
	deps := defaultDeps()
	deps.stdinIsTTY = func() bool { return true }
	deps.stdoutIsTTY = func() bool { return true }

	code := execute(context.Background(), strings.NewReader(answers), &out, &errBuf, []string{
		"new",
		"--dir", target,
		"--git-init=false",
	}, deps)
	if code != exitOK {
		t.Fatalf("interactive 0-arg TTY new exit code = %d, err=%s out=%s", code, errBuf.String(), out.String())
	}
	if !strings.Contains(errBuf.String(), "Sator Interactive Project Wizard") {
		t.Fatalf("expected prompts on stderr, got: %q", errBuf.String())
	}
	if !strings.Contains(out.String(), "Created wizard-app") {
		t.Fatalf("expected summary output on stdout, got:\n%s", out.String())
	}
	if _, err := os.Stat(filepath.Join(target, "internal", "storage", "sqlite", "store.go")); err != nil {
		t.Fatalf("expected sqlite adapter created by wizard: %v", err)
	}

	// 2. Supplying <name> on a TTY NEVER ambushes with the wizard unless --interactive is explicit.
	noAmbushTarget := filepath.Join(t.TempDir(), "no-ambush")
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "no-ambush",
		"--dir", noAmbushTarget,
		"--git-init=false",
	}, deps)
	if code != exitOK {
		t.Fatalf("new <name> on TTY exit code = %d, err=%s", code, errBuf.String())
	}
	if strings.Contains(errBuf.String(), "Sator Interactive Project Wizard") {
		t.Fatalf("supplying <name> on TTY must not trigger wizard, got stderr: %q", errBuf.String())
	}

	// 3. Stdin-only TTY (stdout piped) must NOT auto-trigger the wizard.
	stdinOnlyDeps := defaultDeps()
	stdinOnlyDeps.stdinIsTTY = func() bool { return true }
	stdinOnlyDeps.stdoutIsTTY = func() bool { return false }
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"new"}, stdinOnlyDeps)
	if code != exitUsage || strings.Contains(errBuf.String(), "Sator Interactive Project Wizard") {
		t.Fatalf("stdin-only TTY must not trigger wizard: code=%d err=%q", code, errBuf.String())
	}

	// 4. TERM=dumb must NOT auto-trigger the wizard even when both TTYs are true.
	t.Setenv("TERM", "dumb")
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"new"}, deps)
	if code != exitUsage || strings.Contains(errBuf.String(), "Sator Interactive Project Wizard") {
		t.Fatalf("TERM=dumb must not trigger wizard: code=%d err=%q", code, errBuf.String())
	}
}

func TestCLIUsageExitCodesAndCompletion(t *testing.T) {
	cases := [][]string{
		{"bogus"},
		{"new", "--non-interactive"},
		{"new", "--interactive", "--non-interactive"},
		{"new", "--interactive", "--json"},
		{"new", "../invalid", "--non-interactive"},
		{"new", "demo", "--unknown-flag"},
		{"completion"},
		{"completion", "powershell"},
		{"version", "extra-arg"},
	}
	for _, args := range cases {
		var out, errBuf bytes.Buffer
		code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, args, defaultDeps())
		if code != exitUsage {
			t.Errorf("args %v exit code = %d, want %d (stderr=%q)", args, code, exitUsage, errBuf.String())
		}
	}

	for _, shell := range []string{"bash", "zsh", "fish"} {
		var out, errBuf bytes.Buffer
		code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"completion", shell}, defaultDeps())
		if code != exitOK || out.Len() == 0 {
			t.Errorf("completion %s failed: code=%d len=%d err=%q", shell, code, out.Len(), errBuf.String())
		}
	}
}

func TestCLIModuleCollision(t *testing.T) {
	root := filepath.Join(t.TempDir(), "orders")
	t.Run("no Faber required", func(t *testing.T) {
		t.Setenv("PATH", "")
		args := []string{"new", "orders", "--module", "net", "--dir", root, "--api", "--json"}
		for _, flags := range [][]string{args, append(args, "--dry-run")} {
			out, stderr := runCLIForDoc(t, exitUsage, flags...)
			var env cliErrorEnvelope
			if err := json.Unmarshal([]byte(out), &env); err != nil || stderr != "" ||
				env.OK || env.Error.Code != "usage_error" || env.Error.ExitCode != exitUsage ||
				!strings.Contains(env.Error.Message, `"net"`) || !strings.Contains(env.Error.Message, "--module example.com/orders") {
				t.Fatalf("expected actionable usage error, got %q and %q", out, stderr)
			}
			if _, err := os.Lstat(root); !os.IsNotExist(err) {
				t.Fatalf("target created or inaccessible: %v", err)
			}
		}
	})
	t.Run("force preserves existing files", func(t *testing.T) {
		target := t.TempDir()
		keep := filepath.Join(target, "README.md")
		if err := os.WriteFile(keep, []byte("keep"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("SATOR_MODULE_PREFIX", "github.com")
		out, stderr := runCLIForDoc(t, exitUsage, "new", "jackc", "--dir", target, "--storage=postgres", "--force")
		if out != "" || !strings.Contains(stderr, `"github.com/jackc"`) ||
			!strings.Contains(stderr, `"github.com/jackc/pgx/v5/pgxpool"`) ||
			!strings.Contains(stderr, "--module example.com/jackc") {
			t.Fatalf("expected driver conflict, got %q and %q", out, stderr)
		}
		files, err := os.ReadDir(target)
		if err != nil || len(files) != 1 {
			t.Fatalf("unexpected target contents: %v, %v", files, err)
		}
		if content, err := os.ReadFile(keep); err != nil || string(content) != "keep" {
			t.Fatalf("existing file changed: %q, %v", content, err)
		}
	})
	runCLIForDoc(t, exitOK, "new", "orders", "--module", "example.com/orders", "--api", "--dir", root)
	t.Setenv("PATH", "")
	checkJSON(t, exitOK, "check", root, "--exact", "internal/api", "--json")
}

func TestCLINewUsesEnvPrefixAndAuthor(t *testing.T) {
	t.Setenv("SATOR_MODULE_PREFIX", "github.com/my-org/")
	t.Setenv("SATOR_AUTHOR", "Acme Platform")

	target := filepath.Join(t.TempDir(), "env-app")
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "env-app",
		"--dir", target,
		"--git-init=false",
		"--non-interactive",
		"--json",
	}, defaultDeps())
	if code != exitOK {
		t.Fatalf("new with env defaults failed: code=%d err=%s", code, errBuf.String())
	}

	var res scaffold.Result
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	if res.Project.Module != "github.com/my-org/env-app" {
		t.Errorf("module = %q, want github.com/my-org/env-app", res.Project.Module)
	}
	if res.Project.Author != "Acme Platform" {
		t.Errorf("author = %q, want Acme Platform", res.Project.Author)
	}
}

func TestCLINewStorageFlagVariantsAndWizardEngine(t *testing.T) {
	cases := []struct {
		name        string
		extraArgs   []string
		wantStorage string
		wantFile    string
	}{
		{"bare trailing --storage defaults to sqlite", []string{"--non-interactive", "--storage"}, "sqlite", "internal/storage/sqlite/store.go"},
		{"bare --storage before flag defaults to sqlite", []string{"--storage", "--api", "--non-interactive"}, "sqlite", "internal/storage/sqlite/store.go"},
		{"explicit postgres", []string{"--storage", "postgres", "--non-interactive"}, "postgres", "internal/storage/postgres/store.go"},
		{"explicit mysql with equals", []string{"--storage=mysql", "--non-interactive"}, "mysql", "internal/storage/mysql/store.go"},
		{"explicit mariadb", []string{"--storage", "mariadb", "--non-interactive"}, "mariadb", "internal/storage/mariadb/store.go"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "db-demo")
			args := append([]string{"new", "db-demo", "--dir", target, "--git-init=false", "--json"}, tc.extraArgs...)
			var out, errBuf bytes.Buffer
			code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, args, defaultDeps())
			if code != exitOK {
				t.Fatalf("args %v exit code = %d, err=%s", args, code, errBuf.String())
			}
			var res scaffold.Result
			if err := json.Unmarshal(out.Bytes(), &res); err != nil {
				t.Fatalf("decode json: %v", err)
			}
			if string(res.Project.Storage) != tc.wantStorage {
				t.Fatalf("storage = %q, want %q", res.Project.Storage, tc.wantStorage)
			}
			if _, err := os.Stat(filepath.Join(target, filepath.FromSlash(tc.wantFile))); err != nil {
				t.Fatalf("expected %s: %v", tc.wantFile, err)
			}
		})
	}

	// Unsupported storage engine returns usage exit code 64.
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "bad-db", "--dir", filepath.Join(t.TempDir(), "bad-db"), "--storage", "mongodb", "--non-interactive",
	}, defaultDeps())
	if code != exitUsage {
		t.Fatalf("unsupported storage exit code = %d, want %d (stderr=%q)", code, exitUsage, errBuf.String())
	}

	// Interactive wizard selecting postgres.
	t.Setenv("SATOR_LANG", "")
	t.Setenv("SATOR_DOCS_LANG", "")
	t.Setenv("SATOR_SPECS_LANG", "")
	wizTarget := filepath.Join(t.TempDir(), "wiz-pg")
	answers := strings.Join([]string{
		"go", "wiz-pg",
		"github.com/acme/wiz-pg",
		"Postgres wizard service",
		"",         // Language (defaults to en)
		"n",        // CLI
		"y",        // API
		"y",        // Storage
		"postgres", // Engine
		"n",        // Web
		"n",        // Daemon
		"n",        // Omarchy
		"y",        // Proceed?
	}, "\n") + "\n"
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(answers), &out, &errBuf, []string{
		"new", "wiz-pg", "--dir", wizTarget, "--git-init=false", "--interactive",
	}, defaultDeps())
	if code != exitOK {
		t.Fatalf("interactive postgres exit code = %d, err=%s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(wizTarget, "internal", "storage", "postgres", "store.go")); err != nil {
		t.Fatalf("expected postgres store.go created by wizard: %v", err)
	}
}

func TestCLIAgentJSONContractDryRunErrorsAndEnvSafety(t *testing.T) {
	// 1. version --json emits version and go_version.
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{"version", "--json"}, defaultDeps())
	if code != exitOK {
		t.Fatalf("version --json exit = %d, err=%s", code, errBuf.String())
	}
	var ver versionOutput
	if err := json.Unmarshal(out.Bytes(), &ver); err != nil {
		t.Fatalf("decode version json: %v (raw=%q)", err, out.String())
	}
	if ver.Version == "" || ver.GoVersion == "" {
		t.Fatalf("unexpected version json: %+v", ver)
	}

	// 2. new --dry-run --json previews files and capabilities without touching disk.
	dryTarget := filepath.Join(t.TempDir(), "dry-portal")
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "dry-portal",
		"--dir", dryTarget,
		"--storage", "postgres",
		"--web",
		"--dry-run",
		"--non-interactive",
		"--json",
	}, defaultDeps())
	if code != exitOK {
		t.Fatalf("new --dry-run --json exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
	}
	var dryRes scaffold.Result
	if err := json.Unmarshal(out.Bytes(), &dryRes); err != nil {
		t.Fatalf("decode dry-run json: %v", err)
	}
	if !dryRes.DryRun || !dryRes.FaberReady || dryRes.FaberHint != "" || dryRes.Workflow != "faber" || len(dryRes.Files) == 0 || len(dryRes.Capabilities) == 0 || len(dryRes.NextSteps) == 0 {
		t.Fatalf("unexpected dry-run result: %+v", dryRes)
	}
	if _, err := os.Stat(dryTarget); !os.IsNotExist(err) {
		t.Fatalf("expected --dry-run not to create %s, stat err=%v", dryTarget, err)
	}

	// Human dry-run prints Planned header without touching disk.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "dry-portal", "--dir", dryTarget, "--dry-run", "--non-interactive",
	}, defaultDeps())
	if code != exitOK || !strings.Contains(out.String(), "Planned (dry-run)") || !strings.Contains(out.String(), "faber init") {
		t.Fatalf("unexpected human dry-run: code=%d out=%s", code, out.String())
	}

	// 3. Usage error with --json emits structured JSON error envelope to stdout (exit 64).
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "../bad", "--non-interactive", "--json",
	}, defaultDeps())
	if code != exitUsage || errBuf.Len() != 0 {
		t.Fatalf("expected exit 64 with empty stderr, got code=%d stderr=%q", code, errBuf.String())
	}
	var errEnv cliErrorEnvelope
	if err := json.Unmarshal(out.Bytes(), &errEnv); err != nil {
		t.Fatalf("decode usage error json: %v (out=%q)", err, out.String())
	}
	if errEnv.OK || errEnv.Error.Code != "usage_error" || errEnv.Error.ExitCode != exitUsage || errEnv.Error.Hint == "" {
		t.Fatalf("unexpected usage error envelope: %+v", errEnv)
	}

	// 4. Operational error with --json emits structured JSON error envelope (exit 1).
	nonEmpty := t.TempDir()
	if err := os.WriteFile(filepath.Join(nonEmpty, "keep.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "clash-app", "--dir", nonEmpty, "--non-interactive", "--json",
	}, defaultDeps())
	if code != exitGeneric || errBuf.Len() != 0 {
		t.Fatalf("expected exit 1 with empty stderr, got code=%d stderr=%q", code, errBuf.String())
	}
	var opEnv cliErrorEnvelope
	if err := json.Unmarshal(out.Bytes(), &opEnv); err != nil {
		t.Fatalf("decode operational error json: %v (out=%q)", err, out.String())
	}
	if opEnv.OK || opEnv.Error.Code != "operational_error" || !strings.Contains(opEnv.Error.Hint, "--force") {
		t.Fatalf("unexpected operational error envelope: %+v", opEnv)
	}

	// 5. Human usage error prints actionable Hint on stderr.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "../bad", "--non-interactive",
	}, defaultDeps())
	if code != exitUsage || !strings.Contains(errBuf.String(), "Hint:") || !strings.Contains(errBuf.String(), "sator new --help") {
		t.Fatalf("expected usage hint on stderr, got code=%d stderr=%q", code, errBuf.String())
	}

	// 6. SATOR_NON_INTERACTIVE=1 suppresses auto-wizard even on a 0-arg TTY.
	t.Setenv("SATOR_NON_INTERACTIVE", "1")
	ttyDeps := defaultDeps()
	ttyDeps.stdinIsTTY = func() bool { return true }
	ttyDeps.stdoutIsTTY = func() bool { return true }
	ttyTarget := filepath.Join(t.TempDir(), "ci-safe")
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(""), &out, &errBuf, []string{
		"new", "ci-safe", "--dir", ttyTarget, "--git-init=false",
	}, ttyDeps)
	if code != exitOK || strings.Contains(errBuf.String(), "Interactive Project Wizard") {
		t.Fatalf("expected SATOR_NON_INTERACTIVE=1 to bypass wizard: code=%d stderr=%q", code, errBuf.String())
	}
}
func TestCLIWizardRetriesNumberedStorageImplicationsAndAbort(t *testing.T) {
	// 1. Retry loop recovers from invalid name, invalid language, invalid bool, and invalid storage; numbered selector chooses mariadb;
	// implication hints fire for --web (api) and --omarchy (cli).
	t.Setenv("SATOR_LANG", "")
	t.Setenv("SATOR_DOCS_LANG", "")
	t.Setenv("SATOR_SPECS_LANG", "")
	target := filepath.Join(t.TempDir(), "retry-app")
	answers := strings.Join([]string{
		"go", "../bad", // invalid name attempt 1
		"retry-app",                 // valid name attempt 2
		"github.com/acme/retry-app", // module
		"Wizard retry test",         // description
		"bad_lang",                  // invalid BCP-47 language attempt 1
		"pt-br",                     // valid language attempt 2 (normalized to pt-BR)
		"maybe",                     // invalid bool attempt 1
		"n",                         // CLI = false
		"n",                         // API = false
		"y",                         // Storage = true
		"9",                         // invalid storage attempt 1
		"4",                         // numbered selection -> mariadb
		"y",                         // Web = true (implies api)
		"n",                         // Daemon = false
		"y",                         // Omarchy = true (implies cli)
		"y",                         // Proceed? = true
	}, "\n") + "\n"

	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(answers), &out, &errBuf, []string{
		"new", "--dir", target, "--git-init=false", "--interactive",
	}, defaultDeps())
	if code != exitOK {
		t.Fatalf("wizard retry recovery exit = %d, err=%s out=%s", code, errBuf.String(), out.String())
	}
	for _, want := range []string{
		"Docs & specs language [en]:",
		"Language:     pt-BR",
		"1) sqlite [default]  2) postgres  3) mysql  4) mariadb",
		"--web -> enables api",
		"--omarchy -> enables cli",
		"Note: --web enables --api automatically.",
		"Note: --omarchy enables --cli automatically.",
		"Proceed? (Y/n)",
	} {
		if !strings.Contains(errBuf.String(), want) {
			t.Errorf("wizard stderr missing %q:\n%s", want, errBuf.String())
		}
	}
	if _, err := os.Stat(filepath.Join(target, "internal", "storage", "mariadb", "store.go")); err != nil {
		t.Fatalf("expected mariadb adapter from numbered selection 4: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "internal", "api", "server.go")); err != nil {
		t.Fatalf("expected implied api layer from --web: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "internal", "cli", "cli.go")); err != nil {
		t.Fatalf("expected implied cli layer from --omarchy: %v", err)
	}

	// 2. Answering 'n' to Proceed? aborts cleanly (exit 1) without creating target dir.
	abortTarget := filepath.Join(t.TempDir(), "aborted-app")
	abortAnswers := strings.Join([]string{
		"go", "aborted-app",
		"github.com/acme/aborted-app",
		"Aborted",
		"", // language default
		"n", "n", "n", "n", "n", "n",
		"n", // Proceed? -> no
	}, "\n") + "\n"
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader(abortAnswers), &out, &errBuf, []string{
		"new", "--dir", abortTarget, "--git-init=false", "--interactive",
	}, defaultDeps())
	if code != exitGeneric {
		t.Fatalf("aborted wizard exit = %d, want %d (err=%s)", code, exitGeneric, errBuf.String())
	}
	if _, err := os.Stat(abortTarget); !os.IsNotExist(err) {
		t.Fatalf("expected aborted wizard not to create %s, stat err=%v", abortTarget, err)
	}

	// 3. Exceeding max 3 invalid attempts fails with usage exit code 64.
	out.Reset()
	errBuf.Reset()
	code = execute(context.Background(), strings.NewReader("go\nBAD1\nBAD2\nBAD3\n"), &out, &errBuf, []string{
		"new", "--interactive",
	}, defaultDeps())
	if code != exitUsage {
		t.Fatalf("3 invalid attempts exit = %d, want %d (err=%s)", code, exitUsage, errBuf.String())
	}
}

func TestCLILanguageFlagsEnvPrecedenceAndWizard(t *testing.T) {
	// 1. Precedence matrix on `sator new` (aligned with Faber):
	//    --docs-lang > --lang > $SATOR_DOCS_LANG > $SATOR_LANG > en
	//    --specs-lang > --lang > $SATOR_SPECS_LANG > $SATOR_LANG > en
	newCases := []struct {
		name      string
		env       map[string]string
		extraArgs []string
		wantDocs  string
		wantSpecs string
	}{
		{
			name:      "defaults to en",
			wantDocs:  "en",
			wantSpecs: "en",
		},
		{
			name:      "SATOR_LANG sets both normalized",
			env:       map[string]string{"SATOR_LANG": "pt-br"},
			wantDocs:  "pt-BR",
			wantSpecs: "pt-BR",
		},
		{
			name:      "SATOR_DOCS_LANG overrides SATOR_LANG when no flag is passed",
			env:       map[string]string{"SATOR_LANG": "fr", "SATOR_DOCS_LANG": "pt-br"},
			wantDocs:  "pt-BR",
			wantSpecs: "fr",
		},
		{
			name:      "flag --lang overrides SATOR_LANG and specific env vars",
			env:       map[string]string{"SATOR_LANG": "fr", "SATOR_DOCS_LANG": "pt-br", "SATOR_SPECS_LANG": "de"},
			extraArgs: []string{"--lang", "es"},
			wantDocs:  "es",
			wantSpecs: "es",
		},
		{
			name:      "explicit --docs-lang overrides --lang while specs uses --lang",
			env:       map[string]string{"SATOR_SPECS_LANG": "pt-br"},
			extraArgs: []string{"--lang", "en", "--docs-lang", "es"},
			wantDocs:  "es",
			wantSpecs: "en",
		},
		{
			name:      "explicit --docs-lang and --specs-lang beat --lang and env vars",
			env:       map[string]string{"SATOR_LANG": "fr", "SATOR_DOCS_LANG": "de", "SATOR_SPECS_LANG": "it"},
			extraArgs: []string{"--lang", "es", "--docs-lang", "en", "--specs-lang", "pt-br"},
			wantDocs:  "en",
			wantSpecs: "pt-BR",
		},
	}

	for _, tc := range newCases {
		t.Run("new/"+tc.name, func(t *testing.T) {
			t.Setenv("SATOR_LANG", "")
			t.Setenv("SATOR_DOCS_LANG", "")
			t.Setenv("SATOR_SPECS_LANG", "")
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			target := filepath.Join(t.TempDir(), "lang-app")
			args := append([]string{"new", "lang-app", "--dir", target, "--dry-run", "--non-interactive", "--json"}, tc.extraArgs...)
			var out, errBuf bytes.Buffer
			code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, args, defaultDeps())
			if code != exitOK {
				t.Fatalf("exit = %d, out=%s err=%s", code, out.String(), errBuf.String())
			}
			var res scaffold.Result
			if err := json.Unmarshal(out.Bytes(), &res); err != nil {
				t.Fatalf("decode json: %v", err)
			}
			if res.Project.DocsLang != tc.wantDocs || res.Project.SpecsLang != tc.wantSpecs {
				t.Fatalf("got (docs=%q, specs=%q), want (%q, %q)", res.Project.DocsLang, res.Project.SpecsLang, tc.wantDocs, tc.wantSpecs)
			}
		})
	}

	// 2. Invalid language flags/env exit 64.
	for _, badArgs := range [][]string{
		{"new", "bad-lang", "--lang", "en_US", "--non-interactive"},
		{"new", "bad-lang", "--docs-lang", "english", "--non-interactive"},
		{"new", "bad-lang", "--specs-lang", "123", "--non-interactive"},
		{"new", "bad-lang", "--lang", "", "--non-interactive"},
	} {
		var out, errBuf bytes.Buffer
		if code := execute(context.Background(), strings.NewReader(""), &out, &errBuf, badArgs, defaultDeps()); code != exitUsage {
			t.Errorf("args %v exit = %d, want %d (stderr=%q)", badArgs, code, exitUsage, errBuf.String())
		}
	}

	// 3. Interactive wizard honors $SATOR_LANG default when user presses Enter.
	t.Setenv("SATOR_LANG", "pt-br")
	t.Setenv("SATOR_DOCS_LANG", "")
	t.Setenv("SATOR_SPECS_LANG", "")
	wizTarget := filepath.Join(t.TempDir(), "wiz-pt")
	wizAnswers := strings.Join([]string{
		"go", "wiz-pt",
		"github.com/acme/wiz-pt",
		"PT wizard service",
		"", // accept $SATOR_LANG default [pt-BR]
		"n", "n", "n", "n", "n", "n",
		"y",
	}, "\n") + "\n"
	var out, errBuf bytes.Buffer
	code := execute(context.Background(), strings.NewReader(wizAnswers), &out, &errBuf, []string{
		"new", "--dir", wizTarget, "--git-init=false", "--interactive",
	}, defaultDeps())
	if code != exitOK {
		t.Fatalf("wizard $SATOR_LANG exit = %d, err=%s", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "Docs & specs language [pt-BR]:") {
		t.Fatalf("expected wizard prompt with [pt-BR] default, got:\n%s", errBuf.String())
	}
	agentsBytes, err := os.ReadFile(filepath.Join(wizTarget, "AGENTS.md"))
	if err != nil || !strings.Contains(string(agentsBytes), "# Diretrizes do Repositório: wiz-pt") {
		t.Fatalf("expected pt-BR AGENTS.md from wizard, err=%v", err)
	}

	// 3b. A docs/specs split resolved from flags or environment skips the combined language
	// prompt, so the wizard cannot collapse it into one language.
	splitCases := []struct {
		name      string
		env       map[string]string
		extraArgs []string
	}{
		{name: "flags", extraArgs: []string{"--docs-lang", "en", "--specs-lang", "pt-br"}},
		{name: "env", env: map[string]string{"SATOR_SPECS_LANG": "pt-br"}},
	}
	for _, tc := range splitCases {
		t.Run("wizard keeps split from "+tc.name, func(t *testing.T) {
			t.Setenv("SATOR_LANG", "")
			t.Setenv("SATOR_DOCS_LANG", "")
			t.Setenv("SATOR_SPECS_LANG", "")
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			target := filepath.Join(t.TempDir(), "wiz-split")
			answers := strings.Join([]string{
				"go", "wiz-split",
				"github.com/acme/wiz-split",
				"Split language service",
				"n", "n", "n", "n", "n", "n", // no language answer: the prompt is skipped
				"y",
			}, "\n") + "\n"
			args := append([]string{"new", "--dir", target, "--git-init=false", "--interactive"}, tc.extraArgs...)
			var out, errBuf bytes.Buffer
			if code := execute(context.Background(), strings.NewReader(answers), &out, &errBuf, args, defaultDeps()); code != exitOK {
				t.Fatalf("split wizard exit = %d, err=%s", code, errBuf.String())
			}
			if !strings.Contains(errBuf.String(), "Languages: docs=en, specs=pt-BR (from flags/env)") {
				t.Errorf("expected wizard to report the resolved split, got:\n%s", errBuf.String())
			}
			if strings.Contains(errBuf.String(), "Docs & specs language") {
				t.Errorf("wizard must not prompt for a combined language when docs and specs differ:\n%s", errBuf.String())
			}
		})
	}
}
func FuzzNormalizeArgs(f *testing.F) {
	seeds := []string{
		"",
		"new\x00app\x00--storage",
		"new\x00app\x00--storage\x00--api",
		"new\x00app\x00--storage\x00postgres",
		"new\x00--storage\x00orders",
		"--json\x00new\x00--storage\x00orders",
		"new\x00app\x00--\x00--storage",
		"version\x00--storage",
		"completion\x00bash",
		"help\x00new",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		var orig []string
		if raw != "" {
			orig = strings.Split(raw, "\x00")
		}
		snapshot := slices.Clone(orig)

		out := normalizeArgs(orig)
		if !slices.Equal(orig, snapshot) {
			t.Fatalf("normalizeArgs mutated input slice: got %v, want %v", orig, snapshot)
		}
		if len(out) != len(orig) {
			t.Fatalf("len(out)=%d, want %d", len(out), len(orig))
		}
		if newCommandIndex(orig) < 0 {
			if !slices.Equal(out, orig) {
				t.Fatalf("non-new command modified: %v -> %v", orig, out)
			}
		}
		// Arguments after "--" must remain untouched.
		if idx := slices.Index(orig, "--"); idx >= 0 {
			if !slices.Equal(out[idx:], orig[idx:]) {
				t.Fatalf("args after -- modified: %v -> %v", orig[idx:], out[idx:])
			}
		}
		// Must be idempotent.
		again := normalizeArgs(out)
		if !slices.Equal(again, out) {
			t.Fatalf("normalizeArgs not idempotent: %v -> %v -> %v", orig, out, again)
		}
	})
}

func TestCLIErgonomicsJSONAndDryRunWithoutFaber(t *testing.T) {
	// 1. Persistent --json works before subcommands (`sator --json new ...` and `sator -v --json`).
	var out, errBuf bytes.Buffer
	code := execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"--json", "new", "demo", "--dry-run"}, defaultDeps())
	if code != exitOK || errBuf.Len() != 0 {
		t.Fatalf("--json before new failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}
	var res scaffold.Result
	if err := json.Unmarshal(out.Bytes(), &res); err != nil || !res.DryRun || res.Project.Name != "demo" {
		t.Fatalf("unexpected --json new result: err=%v res=%+v", err, res)
	}

	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"-v", "--json"}, defaultDeps())
	if code != exitOK || errBuf.Len() != 0 || !strings.Contains(out.String(), `"go_version"`) {
		t.Fatalf("-v --json failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}

	// 2. --json on completion is rejected with exit 64.
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"completion", "bash", "--json"}, defaultDeps())
	if code != exitUsage || errBuf.Len() != 0 || !strings.Contains(out.String(), `"usage_error"`) {
		t.Fatalf("completion --json: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}

	// 3. Value spelled "--json" after a string flag does NOT trigger JSON mode.
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"new", "--description", "--json"}, defaultDeps())
	if code != exitUsage || out.Len() != 0 || !strings.Contains(errBuf.String(), "Error:") {
		t.Fatalf("flag value --json triggered JSON mode: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	// 4. JSON output does not HTML-escape angle brackets like <name>.
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"new", "--non-interactive", "--json"}, defaultDeps())
	if code != exitUsage || !strings.Contains(out.String(), "<name>") || strings.Contains(out.String(), `\u003c`) {
		t.Fatalf("expected unescaped <name> in JSON error, got: %s", out.String())
	}

	// 5. `sator help <unknown>` exits 64, and typos suggest a command.
	out.Reset()
	errBuf.Reset()
	if code := execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"help", "bogus"}, defaultDeps()); code != exitUsage {
		t.Fatalf("help bogus exit = %d, want %d (err=%q)", code, exitUsage, errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"nwe"}, defaultDeps())
	if code != exitUsage || !strings.Contains(errBuf.String(), "Did you mean sator new?") {
		t.Fatalf("typo suggestion missing: code=%d err=%q", code, errBuf.String())
	}

	// 6. Bare `--storage orders` treats `orders` as <name> and defaults storage to sqlite,
	//    while `new orders --storage mongodb` still reports unsupported storage.
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"new", "--storage", "orders", "--dry-run", "--json"}, defaultDeps())
	if code != exitOK {
		t.Fatalf("bare --storage orders failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}
	var bareRes scaffold.Result
	if err := json.Unmarshal(out.Bytes(), &bareRes); err != nil || bareRes.Project.Name != "orders" || bareRes.Project.Storage != "sqlite" {
		t.Fatalf("unexpected bare --storage orders result: err=%v res=%+v", err, bareRes)
	}
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"new", "orders", "--storage", "mongodb", "--dry-run"}, defaultDeps())
	if code != exitUsage || !strings.Contains(errBuf.String(), `unsupported storage "mongodb"`) {
		t.Fatalf("expected unsupported storage error, got code=%d err=%q", code, errBuf.String())
	}

	// 7. Grouped flags in `sator new --help` and EXIT CODES in `sator version --help`.
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"new", "--help"}, defaultDeps())
	if code != exitOK {
		t.Fatalf("new --help exit = %d", code)
	}
	for _, section := range []string{"PROJECT FLAGS", "GO CAPABILITY FLAGS", "LANGUAGE FLAGS", "MODE AND SAFETY FLAGS", "GLOBAL FLAGS", "preview"} {
		if !strings.Contains(out.String(), section) {
			t.Errorf("new --help missing %q:\n%s", section, out.String())
		}
	}
	out.Reset()
	errBuf.Reset()
	if code := execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"version", "--help"}, defaultDeps()); code != exitOK || !strings.Contains(out.String(), "EXIT CODES:") {
		t.Fatalf("version --help missing EXIT CODES: code=%d out=%s", code, out.String())
	}

	// 8. Missing Faber succeeds on --dry-run (JSON + human Hint:) and fails with Hint: on real write.
	t.Setenv("PATH", t.TempDir())
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"new", "orders", "--api", "--storage", "--dry-run", "--json"}, defaultDeps())
	if code != exitOK || errBuf.Len() != 0 {
		t.Fatalf("dry-run without faber failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}
	var noFaberPlan scaffold.Result
	if err := json.Unmarshal(out.Bytes(), &noFaberPlan); err != nil || noFaberPlan.FaberReady || !strings.Contains(noFaberPlan.FaberHint, scaffold.FaberInstallURL) {
		t.Fatalf("unexpected dry-run without faber JSON: err=%v res=%+v", err, noFaberPlan)
	}
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"new", "orders", "--dry-run"}, defaultDeps())
	if code != exitOK || !strings.Contains(out.String(), "faber not ready") || !strings.Contains(out.String(), "Hint:") {
		t.Fatalf("human dry-run without faber missing hint: code=%d out=%s", code, out.String())
	}
	out.Reset()
	errBuf.Reset()
	code = execute(t.Context(), strings.NewReader(""), &out, &errBuf, []string{"new", "orders", "--dir", filepath.Join(t.TempDir(), "orders"), "--json"}, defaultDeps())
	var failEnv cliErrorEnvelope
	if code != exitGeneric || json.Unmarshal(out.Bytes(), &failEnv) != nil || !strings.Contains(failEnv.Error.Hint, scaffold.FaberInstallURL) {
		t.Fatalf("real write without faber missing structured hint: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}
}
