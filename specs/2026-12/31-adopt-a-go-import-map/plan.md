<!-- faber:plan v8 en -->

# Plan — adopt a Go import map

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:84bee342021648b1bd1f7f23a52aae3f8e17b497f5476558d46fff8f781c4162
     scope sha256:eed94ad6fcf2f7a3d638e8b57478908762c1ffaecc12c74aa76f79754ad0c6d7
     bound sha256:c42feb1fdb051fe7d7b4f794603197cfde21b3c279a3f5f87a5b7830c1f8ac06 -->

## 1. Summary and Goal

Let an existing module verify its first command import without documenting a fictitious public package. Make a partial success clear even when the reader scans just the headline.

## 2. Decisions and Parts

### Parts

- **Evidence** — Keep a single legend parser per language in `internal/check/diagram.go`. The command mapping and solid-arrow meaning remain mandatory. A short legend leaves the public label unmapped.
- **Interface** — In `internal/cli`, keep human formatting separate from the report. Use the tested recipe in the Day-2 guide and help, and document the scope in the reference.

### Decisions

#### DEC-01

**Require every abbreviation that the diagram uses to have a unique mapping**

- **Affects** FR-01, NFR-01, RISK-01
- **Decided by** Agent

Apply [REC-01](research.md) in the current anchored grammar. Count the command and public mappings over adjacent paragraphs in both languages. An unused node can still make a mapping necessary. Preserve generation and the source access budget.

**Alternative** Always demanding the public sentence means some modules would have to invent a directory. Inferring either path from the filesystem would silently change what the diagram claims.

#### DEC-02

**Teach one real dependency and qualify successful human summaries only**

- **Affects** FR-02, FR-03, RISK-02
- **Decided by** Agent

Follow [REC-02](research.md) and [REC-03](research.md). Include the short example directly in help. Test equality with the published guide and exercise the block. Render the qualifier only for combined clean reports with a sole covered check. Guide readers from a missing diagram to the offline example.

**Alternative** A link to a hosted guide would need a network connection. Changing exit semantics would discard the useful standalone pin check.

## 3. Strategy and Order

- **Branch** `feat/go-architecture-audit` at `3a05648`

Prove the current failure, tighten the ambiguity controls, then adapt help, the summary and documentation. Validate the example with isolated copies and compare earlier reports.

### Open risks

- The command-to-CLI pattern is common in the observed modules. It is still only an example and needs adaptation in other projects.
- An omitted relationship remains outside the review even when every reported check is clean.

## 4. Milestones

### M01: Review one real dependency without a public label

#### M01 Tasks

- M01.TASK01 (IMP-01): Update legend validation and exercise full, short and mixed legends
- M01.TASK02 (IMP-02): Update help, human output, Day 2 and the reference with CLI tests
- M01.TASK03: Prove the same example and its reversal in actual module source copies

#### M01 Validations

- M01.VAL01 (AC-01): Run focused bilingual and ambiguity tests and reverse the short map
- M01.VAL02 (AC-02): Run `make docs-check` and try the help recipe with no tools on PATH
- M01.VAL03 (AC-03): Exercise mixed results and both selectors in real CLI tests
- M01.VAL04 (AC-04): Run the 128 generated cases and compare historical and current reports

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass

## 5. Final Validation

### Local

- FINAL01: Run `make ci-full` and `make fuzz` on the completed change
- FINAL02: Inspect both rendered pages and reject a mismatched example in a disposable checkout
