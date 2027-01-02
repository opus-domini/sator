<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/images/logo.svg" />
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/images/logo-light.svg" />
    <img src="docs/assets/images/logo.svg" alt="Sator" width="320" />
  </picture>
  <p><strong>Create Go and TypeScript projects. Check Go architecture claims as the code changes.</strong></p>
  <p>
    <a href="https://github.com/opus-domini/sator/actions/workflows/ci.yml"><img src="https://github.com/opus-domini/sator/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
    <a href="https://github.com/opus-domini/sator/releases"><img src="https://img.shields.io/github/v/release/opus-domini/sator" alt="Latest release"></a>
    <a href="LICENSE"><img src="https://img.shields.io/github/license/opus-domini/sator" alt="MIT license"></a>
  </p>
  <p>
    <a href="https://opus-domini.github.io/sator/"><strong>Documentation</strong></a> ·
    <a href="https://opus-domini.github.io/sator/#/getting-started/comparison">Compare approaches</a> ·
    <a href="https://opus-domini.github.io/sator/#/reference/cli">CLI reference</a>
  </p>
</div>

Sator is a single Go binary that generates runnable Go projects (stdlib `net/http`, Cobra CLI, SQLite/PostgreSQL/MySQL/MariaDB, embedded Vite + React UI, systemd daemon, or Omarchy plugin) and zero-dependency TypeScript services (preview).

