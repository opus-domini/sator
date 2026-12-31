<!-- faber:requirements v8 en -->

# Requirements — prevent ambiguous module paths

- **Track** architectural
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:82fa1b7d20b9af994b674f0a59d93b422764da41faac19bd6e79247467d753fa
     bound sha256:f51e07975e685367252395d52f7809b68d8815ff1fd48f36210db6a2ccf03329 -->

## 1. Summary and Problem

The optional exact review printed inside a newly generated Go project can flag external dependencies as missing local imports. A user can follow every instruction and still get a misleading report. Prevent the ambiguity while the generator has the evidence to identify it.

## 2. Current Context (Repository Evidence)

[REV-001](../31-verify-fresh-go-import-maps/review.md#rev-001) shows a buildable API with the module path `net`. A storage driver can collide too. The [profile trial](research.md) reproduced the failure for 29 paths. The existing inspection contract uses equality and a slash boundary. The complete rendered file set is available in `internal/templates` before the handoff.

## 3. Goals

- G-01: Reject an ambiguous generation request and give the user a working correction.
- G-02: Keep unrelated and test-only matches usable. Preserve the existing inspection and ownership boundaries.

## 4. Out of Scope (Non-Goals)

- NG-01: No change to existing projects, TypeScript, dependency resolution, generated build requirements or `check` and `map`. Keep [REC-02](research.md) deferred.
- NG-02: No reserved-name inventory, automatic renaming or claim about imports a team may add later.

## 5. Functional Requirements

- FR-01 (G-01, G-02): For the selected Go starter, reject a production import equal to the module path or starting with the path followed by a slash unless a generated production package owns that import. Apply [REC-01](research.md) to the effective path, including environment defaults.
- FR-02 (G-01): Return usage error 64 in preview and write modes. Name the conflicting import and module and give an actionable `--module` alternative. Preserve the JSON error contract.
- FR-03 (G-02): Accept neighboring names, names matching only test dependencies and names that cause no conflict in the requested profile. Document the compatibility cost.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-01, G-02): Use only rendered files in memory and existing package boundaries. Reject before the Faber probe, Git initialization or filesystem writes, including `--force`.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-02, NFR-01): Reject exact and ancestor collisions
  - Given overlapping standard and third-party dependencies in the selected Go starter
  - When creating or previewing the project, even without Faber available
  - Then exit 64 with the conflicting paths and an actionable replacement
  - And preserve JSON framing, leave no new project and keep an existing target intact

- AC-02 (FR-01, FR-03, NFR-01): Accept valid near matches
  - Given a path differing within a segment, a test-only match or an unselected dependency
  - When generating a project and copying the documented exact command
  - Then the review succeeds with only Sator on PATH and local imports remain visible

- AC-03 (FR-02, FR-03): Explain the selection rule
  - Given an invalid choice supplied explicitly or derived from a prefix
  - When following the documentation and diagnostic
  - Then a user can identify the cause and supply a working module path

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01 (FR-01, FR-02): **Generation** — Validate the selected import declarations in the renderer using the domain's usage error contract.
- IMP-02 (FR-02, FR-03): **CLI** — Exercise failure and recovery in text and JSON, including environment and forced generation.
- IMP-03 (FR-01, FR-03): **Docs** — Explain the generation boundary in the reference and an ADR.

## 9. Risks and Mitigations

- RISK-01: Valid short names could be banned across all options.
  - Check (AC-01, AC-02): Exercise `net` with and without HTTP, a longer neighbor and unrelated drivers.
- RISK-02: A forced generation could modify a target before rejecting the name.
  - Check (AC-01, AC-03): Preserve a sentinel file and prove recovery with the suggested module.

## 10. Decisions and Open Questions

### Decisions

#### DEC-01

**Validate ownership at the only point where all files are known**

- **Affects** FR-01, FR-03, NFR-01, RISK-01
- **Decided by** Agent

Adopt the unanimous recommendation in [the comparison](research.md). This intentionally narrows valid generation inputs even for some buildable modules. Keep the complete review in [the linked starter requirements](../31-verify-fresh-go-import-maps/requirements.md) and propose ADR 0007. The approval of this implementation is delegated. The ADR stays proposed for separate owner review.
