# Install Sator

The release contains a single executable for Linux and macOS on amd64 and arm64. You can preview either starter before installing its application toolchain.

## Install from a release

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/sator/main/install.sh -o install-sator.sh
bash install-sator.sh --release
sator version --json
```

Inspect the script before running it. The installer checks the archive against the published SHA-256 digest and writes to `~/.local/bin` by default. If your shell cannot find Sator, run `export PATH="$HOME/.local/bin:$PATH"`. The script leaves shell startup files alone.

To pin a release, run `bash install-sator.sh --version v0.0.1`. Use `--install-dir` to choose another directory or `--no-completion` to skip shell integration.

[Go quickstart](quickstart.md) · [TypeScript quickstart](typescript.md) · [CLI reference](../reference/cli.md)

## Verify the signature

For an independent check, use GitHub CLI and Cosign before extracting a [release](https://github.com/opus-domini/sator/releases). In an empty directory, download the archive for your machine and its verification files. This example uses Linux on amd64.

```bash
set -e
version=0.0.1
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

On macOS select `darwin` and your architecture in the archive name. Replace `sha256sum -c -` with `shasum -a 256 -c -`. Stop if either verification fails. [How releases are built](../internals/releasing.md).

## Build from source

Clone the repository and use the Go version in `go.mod`.

```bash
git clone https://github.com/opus-domini/sator.git
cd sator
make build
./bin/sator new orders --api --dry-run --json
```

Run `make install` to install just the binary, or `./install.sh --from-source` to include shell completions.

## Optional workflow

Install [Faber](https://github.com/opus-domini/faber) if you want to add its engineering workflow. Sator checks `faber -C . version --json` and requires schema 3 or newer. From the parent directory, run

```bash
sator new orders --api --with-faber
cd orders
faber check
faber spec new expire-stale-reservations --compact
```

If adoption fails after generation, enter the created directory and run the retry command Sator printed. Your starter is already on disk.

For a local Docsify site, run `faber docs init` and `faber docs serve` from the application root. The native documentation check runs directly against the Markdown files.
