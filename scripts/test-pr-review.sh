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
# Keep the primary comparison intact and change only the advisory evidence.
cat >"$work/corrupt" <<'CORRUPT'
#!/usr/bin/env bash
set -eo pipefail
if [[ "$1" == affected ]]; then
  "$SATOR_BINARY" "$@" | jq -c "$MUTATION"
else
  exec "$SATOR_BINARY" "$@"
fi
CORRUPT
chmod +x "$work/corrupt"
corrupt() {
  local original=$summary
  local summary
  summary=$(SATOR_BINARY="$binary" MUTATION="$1" bash "$reviewer" "$work/corrupt" "$base" "$head" "$merge")
  expect 'Review candidates unavailable'
  reject 'Changed packages'
  reject 'Unchanged importers'
  reject 'No non-test'
  [[ "${summary%%'**Review candidates'*}" == "${original%%'**Review candidates'*}" ]]
}
base=$(snapshot)
echo 'const Edit = 1' >>b/file.go
review
expect 'Changed packages · 1 · `b`'
expect 'Unchanged importers · 0'
invent='.importers=[{from:"c",path:"c/file.go",line:2,to:"b",target:"b",distance:1,tree:"head"}]'
corrupt "$invent"
for dir in vendor testdata node_modules demo/_hidden nested/vendor/lib; do
  corrupt ".changed[0] |= (.path=\"$dir\" | .files[0].path=\"$dir/file.go\")"
done
echo 'import _ "example.org/orders/ghost"' >>a/file.go
base=$(snapshot)
echo 'package b' >b/file.go
review
expect 'Unscanned targets · 1 in base · 1 in head'
corrupt '.changed[0] |= (.path="ghost" | .files[0].path="ghost/file.go")'
corrupt "$invent | .importers[0] |= (.from=\"ghost\" | .path=\"ghost/file.go\")"
corrupt "$invent"
# Same number of packages, same imports, but b disappears and returns.
printf 'package a\nimport _ "example.org/orders/b"\n' >a/file.go
base=$(snapshot)
mkdir c/new
mv b/file.go c/new/file.go
review
expect 'Unchanged importers · 1 · `a`'
expect 'Unscanned targets · 0 in base · 1 in head'
corrupt '.changed=[] | .importers=[]'
base=$merge
mv c/new/file.go b/file.go
review
expect 'Unchanged importers · 1 · `a`'
expect 'Unscanned targets · 1 in base · 0 in head'
corrupt '.changed=[] | .importers=[]'
base=$merge
echo 'import _ "example.org/orders/vendor"' >>a/file.go
review
expect 'Unscanned targets · 0 in base · 1 in head'

echo 'package a' >a/file.go
printf 'package c\nimport _ "example.org/orders/a"\n' >c/file.go
base=$(snapshot)
# A tracked source can be excluded from release tarballs and still ship in a checkout.
echo 'file.go export-ignore' >a/.gitattributes
echo 'import _ "example.org/orders/b"' >>a/file.go
review
expect 'Imports only'
expect '1 added · 0 removed'
expect 'Added `a` → `b`'
expect 'Changed packages · 1 · `a`'
expect 'Unchanged importers · 1 · `c`'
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
echo 'excluded' >c/file_test.go
review
expect 'No new diagram contradictions'
expect '0 → 1 claims checked'
expect 'No non-test Go files changed.'
reject 'Changed packages'
base=$merge
echo 'const Price = 2' >>b/file.go
review
expect '0 added · 0 removed'
expect 'Changed packages · 1 · `b`'
expect 'Unchanged importers · 2 · `a`, `c`'
reject 'unavailable'
base=$merge
echo 'package a' >a/file.go
diagram 'A --> B' 'A --> C'
review
expect 'New diagram contradictions'
expect '2 new · 0 inherited · 0 resolved'
expect 'New contradiction `a` → `c`'
expect 'Removed `a` → `b`'
expect 'Unchanged importers · 1 · `c`'
# A failed advisory query must not suppress a real contradiction.
cat >"$work/no-candidates" <<'NO_CANDIDATES'
#!/usr/bin/env bash
if [[ "$1" == affected ]]; then
  echo 'private diagnostics' >&2
  exit 1
