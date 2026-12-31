<!-- faber:requirements v8 en -->

# Requirements — review separate import pages

- **Track** architectural
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:6891a1f2c2218017b1154840882798440a8dedc4ca4ef34a9851780132abf570
     bound sha256:710b5f3d672b3dae79fea4226015594767de32b787ec14ec8e9f73a032b73b25 -->

## 1. Summary and Problem

A selective overview can stay accurate while a critical package needs a more detailed review. Adding a second titled diagram makes the document ambiguous. Replacing the overview removes existing claims. Let the team keep both reviews explicit and separate.

## 2. Current Context (Repository Evidence)

`checkImports` reads only `docs/architecture/overview.md`. The diagram parser and exact review also put that path into diagnostics. `map` already prints a review command. In the [comparison](research.md) a single 64-arrow map passed the checks but shrank label heights to 10 pixels even with the improved orientation. A second page would keep the smaller drawing useful.

## 3. Goals

- G-01: Let a team preview and require one selected Go import page without losing any checks on its overview.
- G-02: Make the input scope visible and keep each diagnosis tied to the right file.
- G-03: Preserve module confinement and the read-only, offline workflow.

## 4. Out of Scope (Non-Goals)

- NG-01: No page discovery, merging, multiple diagrams per page, automatic sidebar changes, files written by Sator or new configuration. Keep [REC-03](research.md) deferred.
- NG-02: No change to the import evidence model, supported languages or toolchain rule. A clean page makes no assertion about other pages.

## 5. Functional Requirements

- FR-01 (G-01, G-02): Accept `--page <path>` once in `check` and `map`. Use the module root for resolution. Keep the current default when omitted. Validate before opening the module and return exit 64 for invalid arguments.
- FR-02 (G-01, G-03): Following [REC-01](research.md), let `map` carry the page in its printed command and JSON. Do not inspect the destination, even if it already exists, is unsafe or belongs to a nested module.
- FR-03 (G-01, G-02): With `--page` run only `go.direct-import`, optionally with `--exact` or `--only go.direct-import`. Reject a toolchain selection. Never substitute another page or a correct toolchain pin for missing evidence.
- FR-04 (G-02): In human and JSON reports identify an explicit page even on success. Attribute diagram problems and stale arrows to it. Keep source evidence and nested module diagnostics at their own physical locations.
- FR-05 (G-01, G-02): Show how to keep and run two independent commands, the cost of overlapping claims and the manual steps for navigation in an existing project.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-02, G-03): Follow [REC-02](research.md). Require a canonical module-relative `.md` file path with a portable ASCII spelling of up to 128 bytes safe in the emitted command. Never normalize unsafe paths or echo invalid page values.
- NFR-02 (G-03): Apply the regular-file, no-symlink, 2 MiB and module boundaries to both default and explicit pages. Use existing input budgets, no subprocess, no network, no writes and no new dependency.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-02, NFR-01, NFR-02): Carry the intended page through preview
  - Given a readable selection and a missing, forbidden or existing destination
  - When previewing in English or Portuguese from a different directory
  - Then return the same imports, include the chosen path in JSON and in a copyable review command
  - And leave the destination and the overview untouched

- AC-02 (FR-01, FR-03, FR-04): Require evidence from the named page
  - Given an overview, another map and a toolchain file with independent outcomes
  - When changing each input separately and checking with and without a page
  - Then neither unused input affects the selected review and no default scan occurs
  - And missing or unrelated text gives `no_coverage` with exit 1 even with a clean pin and overview

- AC-03 (FR-03, FR-04, NFR-02): Locate findings precisely
  - Given an edited page, a stale arrow, a new source import and malformed or missing nodes
  - When running an ordinary or exact review
  - Then both outputs identify the chosen page, place diagram issues on it and locate omissions in Go
  - And ambiguous or unreadable evidence prevents a clean result without losing independent findings

- AC-04 (FR-01, FR-03, NFR-01, NFR-02): Enforce input boundaries
  - Given repeated, empty, unsafe, excessive or conflicting arguments and an absent module
  - When invoking either command
  - Then fail with exit 64 before file access and keep the error envelope free of rejected page values
  - And valid paths to symlinks, nested modules, special or oversized files give an incomplete review

- AC-05 (FR-02, FR-03, FR-05): Keep the original summary
  - Given a module whose summary omits some legitimate dependencies
  - When following the guide to copy, check and maintain a focused page
  - Then both checks pass independently, a new import fails only the exact promise and restoration passes

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01 (FR-01, FR-03, FR-04): **Inspection** — Route one path through selection, confined reads, parsing and exact review.
- IMP-02 (FR-01, FR-02, FR-03, FR-04): **CLI** — Provide the flag in both commands, carry it in the proposal, show scope and diagnose invalid combinations.
- IMP-03 (FR-05): **Documentation** — Add an example, reference, scope guidance and ADR.

## 9. Risks and Mitigations

- RISK-01: A missing page might silently inherit a passing check elsewhere.
  - Check (AC-02, AC-03): Test contradictory inputs and absent, ambiguous or unsupported maps.
- RISK-02: An arbitrary path in a copied command could change how a shell interprets it.
  - Check (AC-01, AC-04): Use a portable subset and exercise both valid invocation and hostile spellings.
- RISK-03: A second map increases maintenance.
  - Check (AC-05): Keep two commands explicit and demonstrate a case where the extra promise helps.

## 10. Decisions and Open Questions

### Decisions

#### DEC-01

**Select one page at invocation time**

- **Affects** FR-01, FR-02, FR-03, FR-04, NFR-01, NFR-02, RISK-01, RISK-02, RISK-03
- **Decided by** Agent

Adopt the bounded option in [the comparison](research.md). Both default and explicit import pages stay inside the same module as the code. This also excludes an overview inside a nested module that older checks could read. Keep any additional commands with the project. Propose ADR 0008 for separate owner review.
