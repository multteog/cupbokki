import { show, clamp } from '../engine/lab/display.js';
import { sceneDefinition } from './scene.js';

function setup({ ctx, canvas, data, slider }) {
  let angle = 0,
    column,
    frame;
  slider('Buoyancy', 0, 0.12, 0.005, 0.04, (v) => (data()[4] = v));
  slider('Persistence', 0.9, 0.999, 0.001, 0.98, (v) => (data()[5] = v));
  slider('View angle', -3.14, 3.14, 0.01, 0, (v) => (angle = v));
  return {
    dragHint: 'Move smoke source',
    reset(d) {
      canvas.width = canvas.height = 320;
      column = new Float32Array(d[0] * d[0]);
      frame = ctx.createImageData(320, 320);
    },
    pointer(x, y) {
      let a = (x - 0.5) * 0.8;
      data().set(
        [0.5 + a * Math.cos(angle), Math.max(0.12, Math.min(0.85, y)), 0.5 + a * Math.sin(angle)],
        1,
      );
    },
    draw(d, n) {
      // Integrate density along the view ray first. Interpolate the small projection once per pixel.
      const w = d[0],
        c = Math.cos(angle),
        b = Math.sin(angle);
      column.fill(0);
      for (let i = 0; i < n; i++) {
        const x = (i % w) - w / 2,
          y = Math.floor(i / w) % w,
          z = Math.floor(i / (w * w)) - w / 2;
        const u = w / 2 + x * c + z * b;
        if (u < 0 || u >= w - 1) continue;
        const k = Math.floor(u),
          j = y * w + k,
          f = u - k;
        column[j] += (1 - f) * d[8 + 4 * i];
        column[j + 1] += f * d[8 + 4 * i];
      }
      for (let y = 0; y < 320; y++) {
        const v = (y * (w - 1)) / 320,
          t = Math.floor(v),
          fy = v - t;
        for (let x = 0; x < 320; x++) {
          const u = (x * (w - 1)) / 320,
            j = t * w + Math.floor(u),
            fx = u - Math.floor(u);
          const a = column[j] * (1 - fx) + column[j + 1] * fx;
          const h = column[j + w] * (1 - fx) + column[j + w + 1] * fx;
          const density = 1 - Math.exp((-8 * ((1 - fy) * a + fy * h)) / w);
          const k = (y * 320 + x) * 4;
          frame.data[k] = 242 - 180 * density;
          frame.data[k + 1] = 245 - (140 - (100 * y) / 320) * density;
          frame.data[k + 2] = 253 - (35 + (50 * y) / 320) * density;
          frame.data[k + 3] = 255;
        }
      }
      ctx.putImageData(frame, 0, 0);
      ctx.fillStyle = '#ef996d';
      ctx.beginPath();
      ctx.arc(
        (320 * clamp(0.5 + (d[1] - 0.5) * c + (d[3] - 0.5) * b) * w) / (w - 1),
        (320 * d[2] * w) / (w - 1),
        4.5,
        0,
        7,
      );
      ctx.fill();
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
