<!-- faber:requirements v8 en -->

# Requirements — trace affected Go packages

- **Track** standard
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo authorized Codex in chat on 2027-01-01 to decide and run each Faber cycle using local project reviews

<!-- faber:approval
     reviewed sha256:57758dd2a4b74b8de5c53bb781a24472c43776304270e95e12a26fc81ba63701
     bound sha256:c0bbd4022968c9360d131b92de147eb58f8d81b4168d4618f906c33a8f02edc9 -->

## 1. Summary and Problem

Editing an implementation can change what callers observe even when all imports stay the same. A reviewer needs a way to find which packages to read next without identifying each changed source manually.

## 2. Current Context (Repository Evidence)

The [direct comparison](../01-explain-changed-go-imports/requirements.md) identifies changed import pairs. `internal/check/paths.go` already supports a reverse walk for one selected package. Production source discovery excludes tests and nested modules. File contents are available during parsing but the current inventory only retains their count.

## 3. Goals

- G-01: Find packages with production source changes between two stable local Go modules.
- G-02: Show why each additional package deserves attention and where to look.
- G-03: Keep this evidence independent of diagram policy and project execution.

## 4. Out of Scope (Non-Goals)

- NG-01: Do not infer semantics, affected runtime functions, a complete test set, build tags or a safe reason to skip CI.
- NG-02: Exclude test files, dependencies outside the module, build settings and non-Go assets from change detection. Do not change the verdict, inputs or outputs of other commands.

## 5. Functional Requirements

- FR-01 (G-01, G-03): Add `sator affected --base <directory> [dir]` with `--json`. Use the same two-root validation and production exclusions as `review` without reading diagrams or pins. See [REC-02](research.md).
- FR-02 (G-01): Report packages added, modified or removed in lexical order. Identify changed Go files by module-relative path and status in JSON. Compare names and contents, including comments, formatting and variant files. A rename counts as removal and addition. See [REC-01](research.md).
- FR-03 (G-02): List each unchanged importer with a declared path to a changed package once. Search each copy independently. Select the shortest path across copies, prefer the head on equal distance and break remaining ties deterministically. Include the tree, changed target, distance and first import with its physical location. Order by distance then importer. See [REC-03](research.md).
- FR-04 (G-02, G-03): Make targets without scanned production source visible by tree. Distinguish no changed production files from no unchanged importers. State scope and limits in help, human output and reference. Never present a code change as a failed check. See [REC-04](research.md).

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-01, G-02): Read each tree once under existing confinement, cancellation and resource limits. Use a bounded reverse traversal per tree. Never invoke Git, a compiler or another tool, contact the network, write files or expose file contents or fingerprints.
- NFR-02 (G-03): Support deterministic text and one JSON document, empty lists, safe display of file names and exits 0 on successful queries, 64 on invalid usage and 1 on operational errors. Unreliable inventories produce no partial report.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-02, NFR-01): Identify edits hidden from an import comparison
  - Given stable import pairs and production file additions, moves, deletions and same-length content changes
  - When comparing the module copies in both directions
  - Then package and file evidence reflects each change, including root and variant code, while excluded changes and file times alone do not count

- AC-02 (FR-03, NFR-01): Identify the nearest changed package
  - Given indirect consumers, multiple changed packages, tied routes, cycles, a deletion and an addition
  - When determining the importers of the change
  - Then each unchanged importer appears once in order with a real shortest witness in one tree, with head preferred only on equal distance

- AC-03 (FR-01, FR-04, NFR-02): Preserve the boundaries of the answer
  - Given an edit with no consumers, a missing destination, a test-only edit or identical copies
  - When viewing both formats with no tools on PATH
  - Then successful reports retain the right empty groups and unavailable destinations, with explicit limits in text and no policy verdict

- AC-04 (FR-01, FR-02, FR-03, NFR-01, NFR-02): Keep unreliable scans out of the report
  - Given unsafe selectors or source, invalid modules, exceeded limits, cancellation or output failure
  - When running the query
  - Then usage and operational errors remain distinct, no incomplete inventory is emitted and valid unusual file names stay unambiguous

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01 (FR-02, FR-03, NFR-01): **Inspection** — Preserve file identity during parsing and support multiple starting points in the reverse walk.
- IMP-02 (FR-01, FR-04, NFR-02): **CLI** — Add a two-directory query and expose how to find it.
- IMP-03 (FR-01, FR-02, FR-03, FR-04): **Docs** — Walk through a change with unchanged imports and document the evidence.

## 9. Risks and Mitigations

- RISK-01: A synthetic path crosses revisions or an answer drops a deleted package.
  - Mitigation (FR-03): Compute the two candidate lists separately.
  - Check (AC-02): Compare tied and unequal distances and exercise a base-only relation.
- RISK-02: A short or empty list gives false reassurance.
  - Mitigation (FR-04): Label the scope in every human report and document all exclusions.
  - Check (AC-03): Include edits outside the production inventory.

## 10. Decisions and Open Questions

### Decisions

#### DEC-01

**Keep impact on one named package separate**

- **Affects** FR-01, FR-03, NG-02
- **Decided by** Agent

A new command lets `impact` keep its package argument and gives users a way to investigate a single result. Reinterpreting that argument as a directory when a flag is present could silently change the question.
