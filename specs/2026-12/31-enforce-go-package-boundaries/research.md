<!-- faber:research v8 en -->

# Research — enforce Go package boundaries

- **Examined** 2026-12-31 on b75b4bb

## 1. Answer

**Does the native Go linter enforce the boundaries we teach after handoff?**

A generated CLI compiled and passed `make ci-fast` after its public build metadata package exposed a Cobra command. Conversely a separate, independent `internal/client` package was rejected as if it were `internal/cli`. Both results contradict the starter's guidance.

- **Limit** Controlled edits expose holes in the generated policy. They do not measure how frequently maintainers encounter them.
- **Limit** The pinned linter checks import strings in the files it loads. Its standard library shorthand uses directory prefixes. It cannot identify every custom dotless import path as a nonstandard package.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Fix** — Match the named package and its descendants separately
  - A bare prefix also rejects unrelated siblings. A single exact match loses subpackages, including a PostgreSQL driver subpackage.
  - Against: Two entries per tree take more space. Keep the policy visible in ordinary YAML and exercise it with compiling changes.

- REC-02 (REF-01, REF-02, REF-03): **Fix** — Protect production metadata from application, third-party, HTTP and SQL imports
  - The Go stack guide promises HTTP, Cobra and SQL isolation in the public package. The existing restriction covers private packages only. Preserve the private-package restriction across the whole public tree, including tests.
  - Against: Requiring a policy edit for every additional standard library import would burden five of eight local metadata packages. A blanket module exclusion also broke a legitimate standard import. Protect the starter's own named trees and document the limit for other dotless paths.

- REC-03 (REF-01, REF-04): **Adopt** — Exercise the rule in the actual Go feature lesson
  - The copied example shares the prefix bug. Require the legal sibling, the forbidden child and the existing HTTP failure in the runnable example.
  - Against: Unrelated errors can turn an expected failure into a false pass. Verify compilation and identify each diagnostic by file, import and rule.

- REC-04 (REF-03, REF-04): **Keep** — Use the native lint step in each generated project
  - The existing linter sees the relevant imports. A second implementation in the optional offline reviewer would have to interpret another tool's policy.

## 3. Sources

- REF-01: `internal/templates/assets/base/golangci.yml.tmpl`, `pkg/version.go.tmpl` in the same asset directory, `internal/scaffold/golden_test.go`, `docs/stacks/go.md`, `docs/stacks/go-architecture.md` and `examples/flag-service/run.sh`.
- REF-02: The pinned golangci-lint v2.15.0 binary links depguard v2.2.1. Checked its local `settings.go` prefix comparison and `internal/utils/variables.go` expansion against generated modules.
- REF-03: Local read-only survey using `go/parser` on eight public packages with a version declaration, excluding tests. All used standard library imports. Five used packages beyond errors, including fmt and runtime/debug.
- REF-04: Two independent blind reviews covered daily use and implementation risk. Both supported correcting both failures in the starter and lesson. After one cross-examination both preferred to preserve ordinary standard imports. The narrower tree guards address the demonstrated name collision.

## 4. Evidence

Added `type Command = cobra.Command` and the corresponding import to `pkg/demo/command.go` in a fresh CLI project. The unmodified native CI gate passed. A separate change imported a new local result type from `internal/client` in `internal/health`. The build passed and lint reported a CLI violation.

Tried four module paths with each policy, using the same installed linter and cached dependencies offline. The paths were `example.com/demo`, `netbox`, `runtime` and `errors`. Ran `make vet` before lint. The positive case included the client, fmt, runtime/debug and the generated external test. Every negative diagnostic had to name its source path, dependency, expected list and depguard.

| Policy in the disposable starter | Legal configurations accepted | Named violations found |
|---|---:|---:|
| Original | 0 / 4 | 20 / 40 |
| Separate exact and subtree matches plus a production rule denying the whole module prefix | 3 / 4 | 40 / 40 |
| Same rule limited to the generated package trees | 4 / 4 | 40 / 40 |

The broad exclusion misclassified runtime/debug inside the module named runtime. The ten violations per project covered the CLI root, its child, an HTTP child in diagnostics, private imports in public production and test files, and public production imports of Cobra, HTTP, an HTTP child, SQL and a sibling public package.
