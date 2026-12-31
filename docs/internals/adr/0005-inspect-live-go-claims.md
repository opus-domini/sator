# ADR 0005 — Review explicit Go claims without taking ownership

- **Status:** Proposed
- **Date:** 2026-12-31

## 1. Context

The template tests compare the entire generated import diagram with the Go source. After handoff a team may show only a few relationships. One refactor removed two direct imports while the diagram continued to advertise them. A test still imported one of the packages, masking the difference during a text search.

## 2. Decision

Extend [ADR 0001](0001-starter-ownership.md) with optional, local inspection. `sator check` reads declarations in the selected Go module. A check needs an explicit claim, an independent source of evidence, a counterexample that would prove it wrong and a useful action a maintainer can take. Missing or ambiguous evidence must remain visible.

For an import diagram, compare only plain solid arrows under the supported title and package legend with non-test source declarations. Resolve the module from its own `go.mod`. Report the location of a contradiction and explain the scope of any gaps. A successful exit requires at least one checked claim, no contradictions and no incomplete applicable checks.

Keep the comparison in `internal/check`. Restrict it to bounded reads under the directory the user selected. Keep commands, network access, generated configuration, manifests and repairs outside inspection. [ADR 0002](0002-require-faber.md) continues to govern generation. A team can run its build without either tool.

## 3. Alternatives considered

Regenerating a starter and diffing the trees would conflate intentional edits with drift. Comparing every import against an edited diagram would require a promise that the drawing is exhaustive. A fresh starter makes that promise and its generator tests keep enforcing it. An existing project only makes the claims it has chosen to document.

## 4. Consequences

A team can check a module it created by hand. Diagrams that use another vocabulary may get no coverage. A malformed or ambiguous supported diagram requires manual review. Read a stable checkout because this process cannot provide a snapshot across concurrent edits. A source import can belong to another build variant. A successful check says nothing about compilation or runtime reachability.

Add a check only when a real contradiction can be reproduced and a nearby legitimate case can be distinguished. Keep checks that require execution in the project's native test or lint workflow.
