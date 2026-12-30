// RGBA is premultiplied. Static room links are followed by five mip levels.
function reset(d, base) {
  let q = base + 4096;
  let i = 0;
  while (i < 4096) {
    let hit = d[base + i];
    let p = Math.trunc(hit);
    if (p != 0) {
      d[q] = d[p + 10];
      d[q + 1] = d[p + 11];
      d[q + 2] = d[p + 12];
      d[q + 3] = 1.0;
    } else {
      d[q] = 0.0;
      d[q + 1] = 0.0;
      d[q + 2] = 0.0;
      d[q + 3] = 0.0;
    }
    i += 1;
    q += 4;
  }
}

function deposit(d, q, p, weight) {
  d[q] += weight * (d[p + 10] - d[q]);
  d[q + 1] += weight * (d[p + 11] - d[q + 1]);
  d[q + 2] += weight * (d[p + 12] - d[q + 2]);
  d[q + 3] += weight * (1.0 - d[q + 3]);
}

// Deposit a translated surface cell onto its four neighbors. The half-cell
// shift aligns outer voxel centers to the inner lattice. Clip each tap.
function splat(d, base, p, x, y, z, area) {
  if (x <= -1.0 || x >= 16.0 || z <= -1.0 || z >= 16.0) {
    return;
  }
  let a = Math.floor(x);
  let b = Math.floor(z);
  let u = x - a;
  let v = z - b;
  a += 1.0;
  b += 1.0;
  let q = base + 4 * (Math.trunc(a) + 16 * y + 256 * Math.trunc(b));
  if (x >= 0.0 && z >= 0.0) {
    deposit(d, q - 1028, p, area * (1.0 - u) * (1.0 - v));
  }
  if (x < 15.0 && z >= 0.0) {
    deposit(d, q - 1024, p, area * u * (1.0 - v));
  }
  if (x >= 0.0 && z < 15.0) {
    deposit(d, q - 4, p, area * (1.0 - u) * v);
  }
  if (x < 15.0 && z < 15.0) {
    deposit(d, q, p, area * u * v);
  }
}

function voxelize(d, base) {
  reset(d, base);
  reset(d, base + 22820);
  let start = d[31];
  let k = Math.trunc(start);
  let b = 8;
  while (b < 26) {
    let count = d[k];
    k += 1;
    let stop = k + 2 * Math.trunc(count);
    while (k < stop) {
      let cell = d[k];
      let hit = d[k + 1];
      let i = Math.trunc(cell);
      let p = Math.trunc(hit);
      let ix = i & 31;
      let iy = (i >> 5) & 31;
      let iz = i >> 10;
      let x = d[b] + ix;
      let z = d[b + 2] + iz;
      splat(d, base + 4096, p, x - 8.0, iy, z - 8.0, 1.0);
      splat(d, base + 26916, p, x * 0.5 - 0.25, iy >> 1, z * 0.5 - 0.25, 0.25);
      k += 2;
    }
    b += 6;
  }
}

