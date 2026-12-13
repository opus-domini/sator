#!/usr/bin/env bash
# Use the same release in both Linux x64 CI jobs that generate projects.
set -euo pipefail

version=0.0.3
archive="faber-$version-linux-amd64.tar.gz"
sha256=5786afd121b0c71fffcbaaa803b80ba60317b47f1a3d6fc421d05ff36bee06e8
dir="$(mktemp -d "$RUNNER_TEMP/faber.XXXXXXXX")"
cd "$dir"
curl -fsSL --retry 3 "https://github.com/opus-domini/faber/releases/download/v$version/$archive" -o "$archive"
printf '%s  %s\n' "$sha256" "$archive" | sha256sum -c -
tar -xzf "$archive" faber
./faber version
echo "$dir" >> "$GITHUB_PATH"
