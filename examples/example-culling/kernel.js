// The eye is halfway up equal-height buildings. A nearer silhouette covers
// a farther one vertically. Store a conservative far depth per horizontal bin.
export function solve(d, n) {
  let sn = d[2];
  let cs = d[3];
  let tangent = d[4];
  let extent = Math.abs(sn) + Math.abs(cs);
  let i = 0;
  while (i < 512) {
    d[16 + i] = 1.0e9;
    i += 1;
  }
  let outside = 0;
  let hidden = 0;
  let walls = 0;
  let p = 528;
  let end = p + n * 8;
  while (p < end) {
    let x = d[p] - d[0];
    let z = d[p + 1] - d[1];
    let r = d[p + 2];
    let depth = x * sn + z * cs;
    let side = x * cs - z * sn;
    let low = depth - r * extent;
    let high = depth + r * extent;
    d[p + 3] = low;
    d[p + 7] = 0.0;
    if (d[6] != 0.0 && (high <= 0.1 || low > d[5] || Math.abs(side) - r * extent > high * tangent)) {
      outside += 1;
    } else {
      let left = 512.0;
      let right = 0.0;
      if (low > 0.1) {
        let corner = 0;
        while (corner < 4) {
          let dx = r;
          let dz = r;
          if ((corner & 1) == 0) {
            dx = -r;
          }
          if ((corner & 2) == 0) {
            dz = -r;
          }
          let u = 256.0 + ((256.0 / tangent) * (side + dx * cs - dz * sn)) / (depth + dx * sn + dz * cs);
          left = Math.min(left, u);
          right = Math.max(right, u);
          corner += 1;
        }
      } else {
        left = 0.0;
        right = 512.0;
      }
      left = Math.max(0.0, left);
      right = Math.min(512.0, right);
      if (left >= right && d[6] != 0.0) {
        outside += 1;
      } else {
        d[p + 7] = 1.0;
        d[p + 4] = Math.floor(left);
        d[p + 5] = Math.ceil(right);
        if (low > 0.1 && d[7] != 0.0) {
          let a = Math.ceil(left);
          let b = Math.floor(right);
          i = Math.trunc(a);
          while (i < Math.trunc(b)) {
            d[16 + i] = Math.min(d[16 + i], high);
            i += 1;
          }
        }
      }
    }
    p += 8;
  }

  p = 528;
  while (p < end) {
    if (d[p + 7] != 0.0) {
      let first = d[p + 4];
      let limit = d[p + 5];
      i = Math.trunc(first);
      if (d[7] != 0.0) {
        while (i < Math.trunc(limit) && d[16 + i] < d[p + 3]) {
          i += 1;
        }
      }
      if (first < limit && i == Math.trunc(limit)) {
        d[p + 7] = 2.0;
        hidden += 1;
      } else {
        let x = d[p] - d[0];
        let z = d[p + 1] - d[1];
        let r = d[p + 2];
        let mask = 0;
        if (d[8] == 0.0) {
          mask = 15;
          walls += 4;
        } else {
          if (z > r) {
            mask |= 1;
            walls += 1;
          }
          if (x < -r) {
            mask |= 2;
            walls += 1;
          }
          if (z < -r) {
            mask |= 4;
            walls += 1;
          }
          if (x > r) {
            mask |= 8;
            walls += 1;
          }
        }
        d[p + 6] = mask;
      }
    }
    p += 8;
  }
  d[9] = outside;
  d[10] = hidden;
  d[11] = walls;
}