function mipmaps(d, src) {
  let shift = 3;
  let i = 0;
  let w = 16;
  while (w > 1) {
    let row = w * 4;
    let plane = row * w;
    let dst = src + plane * w;
    let half = w >> 1;
    i = 0;
    while (i < half * half * half) {
      let x = i & (half - 1);
      let y = (i >> shift) & (half - 1);
      let z = i >> (shift + shift);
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
    if (shift > 0) {
      shift -= 1;
    }
  }
}

function room(d, base) {
  let limit = d[30];
  const routes = new Uint16Array(d.buffer, d.byteOffset + 8 * (base + 45640));
  let cursor = 0;
  let p = 128;
  while (p < Math.trunc(limit)) {
    let red = 0.0;
    let green = 0.0;
    let blue = 0.0;
    let ray = 0;
    while (ray < 5) {
      let count = routes[cursor];
      cursor += 1;
      let stop = cursor + count;
      let transmission = 1.0;
      while (cursor < stop) {
        let q = base + 4 * routes[cursor];
        red += transmission * d[q];
        green += transmission * d[q + 1];
        blue += transmission * d[q + 2];
        transmission *= 1.0 - d[q + 3];
        cursor += 1;
        if (transmission == 0.0) {
          break;
        }
      }
      cursor = stop;
      ray += 1;
    }
    d[p + 13] = red * 0.2;
    d[p + 14] = green * 0.2;
    d[p + 15] = blue * 0.2;
    p += 16;
  }
}

// Box motion is horizontal. Filter the same two axes during lookup as during
// deposition. The last four header words accumulate one premultiplied sample.
function sample(d, q, w, x, y, z, weight) {
  let last = w - 1.0;
  x = Math.min(last, Math.max(0.0, x - 0.5));
  z = Math.min(last, Math.max(0.0, z - 0.5));
  let ix = Math.trunc(x);
  let iz = Math.trunc(z);
  let fx = x - ix;
  let fz = z - iz;
  q += 4 * (ix + w * (Math.trunc(y) + w * iz));
  let right = 4;
  let back = 4 * w * w;
  if (ix + 1 == w) {
    right = 0;
  }
  if (iz + 1 == w) {
    back = 0;
  }
  let c = 124;
  while (c < 128) {
    let a = d[q] + (d[q + right] - d[q]) * fx;
    let b = d[q + back] + (d[q + back + right] - d[q + back]) * fx;
    d[c] += weight * (a + (b - a) * fz);
    c += 1;
    q += 1;
  }
}

function trace(d, base, p) {
  let first = d[p + 9];
  let r = Math.trunc(first);
  let red = 0.0;
  let green = 0.0;
  let blue = 0.0;
  while (r < Math.trunc(first) + 15) {
    let t = 2.0;
    let transmission = 1.0;
    while (t < 48.0) {
      let x = d[p] + d[r] * t;
      let y = d[p + 1] + d[r + 1] * t;
      let z = d[p + 2] + d[r + 2] * t;
      let border = Math.min(Math.min(x, 32.0 - x), Math.min(z, 32.0 - z));
      if (border <= 0.0 || y < 0.0 || y >= 32.0) {
        break;
      }
      let diameter = t * 0.45;
      let w = 16;
      let q = base + 26916;
      let inv = 0.5;
      while (diameter * inv >= 1.5 && w > 1) {
        q += 4 * w * w * w;
        w >>= 1;
        inv *= 0.5;
      }
      d[124] = 0.0;
      d[125] = 0.0;
      d[126] = 0.0;
      d[127] = 0.0;
      let fine = 0.0;
      if (border > 8.0 && y < 16.0 && diameter < 3.0) {
        fine = Math.min(1.0, border - 8.0);
        if (diameter < 1.5) {
          sample(d, base + 4096, 16, x - 8.0, y, z - 8.0, fine);
        } else {
          sample(d, base + 20480, 8, x * 0.5 - 4.0, y * 0.5, z * 0.5 - 4.0, fine);
        }
      }
      if (fine < 1.0) {
        sample(d, q, w, x * inv, y * inv, z * inv, (1.0 - fine) * Math.min(1.0, border));
      }
      red += transmission * d[124];
      green += transmission * d[125];
      blue += transmission * d[126];
      transmission *= 1.0 - d[127];
      if (transmission == 0.0) {
        break;
      }
      t += Math.max(1.0, diameter * 0.7);
    }
    r += 3;
  }
  d[p + 13] = red * 0.2;
  d[p + 14] = green * 0.2;
  d[p + 15] = blue * 0.2;
}

function interpolate(d, p, delta) {
  let a = p - delta;
  let b = p + delta;
  d[p + 13] = (d[a + 13] + d[b + 13]) * 0.5;
  d[p + 14] = (d[a + 14] + d[b + 14]) * 0.5;
  d[p + 15] = (d[a + 15] + d[b + 15]) * 0.5;
}

export function solve(d, n) {
  if (n == 0) {
    return;
  }
  let end = d[4];
  let base = Math.trunc(end);
  voxelize(d, base);
  mipmaps(d, base + 4096);
  mipmaps(d, base + 26916);
  room(d, base);
  // Reconstruct the low-frequency indirect term inside each movable face.
  // Include both boundary rows and columns to avoid blending across edges.
  let first = d[122];
  let limit = d[123];
  let f = Math.trunc(first);
  while (f < Math.trunc(limit)) {
    let offset = d[f];
    let width = d[f + 1];
    let height = d[f + 2];
    let w = Math.trunc(width);
    let h = Math.trunc(height);
    let row = w * 16;
    let start = Math.trunc(offset);
    let j = 0;
    while (j < h) {
      if ((j & 1) == 0 || j + 1 == h) {
        let i = 0;
        while (i < w) {
          let p = start + row * j + i * 16;
          if ((i & 1) == 0 || i + 1 == w) {
            trace(d, base, p);
          }
          i += 1;
        }
        i = 1;
        while (i + 1 < w) {
          interpolate(d, start + row * j + i * 16, 16);
          i += 2;
        }
      }
      j += 1;
    }
    j = 1;
    while (j + 1 < h) {
      let p = start + j * row;
      let stop = p + row;
      while (p < stop) {
        interpolate(d, p, row);
        p += 16;
      }
      j += 2;
    }
    f += 3;
  }
}
