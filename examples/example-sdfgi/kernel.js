function trace(d, base, ox, oy, oz, dx, dy, dz) {
  let t = 1.7;
  while (t < 56.0) {
    let x = ox + dx * t;
    let y = oy + dy * t;
    let z = oz + dz * t;
    if (x < 0.0 || x >= 32.0 || z < 0.0 || z >= 32.0 || y < 0.0 || y >= 19.0) {
      return 0;
    }
    let index = base + 2 * (Math.trunc(x) + 32 * Math.trunc(y) + 1024 * Math.trunc(z));
    let hit = d[index + 1];
    if (hit != 0.0) {
      return Math.trunc(hit);
    }
    // Subtract the half diagonal to account for sampling at voxel centers.
    t += Math.max(0.5, d[index] - 0.866026);
  }
  return 0;
}

export function solve(d, n) {
  if (n == 0) {
    return;
  }
  let end = d[4];
  // Geometry and outgoing ray directions are fixed. A light move only
  // changes radiance, so trace the five links once per receiver.
  let offset = d[5];
  let link = Math.trunc(offset);
  let p = 128;
  while (p < Math.trunc(end)) {
    let first = d[p + 9];
    let r = Math.trunc(first);
    let red = 0.0;
    let green = 0.0;
    let blue = 0.0;
    while (r < Math.trunc(first) + 15) {
      if (d[6] == 0.0) {
        let target = trace(d, Math.trunc(end), d[p], d[p + 1], d[p + 2], d[r], d[r + 1], d[r + 2]);
        d[link] = target;
      }
      let address = d[link];
      let hit = Math.trunc(address);
      link += 1;
      if (hit != 0) {
        red += d[hit + 10];
        green += d[hit + 11];
        blue += d[hit + 12];
      }
      r += 3;
    }
    d[p + 13] = red * 0.2;
    d[p + 14] = green * 0.2;
    d[p + 15] = blue * 0.2;
    p += 16;
  }
  d[6] = 1.0;
}
