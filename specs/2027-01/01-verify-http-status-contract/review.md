<!-- faber:review v8 en -->

# Review — verify http status contract

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The SPA rejects malformed dates and its tests catch raw errors outside the status text**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2027-01-01 on fa8fd4f
- **Limit** I tested Linux with Chromium, SQLite and a failing storage double. I did not run other browser engines or external database servers.

### Findings

- [x] [REV-001](#rev-001) (blocker): The SPA accepts expanded years and nonzero milliseconds · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (major): The UI tests miss a raw error rendered outside the status paragraph · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-03

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) The SPA rejects malformed dates and its tests catch raw errors outside the status text | 2027-01-01 on fa8fd4f | approved | — |
| [EVAL-001](#eval-001) The embedded app reports a healthy status for timestamps its Go contract rejects | 2027-01-01 on 829b25f | blocked | 2 |

## 2. Evaluations

### EVAL-001

**The embedded app reports a healthy status for timestamps its Go contract rejects**

- **Verdict** blocked
- **Reviewed** 2027-01-01 on 829b25f
- **Limit** I tested on Linux with a Chromium browser, SQLite and a failing storage double. I did not exercise other browser engines or live database servers.

<!-- faber:reviewed content sha256:edf9d085fd25cf7aee6d23daf2be4e9329fad63d7e372078af366a98e56fc04e after EV-001 -->

#### Findings

##### REV-001

**The SPA accepts expanded years and nonzero milliseconds**

- **Severity** blocker
- **Where** `internal/templates/assets/web/spa/src/App.tsx.tmpl:19-22`

The date round trip removes only `.000Z`. The mounted component accepted `+010000-01-01T00:00:00Z`, `-000001-01-01T00:00:00Z` and `2026-05-20T14:30:00.123Z` yet rejected `.000Z`. I changed the generated Go response to the positive expanded year and then the fractional timestamp. The native handler test rejected both. The embedded page still displayed `Status: ok (dev)` for each.

- **Fix** Require the 20-character UTC form emitted by Go before checking the date round trip. Cover expanded years and fractional seconds in the mounted tests.

##### REV-002

**The UI tests miss a raw error rendered outside the status paragraph**

- **Severity** major
- **Where** `internal/templates/assets/web/spa/src/App.test.tsx.tmpl:29-32`

The helper reads only the status element. In a scratch project I rendered the rejected request error in a sibling `aside`. All 11 tests and the build passed while the page displayed `private-connection-marker`. The original app did not leak the marker.

- **Fix** Check the entire mounted component for the private marker before unmounting. Keep the status text assertion and verify the sibling error mutation fails.

#### Criteria

- **Failed** AC-02 ([REV-001](#rev-001), [REV-002](#rev-002)): The live SPA accepted invalid timestamps and the test suite missed a visible diagnostic outside the status paragraph. Healthy, degraded, invalid JSON and failed request fixtures otherwise rendered the expected status.
- **Passed** AC-01: Both generated variants passed the focused handler tests. Each independent tag rename failed on its own field for healthy responses and for the storage failure. Restoring the tags restored the passes.
- **Passed** AC-03: Fresh API and web projects passed native checks without either generator on PATH. I compared live 200 and 503 responses with the embedded page, checked both localized quickstarts and read both rendered Go pages, including the limit of import inspection.

#### Checks

I reviewed `57f5ee0..829b25f` and [EV-001](execution.md#ev-001). In a detached checkout, `make ci-fast test-generated test-example`, `make test-portal` and `git diff --check 57f5ee0..829b25f` passed. I ran `TestStatusContractGuidance`, `TestServerHealthEndpoints` and `TestServerHealthDegradedOnStorageError` through `scripts/go-test-nonempty.sh`. I ran `make tidy ci-fast` in the generated projects. With the previous fetch logic, `make test-web` failed 10 of 11 cases. Restoring the client brought back 11 passes and `make build-web` succeeded. Three additional timestamp cases failed. An assertion on the full container caught the separate error disclosure mutation.

### EVAL-002

**The SPA rejects malformed dates and its tests catch raw errors outside the status text**

- **Verdict** approved
- **Reviewed** 2027-01-01 on fa8fd4f
- **Limit** I tested Linux with Chromium, SQLite and a failing storage double. I did not run other browser engines or external database servers.

<!-- faber:reviewed content sha256:96b6d346d30b576a5d91bc95034b8838fa40a388abafe17fb1b70370084ceb5c after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): I verified the width check from [EV-003](execution.md#ev-003). The Go handler test and live browser both rejected expanded and negative years, zero and nonzero milliseconds and February 29 in 2026. Both accepted February 29 in 2028 and the restored handler. Removing the width check failed three mounted cases.
- **Resolved** [REV-002](#rev-002): With [EV-003](execution.md#ev-003), adding the raw rejected request error to a sibling `aside` failed the whole-component assertion. The test identified the unique marker even when the project description included its prefix. The unmodified app passed with both the default description and one containing the marker prefix.

#### Criteria

- **Passed** AC-01: Both generated storage modes caught independent `version` and `timestamp` renames and passed after restoration. The focused degraded storage test also passed.
- **Passed** AC-02: All 15 mounted cases passed after restoration. The component rendered valid statuses with the version and showed `unavailable` for bad fields, mismatched HTTP codes, invalid JSON and network failure. No private marker appeared.
- **Passed** AC-03: Both fresh web variants passed `make tidy ci-fast` with neither generator on PATH. I checked the English and Portuguese quickstarts, the rendered import limitation and the embedded page against live 200 and 503 responses.

#### Checks

I compared `829b25f..fa8fd4f` with [EV-002](execution.md#ev-002) and [EV-003](execution.md#ev-003). `git diff --check`, `make ci-fast test-generated test-example`, `make test-portal` and the focused `TestStatusContractGuidance` run passed. I used `scripts/go-test-nonempty.sh` on each timestamp mutation and `agent-browser` on the rebuilt application. Restoring the original fetch logic failed 14 of 15 tests. The repaired client passed `make test-web build-web`.
