import { show } from '../engine/lab/display.js';
import { sceneDefinition } from './scene.js';
function setup({ ctx, data, count, getConfiguration, slider, t }) {
  let order = 0;
  function fill() {
    let d = data(),
      n = count();
    let seed = getConfiguration().seed;
    for (let i = 0; i < n; i++) {
      seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
      d[i + 4] =
        seed * (1 - Math.abs(order)) + 4294967295 * (order > 0 ? i / n : 1 - i / n) * Math.abs(order);
    }
  }

  slider('Order', -1, 1, 0.01, 0, (v) => {
    order = v;
    fill();
  });
  return {
    dragHint: 'Edit upper bars',
    reset: fill,
    pointer(x, y) {
      let d = data(),
        n = count(),
        i = Math.min(n - 1, Math.floor(x * n));
      d.fill(
        Math.max(0, Math.min(1, (244 - y * 540) / 185)) * 4294967295,
        4 + i,
        4 + Math.min(n, i + (n >> 6)),
      );
    },
    draw(d, n) {
      ctx.fillStyle = '#f5f6fb';
      ctx.fillRect(0, 0, 960, 540);
      ctx.font = '18px system-ui';
      for (let j = 0; j < 2; j++) {
        ctx.fillStyle = '#344767';
        ctx.fillText(t(j ? 'Sorted' : 'Input'), 28, 42 + j * 253);
        for (let i = 0; i < 224; i++) {
          let h = (185 * d[(j ? d[1] : 4) + Math.floor((i * n) / 224)]) / 4294967295;
          ctx.fillStyle = j ? '#52b6ae' : '#879acf';
          ctx.fillRect(28 + i * 4, 244 + j * 253 - h, 3, h + 1);
        }
      }
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