fi
exec "$SATOR_BINARY" "$@"
NO_CANDIDATES
chmod +x "$work/no-candidates"
summary=$(SATOR_BINARY="$binary" bash "$reviewer" "$work/no-candidates" "$base" "$head" "$merge" 2>&1)
expect 'New contradiction `a` → `c`'
expect 'Review candidates unavailable'
reject 'Changed packages'
reject 'private diagnostics'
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
affected=$("$binary" affected --base "$work/prior" --json | jq -c .)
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
expect 'Unscanned targets · 0 in base · 5 in head'
reject 'unexpected'
reject 'z3'
base=$merge
printf 'package orders\nimport _ "example.org/orders/a"\n' >root.go
git add -- root.go
review
expect 'Added `.` → `a`'
expect 'Changed packages · 1 · `.`'
base=$merge
for child in first next third unseen; do
  mkdir "c/$child"
  printf 'package child\nimport _ "example.org/orders/b"\n' >"c/$child/file.go"
done
review
expect 'Changed packages · 4 · `c/first`, `c/next`, `c/third` · 1 more'
expect 'Unchanged importers · 0'
reject 'unseen'
base=$merge
echo '// edit' >>b/file.go
review
expect '0 added · 0 removed'
expect 'Unchanged importers · 7 · `a`, `c/first`, `c/next` · 4 more'
reject 'unseen'
base=$merge
rm c/unseen/file.go
review
expect 'Changed packages · 1 · `c/unseen`'
expect 'Unchanged importers · 0'
# Break the package declaration itself. Import inspection stops before function bodies.
echo 'invalid source' >a/file.go
propose
unavailable "$binary" "$base" "$head" "$merge"

cat >"$work/fake" <<'FAKE'
#!/usr/bin/env bash
if [[ "$1" == affected ]]; then
  cat "$AFFECTED_FILE"
  exit "${AFFECTED_RC:-0}"
fi
cat "$REPORT_FILE"
FAKE
chmod +x "$work/fake"
export REPORT_FILE="$work/report"
export AFFECTED_FILE="$work/affected"
printf '%s' "$affected" >"$AFFECTED_FILE"
printf '%s' "$valid" >"$REPORT_FILE"
summary="$(bash "$reviewer" "$work/fake" "$base" "$head" "$merge")"
expect '0 new · 0 inherited · 1 resolved'
expect 'Added `a` → `b`'
expect 'Changed packages · 1 · `a`'
expect 'Unchanged importers · 1 · `c`'
reject 'unavailable'
missing_candidates() {
  summary=$(bash "$reviewer" "$work/fake" "$base" "$head" "$merge" 2>&1)
  expect 'Added `a` → `b`'
  expect '0 new · 0 inherited · 1 resolved'
  expect 'Review candidates unavailable'
  reject 'Changed packages'
  reject 'Unchanged importers'
  reject 'No non-test'
  reject 'unexpected'
}
AFFECTED_RC=1 missing_candidates
for report in "" "{" "null" "$affected$affected"; do
  printf '%s' "$report" >"$AFFECTED_FILE"
  missing_candidates
done
for mutation in \
  '.error="unexpected"' \
  '.module="another"' \
  'del(.changed)' \
  '.changed=[] | .importers=[]' \
  '.changed+=.changed' \
  '.changed[0].path="`\n# unexpected"' \
  '.changed[0].files=[]' \
  '.changed[0].files=[null]' \
  '.changed[0].files[0].path="other/pkg.go"' \
  '.changed[0].files[0].path="a/.skip.go"' \
  '.changed[0].files[0].path="a/_skip.go"' \
  '.changed[0].files[0].path="a/other.go"' \
  '.changed[0].files[0].status="removed"' \
  '.changed[0].files[0].status="unknown"' \
  '.changed[0].status="added"' \
  '.changed[0].status="removed"' \
  '.changed[0].status="unknown"' \
  'del(.importers)' \
  '.importers+=.importers' \
  '.importers[0].from="a"' \
  '.importers[0].from="../unexpected"' \
  '.importers[0].from="x\n"' \
  '.importers[0].target="b"' \
  '.importers[0].tree="other"' \
  '.importers[0].tree="base"' \
  'del(.importers[0].line)' \
  '.importers[0].path="a/wrong.go"' \
  '.importers[0].path="c/_skip.go"' \
  '.importers[0].path="c/.skip.go"' \
  '.importers[0].path="c/bad\\name.go"' \
  '.importers[0].path="c/bad\u0000name.go"' \
  '.importers[0] |= (.from="testdata/c" | .path="testdata/c/file.go")' \
  '.importers[0].distance=2 | .importers[0].to="c"' \
  '.importers[0].distance=0' \
  '.base_unresolved=["unexpected"]' \
  'del(.head_unresolved)'; do
  jq -c "$mutation" <<<"$affected" >"$AFFECTED_FILE"
  [[ "$(cat "$AFFECTED_FILE")" != "$affected" ]]
  missing_candidates
done
printf '%s' "$affected" >"$AFFECTED_FILE"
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
