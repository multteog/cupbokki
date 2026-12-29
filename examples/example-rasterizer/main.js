import { show } from '../engine/lab/display.js';
import { sceneDefinition } from './scene.js';
function setup({ data, ctx, canvas, slider }) {
  let frame;
  slider('Light angle', -3.14, 3.14, 0.01, -0.644, (v) => {
    data()[5] = Math.sin(v);
    data()[6] = Math.cos(v);
  });
  return {
    dragHint: 'Orbit mesh',
    reset(d) {
      canvas.width = canvas.height = d[0];
      frame = ctx.createImageData(d[0], d[0]);
    },
    pointer(x, y) {
      const d = data(),
        a = (x - 0.5) * 6.28,
        b = 0.1 + 1.3 * y;
      d.set([Math.sin(a), Math.cos(a), Math.sin(b), Math.cos(b)], 1);
    },
    draw(d, n) {
      for (let i = 0; i < n; i++) {
        for (let k = 0; k < 3; k++) frame.data[i * 4 + k] = d[32 + 2 * n + i * 3 + k];
        frame.data[i * 4 + 3] = 255;
      }
      ctx.putImageData(frame, 0, 0);
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
