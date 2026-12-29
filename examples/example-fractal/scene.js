import { lab } from '../engine/lab/scene.js';
function step(d, n) {
  let w = Math.trunc(d[0]);
  let i = 0;
  while (i < n) {
    let a = d[1] + ((i % w) / d[0] - 0.5) * d[3];
    let b = d[2] + (Math.floor(i / w) / d[0] - 0.28125) * d[3];
    let x = 0.0;
    let y = 0.0;
    if (d[5] > 0.0) {
      x = a;
      y = b;
      a = d[6];
      b = d[7];
    }
    let k = 0.0;
    while (k < d[4] && x * x + y * y < 4.0) {
      let next = x * x - y * y + a;
      y = 2.0 * x * y + b;
      x = next;
      k += 1.0;
    }
    d[i + 8] = k;
    i += 1;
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