`sator new` creates the project once and initializes [Faber](https://opus-domini.github.io/faber/) for requirements, plans and reviews. Your team owns the files and can build, test and ship without either CLI.

## Review an existing Go project

**Where should I start?** Run `sator inspect` at the module root. [Find a package](https://opus-domini.github.io/sator/#/guides/day-two?id=choose-a-package) by its direct imports and importers, even with no diagram. If you have an overview, see which part of the code it describes.

**What changed in this PR?** Run `sator review --base ../before ./orders` on two stable copies of the same Go module. Find each added or removed import by file and line. See whether a removed import still has an indirect path. If a diagram exists, the report separates new findings from inherited ones. [Try the two-directory workflow](https://opus-domini.github.io/sator/#/guides/day-two?id=compare-two-revisions).

**Imports stayed the same. What else should I read?** Run `sator affected --base ../before ./orders` to [find consumers of changed code](https://opus-domini.github.io/sator/#/guides/day-two?id=find-consumers-of-changed-code). It lists packages with non-test Go edits and points to the first import connecting each unchanged consumer to a change.

**Who depends on this package?** Run `sator impact internal/health ./orders` to list its direct and indirect importers. Follow a specific path with `sator why internal/api internal/health ./orders`. Both commands show where to look in the source.

After a refactor, see which documented imports disappeared and which imports are missing from the map. After a Go upgrade, check whether `mise.toml` still pins a version that meets `go.mod`. The [offline review](https://opus-domini.github.io/sator/#/guides/day-two?id=review-a-go-module) works on hand-written modules too. It needs no installed Go, Git, mise or Faber.

```bash
sator check ./orders
sator check ./orders --only go.direct-import
sator check ./orders --exact internal/api
```

Read both rows in a combined review. It can pass on the pin alone. Use `--only go.direct-import` to require a supported import diagram. Add `--exact` for each package whose outgoing imports the diagram should show in full.

**No diagram yet?** Pick a source package and [preview a map](https://opus-domini.github.io/sator/#/guides/day-two?id=preview-your-first-map). Review the proposed arrows before copying anything. Neither command writes to the project.

```bash
sator map ./orders --from internal/api
sator map ./orders --from internal/api --json
```

Already have a summary? [Keep a separate detail page](https://opus-domini.github.io/sator/#/guides/day-two?id=keep-a-separate-detail-page) with `sator map ./orders --from internal/api --page docs/architecture/api.md`. Check each page with its own command.

## Why

An LLM can scaffold a repository in ten seconds. What breaks on commit one is the structure.

| What breaks first | What Sator puts in the repository |
|---|---|
| **Package boundaries.** Domain logic starts importing HTTP handlers or SQL drivers. | `make lint` runs `depguard` in Go and requires literal local imports in the TypeScript domains selected in `.oxlintrc.json`. |
| **False-green tests.** A renamed test filter matches zero tests and exits `0`. | `scripts/go-test-nonempty.sh` and `scripts/test-nonempty.mjs` fail whenever no matching test passes or a test is skipped. |
| **Leaky health checks.** A database outage fails liveness, or `/status` exposes connection strings. | Separate `/livez` (no DB call), `/readyz` (`503` on ping failure), and error-redacted `/api/v1/status` backed by mutation-tested handlers. |
| **Template-replay lock-in.** Generator updates fight local edits across repositories. | One-shot generation with no update manifest and zero generator dependency in build, test, or CI. |

## What you get

Preview any scaffold before writing files—even before installing Faber:

```console
$ sator new orders --api --storage --dry-run
Planned (dry-run) orders (go)
  Module:       example.com/orders
  Target:       /home/you/orders
  Language:     en
  Capabilities: base, api, storage:sqlite
  Sator files:  29
  Workflow:     faber init
```

```text
orders/
├── cmd/orders/main.go                    # Entrypoint wiring store, clock, and graceful shutdown
├── internal/health/{health,storage}.go   # Transport-free domain report and narrow Pinger port
├── internal/api/{server,dto}.go          # Stdlib net/http: /livez, /readyz, /api/v1/status
├── internal/storage/sqlite/store.go      # Pure-Go modernc.org/sqlite adapter + live-DB test hook
├── internal/contract/docs_test.go        # Rejects broken sidebar links and orphaned docs pages
├── scripts/go-test-nonempty.sh           # Fails CI if a test filter selects zero passing tests
├── .golangci.yml                         # 23 linters + depguard rules protecting package layers
├── .github/workflows/ci.yml              # SHA-pinned GitHub Actions for ci-fast and vuln scan
├── docs/architecture/adr/                # Initial ADR ready for faber adr check
├── mise.toml & Makefile                  # Pinned tool versions, ci-fast, ci-full, docs-check
└── AGENTS.md                             # Repository rules for humans and coding agents
```

Those import boundaries have teeth. Drop `import "net/http"` into `internal/health/leak.go` and run `make lint`:

```console
$ make lint
internal/health/leak.go:3:8: import 'net/http' is not allowed from list 'health-boundary': HTTP belongs in the transport package (depguard)
import "net/http"
       ^
1 issues:
* depguard: 1
```

### Composable scaffolds

Run `sator new` in an interactive terminal for the guided wizard, or pass a project name and flags directly:

| Starting point | Command | What it adds |
|---|---|---|
| Go base | `sator new demo` | Health domain, 23 linters (`depguard`), docs check, CI, `mise.toml` |
| Go CLI | `sator new ledger --cli` | Grouped Cobra commands, JSON output, shell completions |
| Go HTTP + SQL | `sator new orders --api --storage` | Stdlib `net/http` probes + SQLite (`--storage postgres\|mysql\|mariadb` supported) |
| Go + React UI | `sator new portal --web` | Single Go binary serving an embedded Vite + React + TS SPA (implies `--api`) |
| Go daemon / plugin | `--daemon`, `--omarchy` | Signal-handled lifecycle + systemd user unit; Omarchy bar plugin (implies `--cli`) |
| TypeScript · preview | `sator new pulse --stack typescript` | Standalone Node.js HTTP service, 0 runtime deps, Oxlint, compiled-process test |

Need bilingual team documentation? Pass `--docs-lang` and `--specs-lang` (or `--lang pt-BR`) to localize guides and specs while keeping code, CLI output, and commits in English.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/sator/main/install.sh | bash
```

Static binaries for Linux and macOS (`amd64` and `arm64`). Each installer checks the release SHA-256 digest, installs to `~/.local/bin`, **never uses `sudo`**, and **never edits shell profiles**. [Inspect the script](install.sh) or [verify the Sigstore signature](https://opus-domini.github.io/sator/#/getting-started/installation?id=verify-the-signature).

Want to inspect a plan before installing Faber? Install Sator alone and run `sator new orders --api --storage --dry-run --json`—previews run without Faber and report `"faber_ready": false` with an install hint. Writing a project requires Faber on `PATH`.

## How Sator and Faber fit together

| Owner | Scope | Lifecycle |
|---|---|---|
| **Sator** | Starter source, tests, linter boundaries, `Makefile`, CI, starter docs | `sator new` writes once. Run `sator check` on demand to review a Go module. |
| **[Faber](https://opus-domini.github.io/faber/)** | `.agents/skills/faber-*/`, `specs/README.md`, `.faber.json`, optional `docs/assets/faber/` | Initialized by `sator new`; maintained via `faber update` and inspected via `faber ui` |
| **Your team** | Every application file, dated records under `specs/`, local `.work/`, and Day-2 changes | Builds, tests, and ships with native Go or Node.js tools alone |

## What Sator does not do

- **No `sator update` or template replay.** After generation, your team owns every file and never reconciles upstream template diffs.
- **No runtime or CI lock-in.** Generated repositories pass `make ci-fast` and `make ci-full` with neither Sator nor Faber on `PATH`.
- **No framework, ORM, or cloud lock-in.** Go starters use stdlib `net/http` and direct SQL drivers; TypeScript ships zero runtime npm dependencies.
- **No replacing Day-2 engineering judgment.** Sator sets the first boundary and check; your team adds new domains, migrations, and rules as requirements evolve.

## Built to be verified

Sator tests its own starters the way it expects generated teams to test theirs: all 64 Go capability combinations are parsed with `go/parser` and verified 1-to-1 against their generated Mermaid architecture diagrams, generated health endpoints are validated against 7 deliberate code mutations, filesystem writes are confined with Go's `os.Root` and reject symlinks, and generated TypeScript apps are tested inside a clean `env -i` environment with neither CLI on `PATH`. See [How Sator works](https://opus-domini.github.io/sator/#/internals/architecture).

## Documentation

| I want to | Start here |
|---|---|
| Decide whether Sator fits my team | [Why Sator?](https://opus-domini.github.io/sator/#/getting-started/why) · [Compare approaches](https://opus-domini.github.io/sator/#/getting-started/comparison) |
| Install and run a project in 60 seconds | [Install Sator](https://opus-domini.github.io/sator/#/getting-started/installation) · [Your first project](https://opus-domini.github.io/sator/#/getting-started/quickstart) |
| Explore Go options, architecture, and SQL recipes | [Go scaffolds](https://opus-domini.github.io/sator/#/stacks/go) · [Architecture](https://opus-domini.github.io/sator/#/stacks/go-architecture) · [Recipes](https://opus-domini.github.io/sator/#/stacks/go-recipes) |
| Try the zero-dependency TypeScript starter | [TypeScript service (preview)](https://opus-domini.github.io/sator/#/stacks/typescript) |
| Add a feature or prove checks catch regressions | [Build your first feature](https://opus-domini.github.io/sator/#/guides/first-feature) · [Prove your checks fail](https://opus-domini.github.io/sator/#/guides/verification) |
| Evolve a generated repo or recover `faber init` | [Day-2 ownership and Faber](https://opus-domini.github.io/sator/#/guides/day-two) |
| Automate generation or read JSON contracts | [CLI and JSON reference](https://opus-domini.github.io/sator/#/reference/cli) |
| Inspect Sator internals, proofs, and release signing | [How Sator works](https://opus-domini.github.io/sator/#/internals/architecture) · [Releasing](https://opus-domini.github.io/sator/#/internals/releasing) · [ADRs](https://opus-domini.github.io/sator/#/internals/adr/) |

## Contributing

Issues and pull requests are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) first, review release notes in [CHANGELOG.md](CHANGELOG.md), and report vulnerabilities privately via [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
