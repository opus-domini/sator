#!/usr/bin/env bash
# Use the same release in both Linux x64 CI jobs that generate projects.
set -euo pipefail

version=0.9.0
archive="faber-$version-linux-amd64.tar.gz"
sha256=69d8669e87630b64cd65c9446c7018d2c9648801d8f5e492e520c0880e089d9c
dir="$(mktemp -d "$RUNNER_TEMP/faber.XXXXXXXX")"
cd "$dir"
curl -fsSL --retry 3 "https://github.com/opus-domini/faber/releases/download/v$version/$archive" -o "$archive"
printf '%s  %s\n' "$sha256" "$archive" | sha256sum -c -
tar -xzf "$archive" faber
./faber version
echo "$dir" >> "$GITHUB_PATH"
