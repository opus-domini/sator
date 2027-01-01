#!/usr/bin/env bash
# Compare the pull request's proposed merge with the target it would change.
set -euo pipefail

binary=$1
base=$2
head=$3
merge=$4
for sha in "$base" "$head" "$merge"; do
	[[ "$sha" =~ ^[a-f0-9]{40}$ ]] || exit 1
done
[[ "$(git rev-parse HEAD)" == "$merge" ]]
[[ "$(git show -s --format=%P "$merge")" == "$base $head" ]]

mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/pr-review.XXXXXXXX")"
trap 'rm -rf -- "$work"' EXIT
# A release archive can omit tracked code through export-ignore. Check out
# each tree with a private index and leave the runner's own files alone.
gitdir="$(git rev-parse --absolute-git-dir)"
snapshot() (
	export GIT_DIR="$gitdir" GIT_INDEX_FILE="$work/$1.index" GIT_WORK_TREE="$work/$1"
	mkdir "$GIT_WORK_TREE"
	cd "$GIT_WORK_TREE"
	git read-tree --no-sparse-checkout "$2"
	git checkout-index --all
)
snapshot base "$base"
snapshot merge "$merge"

rc=0
"$binary" review --base "$work/base" "$work/merge" --json >"$work/report.json" || rc=$?

# Only fixed labels, counts and portable package selectors can enter Markdown.
# Stage the whole summary so a malformed report cannot publish a partial verdict.
jq -ers --argjson rc "$rc" '
	def selector:
		type == "string" and length <= 128 and
		(. == "." or (test("\\A[A-Za-z0-9_][A-Za-z0-9_.-]*(/[A-Za-z0-9_-][A-Za-z0-9_.-]*)*\\z")
			and (test("\\.(/|\\z)") | not)));
	def count: type == "number" and . >= 0 and . <= 10000 and . == floor;
	def snapshot:
		(.checked | count) and (.imports | count) and (.gaps | type == "array")
		and (if .coverage == "clean" or .coverage == "findings" then .checked > 0 and .gaps == []
		     elif .coverage == "no_coverage" then .checked == 0 and .gaps != []
		     else .coverage == "incomplete" and .gaps != [] end);
	def pairs: map([.from, .to]);
	def distinct: length == (pairs | unique | length);
	def changes:
		(.added + .removed | distinct)
		and (.removed | length) <= .base.imports and (.added | length) <= .head.imports
		and .base.imports - (.removed | length) == .head.imports - (.added | length);
	def incomplete:
		.base.coverage == "incomplete" or .head.coverage == "incomplete"
		or (.base.coverage != "no_coverage" and .head.coverage == "no_coverage");
	# Each classified arrow belongs to one group. A withdrawn arrow may
	# previously have been true or stale. A repair needs evidence on both sides.
	def classified:
		(.inherited + .resolved | length) as $prior |
		(.new + .inherited | length) as $current |
		(.withdrawn | length) as $withdrawn |
		all(.base, .head; .unclassified == null or .unclassified == [])
		and all(.new[], .inherited[], .resolved[]; .kind == "stale_arrow")
		and (.new + .inherited + .resolved + .withdrawn | distinct)
		and (.new + .inherited + .added | distinct)
		and (.inherited + .removed | distinct)
		and ((.resolved | pairs) - (.added | pairs) == [])
		and ($prior + $withdrawn <= .base.checked)
		and ($current + (.resolved | length) <= .head.checked)
		and (if .base.coverage == "findings" then $prior + $withdrawn > 0 else $prior == 0 end)
		and ((.head.coverage == "findings") == ($current > 0));
	def sample($label):
		(.[:3][] | "- \($label) `\(.from)` → `\(.to)`"),
		(if length > 3 then "  - \(length - 3) more in this group" else empty end);

	if length != 1 then error("expected one review document") end | .[0] |
	if has("error") or .page != "docs/architecture/overview.md" or has("exact")
		or (.base | snapshot | not) or (.head | snapshot | not)
		or any(.new, .inherited, .resolved, .withdrawn, .added, .removed;
			type != "array" or any(.[]; (.from | selector | not) or (.to | selector | not)))
		or (changes | not)
	then error("unavailable review evidence") end |

	"### Sator · Go import review", "",
	if .status == "incomplete" and $rc == 1 and incomplete then
		"**Incomplete diagram evidence.** Check both copies before classifying findings."
	elif incomplete or (classified | not)
	then error("inconsistent diagram evidence")
	elif .status == "regressions" and $rc == 1 and (.new | length) > 0 then
		"**New diagram contradictions.**"
	elif .status == "no_regressions" and $rc == 0 and (.new | length) == 0 then
		if .head.coverage == "no_coverage" then "**Imports only.** No overview checked."
		else "**No new diagram contradictions.**" end
	else error("unexpected review outcome") end,
	"",
	"- Direct imports · \(.added | length) added · \(.removed | length) removed",
	"- Overview · \(.base.checked | floor) → \(.head.checked | floor) claims checked",
	if .status != "incomplete" and .head.coverage != "no_coverage" then
		"- Findings · \(.new | length) new · \(.inherited | length) inherited · \(.resolved | length) resolved",
		"- Claims withdrawn · \(.withdrawn | length)",
		(.new | sample("New contradiction")),
		(.withdrawn | sample("Withdrawn"))
	else empty end,
	(.added | sample("Added")),
	(.removed | sample("Removed"))
' "$work/report.json" >"$work/summary.md"
cat "$work/summary.md"
