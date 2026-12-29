import { lab } from '../engine/lab/scene.js';
// Two interleaved RGBA planes. Process one channel or one pixel per iteration.
function step(d, n) {
  let row = d[0] * 4;
  let end = n * 4 + 4;
  let i = 4 + row + 4;
  while (i < end - row - 4) {
    const stop = i + row - 8;
    while (i < stop) {
      let c = d[i];
      let a = d[i - row - 4];
      let b = d[i - row];
      let e = d[i - row + 4];
      let l = d[i - 4];
      let r = d[i + 4];
      let f = d[i + row - 4];
      let g = d[i + row];
      let h = d[i + row + 4];
      let blur = (a + e + f + h + (b + l + r + g) * 2.0 + c * 4.0) * 0.0625;
      let result = blur;
      if (d[1] == 1.0) {
        let x = e + h - a - f + (r - l) * 2.0;
        let y = f + h - a - e + (g - b) * 2.0;
        result = Math.sqrt(x * x + y * y);
      }
      if (d[1] == 2.0) {
        result = c + (c - blur) * 3.0;
      }
      if (d[1] == 3.0) {
        result = c + Math.max(blur - 145.0, 0.0) * 0.7;
      }
      d[n * 4 + i] = c + (result - c) * d[2];
      i += 1;
    }
    i += 8;
  }
}
export const sceneDefinition = lab({
  name: 'example-image',
  title: 'Image filters',
  step,
  Type: Float32Array,
  entityLabel: 'pixels',
  benchmarkCounts: [921600, 2073600, 8294400],
  counts: [57600, 230400, 921600, 2073600, 8294400],
  length: (n) => 4 + 8 * n,
  tolerance: 0.001,
  variants: {
    scalar: { label: 'Scalar', configuration: { vector: false } },
    simd: { label: 'SIMD ×4', configuration: { vector: true } },
  },
  defaultVariant: 'scalar',
  init(d, n) {
    d[0] = Math.sqrt((n * 16) / 9);
    d[2] = 1;
    for (let i = 0; i < n * 4; i++) d[4 + i] = d[4 + n * 4 + i] = (i * 73 + (i >> 5)) & 255;
  },
});
