#!/usr/bin/env bash
# Verify Sator's Docsify portal (Mermaid diagrams, ADR catalog, reduced motion and skip link).
# Pass a base URL (e.g. http://127.0.0.1:3000) or omit it to start an ephemeral loopback server.
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
session="$(agent-browser session id --scope worktree --prefix sator-portal-test)"
server_pid=""

browser() {
	agent-browser --session "$session" "$@"
}

check_errors() {
	local context="$1"
	local errs
	errs="$(browser errors || true)"
	if [ -n "$errs" ]; then
		printf 'error: uncaught page errors (%s):\n%s\n' "$context" "$errs" >&2
		exit 1
	fi
}

cleanup() {
	browser close >/dev/null 2>&1 || true
	if [ -n "$server_pid" ]; then
		kill "$server_pid" 2>/dev/null || true
		wait "$server_pid" 2>/dev/null || true
	fi
}
trap cleanup EXIT

if [ -n "${1:-}" ]; then
	base_url="${1%/}"
else
	command -v python3 >/dev/null 2>&1 || { echo "error: python3 is required to serve docs locally" >&2; exit 1; }
	port="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1]); s.close()')"
	python3 -m http.server "$port" --bind 127.0.0.1 --directory "$repo_root/docs" >/dev/null 2>&1 &
	server_pid=$!
	base_url="http://127.0.0.1:$port"
	for _ in $(seq 1 30); do
		curl -sf "$base_url/" >/dev/null && break
		sleep 0.2
	done
	curl -sf "$base_url/" >/dev/null || { echo "error: docs server did not respond on $base_url" >&2; exit 1; }
fi

# 1. Verify ADR catalog count, filtering, breadcrumb return and Docsify search.
browser open "$base_url/#/"
browser set viewport 1440 900
browser wait --fn 'document.querySelector(".sidebar-nav a[data-adr-count]") !== null'
browser eval '
	const indexes = document.querySelectorAll(".sidebar-nav a[data-adr-index]");
	if (indexes.length !== 1) throw Error("Expected one decision index");
	window.indexHash = indexes[0].hash;
	window.recordCount = Number(indexes[0].dataset.adrCount);
'
browser click '.sidebar-nav a[data-adr-index]'
browser wait --fn 'location.hash === indexHash && !!document.querySelector(".adr-filter-input")'
browser eval '
	document.querySelector(".adr-window-bar:not([hidden]) .adr-action-btn:last-child")?.click();
	const links = [...document.querySelectorAll(".adr-decision-link")];
	if (!links.length || links.length !== recordCount) throw Error("Sidebar count disagrees with the catalog");
	if (links.some(link => !link.hash.startsWith(indexHash))) throw Error("A record links outside its directory");
	window.firstRecord = links.find(link => link.hash.includes("/0001-")).hash;
'
browser fill '.adr-filter-input' '0001'
browser click '.adr-decision-link[href*="/0001-"]'
browser wait --fn 'location.hash === firstRecord && !!document.querySelector(".adr-meta-card")'
browser eval '
	for (const selector of [".adr-breadcrumb-back", ".adr-footer-index a"]) {
		if (document.querySelector(selector)?.hash !== indexHash) throw Error("Broken return link " + selector);
	}
	const next = document.querySelector(".adr-pager-next");
	if (recordCount > 1 && !next?.hash.startsWith(indexHash)) throw Error("Broken next link");
	if (recordCount === 1 && next) throw Error("Single record has a next link");
'
browser click '.adr-breadcrumb-back'
browser wait --fn 'location.hash === indexHash && document.querySelector(".adr-filter-input")?.value === "0001"'
browser fill '.search input' 'ADR 0001'
browser wait --fn 'document.querySelector(".results-panel a")?.hash.split("?")[0] === firstRecord'
browser press Enter
browser wait --fn 'location.hash.split("?")[0] === firstRecord && !!document.querySelector(".adr-breadcrumb")'
check_errors "ADR catalog"

