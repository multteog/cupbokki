import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { planCorridors } from '../engine/crowd/corridors.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { sceneDefinition as hills } from '../example-hills-3d/scene.js';
import { sceneDefinition as flat } from '../example-crowd-2d/scene.js';
import { arenaFor, setCommonGoal } from '../example-crowd-2d/scenarios.js';

test('A* guides the same cost field used for movement without opening walls', () => {
  const arena = { columns: 7, rows: 7, cellSize: 1, originX: 0, originY: 0 };
  const baseCosts = new Uint8Array(49).fill(255);
  for (let y = 1; y <= 5; y++) baseCosts.fill(1, y * 7 + 1, y * 7 + 6);
  baseCosts[24] = 255;
  const goals = new Uint8Array(49);
  goals[26] = 1;
  const route = planCorridors({ goals, baseCosts, routes: [0], positionX: [1], positionY: [3] }, arena);
  assert.equal(route[22] + route[26], 2);
  assert.equal(route[24], 0);
  assert.equal(baseCosts[24], 255);
  assert.ok(baseCosts.includes(2));
  assert.equal(baseCosts[22], 1);
});

test('changing a 2D goal replans without accumulating cost penalties', () => {
  const js = flat.createJsBackend();
  const config = { count: 5000, seed: 1, scenario: 'crossing-4' };
  js.initialize(config);
  const arena = arenaFor(config);
  const { buffers } = js;
  const first = buffers.corridors;
  setCommonGoal(buffers, arena, 12, 8);
  assert.notDeepEqual(buffers.corridors, first);
  const updated = buffers.baseCosts.slice();
  setCommonGoal(buffers, arena, 12, 8);
  assert.deepEqual(buffers.baseCosts, updated);
});

test('walkers and birds advance together and preserve both populations on a switch', async () => {
  const bytes = readFileSync(new URL('../example-hills-3d/scene.wasm', import.meta.url));
  const wasm = hills.createWasmBackend(await loadWasmModule(bytes));
  const js = hills.createJsBackend();
  const config = { count: 4000, predators: 3, seed: 1 };
  for (const b of [js, wasm]) b.initialize(config);
  assert.equal(wasm.counts.boids + wasm.counts.walkers, config.count);
  assert.ok(wasm.buffers.corridors.includes(1));
  assert.deepEqual(wasm.buffers.corridors, js.buffers.corridors);
  const keys = ['positionX', 'air_positionX', 'air_positionY', 'air_positionZ'];
  const initial = keys.map(k => js.buffers[k].slice());
  for (let i = 0; i < 10; i++) for (const b of [js, wasm]) b.step(1 / 60);
  for (const [i, k] of keys.entries()) {
    assert.notDeepEqual(wasm.buffers[k], initial[i]);
    assert.ok(js.buffers[k].every((v, j) => Math.abs(v - wasm.buffers[k][j]) < 0.005), k);
  }
  js.importState(wasm.exportState());
  for (const k of keys) assert.deepEqual(js.buffers[k], wasm.buffers[k]);
});
