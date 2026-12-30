import { initialObjects } from './objects.js';
import { viewParameters } from './camera.js';
import { BACKEND_JS, copyBuffers, createWasmBackend } from '../core/backend.js';

const names = ['pixels'];
const widths = [128, 192, 256, 320, 480, 640, 960];
const area = w => w * w * 9 / 16;
const widthFor = count => widths.reduce((a, b) => Math.abs(area(a) - count) <= Math.abs(area(b) - count) ? a : b);

const renderWidth = config => Math.min(widthFor(config.count), config.preview ? 256 : Infinity);

// Same intersection order, double precision and random sequence as kernel.bokki.
function createJsBackend() {
  let indirect = 1;
  // One jittered camera pass per step. Accumulate linear RGB before displaying it.

  let eyeX, eyeY, eyeZ, cy, sy, cp, sp, zoom, offsetX, offsetY;
  let pixels = null;
  const balls = new Float64Array(24);
  let width = 0;
  let height = 0;
  let sample = 0;
  let rng = 1;
  let distance = 0.0;
  let material = 0;
  let nx = 0.0;
  let ny = 0.0;
  let nz = 0.0;

  function initialize(w, seed) {
    width = w;
    height = w * 9 / 16;
    if (pixels?.length === width * height * 3) { pixels.fill(0); }
    else { pixels = new Float64Array(width * height * 3); }
    sample = 0;
    rng = seed >>> 0;
  }

  function random() {
    rng = (Math.imul(rng, 1664525) + 1013904223) >>> 0;
    return (rng >>> 8) / 16777216.0;
  }

  function sphere(x, y, z, dx, dy, dz, radius, id) {
    let b = x * dx + y * dy + z * dz;
    let d = b * b - (x * x + y * y + z * z - radius * radius);
    if (d <= 0.0 || b >= 0.0) { return; }
    let t = -b - Math.sqrt(d);
    if (t < 0.0001 || t >= distance) { return; }
    distance = t;
    material = id;
    nx = (x + dx * t) / radius;
    ny = (y + dy * t) / radius;
    nz = (z + dz * t) / radius;
  }

  function objects(x, y, z, dx, dy, dz) {
    sphere(x - balls[0], y - balls[1], z - balls[2], dx, dy, dz, balls[3], 2);
    sphere(x - balls[4], y - balls[5], z - balls[6], dx, dy, dz, balls[7], 3);
    sphere(x - balls[8], y - balls[9], z - balls[10], dx, dy, dz, balls[11], 4);
    sphere(x - balls[12], y - balls[13], z - balls[14], dx, dy, dz, balls[15], 5);
    sphere(x - balls[16], y - balls[17], z - balls[18], dx, dy, dz, balls[19], 4);
  }

  function trace(index, u, v, indirect) {
    let x = eyeX;
    let y = eyeY;
    let z = eyeZ;
    u = u * zoom + offsetX;
    v = v * zoom + offsetY;
    let inv = 1.0 / Math.sqrt(1.0 + u*u + v*v);
    let forward = cp + v * sp;
    let dx = (u * cy - forward * sy) * inv;
    let dy = (v * cp - sp) * inv;
    let dz = (-u * sy - forward * cy) * inv;
    let r = 0.0;
    let g = 0.0;
    let b = 0.0;
    let red = 1.0;
    let green = 1.0;
    let blue = 1.0;
    let bounce = 0;
    let visibleEmitter = true;
    while (bounce < 5) {
      bounce += 1;
      material = 0;
      distance = 1000.0;
      if (dy < -0.0001) {
        distance = -y / dy;
        material = 1;
        nx = 0.0; ny = 1.0; nz = 0.0;
      }
      objects(x, y, z, dx, dy, dz);
      if (visibleEmitter) {
        sphere(x - balls[20], y - balls[21], z - balls[22], dx, dy, dz, balls[23], 6);
        if (material == 6) {
          const facing = -(nx * dx + ny * dy + nz * dz);
          r += red * 2.6;
          g += green * (0.52 + facing * 1.35);
          b += blue * (0.09 + facing * 0.55);
          break;
        }
      }
      if (material == 0) {
        r += red * (0.78 - 0.43 * dy);
        g += green * (0.85 - 0.34 * dy);
        b += blue * (0.98 - 0.23 * dy);
        break;
      }
      x += dx * distance + nx * 0.0002;
      y += dy * distance + ny * 0.0002;
      z += dz * distance + nz * 0.0002;
      if (material == 3) {
        let twice = 2.0 * (dx * nx + dy * ny + dz * nz);
        dx -= twice * nx; dy -= twice * ny; dz -= twice * nz;
        red *= 0.87; green *= 0.92; blue *= 0.98;
        continue;
      }
      if (material == 1) {
        red *= 0.74; green *= 0.69; blue *= 0.66;
      } else if (material == 2) {
        red *= 0.95; green *= 0.34; blue *= 0.22;
      } else if (material == 4) {
        red *= 0.18; green *= 0.67; blue *= 0.54;
      } else {
        red *= 0.99; green *= 0.64; blue *= 0.13;
      }
      // Shadow queries overwrite the hit record. Keep this surface normal.
      let a = nx;
      let h = ny;
      let c = nz;
      // Sample a point within the lamp. Stop shadow tests at the light.
      visibleEmitter = false;
      const lx = balls[20] - x + balls[23] * (2.0 * random() - 1.0);
      const ly = balls[21] - y + balls[23] * (2.0 * random() - 1.0);
      const lz = balls[22] - z + balls[23] * (2.0 * random() - 1.0);
      const squared = lx*lx + ly*ly + lz*lz;
      const length = Math.sqrt(squared + 0.000001);
      const scale = 1.0 / length;
      const light = (a * lx + h * ly + c * lz) * scale * (10.0 / (3.0 + squared));
      if (light > 0.0) {
        material = 0;
        distance = length;
        objects(x, y, z, lx * scale, ly * scale, lz * scale);
        if (material == 0) {
          r += red * light * 0.84;
          g += green * light * 0.75;
          b += blue * light * 0.66;
        }
      }
      if (indirect == 0) {
        let ambient = 0.26 + 0.16 * h;
        r += red * ambient; g += green * ambient; b += blue * ambient;
        break;
      }
      // Normal plus a uniform sphere direction gives a cosine-weighted hemisphere.
      let len = 2.0;
      while (len >= 1.0 || len < 0.000001) {
        dx = random() * 2.0 - 1.0;
        dy = random() * 2.0 - 1.0;
        dz = random() * 2.0 - 1.0;
        len = dx*dx + dy*dy + dz*dz;
      }
      inv = 1.0 / Math.sqrt(len);
      dx = a + dx * inv; dy = h + dy * inv; dz = c + dz * inv;
      len = dx*dx + dy*dy + dz*dz;
      if (len < 0.000001) { break; }
      inv = 1.0 / Math.sqrt(len);
      dx *= inv; dy *= inv; dz *= inv;
    }
    if (sample == 0) {
      pixels[index] = r; pixels[index+1] = g; pixels[index+2] = b;
    } else {
      pixels[index] += r; pixels[index+1] += g; pixels[index+2] += b;
    }
  }

  function step(indirect) {
    let unit = 1.04 / (width);
    let row = 0;
    while (row < height) {
      let col = 0;
      while (col < width) {
        let u = ((col) + random()) * unit - 0.52;
        let v = 0.0425 - ((row) + random()) * unit;
        trace((row * width + col) * 3, u, v, indirect);
        col += 1;
      }
      row += 1;
    }
    sample += 1;
  }

  const buffers = { get pixels() { return pixels; } };
  return {
    name: BACKEND_JS, buffers, counts: {}, stateBufferNames: names,
    values: { get samples() { return sample; } },
    initialize(config) {
      indirect = config.preview ? 0 : 1;
      initialize(renderWidth(config), config.seed);
      (config.objects ?? initialObjects).forEach((ball, i) => balls.set(ball, i * 4));
      [eyeX, eyeY, eyeZ, cy, sy, cp, sp, zoom, offsetX, offsetY] = viewParameters(config.camera);
    },
    step() { step(indirect); },
    exportState() { return { buffers, scalars: { sample, rng } }; },
    importState(state) {
      copyBuffers(state.buffers, buffers, names);
      ({ sample, rng } = state.scalars);
    },
  };
}

