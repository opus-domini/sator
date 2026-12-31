<!-- faber:research v8 en -->

# Research — guard exact Go imports

- **Examined** 2026-12-31 on fe05820

## 1. Answer

**How can a team detect an omitted Go dependency without making every diagram exhaustive?**

Ask the team to name the sources whose outgoing module imports must be complete. Keep ordinary diagrams partial. A documented package with no outgoing edges can make a useful promise. An absent package cannot. Use the same command at a terminal and in a project-owned CI step.

- **Limit** The survey measures the shape of local modules and controlled changes. It cannot establish which edges teams want to protect, daily adoption, or the correctness of a build.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-03): **Adopt** — Pin the selected sources outside the map
  - With one line removed, the current review still passes. A selection in CI survives a deleted diagram, node or annotation. The command must name the scope it enforced.
  - Against: Reading the diagram alone will not tell a maintainer which sources are protected. Show the invocation beside the diagram.

- REC-02 (REF-02): **Adopt** — Use literal paths under an explicit legend
  - 23 of 345 source directories fell outside the three starter trees. Five distinct pairs imported the module itself, and two modules had multiple command directories.
  - Against: A second legend creates ambiguity if a document can mix mappings. Require one vocabulary per diagram.

- REC-03 (REF-01, REF-02): **Adopt** — Count a selected leaf and report omissions at the source
  - 94 directories had no imports below or equal to the module path. The first such dependency is material for a protected leaf. Repeated imports should point to the first physical occurrence of the pair.
  - Against: Imports across mutually exclusive build variants need not coexist in a running binary. Name the lexical boundary.

- REC-04 (REF-03): **Defer** — Project-wide equality and automatic repairs
  - The feature lesson keeps its original claims while the implementation grows. The team decides which arrows describe its design.

## 3. Sources

- REF-01: Local removal experiment on 2026-12-31 at `fe05820`, using the published `v0.0.5` binary offline.
- REF-02: Local inventory of eleven Go modules on the same day. Only aggregate counts leave the private workspace.
- REF-03: Tier 1 Faber challenge with three independent reviewers covering architecture, runtime and daily use. All supported opt-in per-source scope. An alternative put the promise in the legend. The architecture and runtime reviewers supported command selection after testing the deletion argument against that alternative. The scope reviewer independently favored it. No reviewer edited the checkout.

## 4. Evidence

Copy `go.mod`, `cmd/`, `internal/`, `pkg/` and the overview to an empty directory. Run `sator check --only go.direct-import` before and after deleting `CHECK --> SAFEFS`. Both runs returned 0 with 11 and 10 checked arrows respectively. Three production files still imported the target, beginning with `internal/check/check.go:15`. The project example in `examples/flag-service/run.sh` also exercises a legal dependency on a sibling that the diagram can omit.

An independent Go parser used `ImportsOnly` on production source across file variants, skipping tests, hidden and underscore names, fixtures, nested modules, vendored code and build directories. It found 1,396 distinct within-module pairs and at most 67 distinct targets in one source. It did not resolve dependencies. Native lint remains the simpler choice for teams that only need forbidden dependency rules. Revisit this selection if explicit package lists routinely outlive their purpose or teams need a build-specific graph.
