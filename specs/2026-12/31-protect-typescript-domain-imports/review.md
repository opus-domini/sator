<!-- faber:review v8 en -->

# Review — protect typescript domain imports

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Lint now rejects bound and unbound direct `require` calls and permits methods**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-31 on fcaa3dd
- **Limit** I ran the locked tools on Linux x86-64. The upgrade probes exercised the current pin. I did not test other releases or platforms.

### Findings

- [x] [REV-001](#rev-001) (blocker): Oxlint accepts direct calls to a locally bound `require` · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-04

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) Lint now rejects bound and unbound direct `require` calls and permits methods | 2026-12-31 on fcaa3dd | approved | — |
| [EVAL-001](#eval-001) A bound `require` loads Node HTTP in a protected domain and passes CI | 2026-12-31 on 454b362 | blocked | 1 |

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

### EVAL-002

**Lint now rejects bound and unbound direct `require` calls and permits methods**

- **Verdict** approved
- **Reviewed** 2026-12-31 on fcaa3dd
- **Limit** I ran the locked tools on Linux x86-64. The upgrade probes exercised the current pin. I did not test other releases or platforms.

<!-- faber:reviewed content sha256:a100fdd815abf5c7ccebba0e462c0f31c3fe511611824a1800fcc54bed7874af after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): I repeated the compiled example from [EVAL-001](#eval-001) after [EV-003](execution.md#ev-003). It still builds and exports a callable `createServer`, but native `make ci-full` stops at `domain(local-imports)` on line 2. Removing the `CallExpression` visitor let the same call pass. Restoring it brought the failure back.

#### Criteria

- **Passed** AC-01: The four missed cases now fail. In 69 extra lint cases each of 39 bound calls and 15 unbound calls or import assignments produced exactly one boundary diagnostic at its file. A separate matrix of 53 import forms rejected all 37 violations, including escaped and disguised parents.
- **Passed** AC-02: All 15 controls for call syntax and scope and all 16 allowed import cases escaped boundary diagnostics. These included `policy.require('read')`, HTTP code outside the domain, literal templates, local type queries, re-exports and source-free exports. Both configured domains rejected Node imports independently.
- **Passed** AC-03: The English and Portuguese portals showed the two probes and the method exception. In both services the local query passed, the external query failed at `domain(local-imports)` and the restored native suite passed with an isolated PATH. Manifests and locks matched across en, pt and pt-BR.
- **Passed** AC-04: The feature lesson extended the original health list, caught the inclusive deadline and both forbidden imports, then restored clean lint. A renamed flags glob in a copy of the guide tripped its list assertion.

#### Checks

I reviewed the changes since `454b362` and ran `make ci-full` on `fcaa3dd` in a new detached worktree. It passed with 88.6% coverage and 32 expected boundary diagnostics in the generated services and lessons. `make test-portal`, `TestStackSelection`, ShellCheck, `node --check` and `git diff --check` passed. I inspected the rendered stack page, guides and generated architecture pages. The repair changed no dependencies or Go assets.
