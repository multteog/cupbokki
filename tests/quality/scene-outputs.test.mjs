import assert from 'node:assert/strict';
import test from 'node:test';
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
