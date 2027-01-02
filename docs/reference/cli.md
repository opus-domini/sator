# CLI reference

```text
sator <command> [arguments] [flags]
```

Every command prints its own help with `--help`. This page documents all commands, flags, defaults, validation rules, the interactive wizard and the JSON contracts.

## Conventions

| Topic | Rule |
|---|---|
| Output | Human-readable summary by default. `--json` is a persistent root flag (`sator --json new ...` and `sator new ... --json` both work) and prints one JSON document on stdout, including on errors. |
| Preview | `sator new --dry-run` validates inputs, renders every file in memory and probes Faber without writing to disk or running `faber init`. A missing or incompatible Faber does not fail `--dry-run`. |
| Prompts | Supplying `<name>` never opens prompts. Omitting `<name>` on an interactive TTY (`stdin` and `stdout` both terminals, `TERM != dumb`) opens the wizard on stderr. |
| Workflow | Real generation requires a compatible [Faber](https://opus-domini.github.io/faber/#/getting-started/installation) CLI (manifest schema `>= 3`) on `PATH` and runs `faber init` in the target directory. |

| Exit code | Meaning |
|---|---|
| `0` | Command succeeded (including `--dry-run` previews). |
| `1` | A check reported findings, incomplete evidence or no coverage. Also used for operational errors such as a missing module, an unavailable Faber installation during generation or a refused target. |
| `64` | Invalid usage: unknown command, invalid flag, bad project name, invalid module path, unsupported storage engine, Go version below floor, incompatible flag combination or invalid language tag. |

## Commands

| Command | Purpose |
|---|---|
| [`sator new [name]`](#sator-new) | Generate a Go project or standalone TypeScript service and initialize Faber. |
| [`sator inspect [dir] [--page path]`](#sator-inspect) | List Go packages, direct dependencies and how many imports a page shows. |
| [`sator check [dir] [--only id] [--exact path]`](#sator-check) | Review explicit claims in a Go module without writing files or running project code. |
| [`sator map [dir] --from path`](#sator-map) | Preview Go imports as a reviewable Markdown diagram. |
| [`sator review --base directory [dir]`](#sator-review) | Compare Go imports and diagram evidence in two stable directories. |
| [`sator affected --base directory [dir]`](#sator-affected) | Locate non-test Go edits and other packages that import the changed ones. |
| [`sator why from to [dir]`](#sator-why) | Follow one shortest path of Go imports. |
| [`sator impact package [dir]`](#sator-impact) | Find the Go packages that import a target directly or indirectly. |
| [`sator version`](#sator-version) | Print the Sator version, commit and Go runtime (`sator -v` and `sator --version` print the short line). |
| [`sator completion <shell>`](#sator-completion) | Print a shell completion script for `bash`, `zsh` or `fish`. |
| `sator help [command]` | Show help for a command. Exits `64` on an unknown topic. |

## sator inspect

```bash
sator inspect
sator inspect ./orders --json
sator inspect --page docs/architecture/api.md
```

Read a stable Go module, defaulting to `.`. Inspection uses the same [whole-module scan](#sator-review) as one side of a review, including build variants, exclusions and read limits. It reads one [import page](#select-an-import-page), by default `docs/architecture/overview.md`. No toolchain pin is needed.

| JSON field | Meaning |
|---|---|
| `module`, `page` | Module path and selected module-relative page. |
| `packages`, `imports` | Number of source packages and distinct direct module import pairs. |
| `unresolved` | Targets with no scanned source. Their declarations count as imports. They have no package row. |
| `coverage`, `checked` | Ordinary import check status and number of arrows assessed, including repeated or stale claims. |
| `findings`, `gaps` | One stale finding per contradicted pair with its first page location, and any evidence gaps. |
| `shown` | Distinct declared pairs also represented by solid arrows. Unknown (`null`) for `no_coverage` or `incomplete`. |
| `sources` | Rows sorted by `path`, with outgoing `imports`, incoming `importers` and `shown` for that source. Only direct pairs count. |

A package with zero outgoing imports can still have importers. A zero in **Shown** carries no promise that a leaf must stay independent. Use [an exact check](#require-all-imports-from-a-package) to make that promise.

Exit `0` means the query completed. This includes `findings` and a default page with `no_coverage`. Use `sator check --only go.direct-import` to enforce the claims. Inspection returns the inventory with exit `1` for `incomplete` or `no_coverage` with an explicit `--page`. A failed source scan returns an operational error without totals. Invalid arguments exit `64`.

## sator review

```bash
sator review --base ../before
sator review --base ../before ./orders --json
sator review --base ../before ./orders --page docs/architecture/api.md --exact internal/api
```

`--base` takes one directory. For a directory named `--base`, write `--base ./--base`. Commands with `--base` treat a separate word starting with `--` as an option. The head defaults to `.`. Use [two distinct local trees](../guides/day-two.md#compare-two-revisions) with the same Go module path. Changes are additions and removals of direct module imports, identified by source and target package. File moves, additional occurrences, diagram IDs and line changes do not create new pairs. The comparison does not evaluate the toolchain pin.

The default page is `docs/architecture/overview.md`. Use one `--page` or repeat `--exact` as for [check](#sator-check). Either flag requires a diagram in the head. A base without one permits adoption. A previously covered page that disappears, an ambiguous diagram or an unavailable selected source makes the comparison incomplete.

| JSON field | Interpretation |
|---|---|
| `module`, `page`, `exact` | The common module and page, plus the sorted exact sources when requested. |
| `base`, `head` | Each has `packages`, `imports`, `unresolved` target paths without scanned sources, diagram `coverage`, `checked` count and `gaps`. |
| `added`, `removed` | Distinct pairs with `from`, `to`, `path`, `line` and `other`. Read additions in the head and removals in the base. |
| `new`, `inherited` | Head evidence for contradictions. A `stale_arrow` points to the page. A `missing_arrow` points to Go source under exact coverage. |
| `resolved`, `withdrawn` | Base evidence. A supported repair resolves a finding. Deleting an arrow withdraws a promise, including a previously true one. |
| `status` | `no_regressions` exits 0 even with inherited findings or changed imports. `regressions` exits 1 on new findings. `incomplete` exits 1 with the source delta and any `unclassified` findings on their respective sides. |

Each `other` object describes a path in the same direction in the **base for additions** and the **head for removals**. These observations leave the diagram verdict unchanged, even if the page is incomplete.

| `other.status` | Evidence in that tree |
|---|---|
| `indirect` | `distance` counts imports on a shortest path. `via` is the first package after the source. Run [`sator why`](#sator-why) for every step on that path. |
| `no_path` | Both endpoints were scanned. No path connects them in this direction. |
| `absent` | `absent` lists the endpoints without scanned source, once each in source then target order. |
| `self` | The declaration names its own source package and that package exists in the other tree. No path is inferred. An absent package takes precedence. |

The report covers non-test declarations across build variants. It skips directories starting with `.` or `_`, `vendor`, `testdata`, `node_modules` and nested modules. It never traverses symlink directories. A module-prefix import still counts when its destination has no scanned production source. Check `unresolved` on the declaring side too. This describes declarations, with no guarantee about linking or execution.

In each tree the [read limits](#read-limits) apply across the entire scan. Directory entries include files skipped in a visited directory. Discovery allows 64 directory levels, 2,048 source packages and 8,192 distinct import pairs. Package paths must be representable as [selectors](#sator-map). A bad source file, exhausted budget, empty inventory or mismatched root fails with an operational error and no delta. Invalid arguments exit 64.

## sator affected

```bash
sator affected --base ../before
sator affected --base ../before ./orders --json
```

[Find consumers of changed code](../guides/day-two.md#find-consumers-of-changed-code) across the same two directories, production source exclusions and scan limits as [review](#sator-review). The head defaults to `.`. This query reads neither diagrams nor toolchain pins. It compares module-relative non-test Go file names and contents. Comments, formatting and platform-specific variants count. A rename removes one file and adds another. Timestamps, test files, configuration, external dependencies and assets do not count.

Text shows the first changed file per package and a count of the remaining files. JSON includes `module` and four arrays, each empty when there are no entries.

| Field | Meaning |
|---|---|
| `changed` | Each package's `path`, `status` and `files`. Each file has a module-relative `path` and `status`. Both lists use lexical path order and the statuses `added`, `modified` and `removed`. |
| `importers` | Each unchanged package (`from`) with a declared path to a changed `target`. The first hop names `to` and the import's `path` and physical `line` in `tree` (`base` or `head`). `distance` counts imports. Rows sort by distance then source. |
| `base_unresolved`, `head_unresolved` | Local import targets without scanned production source in each tree. Paths stop at the last scanned package. |

Each directory supplies its own paths. The shortest path wins, with preference for the head on ties. Within a tree Sator starts with the changed packages in lexical order and visits importers breadth first in lexical neighbor order. A changed package appears only under `changed`. Use [why](#sator-why) to examine a particular connection.

The query exits 0 even when files changed. Invalid usage exits 64. If either scan fails, Sator exits 1 without a partial report. An empty result says nothing about changes outside this scan. Imports across build variants cannot establish runtime effects or determine which tests are safe to skip.

## sator why

```bash
sator why internal/api internal/health ./orders
sator why cmd/orders internal/ledger --base ../before --json
```

Give two distinct module-relative package paths, using `.` for a package at the module root. The optional directory defaults to `.`. Use `--base` once to compare two directories under the same [module and scan limits](#sator-review). Neither query needs a diagram.

Each step follows a declared import from one scanned package to another. The search visits neighbors in lexical order and shows one shortest path. Files from different build variants can contribute to one path. An explanation does not demonstrate a runtime call.

JSON includes `module`, `from`, `to`, `head` and, when requested, `base`. Each side has a `status` and an ordered `steps` array of imports with `from`, `to`, `path` and `line`.

| Status | Meaning |
|---|---|
| `direct` | The source imports the target. |
| `indirect` | The shortest path goes through at least one other package. |
| `no_path` | Both packages exist in this inventory, with no path in this direction. |
| `absent` | The `absent` array names endpoints without scanned production source on this side. Only possible in a comparison. |

The last two outcomes have empty `steps`. All four exit 0. At least one tree must contain both packages. An unavailable answer exits 1. Invalid arguments exit 64.

## sator impact

```bash
sator impact internal/health ./orders
sator impact internal/ledger --json
```

Select one scanned package. The directory, package spelling, [scope and exits](#sator-why) follow `why` for a single tree. A target with no importers produces a successful empty list.

JSON includes `module`, `package`, `direct`, `indirect` and `importers`. Each other package with a path to the target appears once, sorted by `distance` then `from`. The distance is the smallest number of imports to the target. Each row gives the first step with `from`, `to`, `path` and `line`. For indirect importers, follow `to` to the row whose `from` matches it. Each step reduces distance by one. See [the worked example](../guides/day-two.md#trace-a-dependency).

## sator map

```bash
sator map ./orders --from internal/api --from internal/health
sator map --from . --lang pt-BR
```

Run in a Go module or pass its root. The command reads the root `go.mod` and selected sources offline. By default it prints a proposal for `docs/architecture/overview.md`. It never examines that page or `mise.toml`, writes files, resolves targets or recursively scans packages. Review the proposal before adopting it. [Try the complete workflow](../guides/day-two.md#preview-your-first-map).

| Flag | Meaning |
|---|---|
| `--from <package>` | Required at least once. Use the [same package paths as `--exact`](#require-all-imports-from-a-package), including `.` for the root. |
| `--page <path>` | Name a [separate import page](#select-an-import-page) in the diagram title, printed command and JSON. The preview never opens or writes the destination. |
| `--lang <language>` | Pass at most once. Use English (`en`, the default) or Portuguese (`pt` or `pt-BR`) for the diagram and instructions. The environment variables for generation have no effect. |
| `--json` | Return the Markdown together with the module, sources and ordered import evidence. |

Markdown includes a Mermaid block, a literal-path legend and the matching `sator check` invocation. Each arrow represents a distinct direct import from a selected source. A destination only has its own imports examined when you select it too. IDs can change when you add sources. Compare paths across previews.

With six or more distinct destinations outside the selected sources, the preview uses `flowchart LR` to stack targets vertically. Smaller previews use `flowchart TB`. You can switch between the two headers without changing what Sator checks.

The following excerpt omits only the `markdown` string, which equals the normal output including the final newline.

```bash
sator map ./orders --from internal/api --from internal/health --json
```

```json
{
  "module": "example.com/orders",
  "from": ["internal/api", "internal/health"],
  "imports": [
    {"from": "internal/api", "to": "internal/health", "path": "internal/api/dto.go", "line": 4},
    {"from": "internal/api", "to": "pkg/orders", "path": "internal/api/server.go", "line": 13}
  ]
}
```

Sources are sorted by path, imports by source and target. Each location is the first physical import path line in filename order. A source without imports still appears in `from` and in the diagram. When no selected source imports another module package, `imports` is `[]`.

The [import scope](#go-direct-imports) and [read limits](#read-limits) match the review. Prefer a few sources for a readable drawing. An unreadable package, unrepresentable target or excessive diagram fails with exit 1 and no partial proposal. Invalid arguments give exit 64. Both errors use the usual [JSON envelope](#error-envelope) with `--json`.

## sator check

```bash
sator check
sator check ./orders --json
```

Pass the directory containing `go.mod` or omit it to check the current directory. Inspection runs offline without Git, Faber, a Go toolchain or a Sator manifest. It reads a stable checkout. Avoid editing the inputs while the check runs. A missing or invalid module produces an [operational error](#error-envelope).

Here is the complete report for `sator new orders --api --storage`, before the [edit in the guide](../guides/day-two.md#review-a-go-module).

```json
{
  "module": "example.com/orders",
  "status": "clean",
  "checks": [
    {
      "id": "go.direct-import",
      "status": "clean",
      "checked": 5,
      "findings": [],
      "gaps": []
    },
    {
      "id": "go.toolchain",
      "status": "clean",
      "checked": 1,
      "findings": [],
      "gaps": []
    }
  ]
}
```

A completed review always prints its report, including on exit 1. Inspect the overall `status` first. Each entry in `checks` identifies the rule, its status and the number of claims evaluated, including contradictions. Locations use module-relative paths and one-based lines when available.

| Status | Exit | What to do |
|---|---:|---|
| `incomplete` | 1 | Resolve unreadable or ambiguous inputs described in `gaps`. Any proven `findings` remain in the report. |
| `findings` | 1 | Review the contradicted claims. Each finding has a location, a message and a manual correction hint. |
| `no_coverage` | 1 | No supported claim was available. Read the reasons in `gaps`. |
| `clean` | 0 | At least one claim was checked. No contradiction or incomplete check remains. |

The table describes the whole report. An incomplete check takes priority over findings. A check with `no_coverage` contributes no evidence and leaves other checks' results intact. A clean combined review can cover just one check. In that case the first line of human output names it, for example `clean · go.toolchain only`. In JSON, look up results by `id` and verify each required check's `status` and `checked` count.

### Select one check

```bash
sator check ./orders --only go.direct-import
sator check --only go.toolchain ./orders --json
```

Use `--only` once with one exact ID. Only the selected check runs and appears in `checks`. A missing diagram therefore gives exit 1 for `--only go.direct-import`, regardless of the pin. A malformed overview cannot affect `--only go.toolchain`. Both require a valid root `go.mod`. An empty, unknown or repeated selection gives a usage error and exit 64 before any file is read. See [the focused example](../guides/day-two.md#require-architecture-evidence).

### Select an import page

```bash
sator map ./orders --from internal/api --page docs/architecture/api.md
```

Review the proposal and copy it to `orders/docs/architecture/api.md`. From the same parent directory, check the new page. The page path is always relative to the module root.

```bash
sator check ./orders --page docs/architecture/api.md --exact internal/api
```

`--page` selects only `go.direct-import` and requires evidence from that page. You can add `--only go.direct-import` or omit `--exact` for an ordinary arrow check. Combining `--page` with `--only go.toolchain` is a usage error. Without `--page`, the import check reads `docs/architecture/overview.md`. The checker never searches for other maps.

Pass a single module-relative file ending in lowercase `.md`. Use the [package path alphabet](#require-all-imports-from-a-package) and length limit, including the suffix. For example, `API.md` and `docs/design/api-v2.md` work. Empty or repeated values, spaces, hidden segments, absolute paths, backslashes, `./` and `../` give exit 64. Both commands check the spelling before opening a module.

When selected, `page` appears in the preview JSON and in the import entry in `checks`, including on success. Only `check` reads the page. A missing page or absent diagram gives `no_coverage` and exit 1. An ambiguous diagram or unsafe read gives `incomplete`. Diagram findings point to the selected file. Undocumented imports point to Go source. [Keep the overview and detail in sync](../guides/day-two.md#keep-a-separate-detail-page).

### Go direct imports

`go.direct-import` reads a single top-level Mermaid `flowchart TB` or `flowchart LR`. The plain titles `Go imports` and `Dependências em Go` work on any selected page. With `--page`, the preview appends a space, an em dash, a space and the full page path. For example, the English title becomes `Go imports — docs/architecture/api.md`.

The checker compares that path with the selected page, including case. It never opens a path from the title. A different path or a trailing dash without a path makes the review incomplete. The `title_page` gap points to the `accTitle` line. Other unambiguous arrows can still produce findings.

Keep one unambiguous legend immediately after the fence. The starter legend identifies `cmd/<name>`, the `internal/` directory and the meaning of solid arrows. Short labels such as `storage/sqlite` resolve under `internal/`. If a node uses the label `pkg`, even an unused node, the legend must start by naming its public package. Sator never infers that directory.

For a custom layout, use full module-relative labels for **every** node, including `.` for a package in the root. For example, `CLI("internal/cli")` and `LIB("pkg")` now mean those literal directories. Pair the English title with the first legend below or the Portuguese title with the second. Keep only the matching sentence pair.

```text
Package labels are relative to the module root. Solid arrows represent direct Go package imports.
```

```text
Os rótulos dos pacotes são relativos à raiz do módulo. Setas sólidas representam imports diretos entre pacotes Go.
```

Use the starter's quoted node declarations and one plain `SOURCE --> TARGET` arrow per line. Node IDs may change and declarations may follow their uses. Copy the [one-arrow example](../guides/day-two.md#adopt-a-map-in-an-existing-module) or run `sator check --help` offline.

For each arrow, Sator looks for an exact import of the target in the source directory. The finding's `from` and `to` are resolved package directories. The check considers all build variants together, including platform-specific files. It excludes tests, filenames beginning with a dot or underscore, dashed wiring and, by default, undocumented imports. An import belongs to the map when its path equals the module name or starts with that name followed by a slash. A nested target module or an unusually short module name can make that match misleading. Sator does not resolve destinations, check whether the target builds or prove runtime reachability. A missing diagram gives no coverage. Unrecognized syntax in a selected diagram, a missing source package, a nested source module or unparseable source leaves a gap.

An unknown endpoint or a duplicate node ID makes the review `incomplete`. In both ordinary and exact mode, Sator still checks arrows whose endpoints resolve independently. A problem with the whole diagram, such as an ambiguous legend or unsupported syntax, prevents checking any arrows on that page.

### Require all imports from a package

```bash
sator check ./orders --exact internal/api --exact internal/health --json
```

`--exact` runs only `go.direct-import`. It checks **all** solid arrows and requires each selected source to document every direct import within this module. You can include `--only go.direct-import`. Combining `--exact` with `--only go.toolchain` gives exit 64.

Pass a module-relative directory even when the map uses short labels. Both selectors and literal labels accept `.` or a valid slash-separated Go import path of up to 128 ASCII bytes using letters, digits, underscores, hyphens and dots. Avoid leading dots on segments and a leading hyphen on the path. Repeat the flag for up to 256 distinct packages. Empty, duplicate or malformed selections give exit 64. There are no glob patterns.

The check's `exact` array lists the selected paths in sorted order and appears only on request. Each evaluated selection adds one to `checked`, even for a leaf with no outgoing imports. An arrow-free map needs an explicit selection. A missing map gives `no_coverage`. A missing or ambiguous selected node or an unreadable package gives `incomplete`. All three conditions prevent success.

An arrow without an import points to its line on the selected page, which defaults to `docs/architecture/overview.md`. An import without an arrow points to its first occurrence in filename order, at the physical line of the import path. One selection can yield several findings, one per distinct missing target. At most 512 omissions can be reported. An unrepresentable target or an over-budget set leaves a gap. [Try removing an arrow](../guides/day-two.md#catch-an-undocumented-dependency).

### Go toolchain

`go.toolchain` compares an exact `X.Y.Z` string in the root `mise.toml` at `tools.go` with a stable `go X.Y` or `go X.Y.Z` directive in `go.mod` from Go 1.21 onward. Only an older pin is a finding. It carries the `pinned` and `minimum` values and points to the minimum's line. Review the `go` key under `[tools]` in `mise.toml`. Sator never resolves selectors, reads inherited settings, consults the suggested `toolchain` or determines which release runs.

A missing or unsupported minimum, missing file or non-exact pin gives no coverage. This includes version selectors, arrays and tables. The comparison supports numeric versions up to 64 characters. Unreadable or malformed TOML leaves the check incomplete when a supported minimum is present.

### Read limits

The reader rejects symlinks below the chosen root and nonregular file inputs. Both the default overview and any selected page must be outside nested Go modules. A non-test Go filename must be valid UTF-8 so JSON can identify the exact file. Rename an invalid file before reviewing that package. It reads up to 2 MiB per file, 32 MiB of Go source and 10,000 directory entries across the referenced source packages. The diagram supports up to 256 nodes and 512 direct claims. Inputs beyond these limits require manual review.

## sator new

```bash
sator new [name] [flags]
```

### Target and stack flags

| Flag | Default | Effect |
|---|---|---|
| `--stack <name>` | `go` | Project stack: `go` or `typescript` (preview, standalone Node.js HTTP service). |
| `--dir <path>` | `./<name>` | Target directory. Rejected if non-empty unless `--force` is passed, and always rejected when it already uses Faber (holds `.faber.json`): a project is generated once. |
| `--git-init` | `true` | Run `git init -b main` when `.git` does not already exist. Pass `--git-init=false` to skip. |
| `--force` | `false` | Allow overwriting matching paths in a non-empty directory that is not a project yet. Never overwrites across stacks (blocks Go over `package.json` and TypeScript over `go.mod`) and never writes into a directory that already uses Faber. |
| `--dry-run` | `false` | Validate inputs, compute planned files and soft-probe Faber without touching disk. |

### Metadata and language flags

| Flag | Default | Effect |
|---|---|---|
| `--module <path>` | `$SATOR_MODULE_PREFIX/<name>` or `example.com/<name>` | Go module path. Go stack only. |
| `--author <name>` | `$SATOR_AUTHOR` or `Maintainer` | Maintainer name for `LICENSE` and metadata. Single line, no ASCII control characters. |
| `--description <text>` | `Go project crafted with sator` or `TypeScript service crafted with sator` | Short project description. Single line, no ASCII control characters. |
| `--go-version <ver>` | Built-in Go default (see `sator new --help`) | Go toolchain pin for `go.mod` and `mise.toml`. Go stack only. |
| `--lang <tag>` | `$SATOR_LANG` or `en` | Default BCP-47 language for both `docs/` and `specs/`. |
| `--docs-lang <tag>` | Resolved via [Languages](#languages) | BCP-47 language for living documentation (`docs/`). |
| `--specs-lang <tag>` | Resolved via [Languages](#languages) | BCP-47 language for Faber specs (`specs/`). |

### Choosing a Go module path

Use a distinct path such as `sator new orders --api --module example.com/orders`. The optional import review treats the module path and its slash-separated children as local. If that would include an external import used by the selected starter, both `--dry-run` and creation exit with code `64` before the Faber probe or any writes. An explicit `--module` overrides `SATOR_MODULE_PREFIX`.

For example, `--module net --api` overlaps the standard library and `--module github.com/jackc --storage=postgres` overlaps a driver. These choices can compile with Go. Sator rejects them to keep the initial diagram accurate. `netbox` works with the API and `net` works in the minimal starter. Imports used only in tests have no effect. See [the generation decision](../internals/adr/0007-classify-starter-imports.md).

### Go capability flags

TypeScript already includes HTTP and rejects all Go-only flags (`--module`, `--go-version`, `--cli`, `--api`, `--storage`, `--web`, `--daemon`, `--omarchy`) with exit code `64`.

| Flag | Default | Implies | Effect |
|---|---|---|---|
| `--cli` | `false` | — | Grouped Cobra CLI (`internal/cli/`): `version`, `doctor`, `completion`, plus `serve`/`daemon`. |
| `--api` | `false` | — | Stdlib `net/http` server (`internal/api/`) with `/livez`, `/readyz` and `/api/v1/status`. |
| `--storage [engine]` | `none` | — | Isolated SQL adapter (`internal/storage/<engine>/`): `sqlite`, `postgres`, `mysql`, `mariadb`, or `none`. Bare `--storage` (at end of args, before another flag, or before a non-engine positional name) defaults to `sqlite`. |
| `--web` | `false` | `--api` | Vite + React + TypeScript SPA in `web/` embedded into the Go binary via `internal/ui/`. |
| `--daemon` | `false` | — | Signal-driven background runner (`internal/daemon/`) and `packaging/systemd/<name>.service`. |
| `--omarchy` | `false` | `--cli` | Embedded Omarchy desktop bar QML plugin (`internal/omarchy/plugin/`). |

### Interaction and output flags

| Flag | Default | Effect |
|---|---|---|
| `--interactive` | `false` | Force the interactive wizard. Conflicts with `--non-interactive` and `--json`. |
| `--non-interactive` | `false` | Disable prompts and fail with exit `64` if `<name>` is missing. |
| `--json` | `false` | Emit one JSON document on stdout. Disables automatic prompts. |

## Validation rules

### Project names

- Both stacks require lowercase kebab-case of **2 to 64 characters** (`^[a-z][a-z0-9-]{0,62}[a-z0-9]$`), no consecutive hyphens (`--`), and no path separators or `..`.
- **Go stack** additionally strips hyphens to form the public package name (`pkg/<pkg>/`) and rejects:
  - Go language keywords (checked via `go/token.Lookup`, such as `type`, `map`, `select`)
  - Reserved Go directories (`main`, `internal`, `vendor`, `testdata`)
  - Invalid or Windows-reserved Go import paths (checked via `golang.org/x/mod/module.CheckImportPath`, such as `aux`, `au-x`, `con`)
- **TypeScript stack** allows names such as `main` that are valid kebab-case slugs without Go package constraints.

### Go version floors

- Accepted format: `X.Y` or `X.Y.Z`. A two-part `X.Y` value is normalized to `X.Y.0` because `GOTOOLCHAIN` requires a concrete patch version.
- **Minimum `1.25`:** required by `os.Root.ReadFile` in the generated documentation sidebar test.
- **Minimum `1.26` with `--storage sqlite`:** required by the pinned `modernc.org/sqlite` driver.

### Module paths

- Must satisfy `module.CheckImportPath` with no leading/trailing `/`, no `..`, and no segments starting or ending with `.`.

## Languages

Code, comments, CLI copy, Makefile targets and commits stay in English (`en`). Sator uses the first available value in each column to choose the language for documentation (`docs/`) and specs (`specs/`) independently.

| Order | Documentation (`docs_lang`) | Specs (`specs_lang`) |
|---|---|---|
| 1 | `--docs-lang` | `--specs-lang` |
| 2 | `--lang` | `--lang` |
| 3 | `$SATOR_DOCS_LANG` | `$SATOR_SPECS_LANG` |
| 4 | `$SATOR_LANG` | `$SATOR_LANG` |
| 5 | `en` | `en` |

Tags are normalized to canonical BCP-47 casing (for example `pt-br` becomes `pt-BR`). Both `pt-BR` and `pt` select Brazilian Portuguese starter documentation templates; other tags keep English template prose while recording the chosen languages in `AGENTS.md` and passing `--docs-lang` / `--specs-lang` to `faber init`.

## Interactive wizard

Running `sator new` with no `<name>` starts the wizard when both `stdin` and `stdout` are terminals, `TERM` is not `dumb`, and none of `--non-interactive`, `--json`, `CI=true` or `SATOR_NON_INTERACTIVE=1` is set. Pass `--interactive` to force prompts explicitly.

- All prompts write to **stderr** so stdout stays clean for the final summary.
- Each invalid entry allows up to **3 attempts** before failing with exit `64`.
- Boolean prompts accept `y`/`yes`/`s`/`sim` and `n`/`no`/`nao`/`não`.
- Storage prompts accept `1`–`4` or engine names (`sqlite`, `postgres`, `mysql`, `mariadb`).
- Enabling `--web` or `--omarchy` prints an implication note (`--api` / `--cli`).
- If `docs_lang` and `specs_lang` were already split via flags or environment variables, the wizard preserves both instead of overwriting them with a single prompt.
- Answering `n` at `Proceed?` aborts cleanly without writing and exits `1`.

## sator version

```bash
sator version
sator version --json
sator -v
```

`sator version --json` prints build metadata:

```json
{
  "version": "X.Y.Z",
  "commit": "a1b2c3d",
  "go_version": "goX.Y.Z"
}
```

`commit` is omitted on unstamped builds when unavailable.

## sator completion

```bash
sator completion bash
sator completion zsh
sator completion fish
```

Emits the completion script to stdout (exit `0`) or exits `64` on a missing or unsupported shell. The [release installer](../getting-started/installation.md) installs completions automatically under XDG user directories (`~/.local/share/bash-completion/completions`, `~/.local/share/zsh/site-functions`, `~/.config/fish/completions`).

## JSON output

Every `--json` invocation prints one indented JSON document to stdout with HTML characters unescaped (`<name>` stays `<name>`).

### Dry-run plan (`sator new --dry-run --json`)

When Faber is installed and compatible (`"faber_ready": true`):

```json
{
  "workflow": "faber",
  "faber_ready": true,
  "target_dir": "/home/you/orders",
  "dry_run": true,
  "project": {
    "stack": "go",
    "name": "orders",
    "module": "example.com/orders",
    "author": "Maintainer",
    "description": "Go project crafted with sator",
    "go_version": "X.Y.Z",
    "docs_lang": "en",
    "specs_lang": "en",
    "cli": false,
    "api": true,
    "storage": "sqlite",
    "web": false,
    "daemon": false,
    "omarchy": false,
    "git_init": true
  },
  "capabilities": [
    "api",
    "storage:sqlite"
  ],
  "files": [
    ".editorconfig",
    ".github/workflows/ci.yml",
    "cmd/orders/main.go",
    "internal/api/server.go",
    "internal/health/health.go",
    "internal/storage/sqlite/store.go"
  ],
  "git_inited": false,
  "next_steps": [
    "Re-run without --dry-run to write files and initialize Faber"
  ]
}
```

When Faber is missing or older than schema 3, `--dry-run --json` still exits `0`, lists every planned Sator file, sets `"faber_ready": false` and includes `"faber_hint"` with the installation link:

```json
{
  "workflow": "faber",
  "faber_ready": false,
  "faber_hint": "Install Faber from https://opus-domini.github.io/faber/#/getting-started/installation before running without --dry-run",
  "target_dir": "/home/you/orders",
  "dry_run": true
}
```

| Field | Meaning |
|---|---|
| `workflow` | Always `"faber"`. Faber manages its own `.agents/skills/faber-*/`, `specs/README.md` and `.faber.json` files during real generation. |
| `faber_ready` | Present on `--dry-run` (`true` or `false`) and `true` after real generation. |
| `faber_hint` | Present when `faber_ready` is `false`; actionable next step. |
| `project.stack` | `"go"` or `"typescript"`. Read this first: `project.api` and `capabilities` list optional Go flags; TypeScript includes HTTP in its base files (`capabilities: []`). |
| `files` | Sorted repository-relative paths written by Sator. |
| `git_inited` | `true` only when Sator itself ran `git init -b main`. |
| `next_steps` | Ordered commands for the generated project. A baseline commit line appears only when `git_inited` is `true`. |

### Error envelope

Usage and operational errors with `--json` print a single object on stdout with `ok: false` and leave stderr empty. A completed [check report](#sator-check) has a `status` instead.

```json
{
  "ok": false,
  "error": {
    "code": "operational_error",
    "message": "sator new requires faber on PATH: exec: \"faber\": executable file not found in $PATH",
    "exit_code": 1,
    "hint": "Install Faber from https://opus-domini.github.io/faber/#/getting-started/installation and ensure it is on PATH"
  }
}
```

`error.code` is `"usage_error"` (exit `64`) or `"operational_error"` (exit `1`). `error.hint` is included whenever Sator has an actionable recovery step (and printed as `Hint:` on stderr in text mode).

If a Go inspection cannot open a directory, `error.message` quotes the directory you selected once and escapes control characters. Comparisons identify the failing side as `base` or `head`. The reason can vary by operating system. Branch on `error.code` and the exit status in scripts.

## Environment variables

| Variable | Effect |
|---|---|
| `SATOR_MODULE_PREFIX` | Default Go module prefix (for example `github.com/acme` produces `github.com/acme/<name>`). |
| `SATOR_AUTHOR` | Default `--author` value. |
| `SATOR_LANG` | Fallback BCP-47 language for both docs and specs. |
| `SATOR_DOCS_LANG` | Fallback BCP-47 language for living documentation (`docs/`). |
| `SATOR_SPECS_LANG` | Fallback BCP-47 language for specs (`specs/`). |
| `SATOR_NON_INTERACTIVE` | Set to `1`, `true`, `yes` or `on` to disable automatic wizard prompts. |
| `CI` | Any truthy value disables automatic wizard prompts. |

**Next:** [How Sator works](../internals/architecture.md) · [Day-2 ownership](../guides/day-two.md)
