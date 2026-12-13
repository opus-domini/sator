# Changelog

## [0.0.2](https://github.com/opus-domini/sator/compare/v0.0.1...v0.0.2) (2026-12-13)


### Features

* initialize Faber in every scaffold, harden CLI/templates and rewrite documentation ([#7](https://github.com/opus-domini/sator/issues/7)) ([295889c](https://github.com/opus-domini/sator/commit/295889cba60251ae514ce121aa6fbd11b6f75dc2))


### Bug Fixes

* **install:** read the full release response for anonymous downloads ([#4](https://github.com/opus-domini/sator/issues/4)) ([d2a2251](https://github.com/opus-domini/sator/commit/d2a2251e74269a1a61df4351ee7c73aaca0fe612))

## 0.0.1 (2026-12-13)

Sator generates a working project and hands every file to your team. Start with `sator new` or preview a Go service with `sator new orders --api --storage --dry-run --json`.

### Starters

- Generate Go applications with optional Cobra commands, HTTP, storage, an embedded React UI, a systemd daemon or an Omarchy plugin.
- Try the standalone TypeScript preview with `sator new pulse --stack typescript`. It includes a Node.js HTTP service and tests against the compiled process.
- Run each project's own build, tests, import rules and documentation checks. In this release, adding the Faber workflow required an explicit flag (`--with-faber`).

### Distribution

Linux and macOS downloads are available for amd64 and arm64. Each archive includes the CLI and has a matching SPDX inventory. The Cosign bundle authenticates the SHA-256 list.

[Install and verify](https://opus-domini.github.io/sator/#/getting-started/installation) · [Compare approaches](https://opus-domini.github.io/sator/#/getting-started/comparison) · [Build a feature](https://opus-domini.github.io/sator/#/guides/first-feature)
