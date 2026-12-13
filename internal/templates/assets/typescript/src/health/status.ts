// Keep the decision independent of clocks, processes and HTTP.
export function status(service: string, ready: boolean, now: Date) {
  return {
    service,
    status: ready ? 'ok' : 'unavailable',
    timestamp: now.toISOString(),
  };
}
