import assert from 'node:assert/strict';
import test from 'node:test';
import { createConfiguration, resolveVariant } from '../../examples/engine/core/backend.js';
import { sceneDefinition as crowd } from '../../examples/example-crowd-2d/scene.js';
import { sceneDefinition as hills } from '../../examples/example-hills-3d/scene.js';
import { checkSceneOutputs } from './scene-outputs.mjs';

function terrain(padding = 0) {
  const data = new Uint32Array([padding, 1, 2, 3, padding]);
  return {
    counts: { indices: 3 },
    buffers: { indices: data.subarray(1, 4) },
    exportState: () => ({ buffers: {}, scalars: { offsetX: 1 } }),
  };
}

test('compare only the visible bytes of a derived mesh', () => {
  const reference = terrain();
  const actual = terrain(99);
  const check = () => checkSceneOutputs('example-terrain-3d', reference, actual, 'terrain');
  check();
  actual.buffers.indices[2] = 42;
  assert.throws(check, /terrain\/indices differs at byte/);
});

test('detect changed draw counts, missing outputs and element type changes', () => {
  const reference = terrain();
  const actual = terrain();
  const check = () => checkSceneOutputs('example-terrain-3d', reference, actual, 'terrain');
  actual.counts.indices = 2;
  assert.throws(check, /terrain\/counts/);
  actual.counts.indices = 3;
  actual.buffers.indices = new Uint8Array(actual.buffers.indices.buffer, 4, 12);
  assert.throws(check, /terrain\/indices/);
  delete actual.buffers.indices;
  assert.throws(check, /terrain\/buffers/);
});

test('require hit decisions even when both ray casters omit the same buffer', () => {
  const caster = terrain();
  caster.buffers = { pixels: new Uint32Array(1), vertices: new Float32Array(9) };
  assert.throws(() => checkSceneOutputs('example-raycasting-3d', caster, caster, 'ray'), /ray\/pixelTriangle/);
});

test('bound diagnostics for a large state-only buffer and check metadata', () => {
  const source = terrain(), target = terrain();
  const a = new Uint8Array(1 << 20), b = a.slice();
  const state = { buffers: { positions: b }, scalars: { tick: 3 } };
  source.exportState = () => ({ buffers: { positions: a }, scalars: { tick: 3 } });
  target.exportState = () => state;
  const check = () => checkSceneOutputs('example-test', source, target, 'game');
  check();
  b[12345] = 7;
  assert.throws(check, /game\/state\/positions differs at byte 12345: 7 vs 0/);
  b.fill(0);
  state.scalars.tick++;
  assert.throws(check, /game\/state/);
});

for (const [scene, variant] of [[crowd, 'crossing-4'], [hills, 'default']]) {
  test(scene.name + ' preserves staggered routes on resume', async () => {
    const def = resolveVariant(scene, variant);
    const count = (def.benchmarkCounts ?? def.counts)[0];
    const config = createConfiguration(def, {count, seed: 37});
    const first = await scene.createJsBackend();
    const resumed = await scene.createJsBackend();
    try {
      first.initialize(config);
      resumed.initialize(config);
      for (let i = 0; i < 7; i++) first.step(def.fixedDeltaSeconds);
      resumed.importState(first.exportState());
      first.step(def.fixedDeltaSeconds);
      resumed.step(def.fixedDeltaSeconds);
      checkSceneOutputs(scene.name, first, resumed, variant);
    } finally {
      first.dispose?.();
      resumed.dispose?.();
    }
  });
}
