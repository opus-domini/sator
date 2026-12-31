<!-- faber:plan v8 en -->

# Plan — review separate import pages

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:f04714a85f186037cec8450c038dd0cf668e2daed4c207e77da8901498f118cc
     scope sha256:abb2222cac51666dc410e799ea5299b00bc95a169b9c9ce21f4df9f105308a4b
     bound sha256:5407a8ef2a76cf4b315367ab276637e9720f540ec26da88ea59e2e75b1e6af6f -->

## 1. Summary and Goal

Let a maintainer keep a concise overview and add an independently checked page for a critical package. Make the selected evidence clear from the first preview to each diagnostic.

## 2. Decisions and Parts

### Parts

- **Selection and confinement** — Validate the optional page before opening a module. Check ancestors and nested modules before reading either import page.
- **Inspection and preview** — Place diagram locations on the selected page and preserve Go evidence. Emit the same path in the preview's review command.
- **Interface** — Offer one nonrepeatable option per command. Cover human and JSON behavior, then document independent reviews and tradeoffs.

### Decisions

#### DEC-02

**Keep path selection separate from reading**

- **Affects** FR-01, FR-02, FR-03, FR-04, FR-05, NFR-01, NFR-02
- **Decided by** Agent

Use one path vocabulary as in [REC-02](research.md). A preview only needs a valid spelling. Confine actual page reads in the import check, which already has a root and budget. Preserve exact scope in the command under [REC-01](research.md). Defer [REC-03](research.md).

**Alternative** Inspecting a proposed destination could warn about a conflict. It would require extra access on a command meant to work before a page exists. A page check can already identify that conflict.

## 3. Strategy and Order

- **Branch** `feat/day-two-architecture`, from `main`

Reproduce the lost coverage with an unmodified CLI, then prove a single-page review in the checker and both CLI commands. Test the instructions in a generated module, in the repository and on disposable copies.

### Open risks

- Each invocation covers one page. Report that choice, point recovery hints at the correct page and exercise each command despite a clean neighbor.

## 4. Milestones

### M01: Preview and require one page

- **Delivers** Explicit independent review of a team-owned module page in both output formats.

#### M01 Tasks

- M01.TASK01 (IMP-01): Select and read a single page within the module
  - Reuse file and source guards. Preserve locations for parser, source and exact findings.
- M01.TASK02 (IMP-02): Connect both commands and the proposal
  - Validate the option count, carry it through text, JSON and the printed command and test errors.
- M01.TASK03 (IMP-03): Show a two-page review and propose ADR 0008
  - Include the manual copy and navigation steps and repeat both checks after a source edit.

#### M01 Validations

- M01.VAL01 (AC-01, AC-02, AC-03): Exercise two independent documents and physical evidence
  - Run `TestImportPage`, `TestPageCommand` and the existing default map and check cases with nonempty filters. Compare honest and conflicting inputs and verify restoration.
- M01.VAL02 (AC-01, AC-04): Probe selector syntax and confined reads
  - Run `TestPageSelection` and `TestPageBoundaries` via the nonempty runner. Exercise the emitted command with only Sator on PATH and try invalid and nested paths in both commands.
- M01.VAL03 (AC-02, AC-03, AC-05): Follow the guide with a fresh module and two existing summaries
  - Confirm untouched summaries, accurate lines, detection and recovery. Exercise selected maps against the independent source inventory. Run `make docs-check` and `faber adr check 0008`.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make test-portal` and `make ci-full` including the generated and example checks
