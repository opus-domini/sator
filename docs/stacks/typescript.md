# TypeScript service (preview)

**Preview** · Generate a standalone Node.js HTTP service with zero runtime npm dependencies, strictest TypeScript checks, Oxlint import boundaries and a compiled-process smoke test.

```bash
sator new pulse --stack typescript --dry-run --json
```

The standalone TypeScript stack always includes HTTP and rejects Go-only options (`--module`, `--go-version`, `--cli`, `--api`, `--storage`, `--web`, `--daemon`, `--omarchy`). If you want a React UI served by a Go backend instead, use [`--web` on the Go stack](go.md). Every project also initializes the [Faber workflow](../guides/day-two.md).

## Create and verify in 60 seconds

Have [Sator and Faber](../getting-started/installation.md), Git, Node.js, npm, Make and curl ready. Review the generated `mise.toml` and run `mise install` if you use mise.

<div class="guide-pair">

<div>

```bash
sator new pulse --stack typescript
cd pulse
npm ci
make ci-full
```

`make ci-fast` runs type checking, Oxlint, unit/HTTP tests, docs navigation checks and the `tsc` build. `make ci-full` adds `test-build/service.test.mjs`, which spawns the compiled `dist/main.js` on `PORT=0`, curls `/livez`, `/readyz` and `/api/v1/status`, sends `SIGTERM` and verifies clean shutdown.

</div>

```mermaid
flowchart TB
  accTitle: Build and verify the compiled service
  accDescr: npm ci installs pinned dev tools. make ci-fast runs type checks, Oxlint, unit tests, docs checks and compiles src/main.ts to dist/main.js. make ci-full boots dist/main.js on a free port and tests real traffic and SIGTERM shutdown.
  I("<b>npm ci</b><br/>Install 3 locked dev tools"):::entry
  F("<b>make ci-fast</b><br/>Types · Oxlint · Tests · Docs"):::action
  B("<b>tsc build</b><br/>src/main.ts → dist/main.js"):::action
  P("<b>make ci-full</b><br/>Boot dist/main.js · SIGTERM"):::proof
  I --> F --> B --> P
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef proof fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
```

</div>

Start the compiled service with `npm start` and query it from another terminal:

```bash
curl -i http://127.0.0.1:8080/api/v1/status
```

Expect `HTTP/1.1 200 OK`, `cache-control: no-store`, `content-type: application/json`, and a body like:

```json
{"service":"pulse","status":"ok","timestamp":"2026-12-13T12:00:00.000Z"}
```

If port `8080` is busy, run `PORT=9090 npm start`. Stop with Ctrl+C.

## Generated layout

```text
pulse/                             Standalone Node.js service
├── src/
│   ├── main.ts                    Validates HOST/PORT, binds socket, handles SIGINT/SIGTERM
│   ├── http/server.ts             node:http router (/livez, /readyz, /api/v1/status)
│   └── health/status.ts           Pure decision function with explicit Date input
├── test/health.test.ts            Domain and in-process HTTP contract tests
├── test-build/service.test.mjs    Spawns compiled dist/main.js on PORT=0 and tests shutdown
├── scripts/
│   ├── domain-imports.mjs         Local Oxlint rule for protected TypeScript files
│   ├── test-nonempty.mjs          Fails on zero matched or skipped node:test cases
│   └── docs-check.mjs             Checks docs/_sidebar.md and rejects symlink traversal
├── docs/                          Quickstart, architecture and ADR 0001
├── tsconfig.json                  Strict ES2024 + NodeNext + erasableSyntaxOnly
├── tsconfig.build.json            Emits dist/ from src/
├── .oxlintrc.json                 Selects the directories with local-only imports
├── package.json & package-lock.json  0 runtime deps, 3 exact-pinned dev tools
└── mise.toml & Makefile           Pinned Node.js toolchain + uniform ci-fast/ci-full targets
```

## Why zero runtime dependencies?

| Choice | What Sator pins | Why it matters |
|---|---|---|
| `node:http` & `node:test` | Built into the Node.js runtime pinned in `mise.toml` | Zero runtime supply-chain footprint, no framework upgrade churn, and native subtests without Jest/Vitest shims. |
| 3 exact-pinned dev tools | `@types/node`, `oxlint` and `typescript` pinned in `package.json` + `package-lock.json` | Reproducible `npm ci` installs with fast type checking and millisecond linting. |
| Strict `tsconfig.json` | `strict`, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `verbatimModuleSyntax`, `erasableSyntaxOnly`, `rewriteRelativeImportExtensions`, `noEmitOnError` | Eliminates hidden runtime transforms, catches unchecked indexing and lets Node.js execute `.ts` directly in development while `tsc` rewrites relative `.ts` imports to `.js` for `dist/`. |
| `scripts/test-nonempty.mjs` | Runs `node:test` with `isolation: 'none'` | Rejects empty filters and skipped tests instead of reporting a misleading green pass. |

## Execution paths

