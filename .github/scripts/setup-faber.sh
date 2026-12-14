#!/usr/bin/env bash
# Use the same release in both Linux x64 CI jobs that generate projects.
set -euo pipefail

version=0.3.0
archive="faber-$version-linux-amd64.tar.gz"
sha256=4fdaa3a18585240f94fc0a6f1d5f202f6141ca71cf497d6b1aa21b265e76ac4b
dir="$(mktemp -d "$RUNNER_TEMP/faber.XXXXXXXX")"
cd "$dir"
curl -fsSL --retry 3 "https://github.com/opus-domini/faber/releases/download/v$version/$archive" -o "$archive"
printf '%s  %s\n' "$sha256" "$archive" | sha256sum -c -
tar -xzf "$archive" faber
./faber version
echo "$dir" >> "$GITHUB_PATH"
