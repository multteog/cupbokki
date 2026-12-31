import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { sceneDefinition as scene, materials } from '../example-rasterizer/scene.js';

test('rasterizer keeps light and camera depth independent during orbit and relighting', async () => {
  const bytes = readFileSync(new URL('../example-rasterizer/scene.wasm', import.meta.url));
  const wasm = scene.createWasmBackend(await loadWasmModule(bytes));
  const js = scene.createJsBackend();
  const count = 128 * 128;
  for (const backend of [js, wasm]) backend.initialize({ count, seed: 1 });
  const data = wasm.buffers.data;
  const triangles = data.slice(32 + 5 * count, 32 + 5 * count + 18 * data[7]);

  function render(yaw, pitch, light) {
    for (const backend of [js, wasm]) {
      backend.buffers.data.set([Math.sin(yaw), Math.cos(yaw), Math.sin(pitch),
        Math.cos(pitch), Math.sin(light), Math.cos(light)], 1);
      backend.step();
    }
    const reference = js.buffers.data;
    assert.equal(data.findIndex((x, i) => !Number.isFinite(x) || x !== reference[i]), -1);
    assert.ok(triangles.every((x, i) => x === data[32 + 5 * count + i]));
    return {
      shadow: data.slice(32, 32 + count),
      depth: data.slice(32 + count, 32 + 2 * count),
      rgb: data.slice(32 + 2 * count, 32 + 5 * count),
    };
  }

  const first = render(0, 0.1, 0);
  const orbit = render(-2.3, 1.4, 0);
  assert.ok(orbit.shadow.every((x, i) => x === first.shadow[i]));
  assert.ok(orbit.depth.some((depth, i) => depth !== first.depth[i]));
  const relit = render(-2.3, 1.4, 1.8);
  assert.ok(relit.depth.every((x, i) => x === orbit.depth[i]));
  assert.ok(relit.shadow.some((depth, i) => depth !== orbit.shadow[i]));
  assert.ok(relit.rgb.some((value, i) => value !== orbit.rgb[i]));
  const restored = render(0, 0.1, 0);
  for (const key of ['shadow', 'depth', 'rgb']) {
    assert.ok(restored[key].every((x, i) => x === first[key][i]), key);
  }
});

test('lighting passes have distinct effects and agree after editing the scene', async () => {
  const bytes = readFileSync(new URL('../example-rasterizer/scene.wasm', import.meta.url));
  const wasm = scene.createWasmBackend(await loadWasmModule(bytes));
  const js = scene.createJsBackend();
  const count = 128 ** 2;
  for (const engine of [js, wasm]) engine.initialize({ count });
  const d = wasm.buffers.data;
  function render(fog, bounces, ssr, scatter, x = -0.56, z = 0) {
    for (const engine of [js, wasm]) {
      engine.buffers.data.set([fog, bounces, ssr, scatter, x, z], 17);
      engine.step();
    }
    assert.deepEqual([...d.slice(17, 23)], [fog, bounces, ssr, scatter, x, z]);
    assert.equal(d.findIndex((v, i) => !Number.isFinite(v) || v !== js.buffers.data[i]), -1);
    return d.slice(32+2*count, 32+5*count);
  }
  const plain = render(0, 0, 0, 0);
  const ids = d.slice(materials(count), materials(count)+count);
  const changed = (before, after, material) => ids.some((m, i) =>
    m === material && before[3*i] !== after[3*i]);
  for (const m of [1, 2, 3, 4, 5]) {
    assert.ok(ids.some((id, i) => id === m && plain[3*i] > 50), 'visible material ' + m);
  }
  assert.ok(changed(plain, render(0.3, 0, 0, 0), 1));
  const once = render(0, 1, 0, 0);
  assert.equal(d[23], 0);
  const multi = render(0, 6, 0, 0);
  assert.ok(d[23] > 0 && changed(once, multi, 4));
  const reflected = render(0, 0, 1, 0);
  assert.ok(d[24] > 0 && changed(plain, reflected, 1));
  assert.ok(!changed(plain, reflected, 2));
  const wax = render(0, 0, 0, 3);
  assert.ok(changed(plain, wax, 2));
  assert.ok(!changed(plain, wax, 1));
  const full = render(0.12, 3, 0.48, 1.6);
  const moved = render(0.12, 3, 0.48, 1.6, -1.17, 0.42);
  assert.ok(changed(full, moved, 4));
  assert.ok(changed(full, moved, 1));
  assert.deepEqual(render(0.12, 3, 0.48, 1.6), full);
});

// Deliberately ignore the acceleration table. A false negative in row pruning
// must fail even when the two implementations make the same mistake.
function exhaustiveHits(d, n) {
  const size = d[0], ids = materials(n);
  let hits = 0;
  for (let id = 0; id < n; id++) {
    if (d[ids + id] !== 1) continue;
    const u = (((id % size) + 0.5) / size - 0.5) / 1.27;
    const v = ((Math.floor(id / size) + 0.5) / size - 0.385) / 1.27;
    const depth = d[32 + n + id];
    const dot = v * d[4] + d[3];
    const ry = v - 2 * dot * d[4], rz = 1 - 2 * dot * d[3];
    for (let t = 0.025; t < 3.5; t += 0.04 + 0.045 * t) {
      const z = depth + t * rz;
      if (z <= 0.1) break;
      const x = size * (0.5 + 1.27 * u * (depth + t) / z);
      const y = size * (0.385 + 1.27 * (v * depth + ry * t) / z);
      if (x < 0 || y < 0 || x >= size || y >= size) break;
      const pixel = Math.trunc(y) * size + Math.trunc(x);
      const gap = z - d[32 + n + pixel];
      if (d[ids + pixel] > 1 && gap >= -0.015 && gap < 1.5) {
        hits++;
        break;
      }
    }
  }
  return hits;
}

test('scanline bounds preserve exhaustive floor hits at grazing and overhead angles', async () => {
  const bytes = readFileSync(new URL('../example-rasterizer/scene.wasm', import.meta.url));
  const wasm = scene.createWasmBackend(await loadWasmModule(bytes));
  const js = scene.createJsBackend();
  for (const count of [128 ** 2, 256 ** 2]) {
    for (const engine of [js, wasm]) engine.initialize({ count });
    for (const [yaw, pitch] of [[0, 0.16], [1.27, 0.63], [-2.4, 1.38]]) {
      for (const engine of [js, wasm]) {
        const d = engine.buffers.data;
        d.set([Math.sin(yaw), Math.cos(yaw), Math.sin(pitch), Math.cos(pitch)], 1);
        d.set([-1.4, yaw / 2], 21);
        engine.step();
      }
      const d = wasm.buffers.data;
      assert.equal(d[24], exhaustiveHits(d, count));
      assert.equal(d.findIndex((v, i) => !Number.isFinite(v) || v !== js.buffers.data[i]), -1);
    }
  }
});
