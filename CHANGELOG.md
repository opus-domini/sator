# Changelog

## [0.0.4](https://github.com/opus-domini/sator/compare/v0.0.3...v0.0.4) (2026-12-18)


### Features

* align Faber 0.5.0 workflow, add offline version checks, notices and portal verification ([#20](https://github.com/opus-domini/sator/issues/20)) ([18ffcf5](https://github.com/opus-domini/sator/commit/18ffcf537f65de3397e022421caaf8723e747cca))

## [0.0.3](https://github.com/opus-domini/sator/compare/v0.0.2...v0.0.3) (2026-12-14)

Hardens target safety so an already-adopted repository can never be overwritten in place, and aligns generated starter terminology with Faber's `spec` and `requirements.md` model.

### Bug Fixes

- **Refuse targets that already use Faber:** `sator new` now rejects any target directory containing `.faber.json` before writing a byte — even with `--force` or `--dry-run` — so a generated project is never clobbered mid-run ([#10](https://github.com/opus-domini/sator/pull/10)).
- **Faber spec and record wording in generated starters:** Updated generated TypeScript diagrams, `AGENTS.md`, `README.md` and `--specs-lang` CLI copy to use `specs/` and `requirements.md` consistently ([#12](https://github.com/opus-domini/sator/pull/12)).

## [0.0.2](https://github.com/opus-domini/sator/compare/v0.0.1...v0.0.2) (2026-12-13)

Every scaffold now initializes the [Faber engineering workflow](https://opus-domini.github.io/faber/) automatically while `--dry-run` previews run without Faber on `PATH`.

### Features

- **Mandatory Faber handoff with frictionless previews:** Every real `sator new` verifies Faber (schema `>= 3`) and runs `faber init` in the target directory, while `--dry-run` soft-probes Faber and reports `faber_ready` and `faber_hint` so evaluators can inspect planned scaffolds with Sator alone ([#7](https://github.com/opus-domini/sator/pull/7)).
- **CLI ergonomics and Faber parity:** Persistent `--json` root flag, grouped `sator new --help` output, `Did you mean` command suggestions and actionable `Hint:` lines across operational and usage errors ([#7](https://github.com/opus-domini/sator/pull/7)).
- **Rewritten documentation portal:** 4-group layout with [Why Sator?](https://opus-domini.github.io/sator/#/getting-started/why), [Compare approaches](https://opus-domini.github.io/sator/#/getting-started/comparison), full [CLI and JSON reference](https://opus-domini.github.io/sator/#/reference/cli), [How Sator works](https://opus-domini.github.io/sator/#/internals/architecture) claims-to-tests proof table and expanded [release verification guide](https://opus-domini.github.io/sator/#/internals/releasing) ([#7](https://github.com/opus-domini/sator/pull/7)).

### Bug Fixes

- **ADR `0001` parity:** Fixed ADR `0001` heading and catalog format in both Go and TypeScript generated starters so `faber adr check 0001` passes out of the box ([#7](https://github.com/opus-domini/sator/pull/7)).
- **Language precedence and CLI parsing:** Aligned language resolution (`--docs-lang` > `--lang` > `$SATOR_DOCS_LANG` > `$SATOR_LANG` > `en`) with Faber, fixed `--json` flag-value handling, `sator help <unknown>` exit code `64`, HTML-unescaped JSON errors and bare `--storage` before positional names ([#7](https://github.com/opus-domini/sator/pull/7)).
- **Generated CI and starter pinning:** Pinned generated Go GitHub Actions workflows to 40-char commit SHAs, added `concurrency` and `timeout-minutes` to generated TypeScript CI and pinned exact direct versions in `web/package.json` ([#7](https://github.com/opus-domini/sator/pull/7)).
- **Anonymous release installer:** Read the full GitHub release API response under `pipefail` so anonymous downloads do not fail on large release payloads ([#4](https://github.com/opus-domini/sator/pull/4)).

## 0.0.1 (2026-12-13)

Sator generates a working project and hands every file to your team. Start with `sator new` or preview a Go service with `sator new orders --api --storage --dry-run --json`.

### Starters

- Generate Go applications with optional Cobra commands, HTTP, storage, an embedded React UI, a systemd daemon or an Omarchy plugin.
- Try the standalone TypeScript preview with `sator new pulse --stack typescript`. It includes a Node.js HTTP service and tests against the compiled process.
- Run each project's own build, tests, import rules and documentation checks. In this release, adding the Faber workflow required an explicit flag (`--with-faber`).

### Distribution

Linux and macOS downloads are available for amd64 and arm64. Each archive includes the CLI and has a matching SPDX inventory. The Cosign bundle authenticates the SHA-256 list.

[Install and verify](https://opus-domini.github.io/sator/#/getting-started/installation) · [Compare approaches](https://opus-domini.github.io/sator/#/getting-started/comparison) · [Build a feature](https://opus-domini.github.io/sator/#/guides/first-feature)
