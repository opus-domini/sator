# ADR 0007 — Reject a module path that overlaps a starter dependency

- **Status:** Proposed
- **Date:** 2026-12-31

## 1. Context

The [offline review](0005-inspect-live-go-claims.md) treats an import equal to the module path or starting with that path followed by a slash as local. A new API project named with `--module net` imports both `net` and `net/http` from the standard library. A module called `github.com/jackc` can overlap the PostgreSQL driver. In each case the [complete review](0006-explicit-import-coverage.md) in a fresh starter would ask for misleading arrows.

## 2. Decision

Check the effective Go module path against the selected starter before any writes. Index the production packages in the rendered files. If a production import matches the module namespace but has no package in that index, stop with usage error 64. Name the conflict and suggest a distinct module path. Apply the same rule to preview and creation.

## 3. Alternatives considered

A fixed list of names goes stale and rejects unrelated combinations. For instance, `net` works in the minimal starter. A warning would leave a failing review before the first change. Checking destination packages in existing projects would require evidence outside the declared sources and still leave build variants and module resolution unresolved.

## 4. Consequences

Some choices that Go can build now require a different module path at generation. A new external dependency may narrow the choices for later starters. Tests cover names used only by tests, similar names and unselected adapters. Teams retain ownership of existing modules and can review individual arrows when a path match alone gives misleading results.
