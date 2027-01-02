# Day-2 ownership and Faber

**Your team owns every application file.** You can edit, replace, or delete any generated package, Makefile target, or workflow without running Sator again.

## Choose a package

Run `sator inspect` from any Go module root. It works offline with one copy, including projects created by hand. For example, here is the module from `sator new orders --api --storage`.

```text
$ sator inspect ./orders
example.com/orders · declared Go imports
  5 packages · 5 direct imports · 5 shown on this page
  docs/architecture/overview.md · clean · 5 checked

  Imports  Importers  Shown  Package
        2          0      2  cmd/orders
        2          1      2  internal/api
        0          2      0  internal/health
        1          1      1  internal/storage/sqlite
        0          1      0  pkg/orders

  From the module root
    Preview a map     sator map --from internal/storage/sqlite
    Trace importers   sator impact internal/health
    Check claims      sator check --only go.direct-import
```

Choose a row based on your change. The API imports two packages. Run `sator map --from internal/api --json` inside `orders` to see the files and lines. Health has two direct importers. Run `sator impact internal/health` to find them before changing its interface.

**Shown** counts direct imports drawn on this page. A summary can show one of the API's two imports and still be accurate. [Require all imports from a package](../reference/cli.md#require-all-imports-from-a-package) when you want a missing arrow to fail a check. A dash means the diagram offers insufficient evidence. You can still [preview a first map](#preview-your-first-map) from any listed source that fits the map limits.

## Compare two revisions

From the module root, point `--base` at a different directory containing the earlier version. Both copies must declare the same module. Keep them still during review. Sator reads the files on disk, including uncommitted changes, and never invokes Git.

```bash
sator review --base ../before
sator review --base ../before --json
```

For a pull request, choose the point where your branch diverged. For example, with a current `origin/main` and a module at the repository root, you can prepare a temporary sibling checkout yourself. Use a fresh path.

```bash
git worktree add --detach ../before "$(git merge-base origin/main HEAD)"
sator review --base ../before
```

Keep the temporary checkout for any follow-up questions. When you finish, remove it with `git worktree remove ../before`.

Read `+` locations in the current tree and `−` locations in the base. The end of each line describes the **other** tree. Suppose your CLI starts importing an existing `internal/ledger` package. An overview that only says the command imports the CLI still passes. The review shows the new pair and where to look.

```text
    +  internal/cli → internal/ledger  internal/cli/pkg.go:2  · base no path
```

Both packages existed before, with no path from the CLI to the ledger. Decide whether that dependency belongs in the CLI. If it does, decide whether readers need to see it in the overview. To hold the CLI to a complete map, run `sator review --base ../before --exact internal/cli`. Use `--page docs/architecture/entrypoints.md` too if the team keeps that detail on a separate page.

Consider a second change where the command removes a direct import but still reaches the ledger through the CLI.

```text
    −  cmd/orders → internal/ledger  cmd/orders/main.go:3  · head indirect via internal/cli (2 hops)
```

