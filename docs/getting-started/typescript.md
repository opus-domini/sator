# Build a TypeScript service

The TypeScript starter is in preview. [Install Sator](installation.md) to follow along.

The standalone `pulse` service uses Node.js 26, npm, Git and Make. It runs without a framework, cloud account or Go toolchain.

## 1. Create and verify

<div class="guide-pair">

<div>

From a directory where you keep projects, check the tools and start a new service.

```bash
sator new pulse --stack typescript
cd pulse
npm ci
make ci-full
```

The last test starts the compiled service on a temporary port, sends HTTP requests and shuts it down. Look for `compiled service accepts traffic on loopback`.

</div>

```mermaid
flowchart TB
  accTitle: What passes before the first request
  accDescr: npm ci installs the lockfile. The fast gate checks types, imports, tests and docs and builds JavaScript. The full gate also starts the compiled process.
  I("<b>npm ci</b><br/>Locked development tools"):::entry
  F("<b>make ci-fast</b><br/>Types · Imports · Tests · Docs"):::action
  B("Compile src/main.ts<br/>to dist/main.js"):::action
  P("<b>make ci-full</b><br/>Also verify the running service"):::proof
  I --> F --> B --> P
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef proof fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
```

</div>

## 2. Send a request

Run `npm start`. In another terminal, try

```bash
curl -i http://127.0.0.1:8080/api/v1/status
```

Expect HTTP `200` and JSON with `service: "pulse"`, `status: "ok"` and a UTC timestamp. `/livez` and `/readyz` return only an HTTP status. Stop with Ctrl+C. Use `make dev` to reload the source as you edit.

## 3. Follow the readiness decision

```mermaid
flowchart LR
  accTitle: TypeScript import direction
  accDescr: The entry point supplies readiness to the HTTP server. The server calls a rule in health. The rule imports neither the server nor Node modules.
  A("<b>src/main.ts</b><br/>Start and stop"):::entry --> B("<b>src/http/server.ts</b><br/>Map requests"):::http
  B --> C("<b>src/health/status.ts</b><br/>Decide status"):::domain
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef http fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef domain fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
```

**Can a service be alive while it cannot take traffic?** Run `npm test -- 'unready'`. The test supplies a false readiness signal. Liveness stays at `200` while readiness and diagnostics return `503`.

Add a new rule in a folder named for its domain. Give it the inputs it needs, then extend the import rule in `.oxlintrc.json`. [Compare the boundaries](../application/stacks.md) or [use the CLI in automation](../reference/cli.md).