export function tracingScene(name, title) {
  return {
    name, title, entityLabel: 'pixels', counts: widths.map(area),
    defaultCount: area(480), benchmarkCounts: [128, 192, 256].map(area),
    snapCount: count => area(widthFor(count)), renderWidth,
    fixedDeltaSeconds: 1 / 60, configuration: {}, wasmFile: 'scene.wasm',
    createJsBackend,
    createWasmBackend(module) {
      let indirect = 1;
      return createWasmBackend({
        module, stateBufferNames: names,
        buffers: { pixels: {
          type: Float64Array, address: e => e.image(), length: (_, config) => area(renderWidth(config)) * 3,
        } },
        counts: {}, values: { samples: e => e.samples() },
        initialize(e, config) {
          indirect = config.preview ? 0 : 1;
          e.initialize(renderWidth(config), config.seed);
          e.camera(...viewParameters(config.camera));
          (config.objects ?? initialObjects).forEach((ball, i) => e.place(i, ...ball));
        },
        step(e) { e.step(indirect); },
        exportScalars: e => ({ sample: e.samples(), rng: e.state() >>> 0 }),
        importScalars(e, scalars) { e.restore(scalars.sample, scalars.rng); },
      });
    },
    agreement: {
      count: area(128), steps: 8,
      buffers: { pixels: { absoluteTolerance: 0, relativeTolerance: 0 } },
    },
  };
}
