// Coordinates use 32 ticks per voxel. All triangles are small patches of
// the bounded knot, so the cross products fit in signed 32-bit integers.
function overlap(x, y, u, v, a, b) {
  let edge = x * v - y * u;
  let third = a * v - b * u;
  let radius = 16 * (Math.abs(u) + Math.abs(v));
  return Math.min(edge, third) <= radius && Math.max(edge, third) >= -radius;
}

// Nine edge-cross-axis tests and the face normal. The bounding loops
// already test the three box axes. Shared grid planes belong to the upper cell.
function touches(ax, ay, az, bx, by, bz, cx, cy, cz) {
  let ux = bx - ax;
  let uy = by - ay;
  let uz = bz - az;
  let vx = cx - ax;
  let vy = cy - ay;
  let vz = cz - az;
  let nx = uy * vz - uz * vy;
  let ny = uz * vx - ux * vz;
  let nz = ux * vy - uy * vx;
  if (Math.abs(ax * nx + ay * ny + az * nz) > 16 * (Math.abs(nx) + Math.abs(ny) + Math.abs(nz))) {
    return false;
  }
  return (
    overlap(ax, ay, ux, uy, cx, cy) &&
    overlap(ax, az, ux, uz, cx, cz) &&
    overlap(ay, az, uy, uz, cy, cz) &&
    overlap(ax, ay, vx, vy, bx, by) &&
    overlap(ax, az, vx, vz, bx, bz) &&
    overlap(ay, az, vy, vz, by, bz) &&
    overlap(bx, by, cx - bx, cy - by, ax, ay) &&
    overlap(bx, bz, cx - bx, cz - bz, ax, az) &&
    overlap(by, bz, cy - by, cz - bz, ay, az)
  );
}

function mark(d, ax, ay, az, bx, by, bz, cx, cy, cz) {
  let x0 = Math.max(0, Math.min(ax, Math.min(bx, cx)) >> 5);
  let y0 = Math.max(0, Math.min(ay, Math.min(by, cy)) >> 5);
  let z0 = Math.max(0, Math.min(az, Math.min(bz, cz)) >> 5);
  let x1 = Math.min(127, Math.max(ax, Math.max(bx, cx)) >> 5);
  let y1 = Math.min(127, Math.max(ay, Math.max(by, cy)) >> 5);
  let z1 = Math.min(127, Math.max(az, Math.max(bz, cz)) >> 5);
  let z = z0;
  while (z <= z1) {
    let y = y0;
    while (y <= y1) {
      let x = x0;
      while (x <= x1) {
        let slot = 16 + (x >> 5) + y * 4 + z * 512;
        let mask = 1 << (x & 31);
        if ((d[slot] & mask) == 0) {
          let a = x * 32 + 16;
          let b = y * 32 + 16;
          let c = z * 32 + 16;
          if (touches(ax - a, ay - b, az - c, bx - a, by - b, bz - c, cx - a, cy - b, cz - c)) {
            d[slot] |= mask;
            d[6] += 1;
          }
        }
        x += 1;
      }
      y += 1;
    }
    z += 1;
  }
}

export function scalar(d, n) {
  let cs = d[0];
  let sn = d[1];
  let ox = d[2];
  let oy = d[3];
  let tilt = d[4];
  let up = d[5];
  let oz = 2048;
  let i = 65552;
  while (i < 65552 + n) {
    let x0 = d[i + 0 * n];
    let y0 = d[i + 1 * n];
    let z0 = d[i + 2 * n];
    let h0 = (x0 * sn + y0 * cs) >> 12;
    let a0 = ox + ((x0 * cs - y0 * sn) >> 12);
    let b0 = oy + ((h0 * up - z0 * tilt) >> 12);
    let c0 = oz + ((h0 * tilt + z0 * up) >> 12);
    let x1 = d[i + 3 * n];
    let y1 = d[i + 4 * n];
    let z1 = d[i + 5 * n];
    let h1 = (x1 * sn + y1 * cs) >> 12;
    let a1 = ox + ((x1 * cs - y1 * sn) >> 12);
    let b1 = oy + ((h1 * up - z1 * tilt) >> 12);
    let c1 = oz + ((h1 * tilt + z1 * up) >> 12);
    let x2 = d[i + 6 * n];
    let y2 = d[i + 7 * n];
    let z2 = d[i + 8 * n];
    let h2 = (x2 * sn + y2 * cs) >> 12;
    let a2 = ox + ((x2 * cs - y2 * sn) >> 12);
    let b2 = oy + ((h2 * up - z2 * tilt) >> 12);
    let c2 = oz + ((h2 * tilt + z2 * up) >> 12);
    mark(d, a0, b0, c0, a1, b1, c1, a2, b2, c2);
    i += 1;
  }
}
