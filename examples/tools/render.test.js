import assert from 'node:assert/strict';
import test from 'node:test';
import { accumulateNormals, createSphereGeometry } from '../engine/render/geometry3d.js';

test('shared vertices blend adjacent faces by area, independent of index width', () => {
  const positions = new Float32Array([0,0,0, 1,0,0, 0,1,0, 0,0,2]);
  const output = new Float32Array(15).fill(7);
  for (const IndexArray of [Uint16Array, Uint32Array]) {
    const indices = new IndexArray([0,1,2, 0,3,1, 1,1,1, 0,2,3]);
    accumulateNormals(positions, 4, indices, 9, output);
    assert.deepEqual([...output], [0,2,1, 0,2,1, 0,0,1, 0,2,0, 7,7,7]);
  }
});

test('sphere detail levels have unit normals and valid indices', () => {
  for (const level of [1, 2]) {
    const { normals, indices } = createSphereGeometry(level);
    assert.equal(indices.length, 60 * 4 ** level);
    for (const index of indices) {
      const offset = index * 3;
      assert.ok(Math.abs(Math.hypot(normals[offset], normals[offset+1], normals[offset+2]) - 1) < 1e-6);
    }
  }
});