The command now delegates that dependency to the CLI. If the goal was full isolation, [trace the remaining path](#trace-a-dependency). If you see `absent`, first check the named endpoints against the scan exclusions. A missing endpoint leaves the path question open.

An inherited problem alone leaves the exit code at zero. Use `sator check --only go.direct-import` to see every current contradiction. A withdrawn arrow means the overview stopped making a claim. Review that edit before accepting it. See the [review reference](../reference/cli.md#sator-review) for limits and JSON fields.

## Trace a dependency

Suppose `cmd/orders` already imported `internal/cli`, and both revisions contain the ledger. Did the command already have a path to the ledger? Run this from the current module root.

```bash
sator why cmd/orders internal/ledger --base ../before
```

```text
example.org/orders · cmd/orders to internal/ledger · declared Go imports
  base ../before · no path
  head . · indirect
    1  cmd/orders → internal/cli  cmd/orders/main.go:2
    2  internal/cli → internal/ledger  internal/cli/pkg.go:2
```

Open `internal/cli/pkg.go` at line 2 to review the new import. If the command later imports the ledger itself, the shortest path becomes direct. Removing that shortcut can leave the route through the CLI intact.

To plan a change to the ledger, start at the other end.

```text
$ sator impact internal/ledger
example.org/orders · importers of internal/ledger · declared Go imports
  1 direct · 1 indirect
    1 hop  internal/cli → internal/ledger  internal/cli/pkg.go:2
    2 hops  cmd/orders → internal/cli  cmd/orders/main.go:2
```

Review the direct importer first. Follow the two-hop row back to the CLI to see how the command is connected. Use this list to choose code to inspect and tests to run. It combines declarations across build variants, even files that cannot compile together. It cannot establish which functions run or which callers depend on a particular field.

See [why](../reference/cli.md#sator-why) for missing packages and [impact](../reference/cli.md#sator-impact) for the JSON fields.

## Find consumers of changed code

Suppose a later change edits only a price in `internal/ledger/pkg.go`. Both copies already have the imports above. `sator review` finds no added or removed imports. Which packages might rely on that price?

```text
$ sator affected --base ../before
example.org/orders · production Go changes
  base ../before → head .
  1 changed package · 2 unchanged importers
    modified  internal/ledger  "internal/ledger/pkg.go"
    head  1 hop  internal/cli → internal/ledger  internal/cli/pkg.go:2
    head  2 hops  cmd/orders → internal/cli  cmd/orders/main.go:2  · reaches internal/ledger
  Declared imports across build variants. Tests, configuration and assets are outside this scan.
```

Start in the ledger. Then check how the CLI formats the price and whether the command's tests exercise that output. Each unchanged importer appears once, even if it can reach several edited packages. Read a `base` location in the earlier copy. A removed package can still lead you to code that used it.

Use `sator affected --base ../before --json` for [all changed file names and statuses](../reference/cli.md#sator-affected). A comment edit counts too. An import alone cannot tell you whether a caller uses the edited declaration. Keep the full test suite in CI.

## Use the JSON report in a pull request

With the two [module copies](#compare-two-revisions) still in place, keep the full report when a command returns a nonzero exit code.

```bash
rc=0
report=$(sator review --base ../before --json) || rc=$?
printf '%s\n' "$report"
printf 'Exit code %s\n' "$rc"
sator affected --base ../before --json
```

Read the first report's `status` alongside its exit code. A `regressions` or `incomplete` report exits with 1 and still describes the import changes. An error envelope has no comparison. An empty `new` list alone cannot tell you whether any claims were checked. Read the separate `affected` document for packages worth investigating.

| Evidence | Question for the reviewer |
|---|---|
| Added or removed import | Does that direction belong here? Read the opposite tree on the same line. Use `why` for the full path and `impact` on the imported package to select tests. |
| Changed packages and unchanged importers | Does a consumer rely on what changed? Run `sator affected --base ../before` to find each first hop, including when the direct import counts stayed flat. |
| New or inherited contradiction | Which change introduced it? Open the reported location. Record an existing problem separately. |
| Resolved finding or withdrawn claim | Was the claim verified again, or did the diagram stop making it? |
| Imports only, incomplete or unavailable | Check coverage and the two input revisions before drawing a conclusion about the overview. |

Sator's own CI compares the target branch with the [proposed merge](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#pull_request). This answers what would change on the target today. The local merge-base example answers what changed on your branch since it diverged. To reproduce CI, use the first parent of the proposed merge as the base and the proposed merge itself as the current copy.

The [job summary](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands#adding-a-job-summary) shows counts and up to three examples per group. It covers the default overview. The [ledger change](#find-consumers-of-changed-code) would add these lines even with zero import changes.

```text
**Review candidates · non-test Go**

- Changed packages · 1 · `internal/ledger`
- Unchanged importers · 2 · `internal/cli`, `cmd/orders`
```

If a line ends with `3 more`, the local report names those three packages too. Unscanned targets can hide further paths. If the candidates are unavailable, the import review can still show a contradiction. If the main comparison fails, check the two revisions before trying again. The lists are advisory. Keep the full test suite because a declared import cannot establish runtime behavior. Generated projects keep their own CI.

Before deciding whether to block merges, try ten live pull request reviews across two Go projects. Record the revisions, coverage, decision and a short reason for each. Count how often a reviewer changed code, clarified a diagram, accepted the change as intended, found noise or lacked evidence. Check for missed dependencies too. Replaying history tests the comparison. Only reviewers can say whether seeing it in time changed a decision.

## Review a Go module

If your module has no import diagram yet, [start with a preview](#preview-your-first-map).

Use `sator check` after moving responsibilities between packages or raising the minimum Go version. Start with a module created by `sator new orders --api --storage`. You can run the review even before `make tidy`.

```text
$ sator check ./orders
example.com/orders · clean
  go.direct-import · clean · 5 checked · 0 findings
  go.toolchain · clean · 1 checked · 0 findings
```

Try a reversible mistake in a scratch copy. In `docs/architecture/overview.md`, change `API --> HEALTH` to `API --> ADAPTER`. Run the same command. The API relies on an interface, so the new arrow to the concrete storage package has no direct import to support it. The report identifies the line and exits 1. Restore the original arrow and check again.

During a real review, inspect the source before changing the diagram. If the dependency moved, correct or remove the arrow. If the code changed unintentionally, fix the code and run the native tests and linter. Adding an import just to satisfy the drawing can introduce a dependency your design forbids.

By default, the review checks plain solid arrows in the supported Go overview. Dashed wiring, imports in tests and relationships left out of the drawing do not count. A summary can omit packages.

Now raise the patch number on the `go` line of the scratch module's `go.mod`. Leave the exact version under `[tools]` in `mise.toml` untouched. Run the check again. It points to the new minimum and names the older pin. Restore the original minimum to finish the exercise. For a real upgrade, choose a pin that meets the new minimum and verify the build. A newer patch is fine.

**Read both rows.** Even a project without a diagram can pass the toolchain check. If you see `go.direct-import · no coverage`, the review has verified no architecture claims. Read the [scope, gaps and JSON contract](../reference/cli.md#sator-check) before using the result in a script.

### Require architecture evidence

When reviewing a refactor, select the import check. It reads only the module, the overview and the source packages needed for the arrows.

```text
$ sator check ./orders --only go.direct-import
example.com/orders · clean
  go.direct-import · clean · 5 checked · 0 findings
```

Move the overview out of the way in the scratch copy. The selected command now exits 1 with no coverage. From inside the `orders` directory, try the combined review. Only the pin was checked.

```text
$ sator check
example.com/orders · clean · go.toolchain only
  go.direct-import · no coverage · 0 checked · 0 findings
    docs/architecture/overview.md  No architecture overview to check.
    To find packages, run 'sator inspect' from the module root.
    See 'sator check --help' for a one-arrow import map.
  go.toolchain · clean · 1 checked · 0 findings
```

Restore the overview and the selected import check passes again. For a Go upgrade, use `sator check --only go.toolchain`. Run the two commands separately if you require evidence from both.

### Catch an undocumented dependency

Suppose you want the map to show everything the API imports within your module. You also expect `internal/health` to remain independent. Save this command in the review steps your team owns.

```text
$ sator check ./orders --exact internal/api --exact internal/health
example.com/orders · clean
  go.direct-import · clean · 7 checked · 0 findings
    Exact outgoing imports: internal/api, internal/health
```

That covers five arrows and two package selections. Now **delete** `API --> HEALTH` from the scratch map. The ordinary review still passes because its four remaining arrows are true. Run the same `--exact` command again.

```text
example.com/orders · findings
  go.direct-import · findings · 6 checked · 1 finding
    Exact outgoing imports: internal/api, internal/health
    internal/api/dto.go:4  Undocumented direct import of internal/health in internal/api.
      Add the missing solid arrow if intentional, or reconsider the dependency.
```

Restore the arrow and check again. If `internal/health` later imports a package in this module, the command will point to that import too. Removing the health node would also fail the review. Use `--exact` for packages you intend to document fully. Keep the rest of the diagram as selective as you need.

### Check an existing storage diagram

A dashed `opens` or `abre` arrow describes wiring. It does not claim that the package imports the adapter. If you see one in an existing map, run `sator map --from cmd/orders --json` from the module root, substituting the actual caller. Inspect the reported file and line. When the caller imports the adapter directly and you want full coverage, use a solid arrow for that pair and explain connection ownership in prose. Keep a runtime relationship without a direct import out of the solid arrows.

New Go starters include a review command under their map. It names every initial source package, including a standalone Omarchy asset package when selected. Run it before your first edit, then decide which packages to keep under full review as the project grows.

### Preview your first map

Choose a package whose dependencies matter in review. From an existing module with `internal/api` and `internal/health`, try the commands below. For a library in the module root, use `sator map --from .` instead.

```bash
sator map --from internal/api --from internal/health
sator map --from internal/api --from internal/health --json
```

The first command prints Markdown. Rounded blue capsules identify the sources you selected. Arrows point to their direct imports within the module. A source without an arrow makes a useful claim too. The second command shows each pair's first occurrence. For example, in the `orders` starter the API imports `internal/health` in `internal/api/dto.go` and `pkg/orders` in `internal/api/server.go`.

When the selected sources import at least six distinct packages outside the selection, the diagram runs left to right. This gives paths more room but can require vertical scrolling. Try switching `flowchart LR` to `flowchart TB` or vice versa. For dense maps or narrow screens, zoom in or preview fewer sources.

1. Read the import sites. If a package now depends on something it should avoid, fix the code and run your project's tests.
2. If the relationships belong in the documentation, copy the diagram, legend and review command into `docs/architecture/overview.md`. Keep one supported import map per page. Preserve the rest of the page. When it already has a map, compare the proposals by package path and edit the existing diagram by hand.
3. Run the printed command from the module root. For these two sources, run `sator check --exact internal/api --exact internal/health`. With the preview alone in `orders`, that checks two arrows and two selections. With the full starter map, the same command checks seven claims.
4. Save the command with your review steps. After the next refactor, run it against your chosen map before generating another preview. Replacing the diagram first would hide the change you wanted to review.

For a summary, keep only the arrows you care about and run `sator check --only go.direct-import`. Keep at least one arrow in a summary. For a package with no module imports, keep its node and `--exact` command together. Use `--lang pt-BR` for a Portuguese block. See [the map reference](../reference/cli.md#sator-map) for limits.

### Keep a separate detail page

A growing overview can be a good summary even when it leaves out some dependencies. To watch the API closely, keep its complete imports on a separate page. Try this in the `orders` scratch module from the beginning of this guide.

```bash
sator map --from internal/api --page docs/architecture/api.md
```

The command prints a proposal. Review the arrows and copy the block, legend and command into `docs/architecture/api.md` under a heading such as `# API imports`. Keep the overview intact. Add `- [API imports](/architecture/api.md)` under Architecture in `docs/_sidebar.md`, indented like the overview link. Run `faber docs check` to verify navigation in the generated project.

Some portals look up diagrams by title. The overview keeps `Go imports` and the preview uses `Go imports — docs/architecture/api.md`. The full path distinguishes pages within this module, even if they share a filename. If you move the page, update the path in `accTitle`, the sidebar link and the saved check command. Build the portal to catch duplicate titles elsewhere on the site.

Save both checks with your review steps and run them from the module root.

```bash
sator check --only go.direct-import
sator check --page docs/architecture/api.md --exact internal/api
```

The first command checks the five arrows in the original overview. The second checks the two arrows on the new page and the API's complete set of direct imports. If the API starts importing a third module package, the summary can still pass. The second command points to the new import. Decide whether to keep that dependency before editing the diagram.

Each command covers one page. A missing detail page fails its own check, even with a clean overview. If two maps share an arrow, a refactor may require editing both. Stick to one map while it remains readable. See [page selection](../reference/cli.md#select-an-import-page) for path restrictions.

### Adopt a map in an existing module

To start by hand, pick a dependency you expect to keep after a refactor. Suppose `cmd/orders/main.go` imports `example.org/orders/internal/cli` in the module `example.org/orders`. Copy the entire block below into `docs/architecture/overview.md`, including the legend after the diagram. Keep any other sections of your page. The same block is available offline in `sator check --help`.

```markdown
~~~mermaid
flowchart TB
  accTitle: Go imports
  accDescr: The orders command imports the CLI package.
  CMD(["cmd/orders"])
  CLI("cli")
  CMD --> CLI
~~~

Other packages below `cmd/orders` live under `internal/`.
Solid arrows represent direct Go package imports.
```

Adapt `cmd/orders` in the node and the legend, then adjust the description. The short label `cli` means `internal/cli`. From the module root run `sator check --only go.direct-import`. For this example, expect one checked arrow. Reverse it to `CLI --> CMD` to see a missing import on line 7 of the example. Restore the arrow after the experiment.

If any node uses the label `pkg`, start the legend with the sentence “`pkg` stands for `pkg/orders`.” Use the actual public package path in your repository. A diagram with no public node can omit that sentence.

You can start with an existing `go.mod` and Go source. No generation history, Faber files or `mise.toml` are needed. If your layout does not fit the [supported mapping](../reference/cli.md#sator-check), keep your existing diagram and use the checks that apply to your project.

## Ownership boundaries

```mermaid
flowchart LR
  accTitle: One-shot handoff from Sator to your team and Faber
  accDescr: Sator checks Faber and writes the application once. Then faber init installs the shared workflow. The team owns the code and spec records. Faber maintains the skills.
  S("<b>sator new</b><br/>Generate app once"):::entry --> A("<b>Application files</b><br/>Owned by your team"):::core
  S --> F("<b>faber init</b><br/>Skills · specs/ · .faber.json"):::action
  A --> N("<b>Native build & CI</b><br/>No Sator or Faber needed"):::core
  F --> U("<b>Day-2 workflow</b><br/>Requirements · Plan<br/>Execution · Review"):::action
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
```

| Path | Owner | How it evolves |
|---|---|---|
| `cmd/`, `internal/`, `pkg/`, `src/`, `test/`, `web/`, `Makefile`, `.golangci.yml`, `.oxlintrc.json`, `.github/workflows/ci.yml`, generated Markdown pages | **Your team** | Edit freely. Native builds, linters, tests, and CI never call Sator or Faber. |
| Dated records under `specs/` | **Your team** | Keep requirements, optional research, the plan, execution evidence and reviews in Markdown. |
| `.agents/skills/faber-*/`, `specs/README.md`, `.faber.json` | **[Faber](https://opus-domini.github.io/faber/)** | Sator runs `faber init` with your language flags. Use `faber update` to refresh managed files and `faber check` to verify them. |

## How Sator hands off to Faber

During `sator new`, Sator verifies Faber compatibility, writes your application files, initializes Git (unless `--git-init=false`), and runs `faber init` passing through your `--docs-lang` and `--specs-lang` selections.

Inside your new repository, verify the workflow and start a spec for your first change.

```bash
faber check
faber spec new add-flag-expiry --compact
faber ui add-flag-expiry
```

Open the address printed by `faber ui` to read the draft. Edit `requirements.md` in the spec directory. After the team approves the plan, record progress in `execution.md`. The [Faber tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart) covers the steps from requirements to review.

To preview the generated Markdown guides as a local Docsify site, run `faber docs init` once, then `faber docs check` and `faber docs serve`. Your team keeps the pages, sidebar and `docs/index.html`. Faber manages only `docs/assets/faber/` in the portal.

## Day-2 escape hatches

Sator keeps no application update manifest. [ADR 0001](../internals/adr/0001-starter-ownership.md) explains why your team can make these changes independently.

- **Add SPA client-side routing and lock web dependencies (`--web`):** Generated `internal/ui` serves embedded Vite assets with `http.FileServerFS`. When you add client-side routes (such as React Router or TanStack Router), wrap the file server to fall back to `index.html` for unknown non-`/api/` paths that do not match an asset file. `web/package.json` pins exact direct versions; run `make web-install` once and commit the generated `web/package-lock.json` so CI switches automatically to locked `npm ci` installs.
- **Add SQL migrations and driver tuning (`--storage`):** Generated adapters keep defaults minimal and safe (SQLite sets `SetMaxOpenConns(1)` and `PRAGMA busy_timeout = 5000`; PostgreSQL uses `pgxpool`; MySQL/MariaDB configure connection pool bounds). Add `PRAGMA journal_mode = WAL`, `PRAGMA foreign_keys = ON`, or your migration tool (`goose`, `golang-migrate`, `atlas`) directly inside `internal/storage/<engine>/`.
- **Swap HTTP routing or add middleware:** Go uses stdlib `net/http` `ServeMux` inside `internal/api/`. Introducing middleware, structured logging (`log/slog`), or another router touches only `internal/api/`, leaving `internal/health` and other domain packages untouched.
- **Cherry-pick improvements from a newer Sator release:** Generate a fresh comparison project in a temporary directory (`sator new scratch --api --storage --dir /tmp/scratch --git-init=false`) and copy only the patterns you want. Sator never regenerates a project in place: `sator new` refuses a directory that already uses Faber, with or without `--force`.
- **Remove a Go capability** by deleting its directory (`internal/cli`, `internal/api`, `internal/storage`, `internal/ui`, `internal/daemon` or `internal/omarchy`), its wiring in `cmd/<name>` and its `Makefile` targets.
- **Stop using Faber** while keeping your records in `specs/` and local files in `.work/`. If you enabled the portal, run `faber docs eject` to keep the site under team ownership. You can then remove the Faber skills, `specs/README.md` and `.faber.json` without changing native CI.

## Recover from an incomplete scaffold

| Failure stage | Recovery |
|---|---|
| **Before writing** | [Install Faber](../getting-started/installation.md) or fix your `PATH`. Confirm `faber -C . version --json` reports schema 3 or newer (schema 4 for `faber ui`, `execution.md`, and managed portal commands), then re-run `sator new`. |
| **During `faber init`** | Application files are already on disk. Resolve the reported issue, enter the generated directory, and run the exact `faber init` command printed in Sator's output (which preserves your language flags). Confirm with `faber check`. |

Do not run `sator new --force` to recover from a `faber init` failure if you have already edited files—it can overwrite your application code.

**Next:** [CLI and JSON reference](../reference/cli.md) · [Go recipes](../stacks/go-recipes.md) · [ADR 0001: One-shot ownership](../internals/adr/0001-starter-ownership.md) · [ADR 0002: Require Faber](../internals/adr/0002-require-faber.md)
