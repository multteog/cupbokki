// One point light. Bias the receiver to avoid intersecting its own face.
export function direct(d) {
  let end = d[4];
  let p = 128;
  while (p < Math.trunc(end)) {
    let x = d[p] + d[p + 3] * 0.01;
    let y = d[p + 1] + d[p + 4] * 0.01;
    let z = d[p + 2] + d[p + 5] * 0.01;
    let dx = d[0] - x;
    let dy = d[1] - y;
    let dz = d[2] - z;
    let cosine = dx * d[p + 3] + dy * d[p + 4] + dz * d[p + 5];
    let power = 0.0;
    if (cosine > 0.0) {
      let r2 = dx * dx + dy * dy + dz * dz;
      power = (cosine * 670.0) / (Math.sqrt(r2) * (200.0 + r2));
      if (dx == 0.0) {
        dx = 1.0e-8;
      }
      if (dz == 0.0) {
        dz = 1.0e-8;
      }
      let ix = 1.0 / dx;
      let iz = 1.0 / dz;
      let b = 8;
      while (b < 26) {
        // All blockers rest on the floor, below the light.
        if (d[b + 4] > y) {
          let a = (d[b] - x) * ix;
          let c = (d[b + 3] - x) * ix;
          let e = (d[b + 2] - z) * iz;
          let f = (d[b + 5] - z) * iz;
          let enter = Math.max(0.0, Math.max(Math.min(a, c), Math.min(e, f)));
          let leave = Math.min(Math.max(a, c), Math.max(e, f));
          if (enter < leave && y + enter * dy < d[b + 4]) {
            power = 0.0;
            break;
          }
        }
        b += 6;
      }
    }
    d[p + 10] = d[p + 6] * power;
    d[p + 11] = d[p + 7] * power;
    d[p + 12] = d[p + 8] * power;
    p += 16;
  }
}
