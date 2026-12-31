<!-- faber:requirements v8 en -->

# Requirements — guard exact Go imports

- **Track** architectural
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:9af61a0b38112986f758d16b0b08aff77ecb1257cdccaac305378b86a1de5d65
     bound sha256:67008204dc751c45b95be4c378d23b362b9737916201f985f759af1c97cd4fa3 -->

## 1. Summary and Problem

A team can lose an arrow from its architecture page and still get a clean review. A new direct dependency can go undocumented for the same reason. A maintainer needs to protect a few packages while keeping the rest of the overview selective.

## 2. Current Context (Repository Evidence)

`internal/check/imports.go` verifies only positive claims. `TestStaleImports` correctly tolerates extra dependencies. `internal/check/diagram.go` handles a command, an optional public package and internal paths. Its shorthand cannot name a library at the module root. The [earlier scope](../31-check-go-import-claims/requirements.md) and ADR 0005 require explicit evidence.

## 3. Goals

- G-01: Let a team require complete direct import coverage for specific source packages.
- G-02: Support modules with other layouts without guessing at the meaning of existing labels.
- G-03: Explain a disagreement at a line that a reviewer can inspect.

## 4. Out of Scope (Non-Goals)

- NG-01: No global equality requirement, file modification, native lint replacement or dependency resolution. Keep [REC-04](research.md) deferred.
- NG-02: No automatic discovery or map generation in this change.

## 5. Functional Requirements

- FR-01 (G-01): Repeatable `sator check --exact <package>` requires a complete set of outgoing module imports for each selection and checks every existing solid arrow. Run only the import check. Allow the matching `--only` selection and reject conflicts, duplicate paths, noncanonical or empty paths and excess selections before opening a directory. Preserve normal review with no selection. See [REC-01](research.md).
- FR-02 (G-02): Accept quoted module-relative paths and `.` for the root with an explicit English or Portuguese literal-path legend. Require unambiguous mapping. Keep the existing shorthand meanings and interpretation of dashed wiring. See [REC-02](research.md).
- FR-03 (G-01, G-03): Expose the selected paths in deterministic order in text and JSON. Count one additional completeness claim per evaluated source, even with zero outgoing arrows. Require one declared node per selected path. A missing map, selector node, ambiguous alias or unreadable selected package cannot pass. Preserve independent proven findings. See [REC-03](research.md).
- FR-04 (G-03): Report each undocumented ordered pair once at its first physical import path line in sorted file order. Match the module path itself or its exact slash prefix. Keep stale arrows at their physical overview lines. Include an actionable explanation and avoid time or build claims.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-01, G-02): Preserve confined, read-only, offline inspection, cancellation, the shared file and directory budgets, deterministic output and a bounded number of findings. Keep unrelated unselected inputs outside inspection.
- NFR-02 (G-03): Preserve existing report shape without selectors and one JSON document on stdout, with exit 0 for clean evidence, 1 for findings or missing evidence and 64 for usage errors.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-03, NFR-02): Distinguish an intentional summary from a broken promise
  - Given a supported overview and an undocumented source dependency
  - When running ordinary and selected reviews
  - Then only a selection containing that source reports its omission
  - And both modes retain stale arrow findings and selected reviews expose their sorted scope

- AC-02 (FR-02, FR-04): Resolve explicit paths and identify the first real declaration
  - Given bilingual literal maps with a root, nested packages and multiple commands
  - When direct imports include duplicates, a line directive, test files and a similar module prefix
  - Then report the first physical production import for each omitted pair, including a root target
  - And reject ambiguous legends and unsafe paths without changing shorthand semantics

- AC-03 (FR-01, FR-03): Fail closed on deleted or unevaluable scope
  - Given a declared leaf and a clean toolchain pin
  - When the selection has an empty outgoing set
  - Then the leaf alone supplies one claim and its first module import triggers a finding
  - When a selected node disappears, is ambiguous, unreadable or loses the map
  - Then the review fails with the affected scope and preserves any independent evidence

- AC-04 (FR-01, NFR-01, NFR-02): Exercise the CLI boundary
  - Given valid and malformed selectors, mixed flags and invalid roots
  - When running in either output mode
  - Then malformed selections return usage before file access and JSON errors remain single documents
  - And the valid selection works offline and ignores unrelated toolchain files

- AC-05 (FR-03, FR-04, NFR-01): Bound the evidence
  - Given symlinks, special files, nested modules, exhausted budgets or cancellation
  - When evaluating selected sources
  - Then no partial source is presented as complete and inspection never writes to the module
  - And repeated sources share the original limits and remain within the finding budget

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01 (FR-02, FR-03, FR-04): **Inspection** — Resolve paths, keep nodes and attribute import evidence in `internal/check`.
- IMP-02 (FR-01, FR-03): **CLI** — Expose repeatable focus and its coverage in both report formats.
- IMP-03 (FR-01, FR-02, FR-04): **Docs** — Explain team-owned scope, limits, output and ADR 0006.

## 9. Risks and Mitigations

- RISK-01: An incomplete diagram could become a global ban on legitimate dependencies.
  - Check (AC-01, AC-03): Compare exact and ordinary reviews, including a leaf.

- RISK-02: Treating a new path as a shortcut could read the wrong directory.
  - Check (AC-02, AC-05): Exercise literal, mixed, unsafe and nested roots.

## 10. Decisions and Open Questions

### Decisions

#### DEC-01

**Select exact sources outside the document**

- **Affects** FR-01, FR-03, RISK-01
- **Decided by** Agent

A project-owned command still requires coverage when an editor removes a node. A promise recorded only in the deleted text disappears with it. Record the trade-off in a proposed ADR extending ADR 0005.
