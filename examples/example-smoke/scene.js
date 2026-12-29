import { lab } from '../engine/lab/scene.js';
// Two RGBA-like volumes [density, vx, vy, vz], divergence and pressure.
// Backtrace through a one-cell halo. Trilinear advection keeps velocities bounded.
function step(d, n) {
  let w = Math.trunc(d[0]);
  let plane = w * w;
  let div = 8 + 8 * n;
  let pressure = div + n;
  let z = 1;
  while (z < w - 1) {
    let y = 1;
    while (y < w - 1) {
      let x = 1;
      while (x < w - 1) {
        let p = 8 + 4 * (x + w * y + plane * z);
        let a = x;
        let b = y;
        let c = z;
        let dx = a - d[1] * d[0];
        let dy = b - d[2] * d[0];
        let dz = c - d[3] * d[0];
        let source = Math.max(0.0, 1.0 - (dx * dx + dy * dy + dz * dz) / (0.012 * d[0] * d[0]));
        a = Math.max(0.0, Math.min(d[0] - 1.001, a - d[p + 1]));
        b = Math.max(0.0, Math.min(d[0] - 1.001, b - d[p + 2]));
        c = Math.max(0.0, Math.min(d[0] - 1.001, c - d[p + 3]));
        let q = 8 + 4 * (Math.trunc(a) + w * Math.trunc(b) + plane * Math.trunc(c));
        a -= Math.floor(a);
        b -= Math.floor(b);
        c -= Math.floor(c);
        let k = 0;
        let t = p + 4 * n;
        while (k < 4) {
          let l = q + k;
          let r = l + 4 * plane;
          let low =
            (d[l] * (1.0 - a) + d[l + 4] * a) * (1.0 - b) +
            (d[l + 4 * w] * (1.0 - a) + d[l + 4 * w + 4] * a) * b;
          let high =
            (d[r] * (1.0 - a) + d[r + 4] * a) * (1.0 - b) +
            (d[r + 4 * w] * (1.0 - a) + d[r + 4 * w + 4] * a) * b;
          d[t + k] = (low * (1.0 - c) + high * c) * d[5];
          k += 1;
        }
        d[t] = Math.min(1.0, d[t] + source);
        d[t + 1] += source * dz * 0.04;
        d[t + 2] -= d[4] * d[t] + 0.09 * source;
        d[t + 3] -= source * dx * 0.04;
        x += 1;
      }
      y += 1;
    }
    z += 1;
  }
  let pass = 0;
  while (pass < 7) {
    let i = plane + w + 1;
    while (i < n - plane - w - 1) {
      if (i % w > 0 && i % w < w - 1 && i % plane >= w && i % plane < plane - w) {
        let p = 8 + 4 * i;
        let t = p + 4 * n;
        let j = pressure + i;
        if (pass == 0) {
          d[div + i] =
            0.5 *
            (d[t + 5] -
              d[t - 3] +
              d[t + 2 + 4 * w] -
              d[t + 2 - 4 * w] +
              d[t + 3 + 4 * plane] -
              d[t + 3 - 4 * plane]);
          d[j] = 0.0;
        } else if (pass < 6) {
          d[j] = (d[j - 1] + d[j + 1] + d[j - w] + d[j + w] + d[j - plane] + d[j + plane] - d[div + i]) / 6.0;
        } else {
          d[p] = d[t];
          d[p + 1] = d[t + 1] - 0.5 * (d[j + 1] - d[j - 1]);
          d[p + 2] = d[t + 2] - 0.5 * (d[j + w] - d[j - w]);
          d[p + 3] = d[t + 3] - 0.5 * (d[j + plane] - d[j - plane]);
        }
      }
      i += 1;
    }
    pass += 1;
  }
}
export const sceneDefinition = lab({
  name: 'example-smoke',
  title: '3D fluid · smoke',
  step,
  entityLabel: 'cells',
  counts: [4096, 13824, 32768, 64000, 110592],
  defaultCount: 32768,
  length: (n) => 8 + n * 10,
  init(d, n) {
    let w = Math.round(Math.cbrt(n));
    d.set([w, 0.47, 0.82, 0.5, 0.04, 0.98]);
    for (let z = 1; z < w - 1; z++)
      for (let y = 1; y < w - 1; y++)
        for (let x = 1; x < w - 1; x++) {
          let p = 8 + 4 * (x + w * (y + w * z)),
            r = (x / w - 0.5 - 0.1 * Math.sin((y * 9) / w)) ** 2 + (z / w - 0.5) ** 2;
          d[p] = Math.exp(-r * 60 - 12 * (y / w - 0.58) ** 2);
          d[p + 1] = 0.08 * Math.cos(y * 0.5);
          d[p + 2] = -0.2 * d[p];
          d[p + 3] = 0.09 * Math.sin(x * 0.6);
        }
  },
});
