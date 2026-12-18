#!/usr/bin/env bash
# Verify Sator's interactive comparison matrix at desktop and mobile viewports.
# Pass a base URL (e.g. http://127.0.0.1:3000) or omit it to start an ephemeral loopback server.
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
session="$(agent-browser session id --scope worktree --prefix sator-comparison-test)"
server_pid=""

browser() {
	agent-browser --session "$session" "$@"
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

browser open "$base_url/#/getting-started/comparison"
browser set viewport 1280 800
browser wait --fn 'document.querySelector(".comparison-views button") && document.fonts.status === "loaded"'
browser eval '(() => {
	const table = document.querySelector(".workflow-comparison table");
	const visible = element => element.getClientRects().length > 0;
	const products = Array.from(table.tHead.rows[0].cells).slice(1);
	const buttons = document.querySelectorAll(".comparison-views button");
	const progress = [...document.querySelectorAll(".comparison-progress tbody tr")];
	const notes = [...document.querySelectorAll(".comparison-notes li")];
	const rows = [...table.tBodies[0].rows];
	if (products.length !== 6 || products[0].textContent.trim() !== "Sator" || products.length !== buttons.length || products.length !== progress.length || notes.length !== products.length - 1 || !rows.length)
		throw Error("Incomplete matrix");
	if (table.scrollWidth > table.clientWidth || table.getBoundingClientRect().right > innerWidth) throw Error("Desktop overflow");
	const unknown = [...table.querySelectorAll("td")].filter(cell => cell.textContent.trim() === "—");
	if (!unknown.length || unknown.some(cell => cell.getAttribute("aria-label") !== "Unconfirmed by the sources below"))
		throw Error("A missing source must not be announced as missing support");
	for (const [index, product] of products.entries()) {
		if (!index) continue;
		const productName = product.textContent.trim();
		buttons[index].click();
		const pair = products.filter(visible);
		const summary = notes.filter(visible);
		if (pair.length !== 2 || pair[0].textContent.trim() !== "Sator" || pair[1] !== product) throw Error("Wrong columns");
		const handoff = progress.filter(visible);
		if (handoff.length !== 2 || handoff.some((row, i) => row.cells[0].textContent.trim() !== pair[i].textContent.trim()))
			throw Error("Wrong progress rows for " + productName);
		if (summary.length !== 1 || summary[0].querySelector("strong")?.textContent.trim() !== productName)
			throw Error("Wrong summary for " + productName);
		const count = rows.filter(visible).length;
		if (!count || table.tHead.rows[0].cells[0].textContent !== count + " rows shown") throw Error("Wrong row count");
		for (const row of rows) {
			const differs = row.cells[1].textContent.trim() !== row.cells[product.cellIndex].textContent.trim();
			if (visible(row) !== differs) throw Error("Wrong row for " + productName + " / " + row.cells[0].innerText);
			if (differs && [...row.cells].filter(visible).length !== 3) throw Error("Unexpected visible cells");
		}
	}
	buttons[0].click();
	if (![...products, ...progress, ...notes, ...rows].every(visible) || table.querySelector("[hidden]")) throw Error("Reset failed");
})()'

browser set viewport 390 844
browser focus '.comparison-views button:nth-child(3)'
browser press Enter
browser wait --fn 'document.querySelector(".comparison-views button:nth-child(3)").ariaPressed === "true"'
browser eval '(() => {
	if (document.documentElement.scrollWidth > window.innerWidth) throw Error("Mobile horizontal overflow");
	const targetName = document.querySelector(".workflow-comparison thead th:nth-child(4)").textContent.trim();
	const cells = [...document.querySelectorAll(".workflow-comparison td[data-label]")].filter(cell => cell.offsetWidth);
	const labels = new Set(cells.map(cell => cell.dataset.label.trim()));
	if (labels.size !== 2 || !labels.has("Sator") || !labels.has(targetName)) throw Error("Wrong mobile labels: " + [...labels].join(", "));
	const mobileProgress = [...document.querySelectorAll(".comparison-progress tbody tr")].filter(row => row.offsetWidth);
	if (mobileProgress.length !== 2 || mobileProgress.some(row => !labels.has(row.cells[0].textContent.trim())))
		throw Error("Wrong mobile progress rows");
})()'

# On a phone, scrolled text must never show behind the fixed menu button.
browser eval '(() => {
	scrollTo(0, 600);
	const bar = getComputedStyle(document.querySelector(".content"), "::before");
	const menu = document.querySelector(".sidebar-toggle");
	if (bar.position !== "fixed" || !bar.backgroundColor.startsWith("rgb(") || parseFloat(bar.height) < menu.getBoundingClientRect().bottom)
		throw Error("The menu button needs an opaque bar behind it");
	if (menu.getAttribute("aria-expanded") !== "false") throw Error("The closed drawer should be announced as collapsed");
})()'

errs="$(browser errors || true)"
if [ -n "$errs" ]; then
	printf 'error: uncaught page errors:\n%s\n' "$errs" >&2
	exit 1
fi
