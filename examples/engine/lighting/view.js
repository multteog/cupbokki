import { boxes, layout, moveBox } from './scene.js';
import { texture } from './texture.js';
import { clamp } from '../lab/display.js';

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

export function roomView({ ctx, canvas, data, slider, select }, id) {
  let height, mode, strength, faces, drag;
  let yaw = Math.PI / 4,
    pitch = 0.39,
    zoom = 1;
  const last = new Float64Array(26);
  let dirty = true,
    ready = false;
  const visible = [];
  function scaleForView() {
    const halfHeight = 16 * (Math.sin(yaw) + Math.cos(yaw)) * Math.sin(pitch) + 6.03 * Math.cos(pitch);
    return zoom * Math.min(18, 252 / halfHeight);
  }
  function project(x, y, z) {
    const a = Math.cos(yaw),
      b = Math.sin(yaw),
      scale = scaleForView();
    return [
      480 + scale * ((x - 16) * a - (z - 16) * b),
      275 + scale * (Math.sin(pitch) * ((x - 16) * b + (z - 16) * a) - 0.67 * Math.cos(pitch) * (y - 9)),
    ];
  }
  function groundDelta(x, y) {
    const a = Math.cos(yaw),
      b = Math.sin(yaw),
      scale = scaleForView();
    return [(x * a + (y * b) / Math.sin(pitch)) / scale, (-x * b + (y * a) / Math.sin(pitch)) / scale];
  }
  function pick(x, y) {
    for (let i = visible.length - 1; i >= 0; i--) {
      const {
        object,
        matrix: [a, b, c, e, u, v],
      } = visible[i];
      if (object < 0) continue;
      const det = a * e - b * c;
      const s = ((x - u) * e - (y - v) * c) / det,
        t = ((y - v) * a - (x - u) * b) / det;
      if (s >= 0 && s <= 1 && t >= 0 && t <= 1) return object;
    }
    return -1;
  }
  slider('Light height', 14, 21, 0.5, 17, (v) => (data()[1] = v));
  slider('Bounce strength', 0, 4, 0.1, 1.1, (v) => {
    strength = v;
    dirty = true;
  });
  slider('Slice height', 0, 17, 1, 4, (v) => (height = v));
  select('Lighting', ['Combined', 'Direct only', 'Indirect only'], (v) => {
    mode = v;
    dirty = true;
  });
  canvas.addEventListener(
    'wheel',
    (event) => {
      event.preventDefault();
      zoom = clamp(zoom * Math.exp(-0.001 * event.deltaY), 0.58, 2.4);
    },
    { passive: false },
  );
  canvas.addEventListener('dblclick', () => {
    yaw = Math.PI / 4;
    pitch = 0.39;
    zoom = 1;
  });
  return {
    dragHint: 'Light / boxes · background to orbit · wheel to zoom',
    reset(d, n) {
      faces = layout(n)
        .faces.filter((f) => f.sign > 0)
        .map((f) => ({ ...f, ...texture(f) }));
      visible.length = 0;
      dirty = true;
      ready = false;
      drag = null;
    },
    pointer(u, v, start, event) {
      const x = u * 960,
        y = v * 540,
        d = data();
      if (start) {
        const [lx, ly] = project(d[0], d[1], d[2]);
        const target = event.shiftKey ? -1 : Math.hypot(x - lx, y - ly) < 23 ? -2 : pick(x, y);
        const p = target < 0 ? 0 : 8 + 6 * target;
        drag = { x, y, yaw, pitch, target, left: d[p], front: d[p + 2] };
        return;
      }
      if (!drag) return;
      const sx = x - drag.x,
        sy = y - drag.y;
      const [dx, dz] = groundDelta(sx, sy);
      if (drag.target === -1) {
        yaw = clamp(drag.yaw + sx * 0.004, 0.12, Math.PI / 2 - 0.12);
        pitch = clamp(drag.pitch + sy * 0.003, 0.18, 1.24);
      } else if (drag.target === -2) {
        d[0] = clamp(drag.left + dx, 1, 31);
        d[2] = clamp(drag.front + dz, 1, 31);
      } else moveBox(d, drag.target, drag.left + dx, drag.front + dz);
    },
    release() {
      drag = null;
    },
    status(panel, d) {
      if (d.length > d[5]) {
        const words = id === 'example-vxgi' ? d.length - d[5] : d[3] * 5;
        panel.setValue('Ray cache', (words / 128).toFixed(1) + ' KiB');
      }
      panel.setValue('Surface samples', d[3]);
      panel.setValue('Volume data', ((d[5] - d[4]) / 128).toFixed(1) + ' KiB');
    },
    draw(d) {
      // Wait for the initial lighting step before caching a frame.
      if (!ready) dirty = true;
      for (let i = 0; i < last.length; i++) if (d[i] !== last[i]) dirty = true;
      ctx.fillStyle = '#f6f3eb';
      ctx.fillRect(0, 0, 960, 540);
      visible.length = 0;
      // Nonintersecting footprints can be ordered on their separating axis.
      const remaining = [8, 14, 20],
        order = [2];
      while (remaining.length) {
        // Diagonally opposed footprints have disjoint projections. Only impose
        // an order when one box can be behind the other along this view.
        const index = remaining.findIndex(
          (a) =>
            !remaining.some(
              (b) =>
                a !== b &&
                (d[b + 3] <= d[a] || d[b + 5] <= d[a + 2]) &&
                d[a + 3] > d[b] &&
                d[a + 5] > d[b + 2],
            ),
        );
        order.push(...remaining.splice(index, 1));
      }
      for (const b of order) {
        for (const f of faces) {
          if (f.object !== (b - 8) / 6) continue;
          const dx = b === 2 ? 0 : d[b] - boxes[f.object][0],
            dz = b === 2 ? 0 : d[b + 2] - boxes[f.object][2];
          if (dirty) f.update(d, mode, strength, dx, dz);
          const screen = (u, v) => {
            const [x, y, z] = f.point(u, v);
            return project(x + dx, y, z + dz);
          };
          const [x, y] = screen(0, 0),
            [u, v] = screen(1, 0),
            [a, h] = screen(0, 1);
          f.matrix = [u - x, v - y, a - x, h - y, x, y];
          visible.push(f);
          ctx.save();
          ctx.transform(...f.matrix);
          ctx.drawImage(f.canvas, -0.001, -0.001, 1.002, 1.002);
          ctx.restore();
        }
      }
      last.set(d.subarray(0, 26));
      ready = d[7] === 1;
      dirty = false;
      slice(ctx, id, d, height);
      const [x, y] = project(d[0], d[1], d[2]);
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
