<!-- faber:requirements v8 en -->

# Requirements — review Go import changes

- **Track** architectural
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo delegated the full Sator spec cycle in chat and authorized this roadmap on 2027-01-01

<!-- faber:approval
     reviewed sha256:d5fa4dfc3d71c004d468db4edb3a19d900cc03c98cb55b2a7a9043e98faff71a
     bound sha256:979958202464e83662ac92985d01e7764307f6c3291c98c7142cb61f93424265 -->

## 1. Summary and Problem

A contributor wants to see how a change affects package relationships and which documentation problems it introduces. A successful check of a selective diagram can hide new dependencies, and an old discrepancy can distract from the change.

## 2. Current Context (Repository Evidence)

`internal/check/map.go` previews known sources. `internal/check/imports.go` verifies selected claims in one tree. Neither reports differences. The two-copy reproduction in [the research](research.md) demonstrates the gap.

## 3. Goals

- G-01: Review changes to direct Go imports in a single module, even before a team draws a diagram.
- G-02: Keep existing debt, lost coverage and unreliable evidence distinct from new contradictions.

## 4. Out of Scope (Non-Goals)

- NG-01: No Git access, configuration file, stored baseline, repair, build analysis, runtime reachability or toolchain comparison. Keep `check` and `map` independent.

## 5. Functional Requirements

- FR-01 (G-01): Accept a required base directory and a distinct current tree of the same module. Compare the set of module-relative production import pairs and show their first physical locations. This implements [REC-01](research.md).
- FR-02 (G-02): Compare the optional overview or one selected page with the same explicit exact sources. Distinguish new, inherited and resolved contradictions by kind and pair. Identify withdrawn claims separately. This implements [REC-02](research.md).
- FR-03 (G-01, G-02): Report the coverage and gaps on both sides in deterministic text and JSON. Inherited debt and import changes alone are advisory. New contradictions or incomplete comparisons prevent success.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-01, G-02): Bound offline, read-only discovery to each selected module and distinguish declared imports from confirmed package membership. Never claim a removal or fix from failed reads. Keep [REC-03](research.md).

## 7. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Find changes without a diagram
  - Given different stable directories for the same module, including a package with no imports
  - When one pair replaces another and the first location of an unchanged pair moves
  - Then only the removed base pair and added head pair appear with their original physical locations
  - And test imports, excluded subtrees and nested module sources stay outside the inventory

- AC-02 (FR-02, FR-03): Separate inherited, new, repaired and withdrawn claims
  - Given a diagram with both correct and stale arrows and selected complete sources
  - When imports and claims change together, including moved lines and identical counts
  - Then the review identifies omissions and stale arrows independently of line and message
  - And dropping a stale arrow never counts as proving the import returned

- AC-03 (FR-02, FR-03, NFR-01): Make lost evidence visible
  - Given a previously covered page or a required head selection
  - When the diagram disappears, becomes ambiguous or loses a required node
  - Then the review shows the affected side and returns incomplete without inferred fixes
  - But a first valid page can be adopted against an absent baseline

- AC-04 (FR-01, NFR-01): Refuse unsafe or incomparable source evidence
  - Constraint: Test mismatched modules, identical roots, invalid Go, nonregular files, cancellation and resource bounds. No partial source delta may escape.

- AC-05 (FR-03): Integrate the command into the existing CLI
  - Constraint: Use exit 0 for a complete comparison without new findings, 1 for new findings, incomplete evidence or operational failure and 64 for bad usage. Emit a single JSON document, including on failure. Test help, completion, repeated flags and the documented workflow offline.

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01 (FR-01, FR-02, NFR-01): **Architecture** — Share bounded source evidence and the existing claim evaluator. Propose ADR 0009.
- IMP-02 (FR-03): **CLI** — Expose `sator review --base <directory> [dir]` in the command tree.
- IMP-03 (FR-03): **Docs** — Document stable inputs, interpretation, limits and a two-tree example.

## 9. Risks and Mitigations

- RISK-01: A missing file looks like a removed dependency.
  - Mitigation (NFR-01): Reject incomplete source inventories.
  - Check (AC-04): Break the source on one side.

- RISK-02: A narrowed overview makes a discrepancy appear fixed.
  - Mitigation (FR-02): Compare the actual promises that remain.
  - Check (AC-02, AC-03): Withdraw one arrow and then the entire page.

## 10. Decisions and Open Questions

None.
