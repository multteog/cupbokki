import { lab } from '../lab/scene.js';
import { direct } from './light.js';

export const boxes = [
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
// [5] used volume end, [6] valid links, [7] lighting ready, [26..28] pending box move, [29] link offset.
// Each texel stores position, normal, albedo, ray offset, direct RGB and incoming RGB.
export function layout(n) {
  const faces = [];
  let end = 128;
  let object = -1;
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
    faces.push({
      object,
      point,
      normal,
      color,
      start: end,
      w,
      h,
      sign,
      rays: 32 + 15 * (axis + (sign < 0 ? 3 : 0)),
    });
    end += w * h * 16;
  }
  face([0, 0, 0], [32, 0, 32], 1, 1, [0.83, 0.8, 0.74]);
  face([0, 0, 0], [0, 18, 32], 0, 1, [1, 0.36, 0.29]);
  face([0, 0, 0], [32, 18, 0], 2, 1, [0.27, 0.83, 0.7]);
  boxes.forEach((box, i) => {
    object = i;
    for (const axis of [0, 2, 1]) {
      for (const sign of axis === 1 ? [1] : [1, -1])
        face(box.slice(0, 3), box.slice(3), axis, sign, colors[i]);
    }
  });
  return { faces, end };
}

const cell = (x, y, z) => x + 32 * y + 1024 * z;

function prepare(n) {
  const { faces, end } = layout(n);
  const d = new Float64Array(end);
  d.set([17, 17, 10, (end - 128) / 16, end]);
  d.set(boxes.flat(), 8);
  const room = new Uint32Array(32 ** 3);
  const stamps = boxes.map(() => []);
  const ranges = boxes.map(() => [end, 0]);
  for (const { object, point, normal, color, start, w, h, rays } of faces) {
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

    // Sample each unit cell once. Translation only changes a stamp's base address.
    const lo = point(0, 0),
      hi = point(1, 1);
    const width = hi[0] - lo[0] || hi[2] - lo[2],
      depth = hi[1] - lo[1] || hi[2] - lo[2];
    if (object >= 0) {
      ranges[object][0] = Math.min(ranges[object][0], start);
      ranges[object][1] = start + 16 * w * h;
    }
    for (let j = 0; j < depth; j++)
      for (let i = 0; i < width; i++) {
        const a = (i + 0.5) / width,
          b = (j + 0.5) / depth;
        const xyz = point(a, b).map((v, k) => Math.max(0, Math.floor(v - normal[k] * 0.1)));
        const p = start + 16 * (Math.floor(b * h) * w + Math.floor(a * w));
        if (object < 0) room[cell(...xyz)] = p;
        else stamps[object].push(cell(...xyz) - cell(boxes[object][0], 0, boxes[object][2]), p);
      }
  }
  return { texels: d, room, grid: new Uint32Array(room.length), stamps, ranges };
}

// One pending transform per simulation step. The request travels with backend state.
export function moveBox(d, index, x, z) {
  const box = boxes[index],
    w = box[3] - box[0],
    depth = box[5] - box[2];
  x = Math.min(32 - w, Math.max(1, x));
  z = Math.min(32 - depth, Math.max(1, z));
  for (let b = 8; b < 26; b += 6) {
    if (b === 8 + index * 6) continue;
    if (x < d[b + 3] && x + w > d[b] && z < d[b + 5] && z + depth > d[b + 2]) return false;
  }
  d.set([index + 1, x, z], 26);
  return true;
}

// A ray missing the swept voxel bounds has the same first hit. Pad both
// positions to cover rounding to the occupancy lattice and axis-parallel rays.
function invalidate(d, b, x, z) {
  const x0 = Math.min(x, d[b]) - 0.51,
    x1 = Math.max(x, d[b]) + d[b + 3] - d[b] + 0.51;
  const z0 = Math.min(z, d[b + 2]) - 0.51,
    z1 = Math.max(z, d[b + 2]) + d[b + 5] - d[b + 2] + 0.51;
  const roof = d[b + 4] + 0.01;
  let link = d[29];
  for (let p = 128; p < d[4]; p += 16) {
    const ox = d[p],
      oy = d[p + 1],
      oz = d[p + 2];
    let r = d[p + 9];
    for (let k = 0; k < 5; k++, r += 3, link++) {
      const dx = d[r],
        dy = d[r + 1],
        dz = d[r + 2];
      if (
        (ox < x0 && dx <= 0) ||
        (ox > x1 && dx >= 0) ||
        (oz < z0 && dz <= 0) ||
        (oz > z1 && dz >= 0) ||
        (oy > roof && dy >= 0)
      )
        continue;
      let near = 0,
        far = 56;
      if (dx) {
        near = Math.max(near, ((dx > 0 ? x0 : x1) - ox) / dx);
        far = Math.min(far, ((dx > 0 ? x1 : x0) - ox) / dx);
      }
      if (dz) {
        near = Math.max(near, ((dz > 0 ? z0 : z1) - oz) / dz);
        far = Math.min(far, ((dz > 0 ? z1 : z0) - oz) / dz);
      }
      if (dy < 0) near = Math.max(near, (roof - oy) / dy);
      if (dy > 0) far = Math.min(far, (roof - oy) / dy);
      if (near <= far) d[link] = -1;
    }
  }
}

