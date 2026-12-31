<!-- faber:plan v8 en -->

# Plan — guard exact Go imports

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:e388a244d754b357c8a628a2b4b353a2637af66f18f81de2d0b3790c85d1dc08
     scope sha256:ae9ce65d3ac4699088a97a7e6e880528713d672d47ae139ec7d15d7fa13db51d
     bound sha256:c13f47b93403df1977d57b19ad4017ac3f23be096cb015e2748519abb341e10e -->

## 1. Summary and Goal

Turn named source directories into independent completeness promises. A missing edge in a partial summary stays harmless until the team selects its source.

## 2. Decisions and Parts

### Parts

- **Diagram reader** — Retain resolved nodes as well as arrows. An explicit bilingual legend switches the single parser to literal module-relative labels, including `.`.
- **Source reader** — Keep the first physical location of every distinct module import in sorted files. Share a package cache and one budget across arrows and selected sets.
- **CLI** — Apply repeatable `--exact` to the import check alone. Echo the sorted selections in the result and human report.

### Decisions

#### DEC-02

**Count each complete set once**

- **Affects** FR-03, FR-04
- **Decided by** Agent

Zero imports is evidence for a selected declared leaf. Count its outgoing set once, independently of positive arrows. A failed set can have several missing edges. Retain an independent gap when a source cannot be read. This addresses [REC-03](research.md).

**Alternative** Counting individual omissions makes a valid empty set indistinguishable from no evidence.

#### DEC-03

**Give paths a single explicit meaning per diagram**

- **Affects** FR-01, FR-02, NFR-01
- **Decided by** Agent

Use [REC-01](research.md) and [REC-02](research.md). Validate up to 256 unique selectors, with canonical ASCII names up to 128 bytes or the exact root marker. Reject mixed legends. Restrict emitted omissions to 512 per review and report incomplete evidence on overflow. Preserve the shared source budget.

**Alternative** Guessing a path from its appearance could change a previously valid `pkg` node or inspect an unrelated directory.

## 3. Strategy and Order

- **Branch** `feat/day-two-architecture`, from `main`

Deliver one working command with its contract, examples and regression tests.

### Open risks

- A lexical prefix can include nested targets or names that resemble standard library paths. Explain that the check inspects declarations across build variants without resolving destinations.

## 4. Milestones

### M01: Require complete outgoing imports for selected sources

- **Delivers** Selected package coverage, including explicit leaves and precise omissions.

#### M01 Tasks

- M01.TASK01 (IMP-01): Extend `internal/check` and its diagram, source and confinement tests
  - Keep direct imports, selection validation and bounded source evidence in that package.

- M01.TASK02 (IMP-02): Wire selector parsing and reports in `internal/cli` and cover usage errors
  - Exercise terminal and JSON errors, missing selectors, flag ordering and conflicting checks.

- M01.TASK03 (IMP-03): Update the CLI reference, Day-2 guide and ADR catalog with ADR 0006
  - Cover partial, exact and unverified scopes in `docs/` and describe the source location rule.

#### M01 Validations

- M01.VAL01 (AC-01, AC-03, AC-04): Exercise the command with `make test-short`
  - Include `TestCheckExact` and usage cases. Fail on an unchecked selection, changed partial behavior, invalid exit or extra JSON document.

- M01.VAL02 (AC-02, AC-05): Run `TestExactImports` through `scripts/go-test-nonempty.sh`
  - Fail on ambiguous resolution, inaccurate paths or offsets, unsafe reads, repeated import findings or silent truncation.

- M01.VAL03 (AC-01, AC-02, AC-03, AC-04, AC-05): Run `make ci-fast` and a compiled mutation
  - From a copy of this module remove one repeated import arrow. Expect a clean summary, a single source finding on selection and a clean restored selection without tools on PATH.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `faber adr check 0006` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make test-portal` and verify all criteria against the final diff
