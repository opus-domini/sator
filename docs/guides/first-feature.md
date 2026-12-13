# Build your first feature in Go

A release manager needs the CLI and HTTP API to agree on whether checkout is enabled. Both must turn the flag off at exactly the deadline. A disabled flag is a valid result. An unknown key is a separate outcome.

You will run the same application in two states. The [quickstart](../getting-started/quickstart.md) generates the service with health checks. The exercise below adds one business feature to a fresh copy. You can follow the source without installing Sator globally.

## Get a working example

From a clone of [Sator](https://github.com/opus-domini/sator) with the Go toolchain, Git, Make, Bash, a C compiler for race tests and golangci-lint installed, run the following command.

```bash
make example
```

This builds Sator, generates a fresh `flag-service` with `--cli --api --storage`, adds the example and runs the checks. The tests start a temporary server on a loopback port. Change into the directory printed on the final line. Each run gets a separate directory under `.work/tmp/`. Copy any work you want to keep elsewhere before running `make clean` in the Sator checkout.

The checked-in [lesson source](https://github.com/opus-domini/sator/tree/main/examples/flag-service) contains only the feature and the assembly script. The `_app` prefix keeps these Go files out of Sator’s own module until they are copied into the generated module. The changes below happen only in that copy.

## 1. Make the decision testable

Read `Active` in `internal/flags/flags.go`. An enabled flag expires at noon. Which test catches an inclusive comparison?

<figure class="time-ruler">
  <figcaption><strong>TestExpiry</strong> · Enabled flag, noon UTC deadline</figcaption>
  <dl>
    <div><dt>−1 ns</dt><dd><strong>ON</strong> Before</dd></div>
    <div><dt>12:00</dt><dd><strong>OFF</strong> At expiry</dd></div>
    <div><dt>+1 ns</dt><dd><strong>OFF</strong> After</dd></div>
  </dl>
  <p><strong>Only the middle result changes</strong> if equality counts. The flag would still be on at noon.</p>
</figure>

A disabled flag stays off. An enabled flag without an expiry stays on. Run the test in the disposable copy.

```bash
./scripts/go-test-nonempty.sh TestExpiry -count=1 -run '^TestExpiry$' ./internal/flags
```

In the disposable copy, change `now.Before(*f.ExpiresAt)` to `!now.After(*f.ExpiresAt)` and rerun the test. The case at equality should fail. Restore the strict expression and run it again. This exercise isolates a product decision from SQLite and both transports.

## 2. Follow the dependency

The caller in `internal/flags` declares a single `Find` operation. Open `internal/storage/sqlite/flags.go`. The adapter reads a nullable Unix timestamp in seconds, converts it to a Go time and maps a missing row to `flags.ErrNotFound`. The adapter implements `flags.Reader` without adding any methods to a health test double.

In `internal/cli/cli.go`, find where the command is registered and where `serve` passes the store and clock to the HTTP route. Both edges call `flags.Evaluate`. The business package cannot import HTTP, Cobra or the adapter. The exercise uses the [actual rule from the architecture guide](../application/architecture.md#protect-a-new-package).

## 3. Ask both clients

The tests already load SQLite fixtures. To try the compiled service interactively, install the SQLite command-line client and curl. In the fresh example directory, load the fixture **once** and start the server.

```bash
sqlite3 flag-service.db < internal/cli/testdata/flags.sql
./bin/flag-service flag always --json
./bin/flag-service serve --addr 127.0.0.1:9090
```

In a second terminal in the same directory, compare the results.

```bash
curl -fsS http://127.0.0.1:9090/api/v1/flags/always
./bin/flag-service flag expired --json
curl -fsS http://127.0.0.1:9090/api/v1/flags/expired
curl -i http://127.0.0.1:9090/api/v1/flags/unknown
./bin/flag-service flag unknown --json
```

| Key | CLI | HTTP |
|---|---|---|
| `always` | Exit 0, `active: true` | 200, same decision |
| `expired` or `disabled` | Exit 0, `active: false` | 200, same decision |
| `unknown` | Exit 1, `flag not found` | 404 |
| Existing database without the table | Exit 1, `lookup failed` | 500 |

Stop the server with Ctrl+C. The CLI and HTTP operations only read flags. Loading the fixture is a separate setup step.

## 4. Check the whole change

```bash
./scripts/go-test-nonempty.sh TestFlagDecisions -count=1 -run '^TestFlagDecisions$' ./internal/cli
./scripts/go-test-nonempty.sh TestLookupFailure -count=1 -run '^TestLookupFailure$' ./internal/cli
./scripts/go-test-nonempty.sh TestFlagService -count=1 -run '^TestFlagService$' ./internal/cli
make ci-fast
```

The integration tests supply the same instant to both entry points, use real SQLite rows and send HTTP requests through the handler. They verify the decision immediately before, at and after expiry, plus disabled, missing and failing lookups. The service test builds a binary in a temporary directory and exercises both commands against a seeded `flag-service.db` without passing `--db`. This catches a missing route registration or a change to one command’s default database.

From the Sator checkout, `make test-example` repeats the build and tests. It then makes three deliberate mistakes in the disposable copy. An inclusive deadline must fail at equality, `Active` must fail where clients expect `active`, and an HTTP import in `flags` must fail the specific lint rule. The script removes the copy afterward. The CI lifecycle job runs this on PRs and main.
