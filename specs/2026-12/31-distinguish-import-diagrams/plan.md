<!-- faber:plan v8 en -->

# Plan — distinguish import diagrams

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:3ad00712bd4a9033fa5ba5a2653f456051d93874104c2236fa4315765d7a5fdf
     scope sha256:2df589cc40a8521ee8816f108db0ce6ce564f1289dc9393daebab8def7d2fe82
     bound sha256:0f750dfe904c4f4dc5d009340aeb81e7d55f3502748e1fee7b694414ac2e86af -->

## 1. Summary and Goal

Give each named diagram a usable key for a portal that indexes accessible titles. Keep Sator focused on one page.

## 2. Decisions and Parts

### Parts

- **Preview** — Use the page already validated for the printed command.
- **Reader** — Recognize a qualified title in the existing diagram selection. Compare its suffix as text only.
- **Guide** — Document uniqueness within a module and exercise the published example.

### Decisions

#### DEC-01

**Use the selected path as a qualifier**

- **Affects** FR-01, FR-02, FR-03, FR-04, NFR-01
- **Decided by** Agent

Apply [REC-01](research.md) and [REC-02](research.md). Reserve the exact separator after a supported title for this check. A mismatch adds a gap while the checker can still review unambiguous imports. Leave [REC-03](research.md) out of scope.

**Alternative** Source package names can repeat on different pages and would make the title grow with the number of selected packages. A user-supplied identifier would require extra input and coordination.

## 3. Strategy and Order

- **Branch** `fix/distinguish-import-diagrams`, from `main`

Reproduce the failure, establish both title contracts with failing tests and update preview and checking together. Verify the published Markdown by compiling and navigating the two-page case.

### Open risks

- Sites that combine modules or truncate keys may still need a separate uniqueness check. The local acceptance example covers one complete site.

## 4. Milestones

### M01: Distinguish accessible titles without losing import evidence

- **Delivers** A distinct title for named maps, an actionable diagnostic on a move and a verified adoption example.

#### M01 Tasks

- M01.TASK01 (IMP-01): Qualify every explicitly named preview
  - Test language, directory and boundary cases with one selection.
- M01.TASK02 (IMP-02): Inspect qualified maps and report stale qualifiers
  - Keep line numbers, unambiguous findings and language-specific legend checks. Include duplicate diagrams, unsupported titles and untrusted input.
- M01.TASK03 (IMP-03): Align CLI help, the day-two guide and the reference
  - Show a named preview and explain how to change the title and command when moving it.

#### M01 Validations

- M01.VAL01 (AC-01): Run `TestImportPageTitles` and `TestPageCommand` with the nonempty runner
  - Demonstrate the failure on the original implementation and compare human and JSON previews.
- M01.VAL02 (AC-02): Run `TestImportTitleReview`, `TestDiagramSelection` and `TestPageCommand` with the nonempty runner
  - Review a moved page with simultaneous drift, then restore it and inspect a hand-authored page. Check nested or ambiguous input and physical locations.
- M01.VAL03 (AC-03): Run the copied guide commands and build both pages in the site that rejected a duplicate title
  - Check import evidence and the native portal tests. Follow the sidebar and open each distinct diagram in a browser.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make ci-full release-check` and `make test-portal`
  - Repeat the two-page review across the local module sample and verify both languages.
