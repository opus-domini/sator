# Day-2 ownership and Faber

**Sator runs once; your team owns every application file from minute one.** You can edit, replace, or delete any generated package, Makefile target, or workflow without running Sator again.

## Ownership boundaries

```mermaid
flowchart LR
  accTitle: One-shot handoff from Sator to your team and Faber
  accDescr: Sator validates Faber and writes application files once, then faber init installs and verifies workflow files. On Day 2 and beyond, the team owns all application code independently while Faber maintains workflow skills and records.
  S("<b>sator new</b><br/>Generate app once"):::entry --> A("<b>Application files</b><br/>Owned by your team"):::core
  S --> F("<b>faber init</b><br/>Skills · specs/ · .faber.json"):::action
  A --> N("<b>Native build & CI</b><br/>No Sator or Faber needed"):::core
  F --> U("<b>Day-2 workflow</b><br/>faber spec · plan · review · update"):::action
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
```

| Path | Owner | How it evolves |
|---|---|---|
| `cmd/`, `internal/`, `pkg/`, `src/`, `test/`, `web/`, `Makefile`, `.golangci.yml`, `.oxlintrc.json`, `.github/workflows/ci.yml`, `docs/` | **Your team** | Edit freely. Native builds, linters, tests, and CI never call Sator or Faber. |
| `.agents/skills/faber-*/`, `specs/README.md`, `.work/`, `.faber.json` | **[Faber](https://opus-domini.github.io/faber/)** | Installed during `sator new` with your language flags; maintained via `faber update` and checked via `faber check`. |

## How Sator hands off to Faber

During `sator new`, Sator verifies Faber compatibility, writes your application files, initializes Git (unless `--git-init=false`), and runs `faber init` passing through your `--docs-lang` and `--specs-lang` selections.

Once generation finishes, Sator's job is done. Inside your new repository, verify the workflow and open a specification when you start your first real change:

```bash
faber check
faber spec new add-flag-expiry --compact
```

To turn the generated `docs/` Markdown guides into a local Docsify site, run `faber docs init` once and preview with `faber docs serve`. For everything past the handoff—proportionality tracks, plans, evidence recording, and adversarial review—follow the [Faber tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart).

## Day-2 escape hatches

Because there is no update manifest or hidden framework layer ([ADR 0001](../internals/adr/0001-starter-ownership.md)), every common Day-2 evolution stays straightforward:

- **Add SPA client-side routing and lock web dependencies (`--web`):** Generated `internal/ui` serves embedded Vite assets with `http.FileServerFS`. When you add client-side routes (such as React Router or TanStack Router), wrap the file server to fall back to `index.html` for unknown non-`/api/` paths that do not match an asset file. `web/package.json` pins exact direct versions; run `make web-install` once and commit the generated `web/package-lock.json` so CI switches automatically to locked `npm ci` installs.
- **Add SQL migrations and driver tuning (`--storage`):** Generated adapters keep defaults minimal and safe (SQLite sets `SetMaxOpenConns(1)` and `PRAGMA busy_timeout = 5000`; PostgreSQL uses `pgxpool`; MySQL/MariaDB configure connection pool bounds). Add `PRAGMA journal_mode = WAL`, `PRAGMA foreign_keys = ON`, or your migration tool (`goose`, `golang-migrate`, `atlas`) directly inside `internal/storage/<engine>/`.
- **Swap HTTP routing or add middleware:** Go uses stdlib `net/http` `ServeMux` inside `internal/api/`. Introducing middleware, structured logging (`log/slog`), or another router touches only `internal/api/`, leaving `internal/health` and other domain packages untouched.
- **Cherry-pick improvements from a newer Sator release:** Generate a fresh comparison project in a temporary directory (`sator new scratch --api --storage --dir /tmp/scratch --git-init=false`) and copy only the patterns you want. Never run `sator new --force` over active application work—`--force` overwrites matching template paths without merging local edits.
- **Remove a capability or remove Faber:** Each Go capability lives in its own directory (`internal/cli`, `internal/api`, `internal/storage`, `internal/ui`, `internal/daemon`, `internal/omarchy`); delete the directory, its wiring in `cmd/<name>`, and its `Makefile` targets. If a team later decides to drop Faber, remove `.agents/skills/faber-*`, `.faber.json`, `.work/`, and `specs/`—`make ci-fast` and `make ci-full` keep passing unchanged.

## Recover from an incomplete scaffold

| Failure stage | Recovery |
|---|---|
| **Before writing** | [Install Faber](../getting-started/installation.md) or fix your `PATH`. Confirm `faber -C . version --json` reports schema 3 or newer, then re-run `sator new`. |
| **During `faber init`** | Application files are already on disk. Resolve the reported issue, enter the generated directory, and run the exact `faber init` command printed in Sator's output (which preserves your language flags). Confirm with `faber check`. |

Do not run `sator new --force` to recover from a `faber init` failure if you have already edited files—it can overwrite your application code.

**Next:** [CLI and JSON reference](../reference/cli.md) · [Go recipes](../stacks/go-recipes.md) · [ADR 0001: One-shot ownership](../internals/adr/0001-starter-ownership.md) · [ADR 0002: Require Faber](../internals/adr/0002-require-faber.md)
