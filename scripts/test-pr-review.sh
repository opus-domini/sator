#!/usr/bin/env bash
# Exercise the workflow helper against real merge objects without a remote.
# Backticks in these fixtures are literal Markdown.
# shellcheck disable=SC2016
set -euo pipefail

binary=$1
reviewer="$PWD/.github/scripts/review-imports.sh"
# A contradiction can fail the exact self-check inside ci-fast. Report first.
if ! sed '/run: make ci-fast$/q' .github/workflows/ci.yml | grep -F 'bash .github/scripts/review-imports.sh' >/dev/null; then
  echo 'Report the proposed merge before the required gate can reject its overview' >&2
  exit 1
fi
mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/review-test.XXXXXXXX")"
trap 'rm -rf -- "$work"' EXIT
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
git init -q --initial-branch=main --object-format=sha1 "$work/repo"
cd "$work/repo"
git config user.name Fixture
git config user.email fixture@example.org
git config core.hooksPath /dev/null

snapshot() {
  git add -A -- go.mod a b c docs
  git commit-tree "$(git write-tree)" -m fixture "$@"
}
page=docs/architecture/overview.md
diagram() {
  cat >"$page" <<'NODES'
```mermaid
flowchart TB
  accTitle: Go imports
  A("a")
  B("b")
  C("c")
NODES
  printf '  %s\n' "$@" >>"$page"
  cat >>"$page" <<'LEGEND'
```

Package labels are relative to the module root. Solid arrows represent direct Go package imports.
LEGEND
}
propose() {
  head=$(git commit-tree "$base^{tree}" -p "$base" -m topic)
  merge=$(snapshot -p "$base" -p "$head")
  git update-ref HEAD "$merge"
}
review() {
  propose
  echo 'invalid source' >a/untracked.go
  summary="$(bash "$reviewer" "$binary" "$base" "$head" "$merge")"
  rm a/untracked.go
}
expect() {
  grep -Fq -- "$1" <<<"$summary" || { printf 'Missing %s in\n%s\n' "$1" "$summary" >&2; exit 1; }
}
reject() {
  if grep -Fq -- "$1" <<<"$summary"; then
    printf 'Unexpected %s in\n%s\n' "$1" "$summary" >&2
    exit 1
  fi
}
unavailable() {
  if bash "$reviewer" "$@" >"$work/out" 2>"$work/err" || [[ -s "$work/out" ]]; then
    echo 'A failed comparison must leave the summary empty' >&2
    exit 1
  fi
}

mkdir -p a b c docs/architecture
echo 'module example.org/orders' >go.mod
echo 'package a' >a/file.go
echo 'package b' >b/file.go
echo 'package c' >c/file.go
base=$(snapshot)
# A tracked source can be excluded from release tarballs and still ship in a checkout.
echo 'file.go export-ignore' >a/.gitattributes
echo 'import _ "example.org/orders/b"' >>a/file.go
review
expect 'Imports only'
expect '1 added · 0 removed'
expect 'Added `a` → `b`'
reject 'No new'
# CI has a shallow checkout. Its two parents are sufficient.
git clone -q --no-local --depth 2 . "$work/shallow"
(
  cd "$work/shallow"
  echo 'invalid source' >a/file.go
  git add -- a/file.go
  index=$(git write-tree)
  [[ "$(bash "$reviewer" "$binary" "$base" "$head" "$merge")" == "$summary" ]]
  [[ "$(git write-tree)" == "$index" && "$(cat a/file.go)" == 'invalid source' ]]
)
unavailable "$binary" "$head" "$base" "$merge"
unavailable "$binary" "$base" "$head" "$head"
unavailable "$binary" HEAD "$head" "$merge"
git clone -q --no-local --depth 1 . "$work/truncated"
(cd "$work/truncated" && unavailable "$binary" "$base" "$head" "$merge")

