// Shared geometry for the picker and both tracers. The last ball emits light.
export const initialObjects = [
  [-1.45, 0.88, -0.27, 0.88],
  [0.55, 1.15, -0.84, 1.15],
  [1.85, 0.58, 0.33, 0.58],
  [-0.36, 0.43, 1.02, 0.43],
  [-1.95, 0.22, 1.08, 0.22],
  [-1.78, 2.34, 1.48, 0.17],
];

// Invert the same off-axis projection as trace(), including object-fit: contain.
// Leave directions unnormalized so a constant depth spans the image plane.
export function pointerRay(canvas, camera, event) {
  const rect = canvas.getBoundingClientRect();
  const width = Math.min(rect.width, rect.height * 16 / 9);
  if (!width) { return null; }
  const x = (event.clientX - rect.left - rect.width / 2) / width;
  const y = (event.clientY - rect.top - rect.height / 2) / width;
  const [ox, oy, oz, cy, sy, cp, sp, zoom, offsetX, offsetY] = camera;
  const u = x * 1.04 * zoom + offsetX;
  const v = (-0.25 - y * 1.04) * zoom + offsetY;
  const forward = cp + v * sp;
  return {
    inside: Math.abs(x) <= 0.5 && Math.abs(y) <= 9 / 32,
    eye: [ox, oy, oz],
    direction: [u * cy - forward * sy, v * cp - sp, -u * sy - forward * cy],
  };
}

const dot = (a, b) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];

export function pickObject(objects, ray) {
  if (!ray?.inside) { return null; }
  const { eye, direction } = ray;
  const a = dot(direction, direction);
  let pick = null;
  objects.forEach((ball, index) => {
    const delta = eye.map((x, i) => x - ball[i]);
    const b = dot(delta, direction);
    const d = b * b - a * (dot(delta, delta) - ball[3] * ball[3]);
    if (d <= 0 || b >= 0) { return; }
    const depth = (-b - Math.sqrt(d)) / a;
    if (depth <= 0 || (pick && depth >= pick.depth)) { return; }
    pick = { index, depth, start: ball, direction };
  });
  return pick;
}

export function dragObject(objects, pick, ray) {
  const { index, start, depth, direction } = pick;
  const radius = start[3];
  const shift = ray.direction.map((v, i) => (v - direction[i]) * depth);
  // Follow the floor toward the camera when dragging below the resting height.
  if (start[1] + shift[1] < radius && ray.direction[1] < -0.001) {
    const extra = (radius - start[1] - shift[1]) / ray.direction[1];
    for (let i = 0; i < 3; i++) { shift[i] += extra * ray.direction[i]; }
  }
  const pos = shift.map((v, i) => start[i] + v);
  // Keep solids separated and within the orbit of the camera.
  for (let pass = 0; pass < 5; pass++) {
    pos[1] = Math.max(radius, Math.min(4.5, pos[1]));
    const bound = Math.max(1, Math.hypot(pos[0], pos[2]) / (4.6 - radius));
    pos[0] /= bound;
    pos[2] /= bound;
    let clear = true;
    for (const other of objects) {
      if (other === objects[index]) { continue; }
      const delta = pos.map((x, i) => x - other[i]);
      const distance = Math.hypot(...delta);
      const limit = radius + other[3];
      if (distance >= limit - 1e-6) { continue; }
      if (!distance) { return objects; }
      clear = false;
      for (let i = 0; i < 3; i++) { pos[i] += delta[i] * (limit / distance - 1); }
    }
    if (clear) {
      const next = objects.slice();
      next[index] = [...pos, radius];
      return next;
    }
  }
  return objects;
}
