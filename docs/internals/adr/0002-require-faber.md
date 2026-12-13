# ADR 0002 — Initialize Faber in every scaffold

- **Status:** Accepted
- **Date:** 2026-12-13

## 1. Context

Teams want every new project to start with the same engineering workflow for people and AI agents. The initial opt-in allowed two repositories with identical application flags to differ in their skills, records and local workspace, making handoffs unpredictable. At the same time, blocking zero-write `--dry-run` previews when Faber is absent prevented cold evaluators from inspecting what Sator generates before installing both tools.

## 2. Decision

Every real generation requires a compatible Faber CLI (manifest schema 3 or newer) on `PATH`. Sator verifies compatibility before writing, renders and writes the application files, initializes Git when requested and runs `faber init` in the target directory with the selected languages.

A `--dry-run` preview soft-probes Faber without failing: it renders and reports the planned application files, sets `faber_ready` (`true` or `false`), and prints an actionable install hint when Faber is missing or incompatible.

This replaces the opt-in described in [ADR 0001](0001-starter-ownership.md). The team owns the application; Faber owns its managed workflow files.

## 3. Alternatives considered

- An opt-out flag for real generation would fork every generated `README.md` and `AGENTS.md`, double the test matrix and let automation produce repositories without the shared workflow.
- Copying Faber skills into Sator templates would create two sources of truth for skills and their update baselines.
- Downloading Faber automatically during `sator new` would add an implicit network call and bypass the user's tool verification.

## 4. Consequences

Evaluators can inspect planned scaffolds with `sator new --dry-run` using Sator alone. Real generation and CI runners need a compatible Faber binary on `PATH`, while native builds and tests of generated projects stay independent of both CLIs. If `faber init` fails after application files are written, Sator reports an incomplete scaffold and prints the exact retry command so the team can finish initialization without regenerating application files.

[Day-2 ownership and Faber](../../guides/day-two.md) · [ADR Index](./)
