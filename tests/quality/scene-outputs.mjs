import assert from 'node:assert/strict';

// exportState contains what is needed to resume a simulation. Derived data
// such as terrain meshes, hit IDs and colors can be absent from that state.
// Read live views only after timing, before another step or disposal.
export function checkSceneOutputs(scene, reference, actual, label) {
  const state = reference.exportState();
  const other = actual.exportState();
  assert.deepStrictEqual(other, state, label + '/state');
  assert.deepStrictEqual({...actual.counts}, {...reference.counts}, label + '/counts');
  if (scene === 'example-raycasting-3d') {
    for (const name of ['pixels', 'pixelTriangle', 'vertices']) {
      assert.ok(ArrayBuffer.isView(reference.buffers[name]), label + '/' + name);
    }
  }
  const names = Object.keys(reference.buffers).sort();
  assert.deepStrictEqual(Object.keys(actual.buffers).sort(), names, label + '/buffers');
  for (const name of names) {
    const expected = reference.buffers[name];
    const found = actual.buffers[name];
    const path = label + '/' + name;
    assert.ok(ArrayBuffer.isView(expected) && ArrayBuffer.isView(found), path);
    assert.equal(found.constructor, expected.constructor, path);
    assert.equal(found.byteLength, expected.byteLength, path);
    if (state.buffers[name] === expected && other.buffers[name] === found) continue;
    const bytes = Buffer.from(found.buffer, found.byteOffset, found.byteLength);
    const baseline = Buffer.from(expected.buffer, expected.byteOffset, expected.byteLength);
    if (!bytes.equals(baseline)) {
      const offset = bytes.findIndex((byte, i) => byte !== baseline[i]);
      assert.fail(`${path} differs at byte ${offset}: ${bytes[offset]} vs ${baseline[offset]}`);
    }
  }
}
