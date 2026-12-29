import { lab } from '../engine/lab/scene.js';
// Layout: 32 controls/temporary values, light depth, camera depth, RGB, xyz+normal triangles.
// Pass zero rasterizes an orthographic light view. Pass one uses reciprocal depth.
function step(d, n) {
  const [width, sinYaw, cosYaw, sinPitch, cosPitch, lightX, lightZ] = d;
  const stride = Math.trunc(width);
  const cameraDepth = 32 + n;
  const colors = cameraDepth + n;
  const firstTriangle = colors + 3 * n;
  const specOffset = 0.6 * cosPitch * (sinYaw * lightX + cosYaw * lightZ);
  const end = firstTriangle + 18 * Math.trunc(d[7]);
  let i = 0;
  while (i < n) {
    d[32 + i] = 99.0;
    d[cameraDepth + i] = 99.0;
    const pixel = colors + 3 * i;
    d[pixel] = 225.0;
    d[pixel + 1] = 235.0;
    d[pixel + 2] = 248.0;
    i += 1;
  }
  let pass = 0;
  while (pass < 2) {
    let base = firstTriangle;
    while (base < end) {
      let minX = width;
      let minY = width;
      let maxX = 0.0;
      let maxY = 0.0;
      let j = 0;
      while (j < 3) {
        const p = base + 6 * j;
        const x = d[p];
        const y = d[p + 1];
        const z = d[p + 2];
        let u, v;
        let q = 1;
        if (pass === 0) {
          const h = x * lightX + z * lightZ;
          u = (x * lightZ - z * lightX) * 0.16;
          v = (h * 0.8 - y * 0.6) * 0.16;
        } else {
          const h = x * sinYaw + z * cosYaw;
          q = 1.0 / (5.0 - h * cosPitch - y * sinPitch);
          u = (x * cosYaw - z * sinYaw) * q * 1.68;
          v = (h * sinPitch - y * cosPitch) * q * 1.68;
        }
        u = (u + 0.5) * width;
        v = (v + 0.5) * width;
        minX = Math.min(minX, u);
        maxX = Math.max(maxX, u);
        minY = Math.min(minY, v);
        maxY = Math.max(maxY, v);
        d[8 + j] = u;
        d[11 + j] = v;
        d[14 + j] = q;
        j += 1;
      }
      const originX = d[10], originY = d[13];
      const ax = d[8] - originX;
      const ay = d[11] - originY;
      const bx = d[9] - originX;
      const by = d[12] - originY;
      const det = ax * by - ay * bx;
      if (Math.abs(det) < 0.000001) {
        base += 18;
        continue;
      }
      // Clip once per triangle and keep the edge terms constant along a scanline.
      maxX = Math.min(maxX, width - 1);
      maxY = Math.min(maxY, width - 1);
      const firstX = Math.max(0, Math.floor(minX));
      const qa = d[14], qb = d[15], qc = d[16];
      let row = Math.max(0, Math.floor(minY));
      while (row <= maxY) {
        let col = firstX;
        const dy = row + 0.5 - originY;
        const dyBx = dy * bx, axDy = ax * dy;
        const rowBase = row * stride;
        while (col <= maxX) {
          const dx = col + 0.5 - originX;
          let a = (dx * by - dyBx) / det;
          let b = (axDy - ay * dx) / det;
          let c = 1.0 - a - b;
          col += 1.0;
          if (a < 0.0 || b < 0.0 || c < 0.0) {
            continue;
          }
          const id = rowBase + col - 1;
          a *= qa;
          b *= qb;
          c *= qc;
          const depth = 1.0 / (a + b + c);
          if (pass === 1 && depth >= d[cameraDepth + id]) {
            continue;
          }
          a *= depth;
          b *= depth;
          c *= depth;
          const x = a * d[base] + b * d[base + 6] + c * d[base + 12];
          const y = a * d[base + 1] + b * d[base + 7] + c * d[base + 13];
          const z = a * d[base + 2] + b * d[base + 8] + c * d[base + 14];
          const h = x * lightX + z * lightZ;
          const ld = -0.6 * h - 0.8 * y;
          if (pass === 0) {
            d[32 + id] = Math.min(ld, d[32 + id]);
            continue;
          }
          d[cameraDepth + id] = depth;
          // Shadowed pixels need neither an interpolated normal nor a specular highlight.
          let light = 0, spec = 0;
          const sx = (0.5 + 0.16 * (x * lightZ - z * lightX)) * width;
          const sy = (0.5 + 0.16 * (h * 0.8 - y * 0.6)) * width;
          const shadow = sx >= 0 && sy >= 0 && sx < width && sy < width &&
            ld > d[32 + Math.trunc(sy) * stride + Math.trunc(sx)] + 0.035;
          if (!shadow) {
            const nx = a * d[base + 3] + b * d[base + 9] + c * d[base + 15];
            const ny = a * d[base + 4] + b * d[base + 10] + c * d[base + 16];
            const nz = a * d[base + 5] + b * d[base + 11] + c * d[base + 17];
            const inv = 1.0 / Math.sqrt(nx * nx + ny * ny + nz * nz);
            light = (0.6 * (nx * lightX + nz * lightZ) + 0.8 * ny) * inv;
            spec = Math.max(
              0.0,
              2.0 * light * (cosPitch * (nx * sinYaw + nz * cosYaw) + ny * sinPitch) * inv -
                0.8 * sinPitch -
                specOffset,
            );
            spec *= spec;
            spec *= spec;
            spec *= spec;
            spec *= spec;
          }
          const shade = 0.52 + 0.53 * Math.max(light, 0.0);
          let red = 245.0;
          let green = 163.0;
          let blue = 130.0;
          if (base < firstTriangle + 36) {
            red = 209.0;
            green = 224.0;
            blue = 240.0;
          } else if (Math.trunc((y + 1.0) * 8.0) % 2 == 0) {
            red = 247.0;
            green = 226.0;
            blue = 191.0;
          }
          const pixel = colors + 3 * id;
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
