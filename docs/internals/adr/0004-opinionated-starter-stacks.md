# ADR 0004 — Opinionated stdlib-first stacks over generic templates

- **Status:** Accepted
- **Date:** 2026-12-13

## 1. Context

Generic template engines and one-shot LLM prompts can produce any folder tree, but they rarely enforce package boundaries, prove their own tests can fail, or keep generated architecture diagrams aligned with real imports. Maintaining arbitrary framework permutations would prevent Sator from testing every generated profile end to end.

## 2. Decision

Ship two deliberately narrow, stdlib-first stacks whose generated code and negative controls Sator compiles, lints and mutates in CI:

- **Go (default):** standard `net/http` `ServeMux`, explicit DTO mapping, optional Cobra CLI, isolated SQL adapters (`modernc.org/sqlite`, `pgxpool`, MySQL/MariaDB), optional `//go:embed` Vite+React SPA, optional systemd daemon and Omarchy plugin, guarded by 23 `golangci-lint` linters including dynamic `depguard` rules and `scripts/go-test-nonempty.sh`.
- **TypeScript (preview):** standalone Node.js 26 `node:http` service with zero runtime npm dependencies, three exact-pinned dev tools (`typescript`, `oxlint`, `@types/node`), strict `tsconfig.json`, Oxlint import restrictions and a compiled-process smoke test.

## 3. Alternatives considered

- Supporting multiple web frameworks, ORMs or arbitrary user-supplied templates (like Cookiecutter or Copier) would make exhaustive compilation, 64-combination AST-vs-Mermaid verification and mutation testing impractical.
- Embedding heavy frameworks in the starter would lock teams into framework upgrades from commit 1.

## 4. Consequences

Teams that want stdlib-first Go or zero-dependency Node.js services get CI-proven guardrails immediately and can swap any edge adapter on Day 2. Teams that want a Django, Rails, Next.js or template-replay workflow should choose another tool.

[Compare approaches](../../getting-started/comparison.md) · [ADR Index](./)
