# Evolving the architecture

**When does a second domain earn its own name?** Look for a decision that changes independently and can be tested on its own.

The [Go example](../guides/first-feature.md) stops at `flags`. Imagine the team now wants to restrict a release by region. The proposed `targeting` and `rollout` rules below apply in any stack.

## Make the smallest useful change

Start with the request in front of you. Stop when it is covered. [Compare where each starter puts a rule](stacks.md#where-does-a-new-rule-go).

| Request or symptom | Change to try | Evidence worth keeping |
|---|---|---|
| Print build information | A small command calling the version function | CLI output and exit status |
| Turn off expired flags | Put `Flag.Active(now)` in `internal/flags` | Before, exactly at and after expiry |
| Persist flags | Add a focused lookup and a SQLite adapter | Round trip, missing row and real failure |
| Expose the same answer by HTTP | Share evaluation and map errors at each edge | The CLI and HTTP agree on the same rows |
| Add audience rules | Give `targeting` its own vocabulary and tests | Test membership without starting a server |
| Release to eligible visitors | Coordinate the two decisions in `rollout` if they change together | Failure of either decision prevents an unintended release |
| Record publication atomically | Define one operation for the change and its audit event | A failed event insert rolls back the change |
| Split ownership across teams | Record the contract, dependency direction and accountable team in an ADR | A change to storage leaves callers and their tests intact |

## See the second domain before extracting it

Suppose rollout now depends on a visitor's region. A flag's expiry has no reason to depend on how a region is determined. Keep those rules independently testable. If only one caller combines two booleans, that caller may be enough. Extract a named operation when the sequence gains a policy of its own, requires one transaction, or starts to diverge across callers.

```mermaid
flowchart TB
  accTitle: Who decides on rollout?
  accDescr: A CLI or HTTP handler calls rollout, which combines an active flag with an eligible visitor. The two rules remain independent.
  A(["CLI or HTTP"]):::entry --> R("<b>rollout</b><br/>Show the feature?"):::action
  R --> F("<b>flags</b><br/>Active now?"):::core
  R --> T("<b>targeting</b><br/>Eligible visitor?"):::core
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
```

These arrows represent a possible dependency graph. Neither rule imports `rollout` or the other rule. If two packages start importing one another, ask which decision needs both facts. Move the coordination there or pass the computed fact as a value. A shared `utils` directory usually hides the question.

## Keep a transaction inside one adapter

A publisher must persist the new state and its audit event together. Two independent calls to `Save` and `AppendEvent` can leave an unaudited publication after a failure. Let the caller ask for one operation such as `Publish(ctx, change)`. The SQL adapter owns the transaction, rollback and error translation. Inject a failure on the second write and read back the first row to prove it stayed unchanged.

A message to an external service changes the problem. A local transaction cannot undo a delivered message. Decide how delivery and retries work, record the failure contract and use the architectural track before adding another integration.

## Review the cost of a boundary

1. Sketch the imports for the next change. Which packages must change together?
2. Add each protected package to the lint configuration. If the rules become difficult to enumerate, consider a dependency test covering every package and reporting unclassified additions.
3. Try a compilable forbidden import. Then change the backing store in a test. Verify a rule test and an unrelated health test still work without knowing about that store.
4. If the extra abstraction buys no independence or clear failure contract, remove it.

These later stages are design exercises. The generator supplies the starter. [Infrastructure recipes](infrastructure.md) cover changes to transports and adapters.
