#!/usr/bin/env bash
# Use the same release in both Linux x64 CI jobs that generate projects.
set -euo pipefail

version=0.4.1
archive="faber-$version-linux-amd64.tar.gz"
sha256=97cdeb5d0cf696b87e5060b966f4ac243a6587f76614b8a9609c1cbc55d0f984
dir="$(mktemp -d "$RUNNER_TEMP/faber.XXXXXXXX")"
cd "$dir"
curl -fsSL --retry 3 "https://github.com/opus-domini/faber/releases/download/v$version/$archive" -o "$archive"
printf '%s  %s\n' "$sha256" "$archive" | sha256sum -c -
tar -xzf "$archive" faber
./faber version
echo "$dir" >> "$GITHUB_PATH"
