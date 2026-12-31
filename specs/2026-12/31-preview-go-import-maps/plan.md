<!-- faber:plan v8 en -->

# Plan — preview Go import maps

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:f61d0a03754a368de7e0c7504a33609b199a27ea94a89a05285d2d6ad6309122
     scope sha256:1c5799f6db2753acf707af3c36706a9741a1579b1381420028c1ec7130788e19
     bound sha256:3e25e0994ac13e3ae8b7ef1f636accd5fdcbfc4085b5216767b07ddf18a80efb -->

## 1. Summary and Goal

Preview just the relationships a maintainer wants to review. Ensure the proposal can be checked immediately and cannot hide a missing source.

## 2. Decisions and Parts

### Parts

- **Inspection** — Share bounded module access, source evidence and literal labels with the import check. Collect sorted pairs in `internal/check`.
- **Command** — Choose the diagram language, emit Markdown or one JSON document, and show a next step in `internal/cli`.
- **Documentation** — Demonstrate the complete workflow with a new module, a leaf and an existing overview.

### Decisions

#### DEC-01

**Require a list of sources and return one complete proposal**

- **Affects** FR-01, FR-03, NFR-01, RISK-02
- **Decided by** Agent

Apply [REC-01](research.md). Sort and validate the sources once. Read a package only when selected. A target may be present as a label even when its code is absent. Leave source errors and overflow visible as operational failures before any output.

**Alternative** An inventory of the entire module could traverse unrelated code and exceed the diagram limits. Truncation could silently turn a leaf into a false claim.

#### DEC-02

**Use compact IDs and print a matching review command**

- **Affects** FR-02, FR-03, RISK-01, RISK-02
- **Decided by** Agent

Apply [REC-02](research.md) and [REC-03](research.md). Number selected nodes first and distinguish them from other targets by style. Keep the two titles and literal legends beside the parser. Include a command for the module root with one `--exact` for each selected source.

**Alternative** Identifiers derived from a basename collide. Omitting the review command would leave an isolated leaf without an obvious next step.

## 3. Strategy and Order

- **Branch** `feat/day-two-architecture` at `fb899e1`

Deliver one usable preview with tests for the rendered output and the subsequent review.

### Open risks

- A large diagram can be accurate but hard to read. Recommend starting with a single source. Treat existing documentation as team-owned.

## 4. Milestones

### M01: Preview and verify a selected map

- **Delivers** A bounded, bilingual diagram and evidence for review.

#### M01 Tasks

- M01.TASK01 (IMP-01): Collect direct imports, format a supported block and test its limits and round trip
  - Reuse the reader and literal legend from the exact import review.

- M01.TASK02 (IMP-02): Expose `sator map`, help and the structured result and test both output modes
  - Include invalid flags, flag ordering, a missing source and an empty PATH.

- M01.TASK03 (IMP-03): Update README, Day-2 guide, architecture and reference pages
  - Include an existing module, the source selection, expected limitations and a manual adoption step.

#### M01 Validations

- M01.VAL01 (AC-01, AC-02, AC-03, AC-04): Run `TestImportMap` with the nonempty test runner
  - Require round trips, location accuracy, failure isolation, boundary cases and no partial evidence.

- M01.VAL02 (AC-01, AC-02, AC-03): Exercise `TestMapCommand` and `make test-short`
  - Check Markdown, machine output, errors, help, unchanged files and a mutation after copying the block.

- M01.VAL03 (AC-01, AC-02, AC-04): Try compiled previews against an independent parser inventory
  - Compare direct pairs and locations, run exact review, inject one import per source in disposable copies and restore. Confirm rejection above the shared limits.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make test-portal` and inspect actual preview diagrams in both languages in a disposable portal
