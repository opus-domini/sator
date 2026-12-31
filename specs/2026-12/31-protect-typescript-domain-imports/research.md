<!-- faber:research v8 en -->

# Research — protect TypeScript domain imports

- **Examined** 2026-12-31 on 52a2d63

## 1. Answer

**Where should the TypeScript starter enforce its promised domain import boundary?**

The generated project's existing Oxlint step can enforce it. A fresh service passed all of its native checks with both a type query for Node HTTP and a dynamic HTTP import in a protected directory. The emitted JavaScript kept the dynamic import. A small local lint rule saw both, preserved legal relative imports and needed no additional package.

- **Limit** The experiments used generated services on Linux x86-64 with the locked tools. They measure detection on controlled changes. They cannot measure how often teams introduce these imports.
- **Limit** The boundary describes module specifiers in source. It cannot prove what the loader resolves or what a function does.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02, REF-03): **Fix** — Enforce literal local imports in selected domains during lint
  - The original restriction caught five of thirteen disallowed cases. The local rule with the built-in require restriction caught all thirteen and kept the five permitted cases.
  - Against: Oxlint labels JavaScript plugins alpha. The new file belongs to every generated service and depends on the pinned visitor API. Verify both sides of the rule when updating it.

- REC-02 (REF-01, REF-02): **Adopt** — Exercise a legal and an illegal type query on tool upgrades
  - The additional built-in rules rejected a legal local type query while still missing an external template literal. The application tests alone passed with both leaks.
  - Against: A manual check can be forgotten. Also exercise the generated rule automatically in Sator's integration suite.

- REC-03 (REF-01, REF-04): **Keep** — Use a single list of protected globs in the project's lint config
  - The current feature lesson replaces the entire configuration. Extending the existing list preserves the original rule and the application's other choices.

- REC-04 (REF-02, REF-04): **Defer** — Leave Node source inspection out of the Go review command
  - A project-owned native rule has a direct point of enforcement. No observed recurring Node claim justifies adding a second parser to the CLI or executing project code during an offline review.

## 3. Sources

- REF-01: The TypeScript assets in `internal/templates/assets/typescript/`, `scripts/test-generated.sh`, `examples/pulse-service/run.sh` and ADR 0004 at 52a2d63.
- REF-02: Fresh service generated with `sator new pulse --stack typescript`, Node 26.14.0, Oxlint 1.89.0 and the committed lockfile on 2026-12-31. Inspected the installed configuration schema and visitor definitions.
- REF-03: Oxlint's [restricted imports](https://oxc.rs/docs/guide/usage/linter/rules/eslint/no-restricted-imports), [dynamic require](https://oxc.rs/docs/guide/usage/linter/rules/import/no-dynamic-require) and [JavaScript plugins](https://oxc.rs/docs/guide/usage/linter/js-plugins) documentation. The locked binary decides the observed results.
- REF-04: A product reviewer and an architecture reviewer independently challenged the decision. Both supported native enforcement after examining the counterexamples and the upgrade cost. A local history survey found only eight exact Node pins paired with engines, all on one embedded web client and within its range.

## 4. Evidence

Place the following file under `src/health/checks/fixture.ts` in a fresh service, install the locked dependencies and run `make ci-full`.

```typescript
export type Transport = import('node:http').Server
export const loadHttp = () => import(`node:http`)
```

Both source tests and the compiled service test passed. Lint reported zero problems across four source files. The prototype identified both lines.

For the wider comparison each test file held one expression. The thirteen forbidden cases covered a built-in import, re-export, string dynamic import, type query, parameter, constant binding, concatenation, literal and computed templates, parent path, require, escaped import and computed parent path. Local re-export, type query, type-only binding, dynamic import and literal template should pass.

| Configuration | Forbidden cases caught | Permitted cases kept |
|---|---:|---:|
| Original restriction | 5 / 13 | 5 / 5 |
| Add dynamic-require with ES modules and consistent type imports | 11 / 13 | 4 / 5 |
| Also forbid require | 12 / 13 | 4 / 5 |
| Local visitor and built-in require restriction | 13 / 13 | 5 / 5 |

An additional 49-case probe kept all 17 permitted forms but exposed five gaps in the first prototype. Splitting on a slash alone missed parent segments before queries, fragments and trailing space, an encoded parent and a path with a tab. Treat those forms conservatively. Rejecting percent signs also excludes some legal filenames. Document that limit.
