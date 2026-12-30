import { irradiance } from './light.js';

// Smooth noisy hemispherical estimates in each face's own UV domain.
// Never mix texels from opposite sides of an edge.
function filter(src, dst, w, h, stride) {
  for (let i = 0; i < w * h; i++) {
    const k = stride === 1 ? i % w : Math.floor(i / w),
      n = stride === 1 ? w : h;
    const a = 3 * (k ? i - stride : i),
      b = 3 * (k < n - 1 ? i + stride : i);
    for (let c = 0; c < 3; c++) dst[3 * i + c] = (src[a + c] + 2 * src[3 * i + c] + src[b + c]) * 0.25;
  }
}

function contact(d, x, y, z, nx, ny, nz, object) {
  let dist = 4;
  if (!ny) dist = Math.min(dist, y);
  if (!nx) dist = Math.min(dist, x);
  if (!nz) dist = Math.min(dist, z);
  dist *= dist;
  for (let b = 8; b < 26; b += 6) {
    if (b === 8 + 6 * object) continue;
    const a = Math.max(0, d[b] - x, x - d[b + 3]),
      c = Math.max(0, y - d[b + 4]),
      e = Math.max(0, d[b + 2] - z, z - d[b + 5]);
    dist = Math.min(dist, a * a + c * c + e * e);
  }
  return 1 - 0.7 / (1 + Math.sqrt(dist) * 3);
}

// Resolve the direct term at 4–6 samples per world unit, independently
// of the much more expensive GI atlas. Camera changes reuse the entire texture.
export function texture({ start, w, h, point, normal, color, object }) {
  const [nx, ny, nz] = normal;
  const origin = point(0, 0),
    corner = point(1, 1);
  // Walls are already in the penumbra. Keep highest density on small objects.
  const density = object >= 0 ? 6 : ny ? 5 : 4;
  const width = (corner[0] - origin[0] || corner[2] - origin[2]) * density;
  const height = (corner[1] - origin[1] || corner[2] - origin[2]) * density;
  const canvas = document.createElement('canvas');
  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext('2d', { alpha: false }),
    pixels = context.createImageData(width, height);
  const gi = new Float32Array(3 * w * h),
    temp = new Float32Array(gi.length);
  function update(d, mode, strength, dx, dz) {
    for (let i = 0; i < w * h; i++) for (let c = 0; c < 3; c++) gi[i * 3 + c] = d[start + i * 16 + 13 + c];
    for (let pass = 0; pass < Math.ceil((w * 12) / width); pass++) {
      filter(gi, temp, w, h, 1);
      filter(temp, gi, w, h, w);
    }
    const rgb = pixels.data;
    for (let j = 0; j < height; j++) {
      const v = Math.max(0, ((j + 0.5) * h) / height - 0.5),
        row = Math.floor(v),
        fy = v - row;
      const y = origin[1] + (ny ? 0 : (j + 0.5) / density);
      for (let i = 0; i < width; i++) {
        const u = Math.max(0, ((i + 0.5) * w) / width - 0.5),
          col = Math.floor(u),
          fx = u - col;
        const a = 3 * (row * w + col),
          b = col + 1 < w ? a + 3 : a;
        const stride = row + 1 < h ? 3 * w : 0;
        const x = origin[0] + dx + (nx ? 0 : (i + 0.5) / density);
        const z = origin[2] + dz + (nx ? (i + 0.5) / density : ny ? (j + 0.5) / density : 0);
        const ao = contact(d, x, y, z, nx, ny, nz, object);
        const direct = mode === 2 ? 0 : irradiance(d, x, y, z, nx, ny, nz) + 0.055 * ao;
        const k = 4 * (j * width + i);
        for (let c = 0; c < 3; c++) {
          const low = gi[a + c] * (1 - fx) + gi[b + c] * fx;
          const high = gi[a + stride + c] * (1 - fx) + gi[b + stride + c] * fx;
          const bounce = mode === 1 ? 0 : (low * (1 - fy) + high * fy) * strength * ao;
          const light = (direct + bounce) * color[c];
          rgb[k + c] = 255 * Math.sqrt(light / (0.52 + light));
        }
        rgb[k + 3] = 255;
      }
    }
    context.putImageData(pixels, 0, 0);
  }
  return { canvas, update };
}
