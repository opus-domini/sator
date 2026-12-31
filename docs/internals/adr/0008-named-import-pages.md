# ADR 0008 — Check one Go import page at a time

- **Status:** Proposed
- **Date:** 2026-12-31

## 1. Context

[ADR 0005](0005-inspect-live-go-claims.md) lets a team check a selective diagram. An overview with dozens of dependencies can be difficult to read. A team that wants to review a package in detail should be able to preserve the summary and keep its own checks.

## 2. Decision

Read one import page per invocation. Keep `docs/architecture/overview.md` as the default. A caller can name a module-relative Markdown file with `--page`. This selects the Go import check and requires evidence from that page. A preview carries the choice into its review command without opening the destination.

Give the selector a bounded spelling that can appear literally in the printed command. Apply the module boundary and regular-file checks to both default and named pages. Report diagram locations against the selected file. A missing import still points to the declaration in Go.

## 3. Alternatives considered

A single map works well for small projects and minimizes duplication. In a larger module, even a left-to-right diagram can shrink labels to fit the page. Discovering every map would include unrelated examples and impose a policy on which ones have to pass. Merging diagrams would let one page conceal a missing claim on another.

## 4. Consequences

A team can run a short review of the summary and a separate exact review of one area. Keep both commands in the project. Overlapping arrows may need two edits. No invocation guarantees that another page is current. A document inside a different Go module needs a separate review from its own root, including when it occupies the default overview path.
