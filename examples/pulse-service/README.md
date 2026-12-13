# Pulse Service Example (TypeScript)

This example exercises the TypeScript (`--stack typescript`, preview) first-feature flow end to end in a disposable directory under `.work/tmp/`.

## What it verifies

1. Generates a fresh `pulse` service with `sator new pulse --stack typescript`.
2. Adds a pure flag-expiry rule (`src/flags/active.ts`) and exact-deadline unit test (`test/flags.test.ts`).
3. Extends `.oxlintrc.json` to protect `src/flags/**/*.ts` with `no-restricted-imports`.
4. Runs `npm ci` and `make ci-full` (typecheck, Oxlint, non-empty tests, docs check, build, and compiled loopback process test).
5. Proves the checks catch real bugs via two deliberate mutations:
   - Changing `<` to `<=` fails the exact-deadline assertion in `npm test -- 'expiry'`.
   - Importing `node:http` inside `src/flags/active.ts` fails `make lint` with `no-restricted-imports`.

## Run from the Sator repository root

```bash
# Build sator first if bin/sator does not exist
make build

# Verify and clean up automatically
./examples/pulse-service/run.sh "$(pwd)/bin/sator" test

# Or keep the generated copy under .work/tmp/ to explore
./examples/pulse-service/run.sh "$(pwd)/bin/sator" keep
```
