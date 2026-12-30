function incoming(d, slot, channel) {
  let hit = d[slot];
  if (hit == 0.0) {
    return 0.0;
  }
  return d[Math.trunc(hit) + 10 + channel];
}

export function solve(d, n) {
  if (n == 0) {
    return;
  }
  let end = d[4];
  let base = Math.trunc(end);
  let q = base;
  while (q < base + 512 * 18) {
    let c = 0;
    while (c < 3) {
      let xp = incoming(d, q + 0, c);
      let xm = incoming(d, q + 1, c);
      let yp = incoming(d, q + 2, c);
      let ym = incoming(d, q + 3, c);
      let zp = incoming(d, q + 4, c);
      let zm = incoming(d, q + 5, c);
      // First-order diffuse SH in the Cartesian basis.
      d[q + 6 + c] = (xp + xm + yp + ym + zp + zm) / 6.0;
      d[q + 9 + c] = (xp - xm) / 3.0;
      d[q + 12 + c] = (yp - ym) / 3.0;
      d[q + 15 + c] = (zp - zm) / 3.0;
      c += 1;
    }
    q += 18;
  }

  let p = 128;
  while (p < base) {
    let x = Math.max(0.0, Math.min(6.999999, (d[p + 0] + d[p + 3] * 2.0) * 0.25 - 0.5));
    let ix = Math.trunc(x);
    x -= ix;
    d[p + 13] = 0.0;
    let y = Math.max(0.0, Math.min(6.999999, (d[p + 1] + d[p + 4] * 2.0) * 0.25 - 0.5));
    let iy = Math.trunc(y);
    y -= iy;
    d[p + 14] = 0.0;
    let z = Math.max(0.0, Math.min(6.999999, (d[p + 2] + d[p + 5] * 2.0) * 0.25 - 0.5));
    let iz = Math.trunc(z);
    z -= iz;
    d[p + 15] = 0.0;
    let corner = 0;
    while (corner < 8) {
      let index = ix + iy * 8 + iz * 64;
      let weight = 1.0;
      if ((corner & 1) == 0) {
        weight *= 1.0 - x;
      } else {
        weight *= x;
        index += 1;
      }
      if ((corner & 2) == 0) {
        weight *= 1.0 - y;
      } else {
        weight *= y;
        index += 8;
      }
      if ((corner & 4) == 0) {
        weight *= 1.0 - z;
      } else {
        weight *= z;
        index += 64;
      }
      q = base + index * 18 + 6;
      let channel = 0;
      while (channel < 3) {
        let value = d[q] + d[p + 3] * d[q + 3] + d[p + 4] * d[q + 6] + d[p + 5] * d[q + 9];
        d[p + 13 + channel] += weight * Math.max(0.0, value);
        q += 1;
        channel += 1;
      }
      corner += 1;
    }
    p += 16;
  }
}
