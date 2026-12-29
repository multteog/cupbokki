import { lab } from '../engine/lab/scene.js';
function step(d, n) {
  let width = d[0];
  let w = Math.trunc(width);
  let centerX = d[1];
  let centerY = d[2];
  let span = d[3];
  let limit = Math.trunc(d[4]);
  let julia = d[5];
  let real = d[6];
  let imaginary = d[7];
  let height = n / w;
  let i = 0;
  let row = 0;
  while (i < n) {
    let v = centerY + (row / width - 0.28125) * span;
    // The Mandelbrot set is conjugate-symmetric. Reuse a previous row only
    // if the computed coordinates are exact negatives, even at deep zoom.
    let mirror = height - row;
    if (julia === 0.0 && centerY === 0.0 && mirror < row) {
      let other = (mirror / width - 0.28125) * span;
      if (v === -other) {
        d.copyWithin(8 + i, 8 + mirror * w, 8 + mirror * w + w);
        i += w;
        row += 1;
        continue;
      }
    }
    let col = 0;
    while (col < w) {
      let a = centerX + (col / width - 0.5) * span;
      let b = v;
      let x = 0.0;
      let y = 0.0;
      let k = 0;
      if (julia > 0.0) {
        x = a;
        y = b;
        a = real;
        b = imaginary;
      } else {
        // Strict interior of the main cardioid or period-two bulb.
        // Leave points near either boundary to the original iteration.
        let dx = a - 0.25;
        let yy = b * b;
        let q = dx * dx + yy;
        if (q * (q + dx) < 0.25 * yy - 1.0e-12 || (a + 1.0) * (a + 1.0) + yy < 0.0625 - 1.0e-12) {
          k = limit;
        }
      }
      while (k < limit && x * x + y * y < 4.0) {
        let next = x * x - y * y + a;
        y = 2.0 * x * y + b;
        x = next;
        k += 1;
      }
      d[i + 8] = k;
      col += 1;
      i += 1;
    }
    row += 1;
  }
}
export const sceneDefinition = lab({
  name: 'example-fractal',
  title: 'Mandelbrot & Julia',
  step,
  entityLabel: 'pixels',
  counts: [14400, 57600, 129600, 230400, 518400],
  defaultCount: 230400,
  length: (n) => n + 8,
  init(d, n) {
    d.set([Math.sqrt((n * 16) / 9), -0.58, 0, 3.6, 96, 0, -0.79, 0.15]);
  },
});
