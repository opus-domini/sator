# Architecture decisions

These records explain choices that constrain how Sator generates and verifies projects. Each generated project keeps its own decision catalog.

| ID | Decision | Status | Date | Relationships |
| --- | --- | --- | --- | --- |
| 0001 | [Hand off every generated file to the project](0001-starter-ownership.md) | Accepted | 2026-12-13 | Foundation |
| 0002 | [Initialize Faber in every scaffold](0002-require-faber.md) | Accepted | 2026-12-13 | Extends [0001](0001-starter-ownership.md) |
| 0003 | [Confined atomic writes for generated trees](0003-confined-filesystem-writes.md) | Accepted | 2026-12-13 | Foundation |
| 0004 | [Opinionated stdlib-first stacks over generic templates](0004-opinionated-starter-stacks.md) | Accepted | 2026-12-13 | Extends [0001](0001-starter-ownership.md) |
| 0005 | [Review explicit Go claims without taking ownership](0005-inspect-live-go-claims.md) | Accepted | 2026-12-31 | Extends [0001](0001-starter-ownership.md) |
| 0006 | [Keep exact import coverage in the review command](0006-explicit-import-coverage.md) | Proposed | 2026-12-31 | Extends [0005](0005-inspect-live-go-claims.md) |
| 0007 | [Reject a module path that overlaps a starter dependency](0007-classify-starter-imports.md) | Proposed | 2026-12-31 | Extends [0005](0005-inspect-live-go-claims.md) |
| 0008 | [Check one Go import page at a time](0008-named-import-pages.md) | Proposed | 2026-12-31 | Extends [0005](0005-inspect-live-go-claims.md) |
| 0009 | [Compare local Go declarations across two stable trees](0009-review-go-module-pairs.md) | Proposed | 2027-01-01 | Extends [0005](0005-inspect-live-go-claims.md) |