# 2. Verify every Mermaid diagram across docs/**/*.md at laptop width.
version="$(sed -n 's|.*mermaid@\([^/]*\)/.*|\1|p' "$repo_root/docs/assets/faber/mermaid.js" | head -n 1)"
test -n "$version"
mapfile -t mermaid_files < <(cd "$repo_root" && grep -rl '^```mermaid' docs --include='*.md' | sort)
test "${#mermaid_files[@]}" -gt 0 || { echo "error: no Mermaid pages found under docs/" >&2; exit 1; }
browser set viewport 1366 768
checked=0
for file in "${mermaid_files[@]}"; do
	rel="${file#docs/}"
	route="${file#docs}"
	route="${route%README.md}"
	browser open about:blank
	browser open "$base_url/#${route%.md}"
	browser wait --fn 'document.fonts.status === "loaded" && document.querySelector("#main pre.mermaid") && !document.querySelector("#main pre[data-lang=mermaid], #main pre.mermaid-pending")'
	browser eval "(async () => {
		const page = await (await fetch('$rel')).text();
		const sources = [...page.matchAll(/^\`\`\`mermaid\n([^]*?)^\`\`\`/gm)].map(block => block[1]);
		const diagrams = [...document.querySelectorAll('#main pre.mermaid')];
		if (diagrams.length !== sources.length) throw Error('$file: ' + diagrams.length + ' diagrams for ' + sources.length + ' sources');
		for (const [index, diagram] of diagrams.entries()) {
			const where = '$file, diagram ' + (index + 1) + ': ';
			if (!/^\s*accTitle:/m.test(sources[index]) || !/^\s*accDescr\s*[:{]/m.test(sources[index]))
				throw Error(where + 'missing accTitle or accDescr');
			const svg = diagram.querySelector('svg');
			if (!svg || svg.classList.contains('mermaid-error')) throw Error(where + 'not drawn: ' + diagram.textContent.slice(-200));
			if (svg.dataset.mermaidVersion !== '$version') throw Error(where + 'unexpected Mermaid ' + svg.dataset.mermaidVersion);
			if (getComputedStyle(svg).padding !== '0px') throw Error(where + 'the frame padding was also applied to the SVG');
			const natural = svg.viewBox.baseVal.width, shown = svg.getBoundingClientRect().width;
			if (Math.abs(shown - natural) > 1) throw Error(where + Math.round(natural) + ' px wide, drawn at ' + Math.round(100 * shown / natural) + '%');
			const out = [...svg.querySelectorAll('g.node')].filter(node => {
				const shape = node.querySelector('rect, polygon, circle, path, ellipse'), label = node.querySelector('text');
				if (!shape || !label || !label.getBoundingClientRect().width) return false;
				const box = shape.getBoundingClientRect(), text = label.getBoundingClientRect();
				return text.left < box.left - 1 || text.right > box.right + 1 || text.top < box.top - 1 || text.bottom > box.bottom + 1;
			}).map(node => node.textContent.trim());
			if (out.length) throw Error(where + 'a label leaves its node: ' + out.join(', '));
			if (/^\s*(flowchart|stateDiagram)/m.test(sources[index]) && /-->|-\.->|==>/.test(sources[index]) && !svg.querySelector('.edgePaths path:not(.marker)'))
				throw Error(where + 'no edges drawn');
		}
	})()"
	check_errors "$file"
	checked=$((checked + 1))
done
test "$checked" -gt 0 || { echo "error: zero Mermaid pages verified" >&2; exit 1; }

# 3. Verify reduced motion, Sator accent and keyboard skip-link focus.
browser set media reduced-motion
browser open "$base_url/#/"
browser reload
browser wait --fn 'document.querySelector("#main .mermaid-frame .mermaid > svg") && document.fonts.status === "loaded"'
browser eval '(() => {
	if (!matchMedia("(prefers-reduced-motion: reduce)").matches) throw Error("Reduced motion is not emulated");
	const accent = getComputedStyle(document.documentElement).getPropertyValue("--accent").trim();
	if (accent !== "#34d399") throw Error("Expected Sator mint accent #34d399, got " + accent);
	const labels = [...document.querySelectorAll("#main .mermaid-frame .mermaid > svg .node text")];
	if (!labels.length || labels.some(label => label.getBoundingClientRect().height < 10))
		throw Error("Reduced motion left a diagram too small to read");
})()'
browser press Tab
# shellcheck disable=SC2016 # JavaScript interpolates the labels in the error message.
browser eval '(() => {
	const skip = document.activeElement;
	if (!skip.matches("#skip-to-content") || skip.getBoundingClientRect().top < 0)
		throw Error("The first keyboard action should bypass navigation");
	const control = document.querySelector(".sidebar-toggle-button");
	if (skip.textContent !== "Skip to content" || control.getAttribute("aria-label") !== "Hide navigation")
		throw Error(`The controls should speak English: "${skip.textContent}", "${control.getAttribute("aria-label")}"`);
})()'
browser press Enter
browser eval 'if (!document.activeElement.matches("#main h1")) throw Error("Content should receive focus")'
check_errors "reduced motion and skip link"
