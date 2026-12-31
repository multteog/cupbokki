import { show, clamp } from '../engine/lab/display.js';
import { sceneDefinition, materials } from './scene.js';

function setup({ data, count, ctx, canvas, slider, select, panel }) {
  let frame,
    held,
    dirty,
    revision = 0,
    worker,
    pending = false,
    next = 0;
  const live = 'Live JS / Wasm';
  function change() {
    dirty = true;
    revision++;
  }
  function stop() {
    worker?.terminate();
    worker = undefined;
    pending = false;
  }
  function start(enabled) {
    stop();
    panel.setValue(live, '—');
    if (!enabled) return;
    worker = new Worker(new URL('compare.js', import.meta.url), { type: 'module' });
    function fail() {
      stop();
      panel.setValue(live, 'Unavailable');
    }
    worker.onerror = fail;
    worker.onmessage = ({ data: result }) => {
      pending = false;
      if (result.error) return fail();
      // Show the most recent completed pair even during a continuous drag.
      const changing = result.revision !== revision;
      if (changing) next = 0;
      const { js, wasm } = result;
      if (js > 0 && wasm > 0) {
        panel.setValue(
          live,
          (changing ? '≈ ' : '') +
            js.toFixed(1) +
            ' / ' +
            wasm.toFixed(1) +
            ' ms · ' +
            (js / wasm).toFixed(2) +
            '×',
        );
      }
    };
    next = 0;
  }
  select('Live comparison', ['On', 'Off'], (index) => start(index === 0));
  slider('Light angle', -3.14, 3.14, 0.01, -0.644, (v) => {
    data()[5] = Math.sin(v);
    data()[6] = Math.cos(v);
    change();
  });
  function effect(name, index, max, step, value) {
    slider(name, 0, max, step, value, (v) => {
      data()[index] = v;
      change();
    });
  }
  effect('Volumetric fog', 17, 0.5, 0.01, 0.12);
  effect('Mirror bounces', 18, 6, 1, 3);
  effect('Floor SSR', 19, 1, 0.01, 0.48);
  effect('Wax scattering', 20, 4, 0.1, 1.6);

  function resetView() {
    const d = data();
    d.set([0, 1, 0.45, Math.sqrt(1 - 0.45 ** 2)], 1);
    d.set([-0.56, 0], 21);
    change();
  }
  panel.addButton('Reset view', resetView);
  // Intersect a camera ray with the plane through the wax sphere's centre.
  function point(d, x, y) {
    const v = (y - 0.385) / 1.27;
    const depth = (5 * d[3] + 0.24) / Math.max(0.05, d[3] + v * d[4]);
    const side = ((x - 0.5) * depth) / 1.27;
    const along = 5 * d[4] + depth * (v * d[3] - d[4]);
    return [side * d[2] + along * d[1], along * d[2] - side * d[1]];
  }
  return {
    dragHint: 'Coral sphere · orbit background',
    reset(d) {
      canvas.width = canvas.height = d[0];
      frame = ctx.createImageData(d[0], d[0]);
      held = null;
      change();
    },
    pointer(x, y, start) {
      const d = data();
      const [px, pz] = point(d, x, y);
      if (start) {
        const col = Math.min(d[0] - 1, Math.floor(x * d[0]));
        const row = Math.min(d[0] - 1, Math.floor(y * d[0]));
        held = {
          sphere: d[materials(count()) + row * d[0] + col] === 2,
          dx: d[21] - px,
          dz: d[22] - pz,
          x,
          y,
        };
        return;
      }
      if (!held) return;
      if (held.sphere) {
        let x0 = clamp(px + held.dx, -1.6, 1.6);
        let z0 = clamp(pz + held.dz, -1.6, 1.6);
        // Project the centre out of the other spheres on the drag plane.
        const base = materials(count()) - 64;
        for (let j = base + 7; j < base + 28; j += 7) {
          const dx = x0 - d[j],
            dz = z0 - d[j + 2];
          const gap = Math.sqrt((d[base + 3] + d[j + 3]) ** 2 - (d[base + 1] - d[j + 1]) ** 2);
          const distance = Math.hypot(dx, dz);
          if (distance < gap) {
            const angle = Math.atan2(dz, dx);
            x0 = d[j] + gap * Math.cos(angle);
            z0 = d[j + 2] + gap * Math.sin(angle);
          }
        }
        d[21] = x0;
        d[22] = z0;
      } else {
        const yaw = Math.atan2(d[1], d[2]) - (x - held.x) * 5;
        const pitch = clamp(Math.asin(d[3]) + (y - held.y) * 3, 0.16, 1.38);
        d.set([Math.sin(yaw), Math.cos(yaw), Math.sin(pitch), Math.cos(pitch)], 1);
        held.x = x;
        held.y = y;
      }
      change();
    },
    release() {
      held = null;
    },
    draw(d, n, { backend, paused, stepIndex, comparisonPending }) {
      if (dirty && (paused || !stepIndex)) backend.step();
      dirty = false;
      if (worker && !pending && !comparisonPending && performance.now() >= next && !document.hidden) {
        pending = true;
        next = performance.now() + 500;
        worker.postMessage({ count: n, controls: d.slice(0, 23), revision });
      }
      for (let i = 0; i < n; i++) {
        for (let k = 0; k < 3; k++) frame.data[i * 4 + k] = d[32 + 2 * n + i * 3 + k];
        frame.data[i * 4 + 3] = 255;
      }
      ctx.putImageData(frame, 0, 0);
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
