import { layout } from './scene.js';
import { clamp } from '../lab/display.js';

function project([x, y, z]) {
  return [480 + 13 * (x - z), 226 + 4.6 * (x + z) - 10.9 * y];
}

// A small bilinearly filtered lightmap per face. Allocate textures only on reset.
function surface({ start, point, w, h }) {
  const canvas = document.createElement('canvas');
  canvas.width = w;
  canvas.height = h;
  const context = canvas.getContext('2d', { alpha: false });
  const pixels = context.createImageData(w, h);
  const [x, y] = project(point(0, 0)),
    [u, v] = project(point(1, 0)),
    [a, b] = project(point(0, 1));
  return (ctx, d, mode, strength) => {
    const rgb = pixels.data;
    for (let i = 0, p = start; i < rgb.length; i += 4, p += 16) {
      for (let c = 0; c < 3; c++) {
        const direct = mode === 2 ? 0 : d[p + 10 + c] + 0.12 * d[p + 6 + c];
        const indirect = mode === 1 ? 0 : d[p + 13 + c] * strength * d[p + 6 + c];
        const light = direct + indirect;
        rgb[i + c] = 255 * Math.sqrt(light / (0.42 + light));
      }
      rgb[i + 3] = 255;
    }
    context.putImageData(pixels, 0, 0);
    ctx.save();
    ctx.transform((u - x) / w, (v - y) / w, (a - x) / h, (b - y) / h, x, y);
    ctx.drawImage(canvas, 0, 0);
    ctx.restore();
  };
}

// Inspect the actual CPU volume at a horizontal slice through the room.
// Octree tint encodes empty branch depth. SDF tint distinguishes solid cells.
function slice(ctx, id, d, y) {
  const base = d[4],
    n = id === 'example-probe-gi' ? 8 : 32,
    tile = 128 / n;
  ctx.save();
  ctx.translate(26, 385);
  ctx.fillStyle = '#fff';
  ctx.beginPath();
  ctx.roundRect(-7, -7, 142, 142, 10);
  ctx.fill();
  for (let z = 0; z < n; z++)
    for (let x = 0; x < n; x++) {
      let q = 0,
        color = '#253648';
      if (id === 'example-svogi') {
        let branch = base;
        for (let i = 4; i >= 0; i--) {
          branch = d[branch + ((x >> i) & 1) + 2 * ((y >> i) & 1) + 4 * ((z >> i) & 1)];
          if (!branch) {
            color = ['#96b8b3', '#749a99', '#547778', '#355059', '#253648'][i];
            break;
          }
          if (!i) q = branch + 10;
        }
      } else if (id === 'example-sdfgi') {
        const distance = d[base + 2 * (x + 32 * y + 1024 * z)];
        color = distance < 0 ? '#eb9677' : 'hsl(173 30% ' + Math.max(17, 92 - 8 * distance) + '%)';
      } else if (id === 'example-vxgi') {
        if (x >= 8 && x < 24 && z >= 8 && z < 24 && y < 16)
          q = base + 4096 + 4 * (x - 8 + 16 * y + 256 * (z - 8));
        else q = base + 22820 + 4096 + 4 * ((x >> 1) + 16 * (y >> 1) + 256 * (z >> 1));
        if (!d[q + 3]) q = 0;
      } else {
        q = base + 18 * (x + 8 * (y >> 2) + 64 * z) + 6;
      }
      if (q)
        color =
          'rgb(' +
          (50 + 195 * Math.sqrt(d[q])) +
          ' ' +
          (50 + 195 * Math.sqrt(d[q + 1])) +
          ' ' +
          (50 + 195 * Math.sqrt(d[q + 2])) +
          ')';
      ctx.fillStyle = color;
      const pad = n === 8 ? 1 : 0;
      ctx.fillRect(x * tile + pad, z * tile + pad, tile - 2 * pad, tile - 2 * pad);
    }
  ctx.strokeStyle = '#fff9b2';
  ctx.beginPath();
  ctx.arc(4 * d[0], 4 * d[2], 4, 0, Math.PI * 2);
  ctx.stroke();
  ctx.restore();
}

export function roomView({ ctx, data, slider, select }, id) {
  let height, surfaces, mode, strength, offsetX, offsetY;
  slider('Light height', 14, 21, 0.5, 17, (v) => (data()[1] = v));
  slider('Bounce strength', 0, 4, 0.1, 1.5, (v) => (strength = v));
  slider('Slice height', 0, 17, 1, 4, (v) => (height = v));
  select('Lighting', ['Combined', 'Direct only', 'Indirect only'], (v) => (mode = v));
  return {
    dragHint: 'Move light',
    reset(d, n) {
      surfaces = layout(n)
        .faces.filter((f) => f.sign > 0)
        .map(surface);
    },
    pointer(x, y, start) {
      const d = data();
      const u = (x * 960 - 480) / 13,
        v = (y * 540 - 226 + 10.9 * d[1]) / 4.6;
      if (start) {
        offsetX = d[0] - (u + v) / 2;
        offsetY = d[2] - (v - u) / 2;
      }
      d[0] = clamp(offsetX + (u + v) / 2, 1, 31);
      d[2] = clamp(offsetY + (v - u) / 2, 1, 31);
    },
    status(panel, d) {
      if (d.length > d[5]) panel.setValue('Ray cache', ((d.length - d[5]) / 128).toFixed(1) + ' KiB');
      panel.setValue('Surface samples', d[3]);
      panel.setValue('Volume data', ((d[5] - d[4]) / 128).toFixed(1) + ' KiB');
    },
    draw(d) {
      ctx.fillStyle = '#f6f3eb';
      ctx.fillRect(0, 0, 960, 540);
      for (const draw of surfaces) draw(ctx, d, mode, strength);
      slice(ctx, id, d, height);
      const [x, y] = project(d);
      const glow = ctx.createRadialGradient(x, y, 4, x, y, 58);
      glow.addColorStop(0, '#fffce5');
      glow.addColorStop(0.3, '#fff1b473');
      glow.addColorStop(1, '#fff1b400');
      ctx.fillStyle = glow;
      ctx.fillRect(x - 58, y - 58, 116, 116);
      ctx.beginPath();
      ctx.arc(x, y, 10, 0, 2 * Math.PI);
      ctx.fillStyle = '#fffdeb';
      ctx.fill();
      ctx.strokeStyle = '#b38a4777';
      ctx.stroke();
    },
  };
}
