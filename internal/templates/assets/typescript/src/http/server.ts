import { createServer } from 'node:http';
import { status } from '../health/status.ts';

export function createService(service: string, isReady: () => boolean) {
  return createServer((request, response) => {
    const path = request.url?.split('?', 1)[0];
    if (path !== '/livez' && path !== '/readyz' && path !== '/api/v1/status') {
      response.writeHead(404).end();
      return;
    }
    if (request.method !== 'GET' && request.method !== 'HEAD') {
      response.writeHead(405, { allow: 'GET, HEAD' }).end();
      return;
    }

    response.setHeader('cache-control', 'no-store');
    if (path === '/livez') {
      response.writeHead(200).end();
      return;
    }
    const report = status(service, isReady(), new Date());
    response.statusCode = report.status === 'ok' ? 200 : 503;
    if (path === '/readyz') {
      response.end();
      return;
    }
    response.setHeader('content-type', 'application/json');
    response.end(JSON.stringify(report));
  });
}
