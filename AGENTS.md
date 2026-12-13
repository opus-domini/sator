# Sator

Sator is a standalone Go CLI. It generates projects once. The project team owns every generated file.

- Keep code, documentation and CLI output in English. Respect the target languages for generated files.
- Keep command parsing in `internal/cli`, pure configuration in `internal/spec`, rendering in `internal/templates` and confined writes in `internal/scaffold` and `internal/safefs`.
- Use `make ci-fast` for local checks and `make ci-full` before release. Exercise both real starters and prove their native checks reject broken inputs.
- Faber is an optional executable invoked only with `--with-faber`. Keep its managed files out of every starter.
- Keep local artifacts in `.work/tmp/`. Never publish or commit without explicit authorization.

## Working on Sator

- This checkout uses the canonical `.agents/skills/faber-*` and the language settings in `.faber.json`. Keep those files outside `internal/templates/assets/`. Use `faber check` for the development workflow and `faber docs check` for portal navigation.
- Preview generation with `bin/sator new orders --api --storage --dry-run --json`. Test changes to generated code in a fresh application. Keep Go, embedded web and standalone TypeScript checks independent of Faber.
- Run `make docs-check` and preview `make docs-serve` for changes to guides. Run `make test-install release-check` for changes to distribution. See `CONTRIBUTING.md` for the full check matrix.
