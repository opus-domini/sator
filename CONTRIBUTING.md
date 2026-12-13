# Contributing to Sator

Bring a concrete starting point. Show the command a developer would type, the files they would get and the check that would catch a broken project. For security issues, use the [private reporting process](SECURITY.md).

## Get a working checkout

Use the versions in [mise.toml](mise.toml). The Go tests use the race detector, so install a C compiler. The full checks also need Git, Bash, Make, Node.js and npm.

```bash
git clone https://github.com/opus-domini/sator.git
cd sator
make ci-fast
./bin/sator new orders --api --storage --dry-run --json
```

If you use mise, inspect `mise.toml` and install its tools first. To submit changes, push a topic branch to your fork and open a pull request against `main`.

## Find the right change

| Concern | Start here | Useful verification |
|---|---|---|
| CLI, prompts and JSON | `internal/cli/` | `make test` |
| Validation and options | `internal/spec/` | `make test` |
| Starter files and combinations | `internal/templates/` | `make test-generated` |
| Target directories, Git and optional Faber adoption | `internal/scaffold/` and `internal/safefs/` | `make test` |
| Flag service lesson | `examples/flag-service/` | `make test-example` |
| Documentation | `docs/` and `docs/_sidebar.md` | `make docs-check docs-serve` |
| Installer and release archives | `install.sh` and `.goreleaser.yaml` | `make test-install release-check` |

The generator uses [Faber](https://github.com/opus-domini/faber) for its own engineering records. Keep the generated projects independent. See [ADR 0001](docs/internals/adr/0001-starter-ownership.md).

## Before review

- Keep code, comments, commit messages and project documentation in English. Check localized starter output when it changes.
- Include a regression test. For a starter change, generate a fresh project and show a failing input the native checks reject.
- Run `make ci-full` for changes to the generator or templates. It exercises Go, the embedded web UI, standalone TypeScript, the installer, the feature lesson and the Go vulnerability scan.
- Preview documentation with `make docs-serve`. The navigation check catches missing sidebar targets and orphan pages. Also open the links and diagrams you changed.
- Use [Conventional Commits](https://www.conventionalcommits.org/) in the PR title. Describe what you ran, what passed and what remains unverified.

Local artifacts belong under `.work/tmp/`. Release preparation and signing run through [GitHub Actions](docs/internals/releasing.md).
