# ADR 0009 — Compare local Go declarations across two stable trees

- **Status:** Proposed
- **Date:** 2027-01-01

## 1. Context

Two copies of a module can pass the same overview check even after a new package starts importing a concrete adapter. A reviewer also needs to separate an inherited contradiction from a new one. Moving a file changes the diagnostic location without changing the dependency.

## 2. Decision

Extend [ADR 0005](0005-inspect-live-go-claims.md) with a comparison of two caller-selected module roots. Require different directories with the same module path. Discover production sources within a budget, keep physical evidence for each declared pair and evaluate one page against that same inventory. Keep the single-tree commands focused on the packages the caller selected.

Classify findings by kind and pair. Removing an arrow withdraws a claim. Only positive evidence that a requirement now holds establishes a resolution. A missing optional map on both sides permits source review. A missing required map in the head, loss of a previously assessed map or incomplete page evidence prevents a verdict about changes to claims.

## 3. Alternatives considered

Two focused checks have a smaller read footprint. They miss unknown sources and cannot distinguish a withdrawn arrow from a repaired one. Fetching a revision or running the Go toolchain inside Sator would make the result depend on local credentials, configuration and installed tools. The caller already knows the appropriate base for a merge or a local experiment.

## 4. Consequences

A caller must supply stable snapshots and choose the base. The inventory covers declared module paths across build variants. It cannot demonstrate a call, resolve a workspace or prove a target exists. Unreadable source invalidates the whole delta. Large trees may need the narrower `check` or `map` commands. Keep intention and policy in the project. A new dependency alone never fails a review.
