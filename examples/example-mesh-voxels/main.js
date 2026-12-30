import { show, clamp } from '../engine/lab/display.js';
import { sceneDefinition, start } from './scene.js';

function view({ ctx, data, count, panel, slider, t }) {
  let layer, grab, worker, rows, message;
  const frame = ctx.createImageData(960, 540),
    pixels = new Uint32Array(frame.data.buffer);
  const depth = new Int16Array(128 * 128);
  const palette = new Uint32Array(128 * 128);
  for (let t = 0; t < 128; t++)
    for (let l = 0; l < 128; l++) {
      const mix = t / 127,
        scale = 0.47 + l / 149;
      const base = [
        75 + 170 * mix,
        181 - 34 * mix + 47 * Math.sin(mix * Math.PI),
        192 - 65 * mix + 23 * Math.sin(mix * Math.PI),
      ];
      palette[t * 128 + l] = base.reduce(
        (v, x, j) => v | (Math.min(255, Math.round(x * scale)) << (8 * j)),
        0xff000000,
      );
    }
  const chart = new Uint8Array(128 * 128);
  const compare = panel.addButton('Compare three engines', () => {
    worker?.terminate();
    compare.disabled = true;
    message = t('Measuring…');
    rows = null;
    worker = new Worker(new URL('./worker.js', import.meta.url), { type: 'module' });
    const finish = ({ rows: result, error }) => {
      rows = result;
      message = error || '';
      compare.disabled = false;
      worker.terminate();
    };
    worker.onmessage = (e) => finish(e.data);
    worker.onerror = (e) => finish({ error: e.message });
    worker.postMessage(count());
  });
  slider('Rotation', 0, 30, 1, 9, (v) => (data()[8] = v));
  slider('Tilt', -75, 75, 1, 12, (v) => (data()[9] = Math.round((v * 8192) / 360)));
  slider('Depth slice', 0, 127, 1, 64, (v) => (layer = v));
  function label(text, x, y, size = 15, color = '#364855', weight = 500) {
    ctx.fillStyle = color;
    ctx.font = weight + ' ' + size + 'px system-ui';
    ctx.fillText(text, x, y, 255);
  }
  return {
    dragHint: 'Move mesh',
    reset() {
      worker?.terminate();
      compare.disabled = false;
      rows = null;
      message = t('Compare three engines');
    },
    pointer(x, y, first) {
      const d = data();
      if (first) grab = [d[2] - x * 960 * 8, d[3] + y * 540 * 8];
      d[2] = Math.round(clamp(grab[0] + x * 960 * 8, 1152, 2944));
      d[3] = Math.round(clamp(grab[1] - y * 540 * 8, 1152, 2944));
    },
    status(panel, d) {
      panel.setValue('Occupied cells', d[6].toLocaleString());
    },
    draw(d, n) {
      pixels.fill(0xfff5f8fa);
      chart.fill(0);
      depth.fill(-1);
      // Orthographic depth and the selected layer use the actual occupancy bits.
      for (let k = 16; k < start; k++) {
        let word = d[k];
        const z = (k - 16) >> 9,
          y = ((k - 16) >> 2) & 127;
        while (word) {
          const bit = 31 - Math.clz32(word & -word),
            x = ((k & 3) << 5) + bit;
          word &= word - 1;
          const id = y * 128 + x;
          chart[id] |= z === layer ? 3 : 1;
          depth[id] = z;
        }
      }
      for (let i = 0; i < depth.length; i++) {
        const z = depth[i];
        if (z < 0) continue;
        const x = i & 127,
          y = i >> 7;
        let a = 0,
          b = 0,
          occlusion = 0;
        for (let r = 1; r <= 3; r++) {
          const left = x >= r ? depth[i - r] : -1,
            right = x + r < 128 ? depth[i + r] : -1;
          const top = y + r < 128 ? depth[i + 128 * r] : -1,
            bottom = y >= r ? depth[i - 128 * r] : -1;
          a += clamp(right - z, -5, 5) - clamp(left - z, -5, 5);
          b += clamp(top - z, -5, 5) - clamp(bottom - z, -5, 5);
          occlusion += Math.min(8, Math.max(0, left - z, right - z, top - z, bottom - z));
        }
        const diffuse = (0.45 * a - 0.55 * b + 8.5) / Math.sqrt(a * a + b * b + 144);
        const l = clamp(Math.round(45 + 66 * diffuse - 1.1 * occlusion), 8, 120);
        const shade = 128 * clamp(Math.round(0.96 * y + 0.9 * z - 56), 0, 127);
        const face = z === layer ? 0xff76dffa : palette[shade + l];
        let p = (522 - 4 * y) * 960 + 70 + 4 * x;
        for (let j = 0; j < 4; j++) {
          const c = j === 0 && z !== layer ? palette[shade + l + 5] : face;
          pixels[p] = pixels[p + 1] = pixels[p + 2] = c;
          pixels[p + 3] = z === layer ? face : palette[shade + l - 6];
          p += 960;
        }
      }
      ctx.putImageData(frame, 0, 0);
      ctx.fillStyle = '#ffffff';
      ctx.beginPath();
      ctx.roundRect(640, 20, 300, 500, 18);
      ctx.fill();
      label(t('Depth slice') + '   ' + layer + ' / 127', 666, 56, 16, '#233c42', 650);
      for (let i = 0; i < chart.length; i++)
        if (chart[i]) {
          ctx.fillStyle = chart[i] === 3 ? '#cf773b' : '#dfebea';
          ctx.fillRect(662 + 2 * (i & 127), 65 + 2 * (127 - (i >> 7)), 2, 2);
        }
      label(n.toLocaleString() + ' ' + t('triangles'), 666, 339, 19, '#233c42', 650);
      label('128³   ·   ' + d[6].toLocaleString() + ' ' + t('Occupied cells'), 666, 364, 14);
      label(t('Input rate') + '    ·    ms    /    GB/s', 666, 401, 14, '#426960', 650);
      if (rows)
        rows.forEach(({ name, ms, gbps }, i) => {
          label(name, 666, 430 + i * 28);
          label(ms.toFixed(2) + '   /   ' + gbps.toFixed(2), 798, 430 + i * 28);
        });
      else label(message, 666, 446, 15, '#617481');
    },
  };
}
show(sceneDefinition, import.meta.url, view);
