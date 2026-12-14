# CLI reference

```text
sator <command> [arguments] [flags]
```

Every command prints its own help with `--help`. This page documents all commands, flags, defaults, validation rules, the interactive wizard and the JSON contracts.

## Conventions

| Topic | Rule |
|---|---|
| Output | Human-readable summary by default. `--json` is a persistent root flag (`sator --json new ...` and `sator new ... --json` both work) and prints one JSON document on stdout, including on errors. |
| Preview | `sator new --dry-run` validates inputs, renders every file in memory and probes Faber without writing to disk or running `faber init`. A missing or incompatible Faber does not fail `--dry-run`. |
| Prompts | Supplying `<name>` never opens prompts. Omitting `<name>` on an interactive TTY (`stdin` and `stdout` both terminals, `TERM != dumb`) opens the wizard on stderr. |
| Workflow | Real generation requires a compatible [Faber](https://opus-domini.github.io/faber/#/getting-started/installation) CLI (manifest schema `>= 3`) on `PATH` and runs `faber init` in the target directory. |

| Exit code | Meaning |
|---|---|
| `0` | Command succeeded (including `--dry-run` previews). |
| `1` | Operational failure: missing or incompatible Faber on a real write, `faber init` failure, target that already uses Faber, non-empty target without `--force`, cross-stack `--force` conflict, aborted wizard or I/O error. |
| `64` | Invalid usage: unknown command, invalid flag, bad project name, invalid module path, unsupported storage engine, Go version below floor, incompatible flag combination or invalid language tag. |

## Commands

| Command | Purpose |
|---|---|
| [`sator new [name]`](#sator-new) | Generate a Go project or standalone TypeScript service and initialize Faber. |
| [`sator version`](#sator-version) | Print the Sator version, commit and Go runtime (`sator -v` and `sator --version` print the short line). |
| [`sator completion <shell>`](#sator-completion) | Print a shell completion script for `bash`, `zsh` or `fish`. |
| `sator help [command]` | Show help for a command. Exits `64` on an unknown topic. |

## sator new

```bash
sator new [name] [flags]
```

### Target and stack flags

| Flag | Default | Effect |
|---|---|---|
| `--stack <name>` | `go` | Project stack: `go` or `typescript` (preview, standalone Node.js HTTP service). |
| `--dir <path>` | `./<name>` | Target directory. Rejected if non-empty unless `--force` is passed, and always rejected when it already uses Faber (holds `.faber.json`): a project is generated once. |
| `--git-init` | `true` | Run `git init -b main` when `.git` does not already exist. Pass `--git-init=false` to skip. |
| `--force` | `false` | Allow overwriting matching paths in a non-empty directory that is not a project yet. Never overwrites across stacks (blocks Go over `package.json` and TypeScript over `go.mod`) and never writes into a directory that already uses Faber. |
| `--dry-run` | `false` | Validate inputs, compute planned files and soft-probe Faber without touching disk. |

### Metadata and language flags

| Flag | Default | Effect |
|---|---|---|
| `--module <path>` | `$SATOR_MODULE_PREFIX/<name>` or `example.com/<name>` | Go module path. Go stack only. |
| `--author <name>` | `$SATOR_AUTHOR` or `Maintainer` | Maintainer name for `LICENSE` and metadata. Single line, no ASCII control characters. |
| `--description <text>` | `Go project crafted with sator` or `TypeScript service crafted with sator` | Short project description. Single line, no ASCII control characters. |
| `--go-version <ver>` | `1.27.5` | Go toolchain pin for `go.mod` and `mise.toml`. Go stack only. |
| `--lang <tag>` | `$SATOR_LANG` or `en` | Default BCP-47 language for both `docs/` and `specs/`. |
| `--docs-lang <tag>` | Resolved via [Languages](#languages) | BCP-47 language for living documentation (`docs/`). |
| `--specs-lang <tag>` | Resolved via [Languages](#languages) | BCP-47 language for Faber initiative records (`specs/`). |

### Go capability flags

TypeScript already includes HTTP and rejects all Go-only flags (`--module`, `--go-version`, `--cli`, `--api`, `--storage`, `--web`, `--daemon`, `--omarchy`) with exit code `64`.

| Flag | Default | Implies | Effect |
|---|---|---|---|
| `--cli` | `false` | — | Grouped Cobra CLI (`internal/cli/`): `version`, `doctor`, `completion`, plus `serve`/`daemon`. |
| `--api` | `false` | — | Stdlib `net/http` server (`internal/api/`) with `/livez`, `/readyz` and `/api/v1/status`. |
| `--storage [engine]` | `none` | — | Isolated SQL adapter (`internal/storage/<engine>/`): `sqlite`, `postgres`, `mysql`, `mariadb`, or `none`. Bare `--storage` (at end of args, before another flag, or before a non-engine positional name) defaults to `sqlite`. |
| `--web` | `false` | `--api` | Vite + React + TypeScript SPA in `web/` embedded into the Go binary via `internal/ui/`. |
| `--daemon` | `false` | — | Signal-driven background runner (`internal/daemon/`) and `packaging/systemd/<name>.service`. |
| `--omarchy` | `false` | `--cli` | Embedded Omarchy desktop bar QML plugin (`internal/omarchy/plugin/`). |

### Interaction and output flags

| Flag | Default | Effect |
|---|---|---|
| `--interactive` | `false` | Force the interactive wizard. Conflicts with `--non-interactive` and `--json`. |
| `--non-interactive` | `false` | Disable prompts and fail with exit `64` if `<name>` is missing. |
| `--json` | `false` | Emit one JSON document on stdout. Disables automatic prompts. |

## Validation rules

### Project names

- Both stacks require lowercase kebab-case of **2 to 64 characters** (`^[a-z][a-z0-9-]{0,62}[a-z0-9]$`), no consecutive hyphens (`--`), and no path separators or `..`.
- **Go stack** additionally strips hyphens to form the public package name (`pkg/<pkg>/`) and rejects:
  - Go language keywords (checked via `go/token.Lookup`, such as `type`, `map`, `select`)
  - Reserved Go directories (`main`, `internal`, `vendor`, `testdata`)
  - Invalid or Windows-reserved Go import paths (checked via `golang.org/x/mod/module.CheckImportPath`, such as `aux`, `au-x`, `con`)
- **TypeScript stack** allows names such as `main` that are valid kebab-case slugs without Go package constraints.

### Go version floors

- Accepted format: `X.Y` or `X.Y.Z`. A two-part `X.Y` value is normalized to `X.Y.0` because `GOTOOLCHAIN` requires a concrete patch version.
- **Minimum `1.25`:** required by `os.Root.ReadFile` in the generated documentation sidebar test.
- **Minimum `1.26` with `--storage sqlite`:** required by the pinned `modernc.org/sqlite` driver.

### Module paths

- Must satisfy `module.CheckImportPath` with no leading/trailing `/`, no `..`, and no segments starting or ending with `.`.

## Languages

Code, comments, CLI copy, Makefile targets and commits stay in English (`en`). Documentation (`docs/`) and initiative specifications (`specs/`) resolve independently from the first source that has a value, matching Faber's precedence:

| Order | Documentation (`docs_lang`) | Initiative records (`specs_lang`) |
|---|---|---|
| 1 | `--docs-lang` | `--specs-lang` |
| 2 | `--lang` | `--lang` |
| 3 | `$SATOR_DOCS_LANG` | `$SATOR_SPECS_LANG` |
| 4 | `$SATOR_LANG` | `$SATOR_LANG` |
| 5 | `en` | `en` |

Tags are normalized to canonical BCP-47 casing (for example `pt-br` becomes `pt-BR`). Both `pt-BR` and `pt` select Brazilian Portuguese starter documentation templates; other tags keep English template prose while recording the chosen languages in `AGENTS.md` and passing `--docs-lang` / `--specs-lang` to `faber init`.

## Interactive wizard

Running `sator new` with no `<name>` starts the wizard when both `stdin` and `stdout` are terminals, `TERM` is not `dumb`, and none of `--non-interactive`, `--json`, `CI=true` or `SATOR_NON_INTERACTIVE=1` is set. Pass `--interactive` to force prompts explicitly.

- All prompts write to **stderr** so stdout stays clean for the final summary.
- Each invalid entry allows up to **3 attempts** before failing with exit `64`.
- Boolean prompts accept `y`/`yes`/`s`/`sim` and `n`/`no`/`nao`/`não`.
- Storage prompts accept `1`–`4` or engine names (`sqlite`, `postgres`, `mysql`, `mariadb`).
- Enabling `--web` or `--omarchy` prints an implication note (`--api` / `--cli`).
- If `docs_lang` and `specs_lang` were already split via flags or environment variables, the wizard preserves both instead of overwriting them with a single prompt.
- Answering `n` at `Proceed?` aborts cleanly without writing and exits `1`.

## sator version

```bash
sator version
sator version --json
sator -v
```

`sator version --json` prints build metadata:

```json
{
  "version": "0.0.2",
  "commit": "a1b2c3d",
  "go_version": "go1.27.5"
}
```

`commit` is omitted on unstamped builds when unavailable.

## sator completion

```bash
sator completion bash
sator completion zsh
sator completion fish
```

Emits the completion script to stdout (exit `0`) or exits `64` on a missing or unsupported shell. The [release installer](../getting-started/installation.md) installs completions automatically under XDG user directories (`~/.local/share/bash-completion/completions`, `~/.local/share/zsh/site-functions`, `~/.config/fish/completions`).

## JSON output

Every `--json` invocation prints one indented JSON document to stdout with HTML characters unescaped (`<name>` stays `<name>`).

### Dry-run plan (`sator new --dry-run --json`)

When Faber is installed and compatible (`"faber_ready": true`):

```json
{
  "workflow": "faber",
  "faber_ready": true,
  "target_dir": "/home/you/orders",
  "dry_run": true,
  "project": {
    "stack": "go",
    "name": "orders",
    "module": "example.com/orders",
    "author": "Maintainer",
    "description": "Go project crafted with sator",
    "go_version": "1.27.5",
    "docs_lang": "en",
    "specs_lang": "en",
    "cli": false,
    "api": true,
    "storage": "sqlite",
    "web": false,
    "daemon": false,
    "omarchy": false,
    "git_init": true
  },
  "capabilities": [
    "api",
    "storage:sqlite"
  ],
  "files": [
    ".editorconfig",
    ".github/workflows/ci.yml",
    "cmd/orders/main.go",
    "internal/api/server.go",
    "internal/health/health.go",
    "internal/storage/sqlite/store.go"
  ],
  "git_inited": false,
  "next_steps": [
    "Re-run without --dry-run to write files and initialize Faber"
  ]
}
```

When Faber is missing or older than schema 3, `--dry-run --json` still exits `0`, lists every planned Sator file, sets `"faber_ready": false` and includes `"faber_hint"` with the installation link:

```json
{
  "workflow": "faber",
  "faber_ready": false,
  "faber_hint": "Install Faber from https://opus-domini.github.io/faber/#/getting-started/installation before running without --dry-run",
  "target_dir": "/home/you/orders",
  "dry_run": true
}
```

| Field | Meaning |
|---|---|
| `workflow` | Always `"faber"`. Faber manages its own `.agents/skills/` and `.faber.json` files during real generation. |
| `faber_ready` | Present on `--dry-run` (`true` or `false`) and `true` after real generation. |
| `faber_hint` | Present when `faber_ready` is `false`; actionable next step. |
| `project.stack` | `"go"` or `"typescript"`. Read this first: `project.api` and `capabilities` list optional Go flags; TypeScript includes HTTP in its base files (`capabilities: []`). |
| `files` | Sorted repository-relative paths written by Sator. |
| `git_inited` | `true` only when Sator itself ran `git init -b main`. |
| `next_steps` | Ordered commands for the generated project. A baseline commit line appears only when `git_inited` is `true`. |

### Error envelope

Failures with `--json` print a single object on stdout with `ok: false` and leave stderr empty:

```json
{
  "ok": false,
  "error": {
    "code": "operational_error",
    "message": "sator new requires faber on PATH: exec: \"faber\": executable file not found in $PATH",
    "exit_code": 1,
    "hint": "Install Faber from https://opus-domini.github.io/faber/#/getting-started/installation and ensure it is on PATH"
  }
}
```

`error.code` is `"usage_error"` (exit `64`) or `"operational_error"` (exit `1`). `error.hint` is included whenever Sator has an actionable recovery step (and printed as `Hint:` on stderr in text mode).

## Environment variables

| Variable | Effect |
|---|---|
| `SATOR_MODULE_PREFIX` | Default Go module prefix (for example `github.com/acme` produces `github.com/acme/<name>`). |
| `SATOR_AUTHOR` | Default `--author` value. |
| `SATOR_LANG` | Fallback BCP-47 language for both docs and specs. |
| `SATOR_DOCS_LANG` | Fallback BCP-47 language for living documentation (`docs/`). |
| `SATOR_SPECS_LANG` | Fallback BCP-47 language for initiative specifications (`specs/`). |
| `SATOR_NON_INTERACTIVE` | Set to `1`, `true`, `yes` or `on` to disable automatic wizard prompts. |
| `CI` | Any truthy value disables automatic wizard prompts. |

**Next:** [How Sator works](../internals/architecture.md) · [Day-2 ownership](../guides/day-two.md)
