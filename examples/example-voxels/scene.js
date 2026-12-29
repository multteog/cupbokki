import { lab } from '../engine/lab/scene.js';
// Height field -> dense chunk -> packed face records (cell index * 8 + side).
function step(d, n) {
  let w = Math.trunc(d[0]);
  let plane = w * w;
  let base = 8 + plane;
  let outPos = base + n;
  let i = 0;
  while (i < n) {
    let h = Math.floor(i / plane);
    d[base + i] = 0.0;
    if (h < d[8 + (i % plane)] * d[2]) {
      d[base + i] = 1.0;
    }
    i += 1;
  }
  i = 0;
  while (i < n) {
    let p = base + i;
    if (d[p] != 0.0) {
      let face = i * 8.0;
      if (i % w == w - 1 || d[p + 1] == 0.0) {
        d[outPos] = face;
        outPos += 1;
      }
      if (i % plane >= plane - w || d[p + w] == 0.0) {
        d[outPos] = face + 1.0;
        outPos += 1;
      }
      if (i + plane >= n || d[p + plane] == 0.0) {
        d[outPos] = face + 2.0;
        outPos += 1;
      }
      if (i % w == 0 || d[p - 1] == 0.0) {
        d[outPos] = face + 3.0;
        outPos += 1;
      }
      if (i % plane < w || d[p - w] == 0.0) {
        d[outPos] = face + 4.0;
        outPos += 1;
      }
      if (i < plane || d[p - plane] == 0.0) {
        d[outPos] = face + 5.0;
        outPos += 1;
      }
    }
    i += 1;
  }
  d[3] = outPos - base - n;
}
export const sceneDefinition = lab({
  name: 'example-voxels',
  title: 'Voxel landscape',
  step,
  entityLabel: 'voxels',
  counts: [8192, 32768, 110592, 262144],
  length: (n) => 8 + 7 * n + Math.round(Math.cbrt(n * 4)) ** 2,
  init(d, n) {
    let w = Math.round(Math.cbrt(n * 4));
    d.set([w, w / 4, 1, 0]);
    for (let i = 0; i < w * w; i++) {
      let x = (i % w) / w - 0.5,
        y = Math.floor(i / w) / w - 0.5;
      d[i + 8] =
        ((0.16 +
          0.6 * Math.exp(-7 * (x * x + y * y)) +
          0.1 * Math.cos(19 * x + 3 * y) +
          0.09 * Math.sin(y * 17)) *
          w) /
        4;
    }
  },
});
