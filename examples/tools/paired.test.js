import test from 'node:test';
import assert from 'node:assert/strict';
import { pairedSteps } from '../engine/status/paired.js';

test('comparison batches short steps, alternates order and uses identical input', () => {
  let elapsed = 0;
  const config = Object.freeze({ count: 17, seed: 3 });
  const order = [];
  const make = (name, cost) => ({
    calls: 0,
    initialize(input) { assert.equal(input, config); },
    step(dt) {
      assert.equal(dt, 1 / 60);
      this.calls++;
      elapsed += cost;
      order.push(name);
    },
  });
  const wasm = make('w', 0.125);
  const js = make('j', 0.25);
  const result = pairedSteps({ wasm, js }, config, 1 / 60, () => Math.floor(elapsed));
  assert.deepEqual(result, { wasm: 0.125, js: 0.25 });
  assert.equal(wasm.calls, js.calls);
  assert.equal(order.slice(-32).join(''), 'wwwwwwwwjjjjjjjjjjjjjjjjwwwwwwww');
});

test('no invented ratio when timers cannot resolve steps or a backend is missing', () => {
  const engine = { initialize() {}, step() {} };
  assert.throws(() => pairedSteps({ wasm: engine }, {}, 1), /Both backends/);
  assert.throws(() => pairedSteps({ wasm: engine, js: engine }, {}, 1, () => 0), /resolution/);
});
