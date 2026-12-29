import { show } from '../engine/lab/display.js';
import { sceneDefinition } from './scene.js';
function setup({ ctx, canvas, slider, data }) {
  let frame;
  slider('Feed', 0.01, 0.08, 0.0005, 0.0545, (v) => (data()[1] = v));
  slider('Decay', 0.04, 0.075, 0.0005, 0.062, (v) => (data()[2] = v));
  return {
    dragHint: 'Add reagent',
    reset(d) {
      canvas.width = canvas.height = d[0];
      frame = ctx.createImageData(d[0], d[0]);
    },
    pointer(x, y) {
      let d = data(),
        w = d[0];
      for (let i = 0; i < w * w; i++)
        if (((i % w) - x * w) ** 2 + (Math.floor(i / w) - y * w) ** 2 < 0.001 * w * w) {
          d[4 + 2 * i] = 0.3;
          d[5 + 2 * i] = 0.82;
        }
    },
    draw(d, n) {
      for (let i = 0; i < n; i++) {
        const v = d[i * 2 + 5],
          a = d[i * 2 + 4];
        frame.data[4 * i] = 50 + 190 * a + 145 * v;
        frame.data[4 * i + 1] = 95 + 150 * a;
        frame.data[4 * i + 2] = 143 + 102 * a - 100 * v;
        frame.data[4 * i + 3] = 255;
      }
      ctx.putImageData(frame, 0, 0);
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
