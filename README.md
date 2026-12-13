<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/images/logo.svg" />
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/images/logo-light.svg" />
    <img src="docs/assets/images/logo.svg" alt="Sator" width="320" />
  </picture>
  <p><strong>Generate a project you can build, test and own from the first commit.</strong></p>
  <p>
    <a href="https://github.com/opus-domini/sator/actions/workflows/ci.yml"><img src="https://github.com/opus-domini/sator/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
    <a href="https://github.com/opus-domini/sator/releases"><img src="https://img.shields.io/github/v/release/opus-domini/sator" alt="Latest release"></a>
    <a href="LICENSE"><img src="https://img.shields.io/github/license/opus-domini/sator" alt="MIT license"></a>
  </p>
  <p>
    <a href="https://opus-domini.github.io/sator/"><strong>Documentation</strong></a> ·
    <a href="https://opus-domini.github.io/sator/#/application/stacks">Compare starters</a> ·
    <a href="https://opus-domini.github.io/sator/#/reference/cli">CLI reference</a>
  </p>
</div>

Sator is a CLI for starting applications. Pick a stack, preview the files and generate a repository with its own build, tests, import rules, GitHub Actions and Markdown guides. Your team owns the result. Sator can leave your toolchain after generation.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/sator/main/install.sh | bash -s -- --release
```

Available for Linux and macOS on amd64 and arm64. The installer checks the archive digest and writes to `~/.local/bin`. [Inspect the script](install.sh), [verify the signature](docs/getting-started/installation.md#verify-the-signature) or [build from source](docs/getting-started/installation.md#build-from-source).

## Choose a starter

| Start with | Command | What you get |
|---|---|---|
| Go CLI | `sator new ledger --cli` | Cobra commands and shell completions |
| [Go service](docs/getting-started/quickstart.md) | `sator new orders --api --storage` | HTTP, SQLite and separate liveness and readiness probes |
| Go with a web UI | `sator new portal --web` | One Go binary serving a React and Vite application |
| [TypeScript service](docs/getting-started/typescript.md) · preview | `sator new pulse --stack typescript` | Node.js HTTP server, import checks and a compiled service test |

Prefer a guided setup? Run `sator new` in a terminal. For automation, preview the exact file list with `sator new orders --api --storage --dry-run --json`.

## Make the first change

Start in a parent directory with the [Go prerequisites](docs/getting-started/quickstart.md). The project includes the tool versions in `mise.toml`.

```bash
sator new flag-service --cli --api --storage
cd flag-service
make tidy
make ci-fast
make run
```

In another terminal, run `curl -i http://127.0.0.1:8080/readyz`. Expect HTTP 200 once SQLite is ready.

[Build a feature](docs/guides/first-feature.md) to see how one expiry rule serves both a CLI and an HTTP endpoint. [Prove the checks work](docs/guides/verification.md) by breaking a link or running a test filter that matches nothing.

## Working with agents

`sator new orders --api --with-faber` adds the optional [Faber workflow](https://github.com/opus-domini/faber) using your installed Faber CLI. You can also run `faber init` later. The generated build and tests run independently of both tools.

[Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Changelog](CHANGELOG.md) · [MIT license](LICENSE)
