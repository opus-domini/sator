# Pulse Service Example (TypeScript)

This example exercises the TypeScript (`--stack typescript`, preview) first-feature flow end to end in a disposable directory under `.work/tmp/`.

## What it verifies

1. Generates a fresh `pulse` service with `sator new pulse --stack typescript`.
2. Adds a pure flag-expiry rule (`src/flags/active.ts`) and exact-deadline unit test (`test/flags.test.ts`).
3. Reads the domain list from the [feature guide](../../docs/guides/first-feature.md) and adds `src/flags/**/*.{ts,cts,mts}` to the existing health override in `.oxlintrc.json`.
4. Runs `npm ci` and `make ci-full` (typecheck, Oxlint, non-empty tests, docs check, build, and compiled loopback process test).
5. Changes `<` to `<=` and requires the exact-deadline assertion in `npm test -- 'expiry'` to fail.
6. Imports `node:http` separately in `src/flags/active.ts` and `src/health/status.ts`. It repeats the check in fresh `.mts` and `.cts` files in each directory. Each of the six changes must fail `make lint` with `domain(local-imports)` at the edited file. Restoring the service must return `make ci-full` to green.

## Run from the Sator repository root

```bash
# Build sator first if bin/sator does not exist
make build

# Verify and clean up automatically
./examples/pulse-service/run.sh "$(pwd)/bin/sator" test

# Or keep the generated copy under .work/tmp/ to explore
./examples/pulse-service/run.sh "$(pwd)/bin/sator" keep
```
