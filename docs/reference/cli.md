# CLI and automation

Use `sator new` in an interactive terminal to choose a starter. Supply a name to skip the wizard. Add `--dry-run --json` to inspect the result before writing.

```bash
sator new orders --api --storage --dry-run --json
```

Read `project` for normalized options, `capabilities` for enabled features, `target_dir` for the destination and `files` for the paths Sator will write. A preview with `--with-faber` checks the executable and sets `with_faber`. Faber owns the files it creates in a separate step.

## Choose the output

| Intent | Option | Effect |
|---|---|---|
| Select a starter | `--stack go` or `--stack typescript` | Go is the default. TypeScript includes HTTP and rejects Go options. |
| Choose a target | `--dir ./services/orders` | The default is a new directory named after the project. |
| Set metadata | `--author`, `--description` | Set the maintainer and project description. |
| Set languages | `--docs-lang en --specs-lang pt-BR` | Select documentation and specification languages separately. `--lang` sets both defaults. |
| Choose Git behavior | `--git-init=false` | Skip the default initialization on `main`. |
| Add a workflow | `--with-faber` | Run [Faber adoption](../getting-started/installation.md#optional-workflow) after generation. |

For Go, use `--module github.com/acme/orders` to choose an import path and `--go-version` to set the Go pin. [Compare Go capabilities](../application/scaffolding.md#layers-and-capabilities) for CLI, HTTP, databases, web UI, daemon and Omarchy options.

**Existing directory?** Sator rejects a nonempty target by default. `--force` allows replacement of matching paths. It does not merge edits. Preview the exact flags in a disposable copy first.

## Automate a first build

A script can use exit status to decide whether to continue. Start in the parent directory with the [Node.js toolchain](../getting-started/typescript.md).

```bash
set -e
sator new pulse --stack typescript --non-interactive --json
cd pulse
npm ci
make ci-full
```

| Exit | Meaning | Response |
|---|---|---|
| `0` | The requested operation succeeded | A dry run leaves the target untouched. |
| `1` | An operational failure | Inspect the destination before retrying. Some files may already exist. |
| `64` | Invalid usage | Correct the command or incompatible flags. |

With `--json`, a failure prints `error.code`, `error.message` and `error.exit_code` on stdout. Read `error.hint` when present. Use `sator version --json` for build metadata.

## Shell defaults

- `SATOR_MODULE_PREFIX` and `SATOR_AUTHOR` set defaults for new projects.
- Language settings resolve from the specific flag, the specific environment variable (`SATOR_DOCS_LANG` or `SATOR_SPECS_LANG`), `--lang`, `SATOR_LANG`, then `en`.
- `SATOR_NON_INTERACTIVE=1` or `CI=true` disables automatic prompts. An explicit `--interactive` requests the wizard.
- `sator completion bash`, `sator completion zsh` and `sator completion fish` print completion scripts. See `sator new --help` for all flags.
