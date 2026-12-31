<!-- faber:research v8 en -->

# Research — adopt a Go import map

- **Examined** 2026-12-31 on 3a05648

## 1. Answer

**What is the smallest honest starting point for a module without a supported diagram?**

Start with one direct import from a command to an internal package. Ten of eleven local modules already have such an import to their CLI. None of those commands imports a public package. Two projects have no public package tree at all. Requiring an unrelated public path in a one-arrow diagram encourages maintainers to describe a package they do not own.

- **Limit** The convenience sample describes local code and check results. It does not establish why a team omitted a diagram, what other architectures use or whether the new instructions will change adoption.
- **Limit** The controlled short maps were tried on isolated source copies. They were never inserted in the source projects.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02, REF-03): **Adopt** — Require the public package mapping only for a declared pkg label
  - The short map produced an unknown mapping in every copy. Ten direct imports were available to verify. Keep the explicit command, internal directory and solid arrow meaning in both languages.
  - Against: A simple optional match can accept a second contradictory short legend. Count command mappings in both languages and reject missing public mappings even for an unused or forward-declared public node.

- REC-02 (REF-01, REF-02): **Adopt** — Show the same one-arrow recipe in Day 2 and offline help
  - Six overviews had other diagrams and three were absent. Neither gap offered a path to a supported map in the terminal.
  - Against: Duplicating the snippet can create drift. Exercise the exact help and guide text together on a module with no public directory.

- REC-03 (REF-01, REF-03): **Fix** — Name the sole covered check on a clean combined headline
  - Eight of the nine clean summaries verified only the Go pin. A reader scanning the first line could miss that limitation.
  - Against: A qualifier on an incomplete review could suggest the wrong check failed. Preserve the failure headlines, selected reports, JSON contract and exit codes.

- REC-04 (REF-02, REF-03): **Reject** — Do not infer package paths or reinterpret other diagrams
  - A familiar source layout does not establish what a project's architecture diagram means.

## 3. Sources

- REF-01: Local survey on 2026-12-31 using the current CLI and an independent reader based on `go/parser`. Anonymized because the sample includes private projects.
- REF-02: `internal/check/diagram.go`, `internal/cli/check.go`, `docs/guides/day-two.md` and the earlier [adoption lesson](../31-review-after-handoff/requirements.md).
- REF-03: Two independent blind reviews of the problem statement covered daily use and parser correctness. Both supported a single grammar with an optional public sentence after one cross-examination. Both required explicit mapping and a test that ambiguous legends stay incomplete.

## 4. Evidence

Ran the CLI without tools on PATH and compared Git status before and after. For each repository with a root module, looked for a primary command under `cmd/<repository>`. Parsed its non-test Go import declarations independently. Excluded dot and underscore files. The starter's existing example uses a command importing its public package.

| Observation | Count |
|---|---:|
| Local Go modules | 11 |
| Supported overviews | 2 |
| Other overviews | 6 |
| Absent overviews | 3 |
| Combined checks reported clean | 9 |
| Clean with only the pin checked | 8 |
| Primary commands importing internal/cli | 10 |
| Primary commands importing a package below pkg | 0 |

Copied the module declaration, primary command and CLI production sources for the ten matching projects to isolated directories. With one command-to-CLI arrow and only the command and solid-arrow sentences, all ten returned `unknown_mapping` and zero checked claims. The first line of a successful pin-only report matched the first line for both checks passing in the same module.
