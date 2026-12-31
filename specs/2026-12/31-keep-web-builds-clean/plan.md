<!-- faber:plan v8 en -->

# Plan — keep web builds clean

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:6e8c29377c1df9d99302e06f7299fef728ad3c70f3f0fa398a50cc5288af75a0
     scope sha256:8d7503ff4219a55323babbb51f7a95710d1e32e99da5f73f319367175a0cbb58
     bound sha256:53486a04763ab7a021da3acb7a4f6aa12e842d965bd8939b032365f145bfea25 -->

## 1. Summary and Goal

Keep the embedded UI build reproducible across checkout, development, staging and cleanup.

## 2. Decisions and Parts

### Parts

- **Go web templates** — Keep a tracked placeholder before the first build. Vite restores it from its public directory every time it empties its output.
- **Generated Makefile** — Order the web build before running and shipping, clean only generated assets and keep the placeholder.
- **Generated project checks** — Inspect real Git staging and test the lifecycle with the generated native commands.

### Decisions

#### DEC-01

**Use an empty placeholder with the existing all-files embed directive**

- **Affects** FR-01, FR-02
- **Decided by** Agent

The same empty file in both locations suffices before and after a build. It carries no stale markup.

**Alternative** Keep a tracked HTML page. Vite overwrites it with each build and Git exposes the difference.

## 3. Strategy and Order

- **Branch** `feat/go-architecture-audit` from `origin/main` at `a218910`

First reproduce the problem with a fresh web starter. Change the template, check that the rendering tests distinguish web from non-web and exercise Git staging and cleanup.

### Open risks

- Running the web service now includes a web build. Developers can use the Vite server for live edits.

## 4. Milestones

### M01: Keep embedded build output disposable

#### M01 Tasks

- M01.TASK01: Change the web and base assets in `internal/templates` and the file map in `render.go`
- M01.TASK02: Remove the redundant build in `internal/scaffold/generator.go` and test next steps
- M01.TASK03: Cover rendering in `render_test.go` and the native lifecycle in `scripts/test-generated.sh`
- M01.TASK04 (IMP-01): Update the generated guides and `docs/stacks/go-recipes.md`

#### M01 Validations

- M01.VAL01 (AC-01): Use `make test-generated` to test a clean module and inspect the staged paths
- M01.VAL02 (AC-02): Use `make test-generated` to check order, assets, cleanup and rebuild
- M01.VAL03 (AC-03): Run `make ci-fast` with localized rendering, next steps and non-web checks

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast` and `git diff --check` pass on the final starter changes

## 5. Final Validation

### Local

- FINAL01: Verify all criteria against the final revision
- FINAL02: Verify that the documentation and the open risks match the result
