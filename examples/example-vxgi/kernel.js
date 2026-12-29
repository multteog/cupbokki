// 4096 surface links followed by 4681 premultiplied RGBA voxels.
function inject(d, base) {
  let src = base + 4096;
  let i = 0;
  while (i < 4096) {
    let hit = d[base + i];
    if (hit != 0.0) {
      let q = src + 4 * i;
      let p = Math.trunc(hit);
      d[q] = d[p + 10];
      d[q + 1] = d[p + 11];
      d[q + 2] = d[p + 12];
      d[q + 3] = 1.0;
    }
    i += 1;
  }
  let w = 16;
  while (w > 1) {
    let row = w * 4;
    let plane = row * w;
    let dst = src + plane * w;
    let half = w >> 1;
    i = 0;
    while (i < half * half * half) {
      let x = i % half;
      let y = Math.floor(i / half) % half;
      let z = Math.floor(i / (half * half));
      let a = src + 8 * (x + w * (y + w * z));
      let c = 0;
      while (c < 4) {
        d[dst + 4 * i + c] =
          (d[a] +
            d[a + 4] +
            d[a + row] +
            d[a + row + 4] +
            d[a + plane] +
            d[a + plane + 4] +
            d[a + plane + row] +
            d[a + plane + row + 4]) *
          0.125;
        a += 1;
        c += 1;
      }
      i += 1;
    }
    src = dst;
    w = half;
  }
}

export function solve(d, n) {
  if (n == 0) {
    return;
  }
  let end = d[4];
  let base = Math.trunc(end);
  inject(d, base);
  inject(d, base + 22820);
  let p = 128;
  while (p < base) {
    let first = d[p + 9];
    let r = Math.trunc(first);
    let red = 0.0;
    let green = 0.0;
    let blue = 0.0;
    while (r < Math.trunc(first) + 15) {
      let t = 2.0;
      let transmission = 1.0;
      while (transmission > 0.02 && t < 48.0) {
        let x = d[p] + d[r] * t;
        let y = d[p + 1] + d[r + 1] * t;
        let z = d[p + 2] + d[r + 2] * t;
        if (x < 0.0 || x >= 32.0 || y < 0.0 || y >= 32.0 || z < 0.0 || z >= 32.0) {
          break;
        }
        let q = base + 4096;
        let pitch = 1.0;
        if (x >= 8.0 && x < 24.0 && y < 16.0 && z >= 8.0 && z < 24.0) {
          x -= 8.0;
          z -= 8.0;
        } else {
          q += 22820;
          pitch = 2.0;
        }
        let diameter = t * 0.45;
        let w = 16;
        while (pitch * 1.5 <= diameter && w > 1) {
          q += 4 * w * w * w;
          w >>= 1;
          pitch *= 2.0;
        }
        x /= pitch;
        y /= pitch;
        z /= pitch;
        q += 4 * (Math.trunc(x) + w * (Math.trunc(y) + w * Math.trunc(z)));
        red += d[q] * transmission;
        green += d[q + 1] * transmission;
        blue += d[q + 2] * transmission;
        transmission *= 1.0 - d[q + 3];
        t += Math.max(1.0, diameter * 0.7);
      }
      r += 3;
    }
    d[p + 13] = red * 0.2;
    d[p + 14] = green * 0.2;
    d[p + 15] = blue * 0.2;
    p += 16;
  }
}
