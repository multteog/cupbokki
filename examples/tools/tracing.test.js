import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { BackendSwitcher, createConfiguration } from '../engine/core/backend.js';
import { initialObjects, pointerRay, pickObject, dragObject } from '../engine/tracing/objects.js';
import { attachCamera, viewParameters } from '../engine/tracing/camera.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';
import { sceneDefinition as path } from '../example-pathtracing/scene.js';

for (const preview of [false, true]) {
  const scene = { ...path, configuration: { preview } };
  test(scene.name + (preview ? ' preview' : '') + ' preserves accumulated light and RNG across backend switches', async () => {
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

for (const preview of [false, true]) {
  const scene = { ...path, configuration: { preview } };
  test(scene.name + (preview ? ' preview' : '') + ' updates the view, clears old light and restores selected resolution', async () => {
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
  const images = [false, true].map(preview => {
    const scene = { ...path, configuration: { preview } };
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
    getBoundingClientRect: () => ({ left: 0, top: 0, width: 960, height: 540 }),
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
  const panel = { addButton(label, fn) { handlers[label] = fn; } };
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
  assert.deepEqual(changes.at(-1), { camera, objects: initialObjects, preview: false });
  handlers.wheel(120, null, { deltaMode: 0 });
  handlers.Home();
  t.mock.timers.tick(200);
  assert.equal(changes.length, 3);
  assert.deepEqual(changes.at(-1), { camera: {}, objects: initialObjects, preview: false });

  // Verify two distinct frames while the mouse is still held down.
  for (const [index, x, y] of [[0, 278, 255], [5, 146, 60]]) {
    handlers.down(null, event(1, x, y));
    assert.equal(canvas.style.cursor, 'move');
    handlers.move(null, event(1, x + 30, y));
    t.mock.timers.tick(16);
    const first = changes.at(-1);
    handlers.move(null, event(1, x + 60, y));
    t.mock.timers.tick(16);
    const second = changes.at(-1);
    assert.ok(first.preview && second.preview);
    assert.ok(second.objects[index][0] > first.objects[index][0]);
    assert.deepEqual(second.camera, {});
    handlers.up(null, event(1, x + 60, y));
    t.mock.timers.tick(150);
    assert.equal(changes.at(-1).preview, false);
    handlers.Home();
    assert.deepEqual(changes.at(-1).objects, second.objects);
    handlers['Reset scene']();
    assert.deepEqual(changes.at(-1).objects, initialObjects);
  }
});

test('picking accounts for letterboxing, camera transforms and occlusion', () => {
  const canvas = { getBoundingClientRect: () => ({ left: 50, top: 20, width: 960, height: 740 }) };
  const view = viewParameters({ yaw: 0.7, pitch: 0.4, zoom: 0.8, panX: 0.15 });
  const ray = pointerRay(canvas, view, { clientX: 490, clientY: 370 });
  const ball = depth => [...ray.eye.map((v, i) => v + depth * ray.direction[i]), 0.4];
  const balls = [ball(6), ball(4)];
  const pick = pickObject(balls, ray);
  assert.equal(pick.index, 1);
  const moved = dragObject(balls, pick, pointerRay(canvas, view, { clientX: 550, clientY: 350 }));
  assert.deepEqual(moved[0], balls[0]);
  assert.notDeepEqual(moved[1], balls[1]);
  assert.equal(pickObject(balls, pointerRay(canvas, view, { clientX: 490, clientY: 40 })), null);
});

for (const preview of [false, true]) {
  const scene = { ...path, configuration: { preview } };
  test(scene.name + (preview ? ' preview' : '') + ' updates reflected objects and floor lighting in both engines', async () => {
    const wasm = scene.createWasmBackend(await loadWasmModule(
      readFileSync(new URL('../' + scene.name + '/scene.wasm', import.meta.url))));
    const js = scene.createJsBackend();
    const render = objects => {
      const config = createConfiguration(scene, { count: 9216, objects });
      for (const backend of [js, wasm]) {
        backend.initialize(config);
        for (let i = 0; i < 4; i++) { backend.step(); }
      }
      assert.deepEqual(wasm.buffers.pixels, js.buffers.pixels);
      return wasm.buffers.pixels.slice();
    };
    const original = render(initialObjects);
    const changed = (image, x0, y0, size) => {
      let count = 0;
      for (let y = y0; y < y0 + size; y++) {
        for (let x = x0; x < x0 + size; x++) {
          const i = (y * 128 + x) * 3;
          if (Math.abs(image[i] - original[i]) > 0.3) { count++; }
        }
      }
      return count;
    };
    const moved = initialObjects.slice();
    moved[3] = [-1.3, 0.43, 1.45, 0.43];
    const sphere = render(moved);
    const lit = initialObjects.slice();
    lit[5] = [1.78, 2.34, 1.48, 0.17];
    const light = render(lit);
    // Within the mirror silhouette, then on the ground below it.
    for (const image of [sphere, light]) {
      assert.ok(changed(image, 63, 24, 18) > 8);
      assert.ok(changed(image, 70, 54, 15) > 8);
    }
  });
}
