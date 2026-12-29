import { randomSource, lab } from '../engine/lab/scene.js';
// Online backpropagation. Each hidden unit has 32 weights, a bias, an activation and a delta.
function step(d, n) {
  let w = Math.trunc(d[0]);
  let layers = Math.trunc(d[2]);
  let start = 32 + 3 * n;
  let i = 0;
  d[3] = 0.0;
  while (i < n) {
    let layer = 0;
    while (layer < layers) {
      let j = 0;
      while (j < w) {
        let p = start + layer * 1120 + j * 35;
        let v = d[p + 32];
        if (layer == 0) {
          v += d[32 + i * 3] * d[p] + d[33 + i * 3] * d[p + 1];
        } else {
          let k = 0;
          while (k < w) {
            v += d[start + 35 * k + 33] * d[p + k];
            k += 1;
          }
        }
        d[p + 33] = v / Math.sqrt(1.0 + v * v);
        d[p + 34] = 0.0;
        j += 1;
      }
      layer += 1;
    }
    let last = start + (layers - 1) * 1120;
    let outValue = d[4];
    let j = 0;
    while (j < w) {
      outValue += d[last + j * 35 + 33] * d[start + j * 35 + 31];
      j += 1;
    }
    let residual = d[34 + i * 3] - outValue;
    d[3] += residual * residual;
    let rate = d[1] / w;
    d[4] += rate * residual;
    j = 0;
    while (j < w) {
      let p = start + 35 * j + 31;
      d[last + 35 * j + 34] = residual * d[p];
      d[p] += rate * residual * d[last + 35 * j + 33];
      j += 1;
    }
    while (layer > 0) {
      layer -= 1;
      j = 0;
      while (j < w) {
        let p = start + layer * 1120 + j * 35;
        let grad = Math.max(0.0, 1.0 - d[p + 33] * d[p + 33]);
        let delta = grad * Math.sqrt(grad) * d[p + 34];
        d[p + 32] += rate * delta;
        if (layer == 0) {
          d[p] += rate * delta * d[32 + i * 3];
          d[p + 1] += rate * delta * d[33 + i * 3];
        } else {
          let k = 0;
          while (k < w) {
            d[start + 35 * k + 34] += delta * d[p + k];
            d[p + k] += rate * delta * d[start + 35 * k + 33];
            k += 1;
          }
        }
        j += 1;
      }
    }
    i += 1;
  }
  d[3] /= n;
  d[5] += 1.0;
}
export const sceneDefinition = lab({
  name: 'example-neural',
  title: 'Neural classifier',
  step,
  entityLabel: 'training points',
  counts: [128, 512, 2048, 4096],
  configuration: { width: 12, layers: 1 },
  length: (n) => 32 + 3 * n + 2 * 32 * 35,
  init(d, n, config) {
    let rand = randomSource(config.seed);
    d[0] = Math.max(1, Math.min(32, Math.round(+config.width) || 12));
    d[1] = 0.08;
    d[2] = +config.layers === 2 ? 2 : 1;
    for (let i = 0; i < n; i++) {
      let x = 2 * rand() - 1,
        y = 2 * rand() - 1;
      d.set([x, y, x * y > 0 ? 1 : -1], 32 + i * 3);
    }
    for (let i = 32 + 3 * n; i < d.length; i++) d[i] = rand() * 2 - 1;
  },
});
