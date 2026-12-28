import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { BackendSwitcher, createConfiguration } from '../engine/core/backend.js';
import { attachCamera } from '../engine/tracing/camera.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { sceneDefinition as ray } from '../example-raytracing/scene.js';
import { sceneDefinition as path } from '../example-pathtracing/scene.js';

for (const scene of [ray, path]) {
  test(scene.name + ' preserves accumulated light and RNG across backend switches', async () => {
    const bytes = readFileSync(new URL('../' + scene.name + '/scene.wasm', import.meta.url));
    const wasm = scene.createWasmBackend(await loadWasmModule(bytes));
    const js = scene.createJsBackend();
    const reference = scene.createJsBackend();
    const pair = new BackendSwitcher({ wasm, js }, 'wasm');
    const config = createConfiguration(scene, { count: 9216, seed: 0xffffffff });
    pair.initialize(config);
    reference.initialize(config);
    for (let i = 0; i < 8; i++) {
      if (i === 2 || i === 5) { pair.toggle(); }
      pair.active.step();
      reference.step();
      assert.equal(pair.active.values.samples, i + 1);
      assert.deepEqual(pair.active.buffers.pixels, reference.buffers.pixels);
    }
    const image = pair.active.buffers.pixels;
    assert.ok(image.every(Number.isFinite) && image.some(x => x > 0));
    pair.initialize(config);
    assert.ok(pair.active.buffers.pixels.every(x => x === 0));
  });
}

for (const scene of [ray, path]) {
  test(scene.name + ' updates the view, clears old light and restores selected resolution', async () => {
    const wasm = scene.createWasmBackend(await loadWasmModule(
      readFileSync(new URL('../' + scene.name + '/scene.wasm', import.meta.url))));
    const js = scene.createJsBackend();
    const camera = { yaw: 0.65, pitch: 0.4, panX: 0.02, panY: -0.1, zoom: 0.73 };
    const count = 320 * 180;
    const draw = options => {
      const config = createConfiguration(scene, { count, ...options });
      for (const backend of [js, wasm]) {
        backend.initialize(config);
        assert.equal(backend.values.samples, 0);
        backend.step();
      }
      assert.deepEqual(wasm.buffers.pixels, js.buffers.pixels);
      return wasm.buffers.pixels.slice();
    };
    const initial = draw({});
    const preview = draw({ camera, preview: true });
    assert.equal(preview.length, 256 * 144 * 3);
    const full = draw({ camera });
    assert.equal(full.length, initial.length);
    assert.ok(full.some((x, i) => Math.abs(x - initial[i]) > 0.1));
    assert.deepEqual(draw({}), initial);
  });
}

test('indirect illumination changes the image', () => {
  const images = [ray, path].map(scene => {
    const backend = scene.createJsBackend();
    backend.initialize(createConfiguration(scene, { count: 9216 }));
    backend.step();
    return backend.buffers.pixels;
  });
  assert.ok(images[0].some((x, i) => Math.abs(x - images[1][i]) > 0.1));
});

test('input coalesces orbit, pan and pinch, then leaves preview and resets', t => {
  t.mock.timers.enable({ apis: ['setTimeout'] });
  const handlers = {};
  const canvas = {
    clientWidth: 960, clientHeight: 540, style: {},
    addEventListener: (name, fn) => { handlers[name] = fn; },
  };
  const input = {
    onPointerDown(fn) { handlers.down = fn; },
    onPointerMove(fn) { handlers.move = fn; },
    onPointerUp(fn) { handlers.up = fn; },
    onWheel(fn) { handlers.wheel = fn; },
    onKeyDown(key, fn) { handlers[key] = fn; },
  };
  const changes = [];
  const panel = { addButton() {} };
  attachCamera({
    canvas, input, panel, reconfigure: change => changes.push(change),
    requestFrame: fn => setTimeout(fn, 16), cancelFrame: clearTimeout,
  });
  const event = (id, x, y) => ({ pointerId: id, clientX: x, clientY: y, buttons: 1 });
  handlers.down(null, event(1, 10, 10));
  handlers.move(null, event(1, 50, 60));
  handlers.move(null, { ...event(1, 60, 70), shiftKey: true });
  handlers.down(null, event(2, 160, 70));
  handlers.move(null, event(2, 260, 70));
  t.mock.timers.tick(16);
  assert.equal(changes.length, 1);
  const { camera, preview } = changes[0];
  assert.ok(preview && camera.yaw < 0 && camera.pitch > 0 && camera.panX < 0);
  assert.equal(camera.zoom, 0.5);
  handlers.pointercancel(event(2, 0, 0));
  handlers.up(null, event(1, 0, 0));
  assert.equal(canvas.style.cursor, 'grab');
  t.mock.timers.tick(150);
  assert.deepEqual(changes.at(-1), { camera, preview: false });
  handlers.wheel(120, null, { deltaMode: 0 });
  handlers.Home();
  t.mock.timers.tick(200);
  assert.equal(changes.length, 3);
  assert.deepEqual(changes.at(-1), { camera: {}, preview: false });
});
