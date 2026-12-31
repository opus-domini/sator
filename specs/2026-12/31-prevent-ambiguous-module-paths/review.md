<!-- faber:review v8 en -->

# Review — prevent ambiguous module paths

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Generation rejects the selected import conflicts and preserves valid module names**

- **Verdict** approved · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on 9aef307
- **Limit** I tested fresh starters on Linux. I did not evaluate imports added later by a team or resolve transitive dependencies for every control.

### Findings

No findings.

### Criteria

- **Passed** AC-01–AC-03

## 2. Evaluations

### EVAL-001

**Generation rejects the selected import conflicts and preserves valid module names**

- **Verdict** approved
- **Reviewed** 2026-12-31 on 9aef307
- **Limit** I tested fresh starters on Linux. I did not evaluate imports added later by a team or resolve transitive dependencies for every control.

<!-- faber:reviewed content sha256:d2918eb5c1ad68e10a1e66d37b39e4ffe879ea94ccbd1f46e8d0976fda686521 after EV-001 -->

#### Criteria

- **Passed** AC-01: Offline `go list` identified 76 collisions across seven profiles and 29 distinct module names. Each one returned 64 in preview and creation, in text and JSON, without a usable Faber. All 304 refusals named the module, an actual conflicting import and a replacement. JSON stayed on stdout in a single matching envelope. No target appeared. Forced requests preserved the existing file and separate probes detected no Git or Faber invocation.
- **Passed** AC-02: All 297 controls passed the Bash command copied from their overview with only Sator on PATH. For each, `sator map` returned exactly the local edges from the independent inventory. These cases included test imports, segment neighbors, inactive drivers and `net` without HTTP.
- **Passed** AC-03: The reference and proposed ADR 0007 explain the profile rule and its compatibility cost. The suggested `--module` fixed the explicit API collision and overrode conflicting prefixes for PostgreSQL, web and Omarchy. The corrected API and PostgreSQL projects also passed `make tidy build` offline.

#### Checks

I read `ae91e1c..9aef307` and followed the normalized configuration through rendering and the handoff. I reran `TestRenderProjectModuleCollisions`, `TestCLIModuleCollision`, `TestCheckGeneratedProjects`, `TestProjectConfigValidationErrors` and `TestCLINewUsesEnvPrefixAndAuthor` with `scripts/go-test-nonempty.sh`. The first two catch accepting a conflicting path, rejecting a neighbor, writing early or returning the wrong error. The generated project test checked 128 combinations across both languages. A successful preview triggered the Faber probe used as a control. The interactive refusal triggered neither probe.

`make ci-fast` passed with 90.2% coverage, including documentation checks and lint. `make test-generated`, `faber adr check 0007`, `faber docs check`, `faber check` and `git diff --check ae91e1c..9aef307` passed. `make test-portal` passed after shortening the temporary directory path to fit the Chromium socket limit.
