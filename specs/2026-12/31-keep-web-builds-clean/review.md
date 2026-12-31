<!-- faber:review v8 en -->

# Review — keep web builds clean

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Both Go guides match the verified build, cleanup and staging behavior**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-31 on 4b8fe5c
- **Limit** I tested Linux amd64 locally and read the guide sources. I did not repeat the browser check from [EV-003](execution.md#ev-003). The HTTP probe used a starter without a daemon. I checked the daemon command order with `make -n run`.

### Findings

- [x] [REV-001](#rev-001) (major): The Go layout says the binary serves `web/dist` · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-03

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) Both Go guides match the verified build, cleanup and staging behavior | 2026-12-31 on 4b8fe5c | approved | — |
| [EVAL-001](#eval-001) The SPA builds cleanly, but the Go layout still points readers to the wrong directory | 2026-12-31 on b26c66e | changes requested | 1 |

## 2. Evaluations

### EVAL-001

**The SPA builds cleanly, but the Go layout still points readers to the wrong directory**

- **Verdict** changes requested
- **Reviewed** 2026-12-31 on b26c66e
- **Limit** I tested Linux amd64 locally. I checked the daemon command order with `make -n run` and served real HTTP from a generated web starter without the daemon.

<!-- faber:reviewed content sha256:7a962f9b5e25eb79153a04bfc40cf60a6cbb3cadd1195bb8b28781a8279be926 after EV-001 -->

#### Findings

##### REV-001

**The Go layout says the binary serves `web/dist`**

- **Severity** major
- **Where** `docs/stacks/go.md:68`

The pre-existing layout contradicts the updated recipe and the behavior covered by FINAL02. A real `make build` created `internal/ui/dist/index.html` and a JavaScript bundle. It created no `web/dist`. The layout directs developers checking what to stage or clean to a directory the build does not use.

- **Fix** Name `internal/ui/dist` in the full-stack layout and check the Go guides against the Vite output directory.

#### Criteria

- **Passed** AC-01: A fresh web starter passed `make tidy test` before npm ran. `git add -A` staged the lockfile, `web/public/.gitkeep` and only `.gitkeep` in `internal/ui/dist`. A checkout of that index passed `make test`. Removing the only placeholder made Go reject `all:dist`.
- **Passed** AC-02: `make clean test` removed the page, compiled assets and a hidden stale file, leaving only `.gitkeep`. After I changed the page title, `make run` built the SPA before Go. HTTP returned the changed page and all 222,949 bytes of the bundle, identical to the new files. `make build` also rebuilt the assets.
- **Passed** AC-03: English and Portuguese starters explained the placeholders and lockfile. Their JSON next steps listed the fast gate once with no separate web build. The API-only starter had no web tree or web build target. The standalone TypeScript checks passed.

#### Checks

I inspected `git diff a218910..b26c66e` and the approved records. In a detached worktree `make ci-fast` passed with 86.8% coverage and zero lint issues. `make test-generated`, `git diff --check a218910..b26c66e` and `faber docs check --json` passed. Navigation checks do not validate the layout text. Removing the ignore pattern exposed both built files to Git. Removing `web/public/.gitkeep` made `make build` fail before Go ran.

### EVAL-002

**Both Go guides match the verified build, cleanup and staging behavior**

- **Verdict** approved
- **Reviewed** 2026-12-31 on 4b8fe5c
- **Limit** I tested Linux amd64 locally and read the guide sources. I did not repeat the browser check from [EV-003](execution.md#ev-003). The HTTP probe used a starter without a daemon. I checked the daemon command order with `make -n run`.

<!-- faber:reviewed content sha256:19016105b272b69a5409807ed4fe474316b0aa9ed9ce083a6295c86207813b40 after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): [EV-003](execution.md#ev-003) corrected `docs/stacks/go.md:68`. The Go layout, recipe and Vite configuration agree on `internal/ui/dist`, where the generated build wrote HTML and JavaScript. In disposable copies I restored the old layout and separately changed the recipe to `web/dist/.gitkeep`. Each mutation made `make test-generated` reject the wrong path.

#### Criteria

- **Passed** AC-01: A fresh starter passed `make tidy test` before the first frontend build. After `make build` and `git add -A`, Git included the npm lockfile, the public placeholder and only `.gitkeep` under the output path.
- **Passed** AC-02: `make clean test` removed the bundle and a hidden obsolete file and left only `.gitkeep`. I changed the source title and ran `make run`. Vite finished before Go. HTTP returned the new page and the 222,949-byte script, both identical to the built files. Rebuilding left no changes under the staged output path.
- **Passed** AC-03: I generated English and Portuguese web starters and an API-only control. The localized guides covered staging and cleanup, the next steps named the fast gate once, and the control omitted the web files and web target. The standalone TypeScript checks passed.

#### Checks

I reviewed `git diff b26c66e..4b8fe5c` against [EVAL-001](#eval-001) and [EV-003](execution.md#ev-003). In a detached worktree `make ci-fast` passed with 86.8% coverage and zero lint issues. `make test-generated`, `faber docs check --json` and `git diff --check a218910..4b8fe5c` passed. The previous output path no longer occurs in the living guides or starter assets.
