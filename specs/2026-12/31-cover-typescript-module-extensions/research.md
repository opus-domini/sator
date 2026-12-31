<!-- faber:research v8 en -->

# Research — cover TypeScript module extensions

- **Examined** 2026-12-31 on 0300667

## 1. Answer

**Can a TypeScript file that reaches the compiled service bypass the domain import rule?**

Yes. The compiler follows imports into `.mts` and `.cts` files, but the health override selects only filenames ending in `.ts`. In both cases an HTTP dependency survived the entire generated service check. The emitted modules were present and the compiled service served requests.

- **Limit** These are direct source forms in the standalone TypeScript starter. The rule examines syntax. It cannot decide runtime resolution or enforce transitive isolation.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Adopt** — Match all three TypeScript suffixes in the existing Oxlint override
  - One brace pattern per protected directory catches the compiled files and their declaration counterparts. Keep the rules and existing TypeScript project inputs unchanged.
  - Against: Globs can change behavior with linter upgrades. Exercise each extension, including nested cases and the guide's second domain.

- REC-02 (REF-02, REF-03): **Adopt** — Test both sides of the boundary
  - Confirm that the compiler follows the new files and that diagnostics identify each one. Recheck literal local imports and leave HTTP code free to use Node. Demonstrate the manual change for teams that already own the starter.
  - Against: Running the full service for every failure would be slow. Check the emitted references and lint each negative separately. Run the service with valid files.

- REC-03 (REF-03): **Defer** — A Node source parser in Sator or a wider build policy
  - The native linter already sees these files. A second parser or a changed compiler file list would impose new behavior beyond the observed problem.

## 3. Sources

- REF-01: `internal/templates/assets/typescript/.oxlintrc.json`, `tsconfig.json`, `tsconfig.build.json` and `internal/templates/assets/checks/scripts/domain-imports.mjs`.
- REF-02: Fresh local service, Node 26.14.0, Oxlint 1.89.0 and the starter's TypeScript 7.0.2. Separate offline installs exercised the original override and a candidate pattern.
- REF-03: [Original domain decision](../31-protect-typescript-domain-imports/research.md), `scripts/test-generated.sh` and `examples/pulse-service/run.sh`.

## 4. Evidence

In the generated health entry point import `./nested/load.mts`, then repeat with `.cts`. Give the imported file just `void import('node:http');`. Before the correction, `make ci-full` passed twice, including the loopback test. The emitted status file referenced `load.mjs` or `load.cjs` with the external import intact.

Changing only the glob to `src/health/**/*.{ts,cts,mts}` blocked each case at its own path. An external type query in `.d.mts` and `.d.cts` also escaped the original rule and failed under the candidate. The ordinary `.ts` and `.d.ts` controls were already covered. An optional-group pattern did not select both extra suffixes.

With a literal local import in the protected module and `node:http` in the transport, `make ci-full` passed again for each variant. The compiler rejected a `.tsx` entry in these settings. Plain JavaScript inputs were not copied to the built directory. Neither is a reason to change the supported TypeScript compilation model here.
