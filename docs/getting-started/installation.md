# Install Sator

Sator and [Faber](https://opus-domini.github.io/faber/#/getting-started/installation) are static binaries for Linux and macOS on `amd64` and `arm64`. You can install Sator alone to preview project plans with `--dry-run`; writing a project requires Faber (schema 3 or newer; install the latest schema-4 release for `faber ui`, `execution.md`, and managed portal commands) on your `PATH`.

## Install the latest releases

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/sator/main/install.sh | bash
```

Each installer downloads the [release archive](https://github.com/opus-domini/sator/releases) for your platform, checks its SHA-256 digest, and writes the binary to `~/.local/bin`. Both scripts **never use `sudo`** and **never edit your shell profile** (`.bashrc` or `.zshrc`). Requirements: Bash, `curl` (or authenticated `gh`), `tar`, `awk`, and `sha256sum` or `shasum`.

Prefer to inspect scripts before running them? Download both first:

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh -o install-faber.sh
curl -fsSL https://raw.githubusercontent.com/opus-domini/sator/main/install.sh -o install-sator.sh
less install-faber.sh install-sator.sh
bash install-faber.sh --release
bash install-sator.sh --release
```

| Option | Effect |
|---|---|
| `--version vX.Y.Z` | Pin a specific release tag instead of the latest release. |
| `--install-dir DIR` | Install to another directory instead of `~/.local/bin`. |
| `--no-completion` | Skip installing shell completion files. |
| `--from-source` | Build from a local Git checkout instead of downloading a release. |

When piping to `bash`, pass options after `-s --`, such as `... | bash -s -- --version vX.Y.Z`.

## Check the installation

```bash
faber version --json
sator version --json
```

If either command is not found, add `~/.local/bin` to your `PATH`:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

Preview commands (`sator new ... --dry-run`) run even before Faber is installed and report `"faber_ready": false` with an install hint. Real generation verifies `faber -C . version --json` (schema 3 or newer) before writing files and runs `faber init` automatically. Current Faber releases use schema 4 and add `faber ui`, `execution.md`, `faber docs init`, and `faber docs eject`.

## Shell completion

The installer configures completion automatically for `bash`, `zsh`, and `fish`. For `zsh`, ensure `~/.local/share/zsh/site-functions` is on your `fpath` before `compinit`. To print a completion script manually, run `sator completion bash`, `sator completion zsh`, or `sator completion fish`.

## Verify the signature

Every release publishes a checksum list signed with keyless Sigstore (Cosign) and an SPDX software bill of materials per archive. To authenticate the checksum list independently before extracting (Linux `amd64` shown):

```bash
set -e
tag=$(gh release view --repo opus-domini/sator --json tagName --jq .tagName)
version=${tag#v}
archive="sator-$version-linux-amd64.tar.gz"
sums="sator-$version-checksums.txt"
gh release download "v$version" --repo opus-domini/sator \
  --pattern "$archive" --pattern "$sums" --pattern "$sums.bundle"
cosign verify-blob --bundle "$sums.bundle" \
  --certificate-identity "https://github.com/opus-domini/sator/.github/workflows/release.yml@refs/heads/main" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  "$sums"
awk -v file="$archive" '$2 == file' "$sums" | sha256sum -c -
tar -xzf "$archive" sator
./sator version --json
```

On macOS, substitute `darwin` and your architecture (`arm64` or `amd64`) in `archive`, and use `shasum -a 256 -c -`. Stop immediately if either verification fails. See [Releasing and verification](../internals/releasing.md).

## Build from source

Clone Sator and build with the Go version pinned in `go.mod`. When reading documentation from a development branch, build from that same checkout to try changes that have yet to ship.

```bash
git clone https://github.com/opus-domini/sator.git
cd sator
make build
./bin/sator new orders --api --storage --dry-run --json
```

Run `make install` to copy `bin/sator` to `~/.local/bin`, or `./install.sh --from-source` to install the binary and shell completions together.

**Next:** [Your first project](quickstart.md) · [Go scaffolds and options](../stacks/go.md) · [TypeScript service (preview)](../stacks/typescript.md)
