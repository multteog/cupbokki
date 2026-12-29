import { lab } from '../engine/lab/scene.js';
// Byte values in word slots. RLE pairs or LZ tokens (0,literal) / (length,offsetLo,offsetHi).
function step(d, n) {
  let outPos = 4 + n;
  let table = 4 + 4 * n;
  let i = 0;
  if (d[0] != 0) {
    while (i < 65536) {
      d[table + i] = 0;
      i += 1;
    }
  }
  i = 4;
  while (i < n + 4) {
    let run = 1;
    if (d[0] == 0) {
      while (run < 255 && i + run < n + 4 && d[i + run] == d[i]) {
        run += 1;
      }
      d[outPos] = run;
      d[outPos + 1] = d[i];
      outPos += 2;
    } else {
      let key = d[i] * 256;
      if (i + 1 < n + 4) {
        key += d[i + 1];
      }
      let prev = d[table + key];
      d[table + key] = i;
      let offset = i - prev;
      if (prev != 0 && offset < 65536) {
        while (run < 255 && i + run < n + 4 && d[i + run] == d[prev + run]) {
          run += 1;
        }
      }
      if (run < 3) {
        run = 1;
        d[outPos] = 0;
        d[outPos + 1] = d[i];
        outPos += 2;
      } else {
        d[outPos] = run;
        d[outPos + 1] = offset & 255;
        d[outPos + 2] = offset >> 8;
        outPos += 3;
      }
    }
    i += run;
  }
  d[1] = outPos - 4 - n;
  i = 4 + n;
  let dest = 4 + 3 * n;
  while (i < outPos) {
    let run = d[i];
    let v = d[i + 1];
    i += 2;
    if (d[0] != 0 && run != 0) {
      let offset = v + 256 * d[i];
      i += 1;
      while (run > 0) {
        d[dest] = d[dest - offset];
        dest += 1;
        run -= 1;
      }
    } else {
      if (run == 0) {
        run = 1;
      }
      while (run > 0) {
        d[dest] = v;
        dest += 1;
        run -= 1;
      }
    }
  }
  d[2] = dest - 4 - 3 * n;
}
export const sceneDefinition = lab({
  name: 'example-compression',
  title: 'Byte compression',
  step,
  variants: {
    rle: { label: 'RLE', configuration: { algorithm: 0 } },
    lz: { label: 'LZ', configuration: { algorithm: 1 } },
  },
  Type: Uint32Array,
  entityLabel: 'bytes',
  counts: [16384, 65536, 262144, 1048576],
  length: (n) => 4 + 4 * n + 65536,
  init(d, n, { algorithm }) {
    d[0] = algorithm;
    for (let i = 0; i < n; i++) d[i + 4] = ((i >> 5) ^ (i >> 10)) & 255;
  },
});
