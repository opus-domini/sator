# Changelog

## [0.1.2](https://github.com/opus-domini/sator/compare/v0.1.1...v0.1.2) (2027-01-02)

A change can affect callers even when every import stays in place. With an earlier copy of the same Go module in `../before`, run `sator affected --base ../before` to see which packages changed and where to start reading their importers. See the [walkthrough](https://opus-domini.github.io/sator/#/guides/day-two?id=find-consumers-of-changed-code) and [#33](https://github.com/opus-domini/sator/pull/33).

### Features

- **Explore one module.** Run `sator inspect` to list packages, imports and direct importers. The report shows how many distinct imports appear on the selected diagram. You can start without a diagram. Use `sator check` to enforce claims.
- **Understand an import change.** `sator review --base ../before` now shows whether a new direct import shortened a path or a removed import still leaves an indirect dependency. JSON includes `other` for each added or removed pair.
- **Find consumers of edited code.** `sator affected --base ../before --json` lists changed non-test Go files and one nearest changed target per unchanged importer. Sator's own pull request job previews these packages alongside the diagram evidence.

The queries work offline and read local declarations across build variants. Comments and formatting count as edits. Tests, configuration and assets are outside the source comparison. Keep your project's full test suite.

### Fixes

Failed module opens now quote the selected directory once and escape control characters. Use `error.code` and the exit status in scripts. Existing projects and starter templates need no updates.

## [0.1.1](https://github.com/opus-domini/sator/compare/v0.1.0...v0.1.1) (2027-01-01)

Did this pull request add a dependency? From the current Go module, run `sator review --base ../before` with an earlier copy of the same module in `../before`. You get added and removed imports with file and line, even when neither copy has a diagram. See the [day-two guide](https://opus-domini.github.io/sator/#/guides/day-two?id=compare-two-revisions) and [#31](https://github.com/opus-domini/sator/pull/31).

### Features

- **Review a change.** Separate new contradictions from inherited findings, resolved problems and withdrawn arrows. Use `--exact internal/api` to catch omissions from a selected package. A zero exit code can include import changes or inherited findings. Check coverage in the report.
- **Trace one dependency.** Run `sator why internal/cli internal/health --base ../before` to see how a shortest path changed. It can show that a removed direct import still leaves an indirect path.
- **Choose what to test.** Run `sator impact internal/health` to list direct and indirect importers, nearest first. The three commands work offline and accept `--json`. They read Go declarations across build variants and cannot prove runtime calls.
- **Review Sator itself.** The pull request job now shows an advisory comparison of the target and proposed merge. Existing checks still apply.

### Generated projects

New Go API tests verify the status response fields. The embedded React client displays `degraded` for a valid degraded response and `unavailable` for invalid responses or failed requests. Existing projects keep their files. Generate a fresh project to compare the tests and client.

## [0.1.0](https://github.com/opus-domini/sator/compare/v0.0.5...v0.1.0) (2026-12-31)

After a refactor, check whether a package gained a dependency that its diagram leaves out. In a Go module, try `sator map --from internal/api` with a package you own. Inspect the proposed arrows before copying the Markdown. Save the printed `sator check` command for future reviews. Both commands run offline and leave the project untouched. See the [day-two guide](https://opus-domini.github.io/sator/#/guides/day-two?id=preview-your-first-map) and [#28](https://github.com/opus-domini/sator/pull/28).

### Breaking Changes

- Choose a module path distinct from the external imports used by the selected Go starter. For example, `sator new orders --api --module net` now exits 64 before writing files. Use `--module example.com/orders` or your own repository path. This also applies to previews.
- Keep the import page in the Go module being reviewed. An overview inside a nested module now produces an incomplete review. Check that module separately from its own root.

### Features

- **Preview a map.** Repeat `--from` to select sources or use `.` for the root. Add `--lang pt-BR` for Portuguese or `--json` to see the first file and line for each direct import. Wider maps stack destinations vertically.
- **Check for new dependencies.** Run `sator check --exact internal/api` to require all direct module imports from the API. Repeat `--exact` for more packages, including those with no outgoing imports. New Go projects include a complete review command.
- **Keep a concise overview.** Use `--page docs/architecture/api.md` with both commands for a [separate review](https://opus-domini.github.io/sator/#/guides/day-two?id=keep-a-separate-detail-page). Each command covers one page.

### Bug Fixes

- Named previews now include the page path in the Mermaid title so a portal can distinguish maps by title. After moving the page, update `accTitle`, the sidebar link and the saved check command ([#30](https://github.com/opus-domini/sator/pull/30)).
- Ordinary Go reviews retain independent findings when another arrow has a missing or duplicate endpoint. The review remains incomplete until the ambiguity is resolved.
- Fresh Go diagrams show direct imports of storage adapters and the isolated Omarchy package when selected.
- Standalone TypeScript services now enforce domain import rules in `.mts`, `.cts` and their declarations. Projects with the existing plugin can extend their Oxlint override to `src/health/**/*.{ts,cts,mts}`. Existing services keep their files.

## [0.0.5](https://github.com/opus-domini/sator/compare/v0.0.4...v0.0.5) (2026-12-31)

Run `sator check` in an existing Go module after a refactor or a Go upgrade. It reads local files offline, reports the evidence it checked and leaves the project untouched. The [Day-2 guide](https://opus-domini.github.io/sator/#/guides/day-two) shows how to start with one arrow.

### Features

- **Review documented Go imports.** Compare solid arrows in `docs/architecture/overview.md` with direct imports in non-test Go files. Use `sator check --only go.direct-import` to require architecture evidence. A combined check can pass on the Go pin alone ([#26](https://github.com/opus-domini/sator/pull/26)).
- **Catch outdated Go pins.** Compare an exact `[tools].go` version in `mise.toml` with the minimum in `go.mod`. Use `--json` to see findings and gaps for each check ([#26](https://github.com/opus-domini/sator/pull/26)).

### Bug Fixes

- **Go starters.** Import rules now distinguish package trees from similarly named siblings, cover public metadata and check generated Go files in the active build. Embedded web builds keep generated assets out of Git ([#26](https://github.com/opus-domini/sator/pull/26)).
- **Standalone TypeScript starters.** Oxlint now checks protected domain files for nonlocal imports, including type queries, re-exports and dynamic imports. The rule ships with the generated service ([#26](https://github.com/opus-domini/sator/pull/26)).

## [0.0.4](https://github.com/opus-domini/sator/compare/v0.0.3...v0.0.4) (2026-12-18)

Aligns generated starters, repository guardrails, release archives and the documentation portal with [Faber](https://opus-domini.github.io/faber/) `0.5.0`, adds offline version-pin verification and third-party license notices, and upgrades the interactive comparison portal.

### Features

- **Starter Faber `0.5.0` alignment and portal verification:** Generated Go and TypeScript `docs/README.md` guides now include `faber docs init`, `faber docs check` and `faber docs serve`, generated TypeScript workflow diagrams include `execution.md`, generated CI templates sync `actions/setup-node` to the latest pinned SHA, and `make test-generated` verifies the Day-2 portal handoff on fresh Go and TypeScript projects ([#20](https://github.com/opus-domini/sator/pull/20)).
- **Offline version inventory, strict `depguard` and `THIRD_PARTY_NOTICES`:** Added offline version checks (`TestEveryWrittenVersionIsListed`, `TestCopiesOfAVersionAgree`, `TestDocsNameNoPinnedVersion`) covering Sator's toolchain, CI, workflows and starter templates, upgraded `.golangci.yml` to nine per-package `list-mode: strict` `depguard` allowlists, and bundled verified `THIRD_PARTY_NOTICES` in every release archive ([#20](https://github.com/opus-domini/sator/pull/20)).
- **Interactive comparison portal and browser verification:** Upgraded [Compare approaches](https://opus-domini.github.io/sator/#/getting-started/comparison) with per-tool filter toggles, a Day-30 progression table and dated primary sources, verified live in headless Chromium (`make test-portal` and path-scoped `.github/workflows/portal.yml`), fixed Mermaid diagram width in [How Sator works](https://opus-domini.github.io/sator/#/internals/architecture), and recorded the no-manifest rationale in [ADR 0001](https://opus-domini.github.io/sator/#/internals/adr/0001-starter-ownership) ([#20](https://github.com/opus-domini/sator/pull/20)).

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
