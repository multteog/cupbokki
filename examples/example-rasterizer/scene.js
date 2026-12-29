import { lab } from '../engine/lab/scene.js';
// Layout: 32 controls/temporary values, light depth, camera depth, RGB, xyz+normal triangles.
// Pass zero rasterizes an orthographic light view. Pass one uses reciprocal depth.
function step(d, n) {
  let w = Math.trunc(d[0]);
  let end = 32 + 5 * n + 18 * Math.trunc(d[7]);
  let i = 0;
  while (i < n) {
    d[32 + i] = 99.0;
    d[32 + n + i] = 99.0;
    d[32 + 2 * n + i * 3] = 225.0;
    d[33 + 2 * n + i * 3] = 235.0;
    d[34 + 2 * n + i * 3] = 248.0;
    i += 1;
  }
  let pass = 0;
  while (pass < 2) {
    let base = 32 + 5 * n;
    while (base < end) {
      let minX = d[0];
      let minY = d[0];
      let maxX = 0.0;
      let maxY = 0.0;
      let j = 0;
      while (j < 3) {
        let p = base + 6 * j;
        let x = d[p];
        let y = d[p + 1];
        let z = d[p + 2];
        let h = x * d[5] + z * d[6];
        let u = (x * d[6] - z * d[5]) * 0.16;
        let v = (h * 0.8 - y * 0.6) * 0.16;
        let q = 1.0;
        if (pass == 1) {
          h = x * d[1] + z * d[2];
          q = 1.0 / (5.0 - h * d[4] - y * d[3]);
          u = (x * d[2] - z * d[1]) * q * 1.68;
          v = (h * d[3] - y * d[4]) * q * 1.68;
        }
        u = (u + 0.5) * d[0];
        v = (v + 0.5) * d[0];
        minX = Math.min(minX, u);
        maxX = Math.max(maxX, u);
        minY = Math.min(minY, v);
        maxY = Math.max(maxY, v);
        d[8 + j] = u;
        d[11 + j] = v;
        d[14 + j] = q;
        j += 1;
      }
      let ax = d[8] - d[10];
      let ay = d[11] - d[13];
      let bx = d[9] - d[10];
      let by = d[12] - d[13];
      let det = ax * by - ay * bx;
      if (Math.abs(det) < 0.000001) {
        base += 18;
        continue;
      }
      let row = Math.max(0.0, Math.floor(minY));
      while (row <= maxY && row < d[0]) {
        let col = Math.max(0.0, Math.floor(minX));
        while (col <= maxX && col < d[0]) {
          let dx = col + 0.5 - d[10];
          let dy = row + 0.5 - d[13];
          let a = (dx * by - dy * bx) / det;
          let b = (ax * dy - ay * dx) / det;
          let c = 1.0 - a - b;
          col += 1.0;
          if (a < 0.0 || b < 0.0 || c < 0.0) {
            continue;
          }
          let id = 32 + Math.trunc(row) * w + Math.trunc(col) - 1;
          a *= d[14];
          b *= d[15];
          c *= d[16];
          let depth = 1.0 / (a + b + c);
          if (pass == 1 && depth >= d[id + n]) {
            continue;
          }
          a *= depth;
          b *= depth;
          c *= depth;
          let x = a * d[base] + b * d[base + 6] + c * d[base + 12];
          let y = a * d[base + 1] + b * d[base + 7] + c * d[base + 13];
          let z = a * d[base + 2] + b * d[base + 8] + c * d[base + 14];
          let h = x * d[5] + z * d[6];
          let ld = -0.6 * h - 0.8 * y;
          if (pass == 0) {
            d[id] = Math.min(ld, d[id]);
            continue;
          }
          d[id + n] = depth;
          let nx = a * d[base + 3] + b * d[base + 9] + c * d[base + 15];
          let ny = a * d[base + 4] + b * d[base + 10] + c * d[base + 16];
          let nz = a * d[base + 5] + b * d[base + 11] + c * d[base + 17];
          let inv = 1.0 / Math.sqrt(nx * nx + ny * ny + nz * nz);
          let light = (0.6 * (nx * d[5] + nz * d[6]) + 0.8 * ny) * inv;
          let spec = Math.max(
            0.0,
            2.0 * light * (d[4] * (nx * d[1] + nz * d[2]) + ny * d[3]) * inv -
              0.8 * d[3] -
              0.6 * d[4] * (d[1] * d[5] + d[2] * d[6]),
          );
          spec *= spec;
          spec *= spec;
          spec *= spec;
          spec *= spec;
          let sx = (0.5 + 0.16 * (x * d[6] - z * d[5])) * d[0];
          let sy = (0.5 + 0.16 * (h * 0.8 - y * 0.6)) * d[0];
          if (sx >= 0.0 && sy >= 0.0 && sx < d[0] && sy < d[0]) {
            if (ld > d[32 + Math.trunc(sy) * w + Math.trunc(sx)] + 0.035) {
              light = 0.0;
              spec = 0.0;
            }
          }
          let shade = 0.52 + 0.53 * Math.max(light, 0.0);
          let red = 245.0;
          let green = 163.0;
          let blue = 130.0;
          if (base < 68 + 5 * n) {
            red = 209.0;
            green = 224.0;
            blue = 240.0;
          } else if (Math.trunc((y + 1.0) * 8.0) % 2 == 0) {
            red = 247.0;
            green = 226.0;
            blue = 191.0;
          }
          let pixel = 32 + 2 * n + (id - 32) * 3;
          d[pixel] = red * shade + 90.0 * spec;
          d[pixel + 1] = green * shade + 90.0 * spec;
          d[pixel + 2] = blue * shade + 90.0 * spec;
        }
        row += 1.0;
      }
      base += 18;
    }
    pass += 1;
  }
}
export const sceneDefinition = lab({
  name: 'example-rasterizer',
  title: 'Software rasterizer',
  step,
  entityLabel: 'pixels',
  counts: [16384, 65536, 147456, 262144, 589824],
  defaultCount: 262144,
  length: (n) => 32 + 5 * n + 36 * 1300,
  init(d, n) {
    d.set([Math.sqrt(n), 0, 1, 0.45, Math.sqrt(1 - 0.45 ** 2), -0.6, 0.8]);
    let offset = 32 + 5 * n;
    function tri(a, b, c) {
      d.set([...a, ...b, ...c], offset);
      offset += 18;
      d[7]++;
    }
    function ground(x, z) {
      return [x, -1, z, 0, 1, 0];
    }
    tri(ground(-3, -3), ground(3, -3), ground(3, 3));
    tri(ground(-3, -3), ground(-3, 3), ground(3, 3));
    function vertex(i, j) {
      let a = (i * Math.PI) / 16,
        b = (j * Math.PI) / 20,
        r = Math.sin(b),
        x = r * Math.cos(a),
        z = r * Math.sin(a),
        y = Math.cos(b);
      return [x, y, z, x, y, z];
    }
    for (let i = 0; i < 32; i++)
      for (let j = 0; j < 20; j++) {
        let a = vertex(i, j),
          b = vertex(i + 1, j),
          c = vertex(i + 1, j + 1),
          f = vertex(i, j + 1);
        tri(a, b, c);
        tri(a, c, f);
      }
  },
});
