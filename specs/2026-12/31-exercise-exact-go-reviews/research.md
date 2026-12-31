<!-- faber:research v8 en -->

# Research — exercise exact Go reviews

- **Examined** 2026-12-31 on 0d1cee6

## 1. Answer

**How can reviewers detect an omitted dependency when every drawn arrow is true?**

Name the source packages whose imports are meant to be complete. Sator's own diagram covers eight production packages, including two leaves. A second concrete case is the feature lesson. Its original sources still exist after adding flags, but the example creates three new relationships.

- **Limit** This is a local trial in a disposable checkout and a fresh example. It does not establish which packages another team wants to cover.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Adopt** — Select all eight production packages explicitly in `make self-check`
  - The old command accepted the deletion of every individual arrow and the addition of a first dependency to either leaf. Keep the selection in the target so a deleted node cannot remove the check too.
  - Against: A new production package needs a deliberate edit to the list. Explain when and how to do that.

- REC-02 (REF-02, REF-03): **Adopt** — Demonstrate the finding before updating the feature map
  - Keep the independent application and lint tests. A permitted client dependency is a useful counterexample because only the intended documentation scope has changed.
  - Against: Counting arrows by hand is fragile. Read the feature claims from the guide and compare findings with the actual source locations.

- REC-03 (REF-03): **Defer** — Making Sator a mandatory part of every application build
  - The project owns its development process. This repository and its example harness can exercise the review without imposing a workflow on every new project.

## 3. Sources

- REF-01: `Makefile` and `docs/architecture/overview.md` at `9aef307`. The self-check still checked only the positive claims.
- REF-02: `internal/check/exact.go`, the generated optional command and the independent [starter selection trial](../31-verify-fresh-go-import-maps/review.md#eval-002).
- REF-03: `examples/flag-service/run.sh`, the CLI, API and SQLite additions in `examples/flag-service/_app` and the first-feature guide.

## 4. Evidence

In a detached checkout, remove one of the eleven solid arrows, run `make self-check` and restore the diagram before the next change. All eleven deletions passed with ten claims. Add an independent package in `pkg/extra`. Import it from a new production file in `internal/safefs`, then in `pkg/sator` alone. In both cases the project built and the command passed all eleven arrows. Restoration reproduced the starting report.

In a fresh CLI, API and SQLite project, copy the feature's source files. Before editing the diagram, all eight arrows passed. Selecting the three callers identified three missing dependencies on `internal/flags`, each at the actual import in `flags.go`. A preview showed no outgoing module imports from the domain itself.
