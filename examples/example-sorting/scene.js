import { lab } from '../engine/lab/scene.js';
// Preserve the input, alternate two work buffers, and record the final offset.
function step(d, n) {
  let src = 4 + n;
  let dst = src + n;
  let hist = dst + n;
  let i = 0;
  while (i < n) {
    d[src + i] = d[4 + i];
    i += 1;
  }
  let pass = 0;
  let size = 1;
  while (size < n) {
    i = 0;
    if (d[0] == 0) {
      while (i < 256) {
        d[hist + i] = 0;
        i += 1;
      }
      i = 0;
      while (i < n) {
        d[hist + ((d[src + i] >> pass) & 255)] += 1;
        i += 1;
      }
      i = 0;
      let prefix = 0;
      while (i < 256) {
        let freq = d[hist + i];
        d[hist + i] = prefix;
        prefix += freq;
        i += 1;
      }
      i = 0;
      while (i < n) {
        let key = hist + ((d[src + i] >> pass) & 255);
        d[dst + d[key]] = d[src + i];
        d[key] += 1;
        i += 1;
      }
      pass += 8;
      if (pass == 32) {
        size = n;
      }
    } else {
      while (i < n) {
        let a = i;
        let b = Math.min(i + size, n);
        let mid = b;
        let end = Math.min(b + size, n);
        while (i < end) {
          if (b == end || (a < mid && d[src + a] <= d[src + b])) {
            d[dst + i] = d[src + a];
            a += 1;
          } else {
            d[dst + i] = d[src + b];
            b += 1;
          }
          i += 1;
        }
      }
      size *= 2;
    }
    let tmp = src;
    src = dst;
    dst = tmp;
  }
  d[1] = src;
}
export const sceneDefinition = lab({
  name: 'example-sorting',
  title: 'Integer sorting',
  step,
  variants: {
    radix: { label: 'Radix sort', configuration: { algorithm: 0 } },
    merge: { label: 'Merge sort', configuration: { algorithm: 1 } },
  },
  Type: Uint32Array,
  entityLabel: 'integers',
  counts: [4096, 16384, 65536, 262144],
  length: (n) => 4 + 3 * n + 256,
  init(d, n, { seed, algorithm }) {
    d[0] = algorithm;
    for (let i = 0; i < n; i++) {
      seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
      d[4 + i] = seed;
    }
  },
});
