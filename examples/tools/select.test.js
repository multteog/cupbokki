import assert from 'node:assert/strict';
import test from 'node:test';
import {selectBuild} from './select.mjs';

test('build selection rejects noise, excessive growth and slower secondary modes', () => {
  const size = {bytes: 100, gzip: 50};
  const sizes = {after: size, loops: size, guided: {...size, gzip: 56}};
  const mode = (...loops) => ({samples: {
    after: loops.map(() => 10), loops, guided: loops.map(() => 6),
  }});
  const fast = mode(8,8,8,8,9,10);
  assert.equal(selectBuild(sizes, [fast]).selected, 'loops');
  for (const bad of [mode(9.9,9.9,9.9,9.9,9.9,9.9), mode(8,8,8,8,11,11), mode(7,7,7,9.9,9.9,9.9)]) {
    assert.equal(selectBuild(sizes, [bad]).selected, 'after');
  }
  assert.equal(selectBuild(sizes, [fast, mode(11,11,11,11,11,11)]).selected, 'after');
  assert.equal(selectBuild({...sizes, loops:{bytes:108,gzip:54}}, [fast]).selected, 'loops');
  assert.throws(() => selectBuild(sizes, [mode(8,8)]));
  assert.throws(() => selectBuild(sizes, [mode(8,8,8,8,8,NaN)]));
});
