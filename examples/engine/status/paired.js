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
  const samples = { wasm: [], js: [] };
  for (let i = 0; i < 10; i++) {
    const order = i % 2 ? ['js', 'wasm'] : ['wasm', 'js'];
    for (const key of order) samples[key].push(time(backends[key], batch) / batch);
  }
  function median(values) {
    values.sort((a, b) => a - b);
    const value = (values[4] + values[5]) / 2;
    if (!(value > 0 && Number.isFinite(value))) throw new Error('Insufficient timer resolution');
    return value;
  }
  return { wasm: median(samples.wasm), js: median(samples.js) };
}
