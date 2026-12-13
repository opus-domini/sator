import { run } from 'node:test';
import { spec } from 'node:test/reporters';

const [, , pattern, ...extra] = process.argv;
if (extra.length) throw new Error('Expected at most one test name pattern');

const tests = run({
  // Child processes report files with no matching tests as synthetic passes.
  isolation: 'none',
  globPatterns: ['test/**/*.test.ts'],
  testNamePatterns: pattern && new RegExp(pattern),
});

let passed = 0;
tests.on('test:pass', event => {
  if (event.details.type === 'test' && !event.skip && !event.todo) passed++;
});
tests.on('test:fail', () => { process.exitCode = 1; });
tests.on('end', () => {
  if (passed === 0) {
    console.error('No passing tests matched. Check the test files and name pattern.');
    process.exitCode = 1;
  }
});
tests.compose(spec).pipe(process.stdout);
