import { lab } from '../engine/lab/scene.js';
// Byte values in word slots. RLE pairs or LZ tokens (0,literal) / (length,offsetLo,offsetHi).
function step(d, n) {
  const end = 4 + n;
  let outPos = end;
  const lz = d[0];
  const start = 4 + 3 * n;
  const table = start + n;
  if (lz != 0) d.fill(0, table, table + 65536);
  let i = 4;
  while (i < end) {
    let run = 1;
    const first = d[i];
    let tag = 0;
    if (lz == 0) {
      if (i + 1 < end && d[i + 1] == first) {
        const limit = Math.min(255, end - i);
        run = 2;
        while (run < limit && d[i + run] == first) run += 1;
      }
      tag = run;
    } else {
      let key = first * 256;
      if (i + 1 < end) {
        key += d[i + 1];
      }
      const prev = d[table + key];
      d[table + key] = i;
      const offset = i - prev;
      // The key already matches two bytes. Test the third before branching on
      // the table hit. A miss reads the in-bounds header at index 2 and is rejected.
      if (end - i >= 3 && d[i + 2] == d[prev + 2] && prev != 0 && offset < 65536) {
        const limit = Math.min(255, end - i);
        run = 3;
        while (run < limit && d[i + run] == d[prev + run]) {
          run += 1;
        }
        d[outPos] = run;
        d[outPos + 1] = offset & 255;
        d[outPos + 2] = offset >> 8;
        outPos += 3;
        i += run;
        continue;
      }
    }
    d[outPos] = tag;
    d[outPos + 1] = first;
    outPos += 2;
    i += run;
  }
  d[1] = outPos - end;
  i = end;
  let dest = start;
  while (i < outPos) {
    let run = d[i];
    let v = d[i + 1];
    i += 2;
    if (run <= 1) {
      d[dest] = v;
      dest += 1;
      continue;
    }
    if (lz != 0) {
      const offset = v + 256 * d[i];
      i += 1;
      // Overlapping matches must read newly written bytes in forward order.
      if (offset >= run) {
        d.copyWithin(dest, dest - offset, dest - offset + run);
        dest += run;
        continue;
      }
      if (offset != 1) {
        while (run > 0) {
          d[dest] = d[dest - offset];
          dest += 1;
          run -= 1;
        }
        continue;
      }
      v = d[dest - 1];
    }
    while (run > 0) {
      d[dest] = v;
      dest += 1;
      run -= 1;
    }
  }
  d[2] = dest - start;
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