function octree(d, grid) {
  const base = d[4];
  let next = base + 8;
  // Keep the links beyond the largest possible tree, even as node count changes.
  d.fill(0, base, d[29]);
  for (let i = 0; i < grid.length; i++) {
    if (!grid[i]) continue;
    let node = base;
    for (let bit = 4; bit >= 0; bit--) {
      const slot = node + ((i >> bit) & 1) + ((i >> (bit + 4)) & 2) + ((i >> (bit + 8)) & 4);
      if (!bit) {
        d[slot] = grid[i];
        break;
      }
      if (!d[slot]) {
        d[slot] = next;
        next += 8;
      }
      node = d[slot];
    }
  }
  d[5] = next;
}

function clipmaps(d, grid) {
  let fine = d[4],
    coarse = fine + 22820;
  // A moved surface can leave a previously lit base voxel empty.
  d.fill(0, fine);
  for (let z = 0; z < 16; z++)
    for (let y = 0; y < 16; y++)
      for (let x = 0; x < 16; x++) {
        d[fine++] = grid[cell(x + 8, y, z + 8)];
        const p = cell(x * 2, y * 2, z * 2);
        d[coarse++] =
          grid[p] ||
          grid[p + 1] ||
          grid[p + 32] ||
          grid[p + 33] ||
          grid[p + 1024] ||
          grid[p + 1025] ||
          grid[p + 1056] ||
          grid[p + 1057];
      }
}

function distanceField(d, grid) {
  let q = d[4];
  for (let z = 0.5; z < 32; z++)
    for (let y = 0.5; y < 32; y++)
      for (let x = 0.5; x < 32; x++) {
        let distance = Math.min(x, y, z);
        for (let b = 8; b < 26; b += 6) {
          const dx = Math.max(d[b] - x, x - d[b + 3]),
            dy = Math.max(-y, y - d[b + 4]),
            dz = Math.max(d[b + 2] - z, z - d[b + 5]);
          const far = Math.max(dx, dy, dz);
          if (far >= distance) continue;
          const a = Math.max(dx, 0),
            c = Math.max(dy, 0),
            e = Math.max(dz, 0);
          distance = Math.min(distance, far <= 0 ? far : Math.sqrt(a * a + c * c + e * e));
        }
        d[q++] = distance;
        d[q++] = grid[cell(x - 0.5, y - 0.5, z - 0.5)];
      }
}

function probes(d, grid) {
  let q = d[4];
  for (let z = 2; z < 32; z += 4)
    for (let y = 2; y < 32; y += 4)
      for (let x = 2; x < 32; x += 4) {
        for (const step of [1, -1, 32, -32, 1024, -1024]) {
          const v = Math.abs(step) === 1 ? x : Math.abs(step) === 32 ? y : z;
          let p = cell(x, y, z),
            hit = 0;
          for (let i = step > 0 ? 31 - v : v; i > 0 && !hit; i--) {
            p += step;
            hit = grid[p];
          }
          d[q++] = hit;
        }
        q += 12;
      }
}

// Only synchronous scratch is shared. Geometry, visibility and light live in d.
function rebuild(d, model, build) {
  const { room, grid, stamps } = model;
  grid.set(room);
  for (let i = 0; i < boxes.length; i++) {
    const b = 8 + i * 6,
      offset = cell(Math.round(d[b]), 0, Math.round(d[b + 2]));
    const stamp = stamps[i];
    for (let j = 0; j < stamp.length; j += 2) grid[offset + stamp[j]] = stamp[j + 1];
  }
  if (build !== octree) d[6] = 0;
  build(d, grid);
}

export function lightingScene(id, title, solve) {
  const build = { svogi: octree, sdfgi: distanceField, vxgi: clipmaps, 'probe-gi': probes }[id];
  // At most nine layers of occupied 2x2x2 cells below height 18.
  const capacity = {
    svogi: 8 * (1 + 8 + 64 + 512 + 16 * 16 * 9),
    sdfgi: 65536,
    vxgi: 45640,
    'probe-gi': 9216,
  }[id];
  const models = new Map();
  return lab({
    name: 'example-' + id,
    title,
    entityLabel: 'Lightmap resolution',
    counts: [16, 32, 48],
    tolerance: 1e-8,
    length(n) {
      if (!models.has(n)) models.set(n, prepare(n));
      const { texels } = models.get(n);
      return texels.length + capacity + (id === 'svogi' || id === 'sdfgi' ? texels[3] * 5 : 0);
    },
    init(d, n) {
      const model = models.get(n);
      d.set(model.texels);
      d[5] = d[4] + capacity;
      d[29] = d[5];
      rebuild(d, model, build);
    },
    beforeStep(d, n) {
      if (!d[26]) return;
      const i = d[26] - 1,
        b = 8 + 6 * i,
        x = d[27],
        z = d[28];
      d.fill(0, 26, 29);
      if (x === d[b] && z === d[b + 2]) return;
      const model = models.get(n),
        box = boxes[i];
      const dx = x - box[0],
        dz = z - box[2];
      if (build === octree && d[6]) invalidate(d, b, x, z);
      d[b] = x;
      d[b + 2] = z;
      d[b + 3] = box[3] + dx;
      d[b + 5] = box[5] + dz;
      const [start, end] = model.ranges[i];
      for (let p = start; p < end; p += 16) {
        d[p] = model.texels[p] + dx;
        d[p + 2] = model.texels[p + 2] + dz;
      }
      rebuild(d, model, build);
    },
    step(d, n) {
      direct(d);
      solve(d, n);
    },
  });
}
