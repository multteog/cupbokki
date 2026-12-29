import { lab } from '../lab/scene.js';
import { direct } from './light.js';

const boxes = [
  [4, 0, 6, 11, 13, 13],
  [19, 0, 6, 27, 7, 14],
  [12, 0, 19, 19, 5, 26],
];
const colors = [
  [0.93, 0.53, 0.32],
  [0.39, 0.63, 0.97],
  [0.75, 0.49, 0.86],
];

// Header: lamp xyz, texel count, volume offset, box bounds at 8, hemisphere rays at 32.
// Each texel stores position, normal, albedo, ray offset, direct RGB and incoming RGB.
export function layout(n) {
  const faces = [];
  let end = 128;
  function face(lo, hi, axis, sign, color) {
    const u = axis === 0 ? 2 : 0,
      v = axis === 1 ? 2 : 1;
    const w = Math.ceil(((hi[u] - lo[u]) * n) / 32),
      h = Math.ceil(((hi[v] - lo[v]) * n) / 32);
    const origin = [...lo],
      normal = [0, 0, 0];
    normal[axis] = sign;
    if (sign > 0) origin[axis] = hi[axis];
    function point(a, b) {
      const p = [...origin];
      p[u] += a * (hi[u] - lo[u]);
      p[v] += b * (hi[v] - lo[v]);
      return p;
    }
    faces.push({ point, normal, color, start: end, w, h, sign, rays: 32 + 15 * (axis + (sign < 0 ? 3 : 0)) });
    end += w * h * 16;
  }
  face([0, 0, 0], [32, 0, 32], 1, 1, [0.83, 0.8, 0.74]);
  face([0, 0, 0], [0, 18, 32], 0, 1, [1, 0.36, 0.29]);
  face([0, 0, 0], [32, 18, 0], 2, 1, [0.27, 0.83, 0.7]);
  boxes.forEach((box, i) => {
    for (const axis of [0, 2, 1]) {
      for (const sign of axis === 1 ? [1] : [1, -1])
        face(box.slice(0, 3), box.slice(3), axis, sign, colors[i]);
    }
  });
  return { faces, end };
}

const cell = (x, y, z) => x + 32 * y + 1024 * z;
function surfaces(d, faces) {
  const grid = new Uint32Array(32 ** 3);
  for (const { point, normal, color, start, w, h, rays } of faces) {
    const [x, y, z] = normal;
    let r = rays;
    for (const [a, b] of [
      [0, 0],
      [0.8, 0],
      [-0.8, 0],
      [0, 0.8],
      [0, -0.8],
    ]) {
      const k = a || b ? 0.6 : 1;
      d.set([x * k + y * a + z * b, y * k + z * a + x * b, z * k + x * a + y * b], r);
      r += 3;
    }
    for (let j = 0; j < h; j++)
      for (let i = 0; i < w; i++) {
        d.set([...point((i + 0.5) / w, (j + 0.5) / h), ...normal, ...color, rays], start + 16 * (j * w + i));
      }
    // Keep the voxelization independent of the lightmap resolution.
    for (let j = 0; j < 64; j++)
      for (let i = 0; i < 64; i++) {
        const a = (i + 0.5) / 64,
          b = (j + 0.5) / 64;
        const xyz = point(a, b).map((v, k) => Math.max(0, Math.floor(v - normal[k] * 0.1)));
        grid[cell(...xyz)] = start + 16 * (Math.floor(b * h) * w + Math.floor(a * w));
      }
  }
  return grid;
}

function volume(id, grid, base) {
  const out = [];
  if (id === 'svogi') {
    function branch(x, y, z, size) {
      if (size === 1) return grid[cell(x, y, z)];
      const at = out.length,
        half = size / 2;
      for (let i = 0; i < 8; i++) out.push(0);
      let used = false;
      for (let i = 0; i < 8; i++) {
        const child = branch(x + (i & 1) * half, y + ((i >> 1) & 1) * half, z + (i >> 2) * half, half);
        out[at + i] = child;
        if (child) used = true;
      }
      if (used) return base + at;
      out.length = at;
      return 0;
    }
    branch(0, 0, 0, 32);
  } else if (id === 'vxgi') {
    for (const pitch of [1, 2]) {
      const offset = pitch === 1 ? 8 : 0;
      for (let z = 0; z < 16; z++)
        for (let y = 0; y < 16; y++)
          for (let x = 0; x < 16; x++) {
            let hit = 0;
            for (let k = 0; k < pitch; k++)
              for (let j = 0; j < pitch; j++)
                for (let i = 0; i < pitch; i++) {
                  hit ||= grid[cell(offset + x * pitch + i, y * pitch + j, offset + z * pitch + k)];
                }
            out.push(hit);
          }
      for (let i = 0; i < 4681 * 4; i++) out.push(0);
    }
  } else if (id === 'sdfgi') {
    for (let z = 0; z < 32; z++)
      for (let y = 0; y < 32; y++)
        for (let x = 0; x < 32; x++) {
          let distance = Math.min(x, y, z) + 0.5;
          for (const box of boxes) {
            const q = [x, y, z].map((v, k) => Math.max(box[k] - v - 0.5, v + 0.5 - box[k + 3]));
            distance = Math.min(
              distance,
              Math.hypot(...q.map((v) => Math.max(0, v))) + Math.min(0, Math.max(...q)),
            );
          }
          out.push(distance, grid[cell(x, y, z)]);
        }
  } else {
    // Six axial visibility links per probe are static. Only SH coefficients change.
    for (let z = 2; z < 32; z += 4)
      for (let y = 2; y < 32; y += 4)
        for (let x = 2; x < 32; x += 4) {
          for (const step of [1, -1, 32, -32, 1024, -1024]) {
            let p = cell(x, y, z),
              hit = 0;
            const coordinate = step * step === 1 ? x : Math.abs(step) === 32 ? y : z;
            for (let i = 0; i < (step > 0 ? 32 - coordinate : coordinate); i++) {
              p += step;
              if (step > 0 && coordinate + i + 1 === 32) break;
              if (grid[p]) {
                hit = grid[p];
                break;
              }
            }
            out.push(hit);
          }
          for (let i = 0; i < 12; i++) out.push(0);
        }
  }
  return out;
}

export function lightingScene(id, title, solve) {
  // Cache just the compact volume for the current resolution.
  let cached;
  return lab({
    name: 'example-' + id,
    title,
    entityLabel: 'Lightmap resolution',
    counts: [16, 32, 48],
    tolerance: 1e-8,
    length(n) {
      if (cached?.n !== n) {
        const { faces, end } = layout(n);
        const texels = new Float64Array(end);
        texels.set([14, 17, 16, (end - 128) / 16, end]);
        texels.set(boxes.flat(), 8);
        const structure = volume(id, surfaces(texels, faces), end);
        texels[5] = end + structure.length;
        cached = { n, texels, structure: new Float64Array(structure) };
      }
      const links = id === 'svogi' || id === 'sdfgi' ? cached.texels[3] * 5 : 0;
      return cached.texels[5] + links;
    },
    init(d) {
      d.set(cached.texels);
      d.set(cached.structure, cached.texels.length);
    },
    step(d, n) {
      direct(d);
      solve(d, n);
    },
  });
}
