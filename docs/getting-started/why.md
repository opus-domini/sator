# Why Sator?

An LLM can scaffold a Go or TypeScript repository in ten seconds. By commit five, `internal/health` imports `net/http`, a renamed test filter exits zero without running a single assertion, and `/api/v1/status` leaks a database connection string.

## What drifts when boilerplate is ad hoc

The first commit sets the pattern that engineers and coding agents copy for the rest of the repository's life. Sator turns those recurring Day-0 decisions into enforceable repository checks.

| What breaks first | What Sator puts in the repository |
|---|---|
| **Package boundaries.** Domain logic imports HTTP handlers, Cobra, or SQL drivers. | `make lint` runs `depguard` in Go and requires literal local imports in the [protected TypeScript domains](../stacks/typescript.md#enforced-import-boundaries). |
| **False-green tests.** A typoed or stale test regex selects zero tests and CI stays green. | `scripts/go-test-nonempty.sh` and `scripts/test-nonempty.mjs` fail whenever no matching test passes or a test is skipped. |
| **Leaky health endpoints.** A database blip kills liveness, or `/status` returns raw driver errors. | Separate `/livez` (no DB ping), `/readyz` (`503` on ping error), and error-redacted `/api/v1/status` DTOs backed by mutation-tested handlers. |
| **Drifting toolchains and docs.** Local builds diverge from CI, and Markdown navigation silently rots. | `mise.toml` pins, SHA-pinned GitHub Actions, native sidebar/orphan checks, and `AGENTS.md` rules verified from commit one. |

## Why one-shot generation instead of template replay?

Template engines that keep an update manifest in every generated repository force teams to reconcile upstream template diffs against local business changes forever. Sator takes the opposite side ([ADR 0001](../internals/adr/0001-starter-ownership.md)):

- **Generate once, own everything.** Sator writes plain Go or TypeScript source, native Makefiles, and standard GitHub Actions with no `.sator` config file left behind.
- **Zero generator lock-in.** Uninstall Sator right after running `sator new`. Your build, linter, tests, and CI never call Sator again.
- **Close to the standard library.** Go services use stdlib `net/http` and direct SQL drivers (`modernc.org/sqlite`, `pgxpool`, or `go-sql-driver/mysql`); TypeScript services ship zero runtime npm dependencies.

## Why pair Sator with Faber?

Sator and [Faber](https://opus-domini.github.io/faber/) divide the lifecycle cleanly across two single-purpose CLIs:

- **Sator** writes the starter once. Use [the optional Go review](../guides/day-two.md#review-a-go-module) to check documented claims after refactors.
- **Faber** stays for Day 2+—maintaining `.agents/skills/faber-*/`, `specs/README.md`, `.faber.json`, and optional `docs/assets/faber/` while your team keeps dated requirements, plans, execution evidence, and reviews under `specs/` (browsable locally with `faber ui`).

Neither CLI ever enters your application's runtime, build, or test path. See [Day-2 ownership and Faber](../guides/day-two.md) and [ADR 0002](../internals/adr/0002-require-faber.md).

## When not to use Sator

Every opinion has a trade-off. Skip Sator when another tool fits better:

| Situation | Better choice |
|---|---|
| You want an all-in-one framework with an ORM, admin panel, and codegen | Choose Rails, Django, Laravel, or NestJS. Sator stays close to stdlib and explicit adapters. |
| You run dozens of identical services and want central template replays pushed downstream | Choose Copier or an internal platform generator with an update manifest. |
| You are writing a 50-line throwaway script or quick prototype | Run `go mod init` or `npm init` directly with zero ceremony. |
| Your repository already exists and you only want requirements, plan, execution, and review discipline | Run `faber init` directly—see [Adopt a repository](https://opus-domini.github.io/faber/#/getting-started/adoption). |

**Next:** [Compare approaches](comparison.md) · [Install Sator](installation.md) · [Your first project](quickstart.md)
