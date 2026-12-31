# ADR 0006 — Keep exact import coverage in the review command

- **Status:** Proposed
- **Date:** 2026-12-31

## 1. Context

[ADR 0005](0005-inspect-live-go-claims.md) lets a maintainer document a subset of Go imports. Removing a true arrow still leaves all remaining statements true. A team may also want to know when a particular package gains its first internal dependency.

## 2. Decision

Let the caller select the packages whose entire set of direct module imports the diagram must show. Keep the selection in a team-owned command. A missing diagram, an absent or ambiguous selected node, or incomplete source evidence prevents success. A declared package with readable source can have zero outgoing module imports.

Give each diagram one explicit mapping. A literal legend resolves every label relative to the module root. The starter legend keeps its short names. Read production declarations across file variants and identify each undocumented pair at its first physical import line.

## 3. Alternatives considered

A completeness marker inside the diagram would show its scope to readers, but deleting it could silently remove the requirement. Comparing every package against the entire diagram would make an intentional summary fail. Native linters can enforce forbidden dependencies. A permitted import can still make the documentation incomplete.

## 4. Consequences

Show the review command beside the map and keep the selection visible in both report formats. When moving a package, review the invocation as well as the diagram. The caller owns that list. The result describes direct import paths at review time. It cannot date a change, choose build tags or resolve a module graph.
