// Center each cyclic edge's projection interval at zero, as in intersects.
function axis(a, b, u, v, s, t, n) {
  let ab = a * v - b * u;
  let ca = b * s - a * t;
  let bc = n - ab - ca;
  let width = Math.abs(n);
  return (Math.abs((ab << 1) - n) <= width + ((Math.abs(u) + Math.abs(v)) << 5))
     & (Math.abs((ca << 1) - n) <= width + ((Math.abs(s) + Math.abs(t)) << 5))
     & (Math.abs((bc << 1) - n) <= width + ((Math.abs(s-u) + Math.abs(t-v)) << 5));
}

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
  if (Math.abs(ax * nx + ay * ny + az * nz) > 16 * (Math.abs(nx) + Math.abs(ny) + Math.abs(nz))) { return false; }
  return axis(ay, az, uy, uz, vy, vz, nx) & axis(az, ax, uz, ux, vz, vx, ny)
     & axis(ax, ay, ux, uy, vx, vy, nz);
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
          if (touches(ax-a, ay-b, az-c, bx-a, by-b, bz-c, cx-a, cy-b, cz-c)) {
            d[slot] |= mask;
          }
        }
        x += 1;
      }
      y += 1;
    }
    z += 1;
  }
}

function span(x, y, z) {
  return Math.max(x, Math.max(y, z)) - Math.min(x, Math.min(y, z));
}

function seedCells(d, ax, ay, az, bx, by, bz, cx, cy, cz) {
  let x = ax >> 5;
  let y = ay >> 5;
  let z = az >> 5;
  let u = bx >> 5;
  let v = by >> 5;
  let w = bz >> 5;
  let p = cx >> 5;
  let q = cy >> 5;
  let r = cz >> 5;
  setCell(d, x + (y << 7) + (z << 14));
  setCell(d, u + (v << 7) + (w << 14));
  setCell(d, p + (q << 7) + (r << 14));
  return span(x, u, p) + span(y, v, q) + span(z, w, r) > 1;
}

function setCell(d, key) {
  d[16 + (key >> 5)] |= 1 << (key & 31);
}

// Mark the three vertex hits before scanning the rest of the box.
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
    if (((a0 | b0 | c0 | a1 | b1 | c1 | a2 | b2 | c2) >> 12) != 0
      || seedCells(d, a0, b0, c0, a1, b1, c1, a2, b2, c2)) {
      mark(d, a0, b0, c0, a1, b1, c1, a2, b2, c2);
    }
    i += 1;
  }
  let total = 0;
  for (let word = 16; word < 65552; word++) {
    let bits = d[word];
    bits -= (bits >>> 1) & 0x55555555;
    bits = (bits & 0x33333333) + ((bits >>> 2) & 0x33333333);
    total += Math.imul((bits + (bits >>> 4)) & 0x0f0f0f0f, 0x01010101) >>> 24;
  }
  d[6] = total;
}
