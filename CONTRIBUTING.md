# Contributing to Sator

Bring a concrete starting point. Show the command a developer would type, the files they would get and the check that would catch a broken project. For security issues, use the [private reporting process](SECURITY.md).

## Ways to help

- **Report a bug or confusing error.** Open an issue with the exact command, complete output (`--json` when available) and `sator version --json`.
- **Improve a starter or recipe.** Show a real failure case a generated check should reject, or clarify a Day-2 escape hatch in [`docs/`](docs/).
- **Propose a change.** For anything beyond a small fix, open an issue first so the scope is agreed before code changes.
- **Report a vulnerability.** Privately through [SECURITY.md](SECURITY.md).

## Set up

Use the tool versions pinned in [mise.toml](mise.toml) and install [Faber](https://opus-domini.github.io/faber/#/getting-started/installation) on `PATH`. Go race tests require Git and a C compiler; `make ci-full` also uses Bash, Make, Node.js 26 and npm.

```bash
git clone https://github.com/opus-domini/sator.git
cd sator
mise install     # Go, golangci-lint, govulncheck and Node.js pinned in mise.toml
make ci-fast     # the fast PR gate
./bin/sator new orders --api --storage --dry-run --json
```

Without [mise](https://mise.jdx.dev/), install the versions listed in `mise.toml` directly.

## Choose a track

Sator uses the Faber workflow itself. Match process depth to the risk of the change:

| Change | What to do |
|---|---|
| Small, local fix or copy tweak | Branch, change, `make ci-fast`, pull request. |
| Feature, CLI flag or starter behavior change | Write `requirements.md`, `plan.md`, implementation and `review.md` under `specs/` (using `faber-*` skills or by hand). |
| New stack or hard-to-reverse contract | Same as above, plus a decision record under `docs/internals/adr/`. |

## Find the right change

| Concern | Start here | Useful verification |
|---|---|---|
| CLI, wizard and JSON contracts | `internal/cli/` | `make test` |
| Validation, defaults and language tags | `internal/spec/` | `make test` |
| Embedded Go and TypeScript templates | `internal/templates/` | `make test-generated` |
| Target checks, Git, Faber handoff and confined I/O | `internal/scaffold/` and `internal/safefs/` | `make test` |
| Feature exercises (Go & TypeScript) | `examples/flag-service/` and `examples/pulse-service/` | `make test-example` |
| Documentation portal and references | `docs/` and `internal/contract/` | `make docs-check docs-serve` |
| Installer and release archives | `install.sh` and `.goreleaser.yaml` | `make test-install release-check` |

Every real scaffold runs `faber init` for the engineering workflow ([ADR 0002](docs/internals/adr/0002-require-faber.md)). Keep Faber-managed files out of `internal/templates/assets/`, and keep generated builds and checks independent of both CLIs.

## Commands

| Command | Use |
|---|---|
| `make ci-fast` | Tidy check, format, vet, lint (`depguard`), race tests with 75% coverage gate, docs references check, build and `self-check` (`faber check` + `faber docs check`). |
| `make test` | Go tests with `-race -shuffle=on`. |
| `make lint` | `golangci-lint` including the six package-boundary rules. |
| `make fix` | Format Go code and tidy `go.mod`. |
| `make docs-check` | Sidebar reachability, orphan pages, internal links, heading anchors, cited tests, claims table and documented CLI outputs (`TestDocumentedWorkflow`). |
| `make docs-serve` | Serve the documentation portal at `http://127.0.0.1:3000`. |
| `make test-generated` | Generate fresh Go, embedded web and TypeScript projects, test `env -i` independence, `faber adr check 0001` and negative controls. |
| `make test-example` | Build and mutation-test both `examples/flag-service/` (Go) and `examples/pulse-service/` (TypeScript). |
| `make ci-full` | `ci-fast` plus `test-install`, `test-generated`, `test-example` and `govulncheck`. |

`make help` lists every target. Disposable artifacts belong in `.work/tmp/`, never at the repository root.

## What a good change looks like

- **Tests that can fail.** Assert observable behavior and include a negative case or mutation that must be rejected. For starter changes, prove the generated checks reject a broken input.
- **Package boundaries.** Follow the [package map](docs/internals/architecture.md#package-map). `make lint` enforces `depguard` rules across packages.
- **Documentation with the change.** Update the matching page in `docs/`, verify with `make docs-check` and inspect with `make docs-serve`. Quote real command output only.
- **Conventional Commits.** Use `feat:`, `fix:`, `docs:` and related types in PR titles. Release Please drives versioning and changelog updates from them.
- **English.** Keep code, comments, commit messages and Sator's own documentation in English. Verify `pt-BR` template output when changing localized starter templates.

## Pull requests

State what changed and why, link any issue or `specs/` record, list the commands you ran with their results and name anything left unverified. Release preparation and signing run through [GitHub Actions](docs/internals/releasing.md).
