<!-- faber:requirements v8 en -->

# Requirements — check Go import claims

- **Track** architectural
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:cfc07bc25ebd0c8b0f4427f1278e9fc04d6b29baa5e5409db1f40efe281d337f
     bound sha256:dab9fff71f49cfe2e17a0c39c1e7eb14978f62d996766e33d0eeac6a8e8c7ac3 -->

## 1. Summary and Problem

After a refactor, a diagram can keep telling readers that two packages directly depend on each other. A passing build says nothing about that sentence. A maintainer reviewing a Go module needs to see exactly which claims still have source evidence, without giving a generator control over the project.

## 2. Current Context (Repository Evidence)

The bilingual overview under `internal/templates/assets/base/docs/architecture` defines solid arrows as direct imports. The equality test in `internal/templates/render_test.go` runs at generation time. ADR 0001 gives the team ownership after that. An evolved project retained two outdated arrows after a refactor, including one import that survived in a test.

## 3. Goals

- G-01: Review explicit direct import claims in an existing Go module.
- G-02: Give a person or script a precise, reproducible result with honest coverage.
- G-03: Make the review safe to try on unfamiliar projects.

## 4. Out of Scope (Non-Goals)

- NG-01: No inferred layers, missing-arrow reports or general Mermaid support. Keep graph equality in generator tests as in [REC-02](research.md).
- NG-02: No new manifests, writes, repairs, policy configuration, Git history or generated build hooks.
- NG-03: Defer other rules, compilation, full dependency resolution and Node inspection as in [REC-03](research.md).

## 5. Functional Requirements

- FR-01 (G-01): Accept `sator check [dir]` on one module root, defaulting to the working directory. Require no generation history, Faber, Git or Go installation.
- FR-02 (G-01): Use the explicitly titled English or Portuguese Go imports flowchart and its mapping in `docs/architecture/overview.md`. Compare each plain solid claim with exact direct imports in non-test files of its source package as in [REC-01](research.md).
- FR-03 (G-02): For each contradiction identify the check, relative location and line, the two packages, evidence and a manual next step. Explain gaps in coverage.
- FR-04 (G-02): Return success only for nonempty, fully checked, consistent claims. Distinguish findings, incomplete evidence and no applicable checks. Keep independent proven findings visible when another source cannot be assessed.
- FR-05 (G-02): Support the existing `--json` convention with deterministic structured output and distinct operational and usage errors.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-03): Read bounded local files only. Confine reads below the selected root, honor cancellation and avoid commands, network access, prompts and writes.
- NFR-02 (G-01, G-03): Preserve generation, its independent verification and the generated native workflow. Keep the inspector independent of generator defaults and templates.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-02, NFR-02): Verify the direct claims of freshly generated Go projects
  - Given English and Portuguese configurations across the Go capability matrix and storage engines
  - When the module is checked before fetching dependencies
  - Then all plain solid arrows are checked and none are contradicted
  - And native checks still run independently

- AC-02 (FR-02, FR-03): Explain the exact stale edge without policing omissions
  - Given an evolved diagram with forward references, dashed wiring, an omitted import and two stale arrows
  - And one stale import remains only in tests
  - When the module is checked
  - Then only the two stale arrows are reported with exact lines, resolved packages and a next step
  - And an exact aliased import in a platform-specific production source counts as evidence

- AC-03 (FR-02, FR-04): No false clean result from ambiguity or incomplete reads
  - Given missing or unrelated documentation, ambiguous mappings, malformed sources or a nested module
  - When a review has no applicable claims or cannot verify a claim
  - Then it explains the gap and returns a nonzero result
  - And a failure in one package never becomes a missing import or erases independent findings

- AC-04 (FR-01, FR-03, FR-04, FR-05): Offer a stable CLI and JSON result
  - Given a current directory, a named directory and a caller with an empty PATH
  - When the caller repeats a review using text and JSON
  - Then the evidence agrees, JSON is one reproducible document and stderr stays empty for JSON
  - And a clean review exits 0, other reports and operational errors exit 1 and usage errors exit 64

- AC-05 (NFR-01): Bound the review of a stable checkout
  - Given links, special files, unsafe labels, excessive input or a canceled request
  - When the inspector tries to read the evidence
  - Then it stops or explains the scope it could not check without following those paths
  - And no project file changes or project command runs

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01 (NFR-01, NFR-02): **Architecture** — Record the read-only inspection boundary and enforce imports.
- IMP-02 (FR-01, FR-03, FR-04, FR-05): **Docs** — Explain how to run the check, interpret the output and correct a contradiction without replaying templates.

## 9. Risks and Mitigations

- RISK-01: Teams use diagrams as summaries.
  - Check (AC-02): Do not demand an arrow for every import.
- RISK-02: A missing dependency looks like an unreadable package.
  - Check (AC-03, AC-05): Never derive a contradiction from incomplete source evidence.
- RISK-03: A script mistakes no coverage for compliance.
  - Check (AC-04): Test report status and process exit together.

## 10. Decisions and Open Questions

### Decisions

#### DEC-01

**Review source declarations across build variants**

- **Affects** FR-02, NG-03
- **Decided by** Agent

The testable claim is that an import is present in non-test source. A platform build or runtime call graph would require another contract.
