import { lab } from '../engine/lab/scene.js';
// Real input, twiddle real/imaginary, complex output (split planes).
function step(d, n) {
  let r = 4 + 3 * n;
  let h = r + n;
  let j = 0;
  let i = 0;
  while (i < n) {
    d[r + j] = d[4 + i];
    d[h + j] = 0.0;
    let bit = n >> 1;
    while ((bit & j) != 0) {
      j ^= bit;
      bit >>= 1;
    }
    j ^= bit;
    i += 1;
  }
  let span = 2;
  while (span <= n) {
    let half = span >> 1;
    i = 0;
    while (i < n) {
      j = 0;
      while (j < half) {
        let k = 4 + n + j * (n / span);
        let p = i + j;
        let q = p + half;
        let x = d[r + q] * d[k] - d[h + q] * d[k + n];
        let y = d[r + q] * d[k + n] + d[h + q] * d[k];
        d[r + q] = d[r + p] - x;
        d[h + q] = d[h + p] - y;
        d[r + p] += x;
        d[h + p] += y;
        j += 1;
      }
      i += span;
    }
    span *= 2;
  }
}
export const sceneDefinition = lab({
  name: 'example-fft',
  title: 'Audio spectrum · FFT',
  step,
  entityLabel: 'signal samples',
  counts: [2048, 8192, 32768, 65536],
  length: (n) => 4 + 5 * n,
  init(d, n) {
    for (let i = 0; i < n; i++) {
      let angle = (2 * Math.PI * i) / n;
      d[4 + i] = 0.7 * Math.sin(32 * angle) + 0.3 * Math.sin(93 * angle);
      d[4 + n + i] = Math.cos(angle);
      d[4 + 2 * n + i] = -Math.sin(angle);
    }
  },
});
