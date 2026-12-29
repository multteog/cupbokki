import { show, clamp } from '../engine/lab/display.js';
import { sceneDefinition } from './scene.js';
function setup({ ctx, canvas, slider, select, panel, data }) {
  let frame,
    x0,
    y0,
    hue = 0;
  select('Fractal', ['Mandelbrot', 'Julia'], (v) => {
    data()[5] = v;
    data()[1] = v ? 0 : -0.58;
    data()[2] = 0;
    data()[3] = 3.6;
  });
  slider('Iterations', 16, 512, 16, 96, (v) => (data()[4] = v));
  slider('Palette', 0, 6, 0.05, 0, (v) => (hue = v));
  slider('Julia real', -1, 1, 0.01, -0.79, (v) => (data()[6] = v));
  slider('Julia imaginary', -1, 1, 0.01, 0.15, (v) => (data()[7] = v));
  panel.addButton('Reset view', () => data().set([data()[5] ? 0 : -0.58, 0, 3.6], 1));
  canvas.onwheel = (e) => {
    e.preventDefault();
    let d = data(),
      r = canvas.getBoundingClientRect(),
      w = Math.min(r.width, (r.height * 16) / 9),
      s = clamp(d[3] * Math.exp(e.deltaY * 0.001), 1e-12, 8);
    d[1] += ((e.clientX - r.left - r.width / 2) / w) * (d[3] - s);
    d[2] += ((e.clientY - r.top - r.height / 2) / w) * (d[3] - s);
    d[3] = s;
  };
  return {
    dragHint: 'Pan · wheel to zoom',
    reset(d, n) {
      canvas.width = d[0];
      canvas.height = n / d[0];
      frame = ctx.createImageData(canvas.width, canvas.height);
    },
    pointer(x, y, start) {
      let d = data();
      if (!start) {
        d[1] += (x0 - x) * d[3];
        d[2] += ((y0 - y) * d[3] * 9) / 16;
      }
      x0 = x;
      y0 = y;
    },
    draw(d, n) {
      const colors = new Uint8ClampedArray(4 * (d[4] + 1));
      for (let j = 0; j <= d[4]; j++) {
        for (let k = 0; k < 3; k++)
          colors[j * 4 + k] = j === d[4] ? 44 + k * 22 : 179 + 66 * Math.cos(hue + j * 0.31 + k * 2);
        colors[j * 4 + 3] = 255;
      }
      let p = new Uint32Array(frame.data.buffer),
        c = new Uint32Array(colors.buffer);
      for (let i = 0; i < n; i++) p[i] = c[d[i + 8]];
      ctx.putImageData(frame, 0, 0);
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
