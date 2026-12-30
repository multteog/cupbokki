// Camera-independent traversal. Floor and walls never move: keep only the
// mip addresses, not visibility or radiance. The latter change on every drag.
export function conePlan(model, faces) {
  const { texels: d, stamps } = model;
  const base = d[4],
    firstBox = model.ranges[0][0];
  const data = [];
  const offset = () => base + 45640 + data.length;
  d[30] = firstBox;
  for (let p = 128; p < firstBox; p += 16) {
    for (let r = d[p + 9]; r < d[p + 9] + 15; r += 3) {
      const count = data.length;
      data.push(0);
      for (let t = 2; t < 48; t += Math.max(1, t * 0.45 * 0.7)) {
        let x = d[p] + d[r] * t,
          y = d[p + 1] + d[r + 1] * t,
          z = d[p + 2] + d[r + 2] * t;
        if (Math.min(x, y, z) < 0 || Math.max(x, y, z) >= 32) break;
        const fine = x >= 8 && x < 24 && y < 16 && z >= 8 && z < 24;
        let q = base + 4096 + (fine ? 0 : 22820),
          pitch = fine ? 1 : 2,
          w = 16;
        if (fine) {
          x -= 8;
          z -= 8;
        }
        while (pitch * 1.5 <= t * 0.45 && w > 1) {
          q += 4 * w * w * w;
          w >>= 1;
          pitch *= 2;
        }
        data.push(
          (q - base) / 4 + (Math.floor(x / pitch) + w * (Math.floor(y / pitch) + w * Math.floor(z / pitch))),
        );
        data[count]++;
      }
    }
  }
  // Four 16-bit word indices per arena slot. Indices are relative to the
  // volume and less than 11410, so the packed words are finite as f64.
  const routes = new Uint16Array(4 * Math.ceil(data.length / 4));
  routes.set(data);
  data.length = routes.length / 4;
  d[31] = offset();
  // Unit surface samples, independent of the resolution of the lightmap.
  for (const stamp of stamps) {
    data.push(stamp.length / 2);
    for (let i = 0; i < stamp.length; i += 2) data.push(stamp[i], stamp[i + 1]);
  }
  d[122] = offset();
  for (const f of faces) if (f.object >= 0) data.push(f.start, f.w, f.h);
  d[123] = offset();
  const plan = Float64Array.from(data);
  new Uint16Array(plan.buffer).set(routes);
  return plan;
}

export function initializeCones(d, model) {
  const { room } = model;
  const cell = (x, y, z) => x + 32 * y + 1024 * z;
  // Static receiver links. Moving geometry is voxelized by each backend.
  let fine = d[4],
    coarse = fine + 22820;
  for (let z = 0; z < 16; z++)
    for (let y = 0; y < 16; y++)
      for (let x = 0; x < 16; x++) {
        d[fine++] = room[cell(x + 8, y, z + 8)];
        d[coarse++] = room[cell(2 * x, 2 * y, 2 * z)];
      }
  d.set(model.plan, d[4] + 45640);
}
