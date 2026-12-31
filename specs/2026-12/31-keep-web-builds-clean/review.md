<!-- faber:review v8 en -->

# Review — keep web builds clean

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The SPA builds cleanly, but the Go layout still points readers to the wrong directory**

- **Verdict** changes requested · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on b26c66e
- **Limit** I tested Linux amd64 locally. I checked the daemon command order with `make -n run` and served real HTTP from a generated web starter without the daemon.

### Findings

- [ ] [REV-001](#rev-001) (major): The Go layout says the binary serves `web/dist`

### Criteria

- **Passed** AC-01–AC-03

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
