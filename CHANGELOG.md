# Changelog

## 0.0.1 (2026-12-13)

Sator generates a working project and hands every file to your team. Start with `sator new` or preview a Go service with `sator new orders --api --storage --dry-run --json`.

### Starters

- Generate Go applications with optional Cobra commands, HTTP, storage, an embedded React UI, a systemd daemon or an Omarchy plugin.
- Try the standalone TypeScript preview with `sator new pulse --stack typescript`. It includes a Node.js HTTP service and tests against the compiled process.
- Run each project's own build, tests, import rules and documentation checks. Use `--with-faber` to add an engineering workflow separately.

### Distribution

Linux and macOS downloads are available for amd64 and arm64. Each archive includes the CLI and has a matching SPDX inventory. The Cosign bundle authenticates the SHA-256 list.

[Install and verify](https://opus-domini.github.io/sator/#/getting-started/installation) · [Compare starters](https://opus-domini.github.io/sator/#/application/stacks) · [Build a feature](https://opus-domini.github.io/sator/#/guides/first-feature)
