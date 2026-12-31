<!-- faber:research v8 en -->

# Research — verify fresh Go import maps

- **Examined** 2026-12-31 on 477e0d7

## 1. Answer

**Why can an untouched Go starter fail an exact import review?**

Storage wiring uses a dashed arrow for an actual import. The generator's equality test accepts that arrow as an import, but the review explicitly checks solid arrows only. The package embedding Omarchy assets has no outgoing module edge, so omitting its node also passes an edge-only comparison.

- **Limit** This is a declaration-level comparison of fresh local scaffolds across options and document languages. It does not establish which packages an existing team wants to track.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Adopt** — Use one solid arrow per direct import in generated maps
  - The adapter imports are real, irrespective of which package opens the store. Explain connection ownership beside the diagram.
  - Against: Readers can no longer distinguish opening the store by stroke style. Make the role explicit in the prose and preserve the concrete adapter label.

- REC-02 (REF-01, REF-03): **Adopt** — Include isolated packages and a copyable list of exact sources
  - A team should be able to inspect a fresh starter before any feature work. Compare the command's sources to actual non-test directories, independently of the map. A leaf can gain an accidental dependency later.
  - Against: The list needs maintenance when a package moves. Make the optional selection visible and editable by the team.

- REC-03 (REF-02, REF-03): **Defer** — Changing the interpretation of dashed arrows
  - A dashed line can describe runtime wiring. It carries no claim of a direct import. Users can inspect evidence with `sator map` and update only verified lines in their own diagrams.

## 3. Sources

- REF-01: Compiled CLI at `7d22f3c`, evaluated without tools on PATH after generation. The first run covered the two existing language matrices of 64 combinations. The extended trial crossed every storage-enabled combination with all four supported engines.
- REF-02: `internal/templates/assets/base/docs/architecture/overview.md.tmpl`, the command, CLI and daemon templates and `internal/templates/render_test.go`.
- REF-03: `internal/check/diagram.go`, `internal/check/exact.go` and the independent source list obtained from generated file paths.

## 4. Evidence

For each of the two languages, vary the CLI, API, daemon, web and Omarchy flags across all subsets. Repeat without storage and once with each engine. In each disposable module, derive the distinct directories of non-test Go files. Run the combined check and the import review with one `--exact` per directory.

Only 34 of the original 128 starter selections passed the complete review. Across 320 fresh modules, ordinary review passed all 320. Exact review passed 40, reported findings in 120 and was incomplete in 160. Every incomplete case omitted the Omarchy package node. Across all cases 232 modules had omitted solid arrows, including some incomplete modules. The 304 omitted pairs all matched a dashed adapter edge. The callers were the CLI 144 times, daemon 128 times and command 32 times. The extended trial included 2,176 selected sources and 2,254 solid arrows.
