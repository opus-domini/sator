import assert from 'node:assert/strict';
import { once } from 'node:events';
import { test } from 'node:test';
import { status } from '../src/health/status.ts';
import { createService } from '../src/http/server.ts';

test('status uses the supplied instant and readiness', () => {
  const instant = new Date('2026-01-01T09:00:00-03:00');
  assert.deepEqual(status('pulse', false, instant), {
    service: 'pulse',
    status: 'unavailable',
    timestamp: '2026-01-01T12:00:00.000Z',
  });
});

test('unready instances stay live and return consistent diagnostics', async () => {
  await using server = createService('probe', () => false);
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  const address = server.address();
  assert.ok(address && typeof address !== 'string');
  const root = `http://127.0.0.1:${address.port}`;
  const live = await fetch(root + '/livez');
  assert.equal(live.status, 200);
  assert.equal(await live.text(), '');
  const ready = await fetch(root + '/readyz');
  assert.equal(ready.status, 503);
  assert.equal(await ready.text(), '');
  const response = await fetch(root + '/api/v1/status');
  assert.equal(response.status, 503);
  assert.partialDeepStrictEqual(await response.json(), { service: 'probe', status: 'unavailable' });
  assert.equal((await fetch(root + '/healthz')).status, 404);
  assert.equal((await fetch(root + '/livez', { method: 'POST' })).status, 405);
});
