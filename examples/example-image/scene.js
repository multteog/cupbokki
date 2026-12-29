import { lab } from '../engine/lab/scene.js';
// Two interleaved RGBA planes. Process one channel or one pixel per iteration.
function step(d, n) {
  const row = d[0] * 4;
  if (row < 12 || n <= row / 2) return;
  const filter = d[1], amount = d[2];
  const edge = filter === 1, sharpen = filter === 2, bloom = filter === 3;
  const output = n * 4;
  // Start at the first interior pixel. Keep the one-pixel frame intact.
  for (let start = row + 8; start < output - row; start += row) {
    const stop = start + row - 8;
    for (let i = start; i < stop; i++) {
      const c = d[i];
      const a = d[i - row - 4], b = d[i - row], e = d[i - row + 4];
      const l = d[i - 4], r = d[i + 4];
      const f = d[i + row - 4], g = d[i + row], h = d[i + row + 4];
      let result;
      if (edge) {
        const x = e + h - a - f + (r - l) * 2;
        const y = f + h - a - e + (g - b) * 2;
        result = Math.sqrt(x * x + y * y);
      } else {
        const blur = (a + e + f + h + (b + l + r + g) * 2 + c * 4) * 0.0625;
        result = blur;
        if (sharpen) result = c + (c - blur) * 3;
        else if (bloom) result = c + Math.max(blur - 145, 0) * 0.7;
      }
      d[output + i] = c + (result - c) * amount;
    }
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
