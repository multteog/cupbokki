import {isDeepStrictEqual} from 'node:util';
import assert from 'node:assert/strict';

// exportState contains what is needed to resume a simulation. Derived data
// such as terrain meshes, hit IDs and colors can be absent from that state.
// Read live views only after timing, before another step or disposal.
export function checkSceneOutputs(scene, reference, actual, label) {
  const state = reference.exportState();
  const other = actual.exportState();
  // A structural assertion can allocate a multi-gigabyte text diff for
  // divergent simulations. Compare state views as bytes before checking
  // the remaining metadata, and bound the diagnostic to one difference.
  const {buffers: expectedState, ...metadata} = state;
  const {buffers: actualState, ...otherMetadata} = other;
  assert.ok(isDeepStrictEqual(otherMetadata, metadata), label + '/state');
  assert.deepStrictEqual(Object.keys(actualState).sort(), Object.keys(expectedState).sort(), label + '/state/buffers');
  for (const name of Object.keys(expectedState)) {
    compareView(expectedState[name], actualState[name], label + '/state/' + name);
  }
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
    if (expectedState[name] === expected && actualState[name] === found && expected !== undefined) continue;
    compareView(expected, found, label + '/' + name);
  }
}

function compareView(expected, found, path) {
  assert.ok(ArrayBuffer.isView(expected) && ArrayBuffer.isView(found), path);
  assert.equal(found.constructor, expected.constructor, path);
  assert.equal(found.byteLength, expected.byteLength, path);
  const bytes = Buffer.from(found.buffer, found.byteOffset, found.byteLength);
  const baseline = Buffer.from(expected.buffer, expected.byteOffset, expected.byteLength);
  if (!bytes.equals(baseline)) {
    const offset = bytes.findIndex((byte, i) => byte !== baseline[i]);
    assert.fail(`${path} differs at byte ${offset}: ${bytes[offset]} vs ${baseline[offset]}`);
  }
}