base=$merge
diagram 'A --> B'
review
expect 'No new diagram contradictions'
expect '0 → 1 claims checked'
base=$merge
echo 'package a' >a/file.go
diagram 'A --> B' 'A --> C'
review
expect 'New diagram contradictions'
expect '2 new · 0 inherited · 0 resolved'
expect 'New contradiction `a` → `c`'
expect 'Removed `a` → `b`'
base=$merge
diagram 'A --> B'
review
expect '0 new · 1 inherited · 0 resolved'
expect 'Withdrawn `a` → `c`'
base=$merge
mkdir "$work/prior"
cp -R go.mod a b c docs "$work/prior"
echo 'import _ "example.org/orders/b"' >>a/file.go
review
expect '0 new · 0 inherited · 1 resolved'
valid=$("$binary" review --base "$work/prior" --json | jq -c .)
rm "$page"
review
expect 'Incomplete diagram evidence'
expect '1 → 0 claims checked'
expect '1 added · 0 removed'
reject 'resolved'
reject 'No new'

hostile='a/`@unexpected`.go'
echo 'package a' >"$hostile"
for target in z1 z2 z3 z4 z5; do
  printf 'import _ "example.org/orders/%s"\n' "$target" >>"$hostile"
done
review
expect '6 added · 0 removed'
expect '3 more in this group'
reject 'unexpected'
reject 'z3'
base=$merge
printf 'package orders\nimport _ "example.org/orders/a"\n' >root.go
git add -- root.go
review
expect 'Added `.` → `a`'
# Break the package declaration itself. Import inspection stops before function bodies.
echo 'invalid source' >a/file.go
propose
unavailable "$binary" "$base" "$head" "$merge"

cat >"$work/fake" <<'FAKE'
#!/usr/bin/env bash
cat "$REPORT_FILE"
FAKE
chmod +x "$work/fake"
export REPORT_FILE="$work/report"
printf '%s' "$valid" >"$REPORT_FILE"
summary="$(bash "$reviewer" "$work/fake" "$base" "$head" "$merge")"
expect '0 new · 0 inherited · 1 resolved'
expect 'Added `a` → `b`'
# jq can preserve the original spelling of a number with redundant decimals.
count='"checked":1'
printf -v zeros '%01200000d' 0
printf '%s' "${valid//"$count"/"$count.$zeros"}" >"$REPORT_FILE"
[[ "$(wc -c <"$REPORT_FILE")" -gt 2400000 ]]
bash "$reviewer" "$work/fake" "$base" "$head" "$merge" >"$work/padded"
[[ "$(wc -c <"$work/padded")" -lt 4096 ]]
grep -Fq '1 → 1 claims checked' "$work/padded"
for report in "" "{" "$valid$valid"; do
  printf '%s' "$report" >"$REPORT_FILE"
  unavailable "$work/fake" "$base" "$head" "$merge"
done

# Change the CLI's actual repair report, keeping unrelated evidence intact.
for mutation in \
  '.error="internal detail"' \
  'del(.removed)' \
  '.new=.resolved' \
  '.head.checked=-1' \
  '.head.checked=0' \
  '.head.coverage="findings"' \
  '.head.coverage="incomplete"' \
  '.head.checked=0 | .head.coverage="no_coverage" | .head.gaps=[{code:"no_overview"}]' \
  '.base.checked=0 | .base.coverage="no_coverage" | .base.gaps=[{code:"no_overview"}]' \
  '.base.coverage="clean"' \
  '.base.checked=2 | .withdrawn=.resolved' \
  '.status="regressions"' \
  '.added[0].to="c"' \
  '.added+=.added | .head.imports=2' \
  '.removed=.added | .base.imports=1' \
  '.head.imports=0' \
  '.inherited=.resolved | .resolved=[] | .head.coverage="findings"' \
  '.base.gaps=[{code:"limit"}]' \
  '.head.gaps=[{code:"limit"}]' \
  '.head.unclassified=.resolved' \
  '.resolved[0].kind="missing_arrow"' \
  '(.added[0].from,.resolved[0].from)="`\n# injection"' \
  '(.added[0].from,.resolved[0].from)="../external/file.go"' \
  '(.added[0].from,.resolved[0].from)="/absolute/file.go"'; do
  jq -c "$mutation" <<<"$valid" >"$REPORT_FILE"
  [[ "$(cat "$REPORT_FILE")" != "$valid" ]]
  unavailable "$work/fake" "$base" "$head" "$merge"
done
[[ -z "$(find "$work" -type d -name 'pr-review.*' -print -quit)" ]]
echo 'Verified merge selection, review outcomes, bounded Markdown and unavailable evidence.'
