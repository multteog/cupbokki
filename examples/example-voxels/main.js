import { show } from '../engine/lab/display.js';
import { sceneDefinition } from './scene.js';
function setup({ ctx, canvas, slider, data, select }) {
  let brush = 1,
    scale = 1;
  slider('Elevation', 0.25, 1.5, 0.01, 1, (v) => (data()[2] = scale = v));
  select('Brush', ['Raise', 'Lower'], (v) => (brush = v ? -1 : 1));
  return {
    dragHint: 'Sculpt terrain',
    reset(d) {
      canvas.width = 900;
      canvas.height = 660;
      d[2] = scale;
    },
    status(p, d) {
      p.setValue('Faces', d[3]);
    },
    pointer(x, y) {
      const d = data(),
        w = d[0];
      let best = Infinity,
        at = 0;
      for (let i = 0; i < w * w; i++) {
        const a = i % w,
          b = Math.floor(i / w),
          dist =
            (450 + (390 * (a - b)) / w - x * 900) ** 2 +
            (180 + ((a + b + 1) * 195) / w - (d[8 + i] * d[2] * 390) / w - y * 660) ** 2;
        if (dist < best) {
          best = dist;
          at = i;
        }
      }
      for (let i = 0; i < w * w; i++)
        if (((i % w) - (at % w)) ** 2 + (Math.floor(i / w) - Math.floor(at / w)) ** 2 < 6)
          d[8 + i] = Math.max(0, Math.min(w / 4, d[8 + i] + brush * 0.65));
    },
    draw(d, n) {
      ctx.fillStyle = '#f5f6fb';
      ctx.fillRect(0, 0, 900, 660);
      const w = d[0],
        s = 390 / w,
        start = 8 + w * w + n;
      const palettes = [
        ['#70a8ce', '#9acbe2', '#b7e0ef'],
        ['#d29473', '#eab995', '#f8deb4'],
        ['#53978b', '#76bc9d', '#a3dabb'],
        ['#869ab7', '#a6b8d5', '#e2e9fa'],
      ];
      for (let j = 0; j < d[3]; j++) {
        let f = d[start + j],
          k = f % 8;
        if (k >= 3) continue;
        let i = f >> 3,
          a = i % w,
          b = Math.floor(i / w) % w,
          h = Math.floor(i / (w * w)) + 1;
        let x = 450 + (a - b) * s,
          y = 180 + ((a + b) * s) / 2 - h * s;
        ctx.fillStyle = palettes[h <= w * 0.075 ? 0 : h <= w * 0.1 ? 1 : h <= w * 0.18 ? 2 : 3][k];
        ctx.beginPath();
        if (k === 2) {
          ctx.moveTo(x, y);
          ctx.lineTo(x + s, y + s / 2);
          ctx.lineTo(x, y + s);
          ctx.lineTo(x - s, y + s / 2);
        } else {
          let q = k ? -s : s;
          ctx.moveTo(x, y + s);
          ctx.lineTo(x + q, y + s / 2);
          ctx.lineTo(x + q, y + s * 1.5);
          ctx.lineTo(x, y + s * 2);
        }
        ctx.closePath();
        ctx.strokeStyle = ctx.fillStyle;
        ctx.lineWidth = 0.8;
        ctx.stroke();
        ctx.fill();
      }
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
