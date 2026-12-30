// Broad emitter approximation for floor-aligned blockers. Test the light
// segment below each roof against its footprint on three separating axes.
// Projected source radius grows with receiver-to-blocker separation.
export function irradiance(d, x, y, z, nx, ny, nz) {
  let dx = d[0] - x;
  let dy = d[1] - y;
  let dz = d[2] - z;
  let cosine = dx * nx + dy * ny + dz * nz;
  if (cosine <= 0.0) {
    return 0.0;
  }
  let length2 = dx * dx + dz * dz;
  let r2 = length2 + dy * dy;
  let power = (cosine * 670.0) / (Math.sqrt(r2) * (200.0 + r2));
  let inv = 1.0 / Math.sqrt(length2 + 0.000001);
  let b = 8;
  while (b < 26) {
    if (d[b + 4] > y) {
      let a = d[b] - x;
      let c = x - d[b + 3];
      let e = d[b + 2] - z;
      let f = z - d[b + 5];
      if (
        (nx == 0.0 || (a > 0.00001 && nx > 0.0) || (c > 0.00001 && nx < 0.0)) &&
        (nz == 0.0 || (e > 0.00001 && nz > 0.0) || (f > 0.00001 && nz < 0.0))
      ) {
        let t = (d[b + 4] - y) / dy;
        let u = dx * t;
        let v = dz * t;
        let gap = Math.max(
          Math.max(a - Math.max(u, 0.0), c + Math.min(u, 0.0)),
          Math.max(e - Math.max(v, 0.0), f + Math.min(v, 0.0)),
        );
        if (gap > 0.095 + 1.65 * t) {
          b += 6;
          continue;
        }
        let cross =
          (Math.abs((a - c) * dz - (e - f) * dx) + (a + c) * Math.abs(dz) + (e + f) * Math.abs(dx)) *
          0.5 *
          inv;
        gap = Math.max(gap, cross);
        let near = Math.max(Math.max(a, c), Math.max(e, f));
        let radius = 0.095 + 1.65 * Math.min(t, Math.max(0.0, near * inv * 1.35));
        let s = Math.min(1.0, Math.max(0.0, 0.5 + (0.5 * gap) / radius));
        if (s == 0.0) {
          return 0.0;
        }
        power *= s * s * (3.0 - 2.0 * s);
      }
    }
    b += 6;
  }
  return power;
}

export function direct(d) {
  d[7] = 1.0;
  let end = d[4];
  let p = 128;
  while (p < Math.trunc(end)) {
    let power = irradiance(d, d[p], d[p + 1], d[p + 2], d[p + 3], d[p + 4], d[p + 5]);
    d[p + 10] = d[p + 6] * power;
    d[p + 11] = d[p + 7] * power;
    d[p + 12] = d[p + 8] * power;
    p += 16;
  }
}
