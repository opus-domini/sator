<!-- faber:plan v8 en -->

# Plan — keep Go import maps readable

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:0e88691a89e5f46f116eecc8a6e00858bce6969d91d7605214d822be3f0753d0
     scope sha256:94163ab3927f9503e0a0d296e6233ebc7ce4381489021df45640ea7184e94cd3
     bound sha256:a6b793f3a3455aebd95fc80ef334b45e2484788d6ed9fc7ee4fcc86c8000f35e -->

## 1. Summary and Goal

Keep the two common Mermaid orientations interchangeable when reviewing an import map. Choose the narrower layout for a typical large group of destinations.

## 2. Decisions and Parts

### Parts

- **Drawing** — Assign IDs before emitting Markdown, preserving first appearance and the node limit.
- **Inspection** — Admit exactly two headers. Reuse the full parser and evidence path.
- **Guidance** — Show maintainers what layout can change and when a smaller selection helps.

### Decisions

#### DEC-01

**Count destinations outside the selection**

- **Affects** FR-01, FR-02, FR-03, NFR-01
- **Decided by** Agent

Use [REC-01](research.md) to keep previews predictable and [REC-02](research.md) to preserve inspection after manual orientation edits. Defer [REC-03](research.md).

**Alternative** Always switching to LR shrinks a one-target graph on mobile. Counting raw edges penalizes a compact graph with many shared links.

## 3. Strategy and Order

- **Branch** `feat/day-two-architecture`, from `main`

Pin the boundary cases and parser rejections, then adjust rendering and inspection together. Exercise actual Markdown in the browser.

### Open risks

- Font and viewport differences can change the visual result. Report measured samples separately from the enforced orientation rule.

## 4. Milestones

### M01: Choose the direction without changing claims

- **Delivers** A compact default, a left-to-right layout for wide maps and equivalent inspection.

#### M01 Tasks

- M01.TASK01 (IMP-01): Determine the header from the ordered list of new destinations
  - Test the cutoff, shared nodes, deterministic ordering and bilingual output.
- M01.TASK02 (IMP-02): Check either header with unchanged import rules
  - Cover exact and ordinary mutations, unsupported input and a fuzz seed.
- M01.TASK03 (IMP-03): Update CLI reference and day-two guide
  - Describe manual edits and when to reduce scope or zoom.

#### M01 Validations

- M01.VAL01 (AC-01): Run `TestImportMap` and `TestImportMapLayout` via the nonempty runner
  - Compare orientations with the package inventory, including multi-source selections.
- M01.VAL02 (AC-02): Run `TestDiagramSelection` and round-trip both layouts
  - Check changed dependencies, negative inputs and prior limits on disposable copies.
- M01.VAL03 (AC-03): Compare generated Markdown with the original browser samples
  - Inspect one, twelve and 67 destinations at both viewport widths. Check the published guidance with `make docs-check`.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make test-portal` and confirm Sator’s own review still checks all selected packages
