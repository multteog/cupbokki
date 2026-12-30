// Compare fresh instances at the same configuration. Never advance the live
// simulation or mix measurements taken at different points in the animation.
export function pairedSteps(backends, config, dt, now = () => performance.now()) {
  const { wasm, js } = backends;
  if (!wasm || !js) throw new Error('Both backends are required');
  wasm.initialize(config);
  js.initialize(config);

  function time(backend, count) {
    const start = now();
    for (let i = 0; i < count; i++) backend.step(dt);
    return now() - start;
  }

  // Keep the step sequence identical, even when only one timer reads zero.
  let batch = 1;
  for (let i = 0; i < 3; i++) {
    time(wasm, 1);
    time(js, 1);
  }
  while (batch < 256) {
    const a = time(wasm, batch);
    const b = time(js, batch);
    if (Math.min(a, b) >= 1 || Math.max(a, b) >= 32) break;
    batch *= 2;
  }
  // One calibration interval can straddle a clock tick even when most
  // batches will read zero. Confirm the resolution on both timed series.
  for (;;) {
    const samples = { wasm: [], js: [] };
    for (let i = 0; i < 10; i++) {
      const order = i % 2 ? ['js', 'wasm'] : ['wasm', 'js'];
      for (const key of order) samples[key].push(time(backends[key], batch) / batch);
    }
    const resolved = values => values.every(value => value > 0 && Number.isFinite(value));
    if (resolved(samples.wasm) && resolved(samples.js)) {
      return { wasm: median(samples.wasm), js: median(samples.js) };
    }
    // Retry the whole pair, never discard individual zero samples or
    // advance one simulation farther than the other.
    if (batch >= 256 || Math.max(median(samples.wasm), median(samples.js)) * batch >= 32)
      throw new Error('Insufficient timer resolution');
    batch *= 2;
  }

  function median(values) {
    values.sort((a, b) => a - b);
    return (values[4] + values[5]) / 2;
  }
}
