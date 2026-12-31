<!-- faber:review v8 en -->

# Review — protect typescript domain imports

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**A bound `require` loads Node HTTP in a protected domain and passes CI**

- **Verdict** blocked · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on 454b362
- **Limit** I tested Linux x86-64 with the pinned Node and Oxlint. I did not run a different linter release or another operating system.

### Findings

- [ ] [REV-001](#rev-001) (blocker): Oxlint accepts direct calls to a locally bound `require`

### Criteria

- **Failed** AC-01 ([REV-001](#rev-001)): [EV-001](execution.md#ev-001) covers an unbound call. In 31 additional cases the four missed violations involved a parameter, a declaration, an optional call and a non-null assertion on a bound `require`. The import and path controls passed.
- **Passed** AC-02–AC-04

## 2. Evaluations

### EVAL-001

**A bound `require` loads Node HTTP in a protected domain and passes CI**

- **Verdict** blocked
- **Reviewed** 2026-12-31 on 454b362
- **Limit** I tested Linux x86-64 with the pinned Node and Oxlint. I did not run a different linter release or another operating system.

<!-- faber:reviewed content sha256:87a6581e8d5802c19aba5f0493cfa4637e13e9465ffa6576d997d6b2b17ae976 after EV-001 -->

#### Findings

##### REV-001

**Oxlint accepts direct calls to a locally bound `require`**

- **Severity** blocker
- **Where** `internal/templates/assets/typescript/.oxlintrc.json:9` and `scripts/test-generated.sh:130-131`

In a fresh service I put `const require = process.getBuiltinModule('node:module').createRequire(import.meta.url); export const http = require('node:http');` in `src/health/fixture.ts`. Native `make ci-full` passed. Importing the emitted file returned an HTTP module with a callable `createServer`. The built-in rule overlooks local bindings. A parameter named `require` of type `NodeJS.Require` also let the direct call through.

- **Fix** Check direct calls to the identifier `require` in the selected files even when locally bound. Cover the compiled example and a parameter in isolated generated tests, check the reported file and rule, and keep the published diagnostics accurate.

#### Criteria

- **Failed** AC-01 ([REV-001](#rev-001)): [EV-001](execution.md#ev-001) covers an unbound call. In 31 additional cases the four missed violations involved a parameter, a declaration, an optional call and a non-null assertion on a bound `require`. The import and path controls passed.
- **Passed** AC-02: Local type imports and queries, both re-export forms, dynamic strings and templates, source-free exports and HTTP imports outside the override passed. The lesson rejected static Node imports independently in health and flags.
- **Passed** AC-03: The English and Portuguese examples rendered in both portals. The published local query passed, the external one failed with `domain(local-imports)` and both restored services passed isolated `make ci-full`. Manifests and locks matched across en, pt and pt-BR.
- **Passed** AC-04: The lesson extended the generated override, caught the noon assertion and both leaks at the edited files, then restored clean lint. Changing the flags glob in a disposable guide failed the domain list assertion.

#### Checks

I read the full change from `52a2d63` through `454b362` and checked the clean tree. In a detached worktree, `make ci-full` passed with 88.6% coverage, including `make test-generated` and `make test-example`. `TestStackSelection`, `make test-portal`, ShellCheck, `node --check` and `git diff --check` passed. I inspected the four changed guide pages and both generated portals. Removing the type visitor from a generated copy made the external upgrade probe pass incorrectly. Restoring it restored the expected failure.
