#!/usr/bin/env bash
# Use the real installer, a local archive and a disposable completion directory.
set -euo pipefail

mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/install.XXXXXXXX")"
trap 'rm -rf -- "$work"' EXIT
export XDG_DATA_HOME="$work/share" XDG_CONFIG_HOME="$work/config" SHELL=/bin/bash
unset VERSION REPO INSTALL_DIR INSTALL_COMPLETION
./install.sh --from-source --install-dir "$work/source"
"$work/source/sator" completion bash | cmp - "$work/share/bash-completion/completions/sator"
(
  cd "$work"
  source/sator new orders --api --dry-run --json > preview.json
  grep -q '"dry_run": true' preview.json
  grep -q '"workflow": "faber"' preview.json
  test ! -e orders
)

# Only the transport is substituted. Run checksum selection, verification,
# extraction and installation exactly as a public, unauthenticated user would.
export FIXTURES="$work/release"
mkdir "$FIXTURES" "$work/tools"
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "Unsupported release architecture" >&2; exit 1 ;;
esac
archive="sator-0.0.1-$(uname -s | tr '[:upper:]' '[:lower:]')-$arch.tar.gz"
(
  cd "$FIXTURES"
  tar czf "$archive" -C "$work/source" sator
  if command -v sha256sum >/dev/null; then
    sha256sum "$archive"
  else
    shasum -a 256 "$archive"
  fi > sator-0.0.1-checksums.txt
)
printf '#!/bin/sh\nexit 1\n' > "$work/tools/gh"
cat > "$work/tools/curl" <<'TRANSPORT'
#!/usr/bin/env bash
set -eu
# A release with multiple assets can exceed the pipe buffer. The client must
# consume all of it even though the tag is near the top of the response.
if [[ "${!#}" == https://api.github.com/repos/opus-domini/sator/releases/latest ]]; then
  printf '{\n  "tag_name": "v0.0.1",\n  "body": "%1048576s"\n}\n' 'release notes'
  exit 0
fi
while [[ "$1" != -o ]]; do shift; done
[[ "$3" == https://github.com/opus-domini/sator/releases/download/v0.0.1/* ]]
cp "$FIXTURES/${3##*/}" "$2"
TRANSPORT
chmod +x "$work"/tools/*
export PATH="$work/tools:$PATH"
install_archive() {
  ./install.sh --install-dir "$work/bin" --no-completion "$@"
}
install_archive --release
cmp "$work/bin/sator" "$work/source/sator"
printf 'tampered' >> "$FIXTURES/$archive"
printf "existing install" > "$work/previous"
mv "$work/previous" "$work/bin/sator"
if install_archive --version v0.0.1 > "$work/log" 2>&1; then
  echo "Accepted a modified archive" >&2
  exit 1
fi
grep -q 'checksum verification failed' "$work/log"
grep -qx 'existing install' "$work/bin/sator"
