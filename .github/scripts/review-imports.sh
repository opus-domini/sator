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
# The optional query can fail independently. Discard even a complete-looking
# document on failure, and leave the primary findings available to the reviewer.
if ! "$binary" affected --base "$work/base" "$work/merge" --json >"$work/affected.json" 2>"$work/affected.err"; then
	: >"$work/affected.json"
fi

# Only fixed labels, counts and portable package selectors can enter Markdown.
# Stage the whole summary so a malformed report cannot publish a partial verdict.
jq -ers --argjson rc "$rc" --rawfile affected "$work/affected.json" '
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
	def package_list($label):
		"- \($label) · \(length)"
		+ (if length > 0 then " · " + (.[:3] | map("`\(.)`") | join(", ")) else "" end)
		+ (if length > 3 then " · \(length - 3) more" else "" end);
	# Excluded directories can be unresolved targets, never scanned sources.
	def scanned:
		selector and (. == "." or (split("/") | all(.[];
			(startswith("_") or . == "vendor" or . == "testdata" or . == "node_modules") | not)));
	def source_in($dir):
		type == "string" and endswith(".go") and (endswith("_test.go") | not)
		and index("\\") == null and index("\u0000") == null
		and (split("/") | (.[-1] | startswith(".") or startswith("_") | not)
			and .[:-1] == (if $dir == "." then [] else ($dir | split("/")) end));
	def change:
		.path as $dir | .status as $status |
		($status == "added" or $status == "modified" or $status == "removed")
		and (.files | type == "array" and length > 0 and map(.path) == (map(.path) | unique))
		and all(.files[]; (.path | source_in($dir))
			and (.status == "added" or .status == "modified" or .status == "removed")
			and ($status == "modified" or .status == $status));
	# After the first hop, an unchanged importer must be one step closer
	# to the same chosen target. Its own imports are identical in both trees.
	def importer($index; $removed; $after):
		(.from as $dir | .path | source_in($dir))
		and (.line | type == "number" and . > 0 and . <= 2097152 and . == floor)
		and (.distance | count and . > 0) and (.to | selector)
		and (if .tree == "base" then ([.target] - $removed) == []
			elif .tree == "head" then ([.target] - $after) == []
			else false end)
		and (if .distance == 1 then .to == .target
			else $index[.to] as $next | $next.distance == .distance - 1
				and $next.target == .target and $next.tree == .tree end);

	# A missing target unique to this tree requires a new import or a
	# disappeared package. A changed import must come from a changed file.
	def consistent($tree; $other; $delta; $present; $absent; $exclude):
		$tree.unresolved as $missing |
		($present + [.importers[].from]) as $known |
		([$delta[].to] - $missing | unique) as $resolved |
		$missing == ($missing | unique) and all($missing[]; selector)
		and ($missing - $known) == $missing
		and ($missing - $other.unresolved - [$delta[].to] - $absent) == []
		and ($resolved - $absent) == $resolved and all($resolved[]; scanned)
		and ($known + $resolved | unique | length) <= $tree.packages
		and ([.importers[].to] - $known - $missing) == []
		and ([$delta[].from] - $present) == []
		and ([$delta[].path] - [.changed[].files[] | select(.status != $exclude) | .path]) == [];
	# Each unchanged importer needs a distinct shared pair. Reserve another
	# pair for each unresolved target not explained by a change or first hop.
	def shared_pairs($review; $removed):
		($review.base.imports - ($review.removed | length)) as $common |
		(.base_unresolved - [$review.removed[].to]) as $base |
		(.head_unresolved - [$review.added[].to]) as $head |
		($base + $head - [.importers[].to] | unique | length) as $extra |
		(.importers | length) + $extra <= $common
		and ($common == 0 or ($removed | length) < $review.base.packages);
	# Removed packages count only in base, added ones only in head. Every
	# remaining package is unchanged and can appear at most once as an importer.
	def candidates($review):
		if has("error") or .module != $review.module or (.module | type != "string" or length == 0)
			or any(.changed, .importers, .base_unresolved, .head_unresolved; type != "array")
			or .base_unresolved != $review.base.unresolved or .head_unresolved != $review.head.unresolved
			or any($review.base.packages, $review.head.packages; (count | not) or . < 1 or . > 2048)
			or any(.changed[]; change | not)
		then error("invalid candidate report") end |
		(.changed | map(.path)) as $changed |
		(.importers | map(.from)) as $importers |
		(.changed | map(select(.status != "added") | .path)) as $before |
		(.changed | map(select(.status != "removed") | .path)) as $after |
		($before - $after) as $removed |
		($after - $before) as $added |
		($review.base.packages - ($before | length)) as $unchanged |
		INDEX(.importers[]; .from) as $index |
		if ($changed + $importers | any(.[]; scanned | not) or length != (unique | length))
			or $changed != ($changed | sort) or .importers != (.importers | sort_by(.distance, .from))
			or $unchanged != $review.head.packages - ($after | length)
			or ($importers | length) > $unchanged
			or (shared_pairs($review; $removed) | not)
			or (consistent($review.base; $review.head; $review.removed; $before; $added; "added") | not)
			or (consistent($review.head; $review.base; $review.added; $after; $removed; "removed") | not)
			or any(.importers[]; importer($index; $removed; $after) | not)
		then error("inconsistent candidate groups") end |
		[
			if $changed == [] then "- No non-test Go files changed."
			else ($changed | package_list("Changed packages")), ($importers | package_list("Unchanged importers"))
			end,
			if .base_unresolved != [] or .head_unresolved != [] then
				"- Unscanned targets · \(.base_unresolved | length) in base · \(.head_unresolved | length) in head"
			else empty end
		];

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
	(.removed | sample("Removed")),
	"", "**Review candidates · non-test Go**", "",
	(. as $review | try ($affected | fromjson | candidates($review))
		catch ["- Review candidates unavailable. Run `sator affected` locally."])[]
' "$work/report.json" >"$work/summary.md"
cat "$work/summary.md"
