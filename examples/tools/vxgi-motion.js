// Run after build.js. Optional argument: previous checkout with built scene.wasm.
// The two variants share the fixed scene input and movement protocol.
import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { moveBox } from '../engine/lighting/scene.js';
import { pathToFileURL } from 'node:url';
import { resolve, sep } from 'node:path';

const programs = [];
const roots = [new URL('../', import.meta.url)];
if (process.argv[2]) roots.unshift(pathToFileURL(resolve(process.argv[2], 'examples') + sep));
for (const root of roots) {
  const url = new URL(root === roots.at(-1) ? 'tools/fixtures/vxgi/' : 'example-vxgi/', root);
  const scene = (await import(new URL('scene.js', url))).sceneDefinition;
  const bytes = readFileSync(new URL('scene.wasm', url));
  const wasm = scene.createWasmBackend(await loadWasmModule(bytes));
  const js = scene.createJsBackend();
  programs.push({ wasm, js, root, bytes: bytes.length });
}

for (const n of [16, 32, 48]) {
  const entries = programs.flatMap((o) => [o.wasm, o.js]);
  const times = entries.map(() => []);
  for (let j = 0; j < 6; j++) {
    const samples = entries.map(() => []);
    for (const backend of entries) {
      backend.initialize({ count: n, seed: 1 });
      backend.step();
    }
    // Rotate priority within each frame to share frequency and load changes.
    const order = [...entries.keys()];
    if (j % 2) order.reverse();
    for (let i = 0; i < 250; i++) {
      const x = 12 + 5 * Math.sin(0.21 * i),
        z = 20 + 2 * Math.cos(0.21 * i);
      for (const k of order) {
        const backend = entries[k];
        const start = performance.now();
        assert.ok(moveBox(backend.buffers.data, 2, x, z));
        backend.step();
        const dt = performance.now() - start;
        if (i >= 50) samples[k].push(dt);
      }
      order.push(order.shift());
    }
    samples.forEach((t, k) => {
      t.sort((a, b) => a - b);
      times[k].push((t[99] + t[100]) / 2);
    });
  }
  for (const o of programs)
    assert.ok(o.js.buffers.data.every((v, i) => Number.isFinite(v) && o.wasm.buffers.data[i] === v));
  const median = times.map((a) => (a.sort((x, y) => x - y)[2] + a[3]) / 2);
  for (const [i, o] of programs.entries()) {
    const d = o.wasm.buffers.data;
    console.log(
      o.root.href,
      n,
      'Wasm',
      median[i * 2].toFixed(4),
      'JS',
      median[2 * i + 1].toFixed(4),
      'ms, arena',
      d.byteLength,
      'module',
      o.bytes,
      'bytes',
    );
  }
}
// Measure raw one-step indirect RGB differences, including all moving receivers.
for (const { root, wasm } of programs) {
  wasm.initialize({ count: 32, seed: 1 });
  const d = wasm.buffers.data,
    prev = new Float64Array(d[4]);
  let peak = 0;
  for (let i = 0; i <= 400; i++) {
    assert.ok(moveBox(d, 2, 10 + i * 0.01, 20));
    wasm.step();
    if (i)
      for (let p = 128; p < d[4]; p += 16)
        for (let c = 13; c < 16; c++) peak = Math.max(peak, Math.abs(d[p + c] - prev[p + c]));
    prev.set(d.subarray(0, d[4]));
  }
  console.log(root.href, 'maximum indirect RGB step', peak);
}
