<!-- faber:research v8 en -->

# Research — review separate import pages

- **Examined** 2026-12-31 on e77bd5b

## 1. Answer

**Can a team check a focused import map while keeping a selective overview?**

Only by combining both sets of claims by hand or replacing the overview before each review. Combining them worked in a trial, but the labels were still small after changing direction. Keeping one summary and naming a separate page for a detailed review would preserve both purposes.

- **Limit** The trials compare layouts and evidence on two modules with supported diagrams. A team must decide if an extra document and an extra command are worth maintaining.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02, REF-03): **Adopt** — Support one explicit Markdown page per import review
  - Let `map` name it in the proposed command. Let `check` read that page and require its evidence. Resolve it from the module root and show the caller's selection on each report.
  - Against: Two pages can show the same arrow. Check each one separately. A combined diagram remains simpler when it is readable.

- REC-02 (REF-01, REF-03): **Adopt** — Carry the existing inspection limits into the selection
  - Use a bounded, canonical path that can safely appear in the printed command. Reject ambiguous selections before opening the module. Refuse to cross nested modules or follow symlinks. Never read the destination during preview.
  - Against: The portable path vocabulary excludes some valid filenames. A user can choose a different page without changing package names.

- REC-03 (REF-02, REF-03): **Defer** — Discovery, page merging or a saved list of maps
  - Every added input would need its own scope and missing-evidence policy. The CLI can already express a team's chosen scope in one command per drawing.

## 3. Sources

- REF-01: `internal/check/imports.go`, `internal/check/diagram.go`, `internal/check/exact.go`, `internal/safefs/safefs.go` and the CLI at `822599a`.
- REF-02: [Layout comparison](../31-keep-go-import-maps-readable/research.md), Sator's overview and disposable copies of two modules with named Go import maps.
- REF-03: [Explicit import review](../31-guard-exact-go-imports/requirements.md), [preview](../31-preview-go-import-maps/requirements.md) and ADR 0005.

## 4. Evidence

For each module select two sources and compare the original overview, a second file, two maps in one file and the preview alone. A separate file had no effect. Two titled diagrams in one file yielded `ambiguous_diagram`. Replacing Sator's own overview with a focused map removed ten other valid claims from the review.

The second summary had 45 arrows including two stale claims. Asking for full coverage of two sources identified another 21 dependencies outside the summary. These were omissions only under the stronger promise. Their preview held 32 arrows. Using that preview alone would drop 32 other valid summary claims.

Tested the simpler alternative by removing the stale claims, switching the diagram to literal labels and including the missing dependencies. One diagram with 30 nodes and 64 arrows passed all 66 claims. Rendered the same shapes with substitute labels of the same lengths. In a 968-pixel desktop article, TB and LR gave 6 and 10 pixel label heights. The two-source LR drawing fit at 719 pixels wide and gave 17 pixel labels. At a 390-pixel viewport even the focused drawing required zoom for some readers.

Two independent reviewers challenged the decision from scope and confinement perspectives. Both recommended narrowing the contract to a single explicit page, with the combined-page trial deciding whether to proceed. The trial supports the narrower change. Retain the one-page workflow where it fits.
