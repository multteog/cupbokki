import { chromium } from 'playwright';
import fs from 'node:fs';
import { resolve, sep } from 'node:path';
const root = resolve('examples');
import assert from 'node:assert/strict';
const browser = await chromium.launch();
try {
  const page = await browser.newPage({ viewport: { width: 960, height: 540 } });
  await page.route('http://local/**', (route) => {
    const path = decodeURIComponent(new URL(route.request().url()).pathname);
    const file = resolve(root, '.' + path);
    if (!file.startsWith(root + sep)) return route.abort();
    if (!fs.existsSync(file) || !fs.statSync(file).isFile()) return route.fulfill({ status: 404, body: '' });
    return route.fulfill({ path: file });
  });
  const errors = [];
  page.on('pageerror', (e) => {
    console.log(e.message);
    errors.push(e.message);
  });
  await page.goto('http://local/index.html');
  console.log('Chromium', browser.version(), 'motion and drawing, median and p95 in ms');
  for (const id of ['vxgi', 'svogi', 'sdfgi', 'probe-gi']) {
    console.log(
      id,
      await page.evaluate(async (id) => {
        const { roomView } = await import('/engine/lighting/view.js');
        const { moveBox } = await import('/engine/lighting/scene.js');
        const { sceneDefinition: scene } = await import('/example-' + id + '/scene.js');
        const { loadWasmModule } = await import('/engine/core/wasm_loader.js');
        const backend = scene.createWasmBackend(await loadWasmModule('/example-' + id + '/scene.wasm'));
        backend.initialize({ count: 32, seed: 1 });
        const canvas = document.createElement('canvas');
        canvas.width = 960;
        canvas.height = 540;
        const ctx = canvas.getContext('2d', { alpha: false });
        const d = backend.buffers.data;
        const view = roomView(
          { ctx, canvas, data: () => d, slider: (l, a, b, c, v, fn) => fn(v), select: (l, a, fn) => fn(0) },
          'example-' + id,
        );
        view.reset(d, 32);
        backend.step();
        const timings = [];
        for (let i = 0; i < 75; i++) {
          const start = performance.now();
          moveBox(d, 2, 12 + 5 * Math.sin(0.21 * i), 20 + 2 * Math.cos(0.21 * i));
          backend.step();
          view.draw(d);
          ctx.getImageData(0, 0, 1, 1);
          if (i >= 15) timings.push(performance.now() - start);
        }
        timings.sort((a, b) => a - b);
        return [(timings[29] + timings[30]) / 2, timings[56]];
      }, id),
    );
  }
  // Verify visible updates before release, while the pointer is held.
  for (const id of ['vxgi', 'svogi', 'sdfgi', 'probe-gi']) {
    await page.goto('http://local/example-' + id + '/index.html?lang=ko');
    await page.waitForFunction(() => document.body.innerText.includes('단면 높이'));
    await page.keyboard.press('h');
    const frame = () => page.locator('canvas.scene').evaluate((c) => c.toDataURL());
    for (const [x, y, dx, dy] of [
      [440, 250, -65, 20],
      [635, 331, 45, 10],
      [383, 395, 38, 25],
      [567, 154, 70, 4],
      [806, 400, 95, 70],
    ]) {
      const before = await frame();
      await page.mouse.move(x, y);
      await page.mouse.down();
      await page.mouse.move(x + dx, y + dy, { steps: 4 });
      await page.waitForFunction(
        (before) => document.querySelector('canvas.scene').toDataURL() !== before,
        before,
        { timeout: 5000 },
      );
      await page.mouse.up();
    }
    const moved = await frame();
    await page.keyboard.press('b');
    await page.waitForTimeout(150);
    assert.ok(moved === (await frame()), 'backend switch ' + id);
    await page.mouse.wheel(0, 240);
    await page.waitForFunction(
      (before) => document.querySelector('canvas.scene').toDataURL() !== before,
      moved,
      { timeout: 5000 },
    );
    assert.deepEqual(errors, []);
  }
} finally {
  await browser.close();
}