| Task | Command | What runs |
|---|---|---|
| Edit with live reload | `make dev` | `node --watch src/main.ts` (native erasable TypeScript execution) |
| Check types and imports | `make typecheck lint` | `tsc --noEmit` and `oxlint` |
| Run one named test | `npm test -- 'unready'` | Filtered `node:test` run guarded against zero matches |
| Compile and start | `make run` | `tsc -p tsconfig.build.json` then `node dist/main.js` |
| Run mainline checks | `make ci-full` | Fast checks plus `test-build/service.test.mjs` |

Both `make dev` and `npm start` read `HOST` (default `127.0.0.1`) and `PORT` (default `8080`, validated as an integer `0..65535`). Set `PORT=0` to bind an OS-assigned free port and read the listening URL from stdout.

## Architecture and shutdown contract

**Can a service be alive while it cannot accept traffic?** Yes. `src/main.ts` owns process readiness and passes `() => ready` to `createService`. `src/http/server.ts` passes the current readiness flag, service name and `new Date()` into `status(...)`, keeping domain logic free of clocks and sockets.

```mermaid
flowchart LR
  accTitle: TypeScript module boundaries
  accDescr: src/main.ts binds the server and supplies readiness. src/http/server.ts routes requests and calls status in src/health/status.ts, which has no Node or HTTP imports.
  A("<b>src/main.ts</b><br/>HOST/PORT · SIGINT/SIGTERM"):::entry -->|createService| B("<b>src/http/server.ts</b><br/>Route · cache-control: no-store"):::http
  B -->|status| C("<b>src/health/status.ts</b><br/>Pure decision · UTC ISO"):::domain
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef http fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef domain fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
```

| Path | Ready (`200`) | Unready (`503`) | Notes |
|---|---|---|---|
| `GET`/`HEAD` `/livez` | `200` empty | `200` empty | Confirms the event loop responds; `cache-control: no-store` |
| `GET`/`HEAD` `/readyz` | `200` empty | `503` empty | Reflects `isReady()`; `cache-control: no-store` |
| `GET`/`HEAD` `/api/v1/status` | `200` `status: "ok"` | `503` `status: "unavailable"` | JSON report with UTC timestamp; `cache-control: no-store` |

Unknown paths return `404`. Unsupported methods on known paths return `405` with `allow: GET, HEAD`. On `SIGINT` or `SIGTERM`, `src/main.ts` sets `ready = false` immediately and calls `server.close()` so new readiness probes report `503` while active connections drain. Exercise the unready branch directly with `npm test -- 'unready'`.

### Enforced import boundaries

`make lint` runs Oxlint across `src`, `test` and `test-build` with correctness errors enabled. The override in `.oxlintrc.json` adds two rules to `src/health/**/*.{ts,cts,mts}`. Extend its `files` list to [protect another domain](../guides/first-feature.md). HTTP and startup code can still use Node modules.

**Updating an existing project.** If your configuration already uses the `domain/local-imports` plugin, replace the `**/*.ts` suffix of each protected directory pattern with `**/*.{ts,cts,mts}`. Keep the plugin, rules and compiler settings. This covers nested files and declaration files such as `.d.mts`. An import from a `.ts` file can pull a `.cts` or `.mts` file into the compiled service even when the compiler's input list mentions only `.ts`.

Try `void import('node:http');` in a new `src/health/probe.mts` and run `make lint`. Expect `domain(local-imports)` at that file. Remove the probe, repeat with `probe.cts` and remove it before running `make ci-full`.

| In a protected file | Result |
|---|---|
| `export { status } from './status.ts'` or `typeof import('./status.ts').status` | Allowed. The source is a literal local path. |
| `import('node:http')` or `import('node:http').Server` in a type | `domain/local-imports` rejects the external source. |
| `import(name)`, `import('../http/server.ts')` or `export * from 'node:sqlite'` | `domain/local-imports` rejects computed paths, parent paths and external re-exports. |
| `require('./status.ts')` with no local binding | `typescript/no-require-imports` rejects the call, even for a local path. |
| `require('node:http')` with a parameter or variable named `require` | `domain/local-imports` rejects the call, including a binding created with `createRequire`. |

The project owns `scripts/domain-imports.mjs`. It checks import syntax, including type imports, re-exports and dynamic imports. Use literal paths starting with `./`. A template literal without substitutions is fine. The rule conservatively rejects `..` segments, backslashes, control characters, line breaks and `%`, even in some valid filenames. A direct call to a function named `require` fails even if you wrote that function yourself. Method calls such as `policy.require('read')` are outside this check. It cannot follow filesystem links, trace aliases or prove that a function is pure.

Oxlint labels its [JavaScript plugin API](https://oxc.rs/docs/guide/usage/linter/js-plugins) alpha. When changing the pin, run the two probes from the generated `docs/architecture/overview.md`. A local type query must pass and an external query must fail with `domain(local-imports)`. Delete the scratch file and run `make ci-full`. Neither the linter nor the service needs a Sator installation.

**Next:** [Build your first feature](../guides/first-feature.md) · [Prove checks fail](../guides/verification.md) · [Day-2 ownership](../guides/day-two.md)
