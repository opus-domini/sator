import { lstatSync, readFileSync, readdirSync } from 'node:fs';
import { posix as path } from 'node:path';

// Only read files discovered under docs/. Never follow a link outside the portal.
const files = new Set();
function visit(dir) {
  for (const entry of readdirSync(path.join('docs', dir), { withFileTypes: true })) {
    const name = path.join(dir, entry.name);
    if (entry.isFile()) files.add(name);
    if (entry.isDirectory() && name !== 'assets') visit(name);
  }
}
if (!lstatSync('docs').isDirectory()) throw new Error('Expected a docs directory');
visit('');
if (!files.has('_sidebar.md')) throw new Error('Missing docs/_sidebar.md');

const linked = new Set(['README.md', '_404.md', '_sidebar.md']);
const indexes = new Set(['_sidebar.md']);
let checked = 0;
for (const index of indexes) {
  const prefix = index === '_sidebar.md' ? '' : path.dirname(index) + '/';
  const text = readFileSync('docs/' + index, 'utf8')
    .replace(/^`{3}[^\n]*\n[\s\S]*?^`{3}|^~~~[^\n]*\n[\s\S]*?^~~~/gm, '')
    .replace(/`[^`\n]*`/g, 'code');
  for (const [, target] of text.matchAll(/(?<!!)\[[^\]]+\]\(([^)]+)\)/g)) {
    if (/^(?:[a-z]+:|\/\/|#)/i.test(target)) continue;
    const [raw] = target.trim().split(/\s/)[0].replace(/^<|>$/g, '').split(/[?#]/);
    if (!raw || raw === '/') continue;
    const base = raw.startsWith('/') ? '' : prefix;
    let file = path.join(base, decodeURIComponent(raw.replace(/^\//, '')));
    if (raw.endsWith('/')) file = path.join(file, 'README.md');
    else if (!path.extname(file)) file += '.md';
    checked++;
    if (!files.has(file)) throw new Error(`${index} points to missing file ${file}`);
    if (file.startsWith(prefix)) linked.add(file);
    if (file.endsWith('/README.md')) indexes.add(file);
  }
}
if (!checked) throw new Error('No local sidebar links');
for (const file of files) {
  if (file.endsWith('.md') && !linked.has(file)) throw new Error(`Orphaned docs page: ${file}`);
}
console.log(`Verified ${checked} local links in ${indexes.size} navigation files`);
