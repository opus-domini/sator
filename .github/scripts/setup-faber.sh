#!/usr/bin/env bash
# Use the same release in both Linux x64 CI jobs that generate projects.
set -euo pipefail

version=0.4.3
archive="faber-$version-linux-amd64.tar.gz"
sha256=e2be93d93261db53c38d9912026901139fcdb919515e3a2cf4b44cccf5df56c5
dir="$(mktemp -d "$RUNNER_TEMP/faber.XXXXXXXX")"
cd "$dir"
curl -fsSL --retry 3 "https://github.com/opus-domini/faber/releases/download/v$version/$archive" -o "$archive"
printf '%s  %s\n' "$sha256" "$archive" | sha256sum -c -
tar -xzf "$archive" faber
./faber version
echo "$dir" >> "$GITHUB_PATH"
