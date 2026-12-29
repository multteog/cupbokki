import { show, clamp } from '../engine/lab/display.js';
import { sceneDefinition } from './scene.js';

const palette = ['#92c4b5', '#e5a58e', '#9caed4', '#d1b4d3', '#e9c37e'];
const corners = [
  [-1, -1],
  [1, -1],
  [1, 1],
  [-1, 1],
];
function setup({ ctx, data, slider, select, t }) {
  let angle = 0.32,
    start,
    offset,
    side;
  const faces = [];
  function turn(value) {
    angle = value;
    data()[2] = Math.sin(angle);
    data()[3] = Math.cos(angle);
  }
  slider('Field of view', 35, 110, 1, 72, (v) => (data()[4] = Math.tan((v * Math.PI) / 360)));
  slider('View distance', 5, 100, 1, 40, (v) => (data()[5] = (side * v) / 20));
  for (const [i, key] of ['Frustum', 'Occlusion', 'Backface'].entries()) {
    select(key, ['Enabled', 'Disabled'], (v) => (data()[6 + i] = 1 - v));
  }

  function map(d) {
    const size = 258,
      scale = 240 / (side * 5 + 4);
    ctx.save();
    ctx.translate(681, 20);
    ctx.fillStyle = '#fffefa';
    ctx.beginPath();
    ctx.roundRect(0, 0, size, size, 16);
    ctx.fill();
    ctx.clip();
    ctx.translate(size / 2, size / 2);
    const eye = -d[1] * scale;
    ctx.save();
    ctx.translate(0, eye);
    ctx.rotate(angle);
    const far = d[5] * scale;
    ctx.fillStyle = '#ffedac';
    ctx.beginPath();
    ctx.moveTo(0, 0);
    ctx.lineTo(-far * d[4], -far);
    ctx.lineTo(far * d[4], -far);
    ctx.fill();
    ctx.restore();
    for (let p = 528; p < d.length; p += 8) {
      const r = Math.max(0.6, d[p + 2] * scale);
      ctx.fillStyle = ['#dce1e5', '#157866', '#dd795a'][d[p + 7]];
      ctx.fillRect(d[p] * scale - r, -d[p + 1] * scale - r, 2 * r, 2 * r);
    }
    ctx.translate(0, eye);
    ctx.rotate(angle);
    ctx.fillStyle = '#253956';
    ctx.beginPath();
    ctx.moveTo(0, -8);
    ctx.lineTo(-5, 4);
    ctx.lineTo(5, 4);
    ctx.fill();
    ctx.restore();
    ctx.font = '600 13px system-ui';
    ctx.fillStyle = '#fffefa';
    ctx.beginPath();
    ctx.roundRect(681, 285, 258, 32, 12);
    ctx.fill();
    for (const [i, key] of ['Visible', 'Hidden', 'Outside'].entries()) {
      ctx.fillStyle = ['#157866', '#bd5537', '#687481'][i];
      ctx.fillText(t(key), 693 + i * 82, 306, 77);
    }
  }

  return {
    dragHint: 'Turn and move',
    reset(d, n) {
      side = Math.sqrt(n);
      turn(angle);
    },
    pointer(x, y, first) {
      if (first) {
        start = angle - x * 5;
        offset = data()[1] + y * side * 3;
      }
      turn(start + x * 5);
      data()[1] = clamp(offset - y * side * 3, -side * 2.2, side * 2.2);
    },
    status(panel, d, n) {
      panel.setValue('Visible', n - d[9] - d[10]);
      panel.setValue('Outside', d[9]);
      panel.setValue('Hidden', d[10]);
      panel.setValue('Submitted walls', d[11]);
    },
    draw(d) {
      const sky = ctx.createLinearGradient(0, 0, 0, 540);
      for (const [y, c] of [
        [0, '#bdd7ed'],
        [0.5, '#fff4dc'],
        [0.501, '#f2e9d9'],
        [1, '#ddd9d1'],
      ])
        sky.addColorStop(y, c);
      ctx.fillStyle = sky;
      ctx.fillRect(0, 0, 960, 540);
      const focal = 480 / d[4];
      faces.length = 0;
      for (let p = 528; p < d.length; p += 8) {
        if (d[p + 7] !== 1) continue;
        const r = d[p + 2],
          x = d[p] - d[0],
          z = d[p + 1] - d[1];
        for (let j = 0; j < 4; j++) {
          if (!(d[p + 6] & (1 << j))) continue;
          const a = corners[j],
            b = corners[(j + 1) % 4];
          let u = (x + a[0] * r) * d[3] - (z + a[1] * r) * d[2],
            v = (x + b[0] * r) * d[3] - (z + b[1] * r) * d[2];
          let l = (x + a[0] * r) * d[2] + (z + a[1] * r) * d[3],
            h = (x + b[0] * r) * d[2] + (z + b[1] * r) * d[3];
          if (Math.max(l, h) <= 0.1 || Math.min(l, h) > d[5]) continue;
          if (l < 0.1) {
            u += ((v - u) * (0.1 - l)) / (h - l);
            l = 0.1;
          }
          if (h < 0.1) {
            v += ((u - v) * (0.1 - h)) / (l - h);
            h = 0.1;
          }
          if (l > d[5]) {
            u += ((v - u) * (d[5] - l)) / (h - l);
            l = d[5];
          }
          if (h > d[5]) {
            v += ((u - v) * (d[5] - h)) / (l - h);
            h = d[5];
          }
          faces.push({
            depth: (l + h) / 2,
            a: 480 + (focal * u) / l,
            b: 480 + (focal * v) / h,
            left: (2 * focal) / l,
            right: (2 * focal) / h,
            j,
            p,
          });
        }
      }
      faces.sort((a, b) => b.depth - a.depth);
      for (const f of faces) {
        ctx.beginPath();
        ctx.moveTo(f.a, 270 - f.left);
        ctx.lineTo(f.b, 270 - f.right);
        ctx.lineTo(f.b, 270 + f.right);
        ctx.lineTo(f.a, 270 + f.left);
        ctx.closePath();
        ctx.fillStyle = palette[(f.p / 8) % 5];
        ctx.fill();
        ctx.fillStyle = f.j % 2 ? '#35506a32' : '#ffffff20';
        ctx.fill();
        ctx.fillStyle = 'rgba(243,248,255,' + Math.min(0.85, f.depth / 90) + ')';
        ctx.fill();
        ctx.strokeStyle = '#ffffff50';
        ctx.stroke();
      }
      map(d);
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
