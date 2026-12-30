import { lab } from '../engine/lab/scene.js';
import { scalar } from './kernel.js';

export const start = 65552;
const tau = 2 * Math.PI;
// A periodic tube around a trefoil. SoA triangles contain three Q5 positions.
// Each preset doubles one dimension of the same closed surface.
function mesh(d, n) {
  const rings = 2 ** Math.ceil(Math.log2(n / 2) / 2 + 1),
    sides = n / (2 * rings);
  const points = new Int32Array(3 * rings * sides);
  for (let r = 0; r < rings; r++) {
    const t = (tau * r) / rings;
    const x = 13 * (Math.sin(t) + 2 * Math.sin(2 * t)),
      y = 13 * (Math.cos(t) - 2 * Math.cos(2 * t)),
      z = -17 * Math.sin(3 * t);
    const a = 13 * (Math.cos(t) + 4 * Math.cos(2 * t)),
      b = 13 * (-Math.sin(t) + 4 * Math.sin(2 * t)),
      c = -51 * Math.cos(3 * t);
    const l = Math.hypot(a, b),
      length = Math.hypot(l, c);
    for (let j = 0; j < sides; j++) {
      const u = 8.6 * Math.cos((tau * j) / sides),
        v = 8.6 * Math.sin((tau * j) / sides);
      const k = 3 * (r * sides + j);
      points[k] = Math.round(32 * (x - (u * b) / l - (v * a * c) / (l * length)));
      points[k + 1] = Math.round(32 * (y + (u * a) / l - (v * b * c) / (l * length)));
      points[k + 2] = Math.round(32 * (z + (v * l) / length));
    }
  }
  let i = start;
  function triangle(a, b, c) {
    for (let j = 0; j < 3; j++) {
      d[i + j * n] = points[3 * a + j];
      d[i + (j + 3) * n] = points[3 * b + j];
      d[i + (j + 6) * n] = points[3 * c + j];
    }
    i++;
  }
  for (let r = 0; r < rings; r++)
    for (let j = 0; j < sides; j++) {
      const a = r * sides,
        b = ((r + 1) % rings) * sides,
        k = (j + 1) % sides;
      triangle(a + j, b + j, a + k);
      triangle(a + k, b + j, b + k);
    }
}

export const sceneDefinition = lab({
  name: 'example-mesh-voxels',
  title: 'Dynamic mesh voxelization',
  entityLabel: 'triangles',
  counts: [32768, 65536, 131072, 262144, 524288],
  benchmarkCounts: [32768, 131072, 524288],
  Type: Int32Array,
  length: (n) => start + n * 9,
  variants: {
    scalar: { label: 'Scalar', configuration: { vector: false } },
    simd: { label: 'SIMD ×4', configuration: { vector: true } },
  },
  init(d, n) {
    d.set([4096, 0, 2048, 2048, 0, 4096, 0, 0, 9, 260]);
    mesh(d, n);
  },
  beforeStep(d) {
    d[7] = (d[7] + d[8]) & 8191;
    const angle = (tau * d[7]) / 8192,
      tilt = (tau * d[9]) / 8192;
    d[0] = Math.round(4096 * Math.cos(angle));
    d[1] = Math.round(4096 * Math.sin(angle));
    d[4] = Math.round(4096 * Math.sin(tilt));
    d[5] = Math.round(4096 * Math.cos(tilt));
  },
  step(d, n) {
    d.fill(0, 16, start);
    d[6] = 0;
    scalar(d, n);
  },
});
