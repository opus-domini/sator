<!-- faber:requirements v8 en -->

# Requirements — discover Go import coverage

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo authorized Codex in chat on 2027-01-01 to decide and run each Faber cycle using local project reviews

<!-- faber:approval
     reviewed sha256:a4ce04e9ad22f2760bdf2983853dbe25adeb99c2c9dba9e6bc5d72a71522158c
     bound sha256:1c39ab116d40a237727625e10a9a3a0bd4fc2d090b715cebe7757a8240f3fb60 -->

## 1. Problem and Scope (Including Out of Scope)

A reviewer with one checkout needs to find packages before choosing a map or asking who depends on them. The current hint assumes a package name. A passing toolchain check tells the reviewer nothing about coverage of direct imports.

- G-01: Make the first inspection useful with one local copy, including projects with no map.
- G-02: Separate the imports depicted on one page from the promises a team enforces.

- NG-01: Keep lint policy, coverage thresholds, build selection, Git operations and file changes outside this query. Retain the scope of `check` and `map` as in [REC-04](research.md).

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Add `sator inspect [dir]` with optional `--page` and `--json`. Default to the current directory and the overview. Report every scanned package in lexical order, including the root and leaves, with counts of distinct direct module imports and direct importers. Report totals and name targets without scanned source separately. See [REC-01](research.md).
- FR-02 (G-02): Report the page, ordinary import status, checked count, contradictions and gaps. Count the distinct declared pairs also shown by solid arrows overall and per source. With absent or incomplete coverage, show unknown overlap in text and `null` in JSON. See [REC-02](research.md).
- FR-03 (G-01, G-02): Offer runnable examples from the module root with actual package names. Preserve a named page for a preview, respect map bounds and point to `check` for enforcement. Make discovery visible from root help and the check hint when the source is unknown. See [REC-03](research.md).
- FR-04 (G-01, G-02): A completed query exits 0, including stale arrows and an absent optional diagram. Return the inventory and exit 1 on incomplete evidence or missing requested coverage. Usage errors exit 64 before scanning. Operational failures exit 1 without a partial inventory.
- NFR-01 (G-01): Reuse the bounded, offline production inventory and a single page. Preserve source exclusions, confinement, cancellation, deterministic output and the CLI error contract.

## 3. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Find packages in one copy
  - Given a module with a root package, repeated imports across variants, a leaf, an absent target, excluded files and a nested module
  - When a reviewer inspects it without an overview
  - Then both formats agree on the unique pairs, importers and missing targets, and the inventory needs no external tool or write

- AC-02 (FR-02, FR-04): Distinguish a selective page from a complete promise
  - Given three real pairs and a page with a repeated true arrow, a stale arrow and no other claims
  - When the reviewer inspects it and runs the ordinary import check
  - Then inspection reports one shown pair, three checked claims and the contradiction with exit 0, while the check fails

- AC-03 (FR-02, FR-04, NFR-01): Preserve uncertainty and refuse incomplete inventories
  - Given a missing, ambiguous or inaccessible page, a bad selector, broken production source or cancellation
  - When the reviewer requests a report
  - Then page gaps retain the inventory with unknown overlap and the specified exit, invalid usage fails before reads, and a failed scan returns no inventory

- AC-04 (FR-03, FR-04, NFR-01): Take a useful next step
  - Given a small project and one too large for a single map
  - When the reviewer follows the discovery hint and runs the suggested commands at the module root
  - Then examples use safe selectors and fit their commands, keep any selected page and explain where checks enforce claims

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, FR-02, NFR-01): **Inspection** — Aggregate existing evidence once in `internal/check`.
- IMP-02 (FR-03, FR-04): **CLI** — Expose discovery and guide users through the output.
- IMP-03 (FR-01, FR-02, FR-03, FR-04): **Docs** — Publish examples, exit semantics, scope and limits.

- RISK-01: Readers mistake a small summary for an architectural defect.
  - Mitigation (FR-02, FR-03): Label the overlap as descriptive, retain contradictions and keep enforcement explicit.
- RISK-02: Unusable evidence looks like zero imports.
  - Mitigation (FR-04, NFR-01): Fail incomplete queries and withhold unsupported counts.
