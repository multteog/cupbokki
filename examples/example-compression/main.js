import { show } from '../engine/lab/display.js';
import { sceneDefinition } from './scene.js';
function setup({ ctx, data, count, getConfiguration, slider, t }) {
  let size = 32,
    noise = 0;
  function pattern() {
    let n = count(),
      d = data();
    let seed = getConfiguration().seed;
    for (let i = 0; i < n; i++) {
      seed = (Math.imul(1664525, seed) + 1013904223) >>> 0;
      d[i + 4] = seed / 4294967296 < noise ? seed & 255 : (Math.floor(i / size) ^ (i >> 10)) & 255;
    }
  }

  slider('Run length', 1, 128, 1, 32, (v) => {
    size = v;
    pattern();
  });
  slider('Noise', 0, 1, 0.01, 0, (v) => {
    noise = v;
    pattern();
  });
  return {
    dragHint: 'Paint input bytes',
    reset: pattern,
    status(panel, d, n) {
      panel.setValue('Encoded', d[1] + ' B · ' + ((100 * d[1]) / n).toFixed(1) + '%');
    },
    pointer(x, y) {
      let i = Math.min(
        2047,
        Math.min(127, Math.floor((x * 960 - 28) / 7)) + 128 * Math.min(15, Math.floor((y * 540 - 55) / 7)),
      );
      if (i < 0 || y * 540 > 167 || x * 960 < 28) return;
      data().fill(255, 4 + i, 4 + Math.min(count(), i + 48));
    },
    draw(d, n) {
      ctx.fillStyle = '#f5f6fb';
      ctx.fillRect(0, 0, 960, 540);
      ctx.font = '18px system-ui';
      for (let j = 0; j < 3; j++) {
        let len = [n, d[1], n][j],
          base = [4, 4 + n, 4 + 3 * n][j];
        ctx.fillStyle = '#344767';
        ctx.fillText(t(['Input', 'Encoded', 'Decoded'][j]) + '   ' + len + ' B', 26, 40 + j * 169);
        for (let i = 0; i < Math.min(2048, len); i++) {
          let v = d[base + i];
          ctx.fillStyle = 'hsl(' + (157 + v * 0.5) + ' 51% ' + (50 + v * 0.14) + '%)';
          ctx.fillRect(28 + (i % 128) * 7, 55 + j * 169 + (i >> 7) * 7, 7, 7);
        }
        ctx.fillStyle = '#ec9478';
        ctx.fillRect(28, 171 + j * 169, (448 * len) / n, 5);
      }
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
