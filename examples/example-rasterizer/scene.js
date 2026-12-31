import { lab } from '../engine/lab/scene.js';
// Integrate in-scattered light from the eye to the visible surface.
// The light projection is affine, so march directly in shadow-map space.
function fog(d, n) {
  if (d[17] <= 0.0) {
    return;
  }
  let w = d[0];
  let stride = Math.trunc(w);
  let lx = d[5];
  let lz = d[6];
  let ex = 5.0 * d[1] * d[4];
  let ey = 5.0 * d[3];
  let ez = 5.0 * d[2] * d[4];
  let h = ex * lx + ez * lz;
  let ox = w * (0.5 + 0.16 * (ex * lz - ez * lx));
  let oy = w * (0.5 + 0.16 * (h * 0.8 - ey * 0.6));
  let oz = -0.6 * h - 0.8 * ey;
  let i = 0;
  while (i < n) {
    let u = (((i % stride) + 0.5) / w - 0.5) / 1.27;
    let v = ((Math.trunc(i / stride) + 0.5) / w - 0.385) / 1.27;
    let forward = v * d[3] - d[4];
    let dx = u * d[2] + forward * d[1];
    let dy = -v * d[4] - d[3];
    let dz = forward * d[2] - u * d[1];
    let dh = dx * lx + dz * lz;
    let dt = Math.min(7.0, d[32 + n + i]) / 12.0;
    let sx = w * 0.16 * (dx * lz - dz * lx) * dt;
    let sy = w * 0.16 * (dh * 0.8 - dy * 0.6) * dt;
    let sz = (-0.6 * dh - 0.8 * dy) * dt;
    let x = ox + sx * 0.5;
    let y = oy + sy * 0.5;
    let z = oz + sz * 0.5;
    let height = ey + dy * dt * 0.5;
    let transmission = 1.0;
    let scatter = 0.0;
    let rate = d[17] * dt;
    let rise = dy * dt;
    let j = 0;
    while (j < 12) {
      let amount = 0.72 - height * 0.38;
      if (amount > 0.0) {
        if (amount > 1.0) {
          amount = 1.0;
        }
        let density = rate * amount;
        let weight = (transmission * density) / (1.0 + density);
        // The tallest sphere reaches 0.52. Light travels upward, and
        // the 0.08 margin exceeds a texel at the smallest map size.
        if (
          height > 0.6 ||
          x < 0.0 ||
          x >= w ||
          y < 0.0 ||
          y >= w ||
          z <= d[32 + Math.trunc(y) * stride + Math.trunc(x)] + 0.012
        ) {
          scatter += weight;
        }
        transmission -= weight;
      }
      x += sx;
      y += sy;
      z += sz;
      height += rise;
      j += 1;
    }
    let p = 32 + 2 * n + 3 * i;
    let veil = 1.0 - transmission;
    d[p] = transmission * d[p] + 110.0 * veil + 145.0 * scatter;
    d[p + 1] = transmission * d[p + 1] + 125.0 * veil + 113.0 * scatter;
    d[p + 2] = transmission * d[p + 2] + 165.0 * veil + 62.0 * scatter;
    i += 1;
  }
}

// Four sphere proxies in two bounding spheres. Refit both branches on motion.
// Sphere records are xyz, radius, RGB. The two silver spheres reflect recursively.
function mirrors(d, n, objects, ids) {
  let limit = Math.trunc(d[18]);
  if (limit == 0) {
    return;
  }
  let branch = 0;
  while (branch < 2) {
    let a = objects + 14 * branch;
    let box = objects + 28 + 4 * branch;
    let span = 0.0;
    let channel = 0;
    while (channel < 3) {
      let delta = (d[a + 7 + channel] - d[a + channel]) * 0.5;
      span += delta * delta;
      d[box + channel] = d[a + channel] + delta;
      channel += 1;
    }
    d[box + 3] = Math.sqrt(span) + Math.max(d[a + 3], d[a + 10]);
    branch += 1;
  }
  let stride = Math.trunc(d[0]);
  let i = 0;
  while (i < n) {
    let id = i;
    i += 1;
    if (d[ids + id] < 4.0) {
      continue;
    }
    let u = (((id % stride) + 0.5) / d[0] - 0.5) / 1.27;
    let v = ((Math.trunc(id / stride) + 0.5) / d[0] - 0.385) / 1.27;
    let forward = v * d[3] - d[4];
    let dx = u * d[2] + forward * d[1];
    let dy = -v * d[4] - d[3];
    let dz = forward * d[2] - u * d[1];
    let depth = d[32 + n + id];
    let x = 5.0 * d[1] * d[4] + depth * dx;
    let y = 5.0 * d[3] + depth * dy;
    let z = 5.0 * d[2] * d[4] + depth * dz;
    let inv = 1.0 / Math.sqrt(dx * dx + dy * dy + dz * dz);
    dx *= inv;
    dy *= inv;
    dz *= inv;
    let surface = objects + 7 * (Math.trunc(d[ids + id]) - 2);
    let p = 32 + 2 * n + 3 * id;
    let energy = 0.78;
    d[p] *= 0.22;
    d[p + 1] *= 0.22;
    d[p + 2] *= 0.22;
    let bounce = 0;
    while (bounce < limit) {
      let nx = x - d[surface];
      let ny = y - d[surface + 1];
      let nz = z - d[surface + 2];
      let k = (2.0 * (nx * dx + ny * dy + nz * dz)) / (nx * nx + ny * ny + nz * nz);
      dx -= k * nx;
      dy -= k * ny;
      dz -= k * nz;
      let nearest = 100.0;
      let hit = 0;
      branch = 0;
      while (branch < 2) {
        let bound = objects + 28 + 4 * branch;
        let j = objects + 14 * branch;
        branch += 1;
        let bx = d[bound] - x;
        let by = d[bound + 1] - y;
        let bz = d[bound + 2] - z;
        let dot = bx * dx + by * dy + bz * dz;
        if (dot * dot + d[bound + 3] * d[bound + 3] < bx * bx + by * by + bz * bz) {
          continue;
        }
        let end = j + 14;
        while (j < end) {
          if (j != surface) {
            let rx = d[j] - x;
            let ry = d[j + 1] - y;
            let rz = d[j + 2] - z;
            let t = rx * dx + ry * dy + rz * dz;
            let disc = t * t + d[j + 3] * d[j + 3] - rx * rx - ry * ry - rz * rz;
            if (disc > 0.0) {
              let distance = t - Math.sqrt(disc);
              if (distance > 0.001 && distance < nearest) {
                hit = j;
                nearest = distance;
              }
            }
          }
          j += 7;
        }
      }
      bounce += 1;
      if (bounce > 1) {
        d[23] += 1.0;
      }
      if (hit == 0) {
        let sky = 0.5 + 0.5 * dy;
        d[p] += energy * (126.0 + 118.0 * sky);
        d[p + 1] += energy * (142.0 + 102.0 * sky);
        d[p + 2] += energy * (168.0 + 84.0 * sky);
        break;
      }
      x += dx * nearest;
      y += dy * nearest;
      z += dz * nearest;
      surface = hit;
      let light =
        (0.6 * ((x - d[hit]) * d[5] + (z - d[hit + 2]) * d[6]) + 0.8 * (y - d[hit + 1])) / d[hit + 3];
      let share = 1.0;
      if (hit >= objects + 14 && bounce < limit) {
        share = 0.22;
      }
      let shade = energy * share * (0.45 + 0.6 * Math.max(0.0, light));
      d[p] += shade * d[hit + 4];
      d[p + 1] += shade * d[hit + 5];
      d[p + 2] += shade * d[hit + 6];
      if (share == 1.0) {
        break;
      }
      energy *= 0.78;
    }
  }
}

// Reflect the camera ray about the floor normal in view space. March
// against camera depth, rejecting off-screen points and large depth gaps.
// Only read object pixels, never previously composited floor pixels.
function floorReflection(d, n, ids) {
  if (d[19] <= 0.0) {
    return;
  }
  let w = d[0];
  let stride = Math.trunc(w);
  // Reuse diffusion scratch after the vertical pass. Bounds need four
  // words per row, and the 3.5-unit march needs at most 36 four-word taps.
  let bounds = ids + n;
  let taps = bounds + 4 * stride;
  let row = 0;
  while (row < stride) {
    let nearZ = 99.0;
    let farZ = 0.0;
    let left = w;
    let right = 0.0;
    let col = 0;
    while (col < stride) {
      let point = row * stride + col;
      if (d[ids + point] > 1.0) {
        let z = d[32 + n + point];
        if (z < nearZ) {
          nearZ = z;
        }
        if (z > farZ) {
          farZ = z;
        }
        if (left == w) {
          left = col;
        }
        right = col + 1;
      }
      col += 1;
    }
    let b = bounds + 4 * row;
    d[b] = nearZ;
    d[b + 1] = farZ;
    d[b + 2] = left;
    d[b + 3] = right;
    row += 1;
  }

  // The floor is horizontal and the camera has no roll. Depth depends
  // only on the row. Keep the original march distances and refine each
  // hit with the pixel's actual depth, including at projection boundaries.
  row = 0;
  while (row < stride) {
    let first = row * stride;
    let v = ((row + 0.5) / w - 0.385) / 1.27;
    row += 1;
    let dot = v * d[4] + d[3];
    if (dot <= 0.0) {
      continue;
    }
    let ry = v - 2.0 * dot * d[4];
    let rz = 1.0 - 2.0 * dot * d[3];
    let plane = (5.0 * d[3] + 1.0) / dot;
    let t = 0.025;
    let last = 0.0;
    let end = taps;
    while (t < 3.5) {
      let viewZ = plane + t * rz;
      if (viewZ <= 0.1) {
        break;
      }
      let y = w * (0.385 + (1.27 * (v * plane + ry * t)) / viewZ);
      if (y < -0.000001 || y >= w + 0.000001) {
        break;
      }
      let line = Math.floor(y);
      let low = 0.0;
      let high = w;
      if (y - line > 0.000001 && y - line < 0.999999) {
        let bound = bounds + 4 * Math.trunc(line);
        low = d[bound + 2];
        high = d[bound + 3];
        if (viewZ < d[bound] - 0.015001 || viewZ >= d[bound + 1] + 1.500001) {
          high = 0.0;
        }
      }
      if (low < high) {
        d[end] = t;
        d[end + 1] = last;
        d[end + 2] = low;
        d[end + 3] = high;
        end += 4;
      }
      last = t;
      t += 0.04 + 0.045 * t;
    }
    if (end == taps) {
      continue;
    }
    let col = 0;
    while (col < stride) {
      let id = first + col;
      col += 1;
      if (d[ids + id] != 1.0) {
        continue;
      }
      let u = ((col - 0.5) / w - 0.5) / 1.27;
      let depth = d[32 + n + id];
      let tap = taps;
      while (tap < end) {
        let distance = d[tap];
        let previous = d[tap + 1];
        tap += 4;
        let z = depth + distance * rz;
        let sx = w * (0.5 + (1.27 * u * (depth + distance)) / z);
        if (sx < d[tap - 2] || sx >= d[tap - 1]) {
          continue;
        }
        let sy = w * (0.385 + (1.27 * (v * depth + ry * distance)) / z);
        if (sy < 0.0 || sy >= w) {
          break;
        }
        let sample = Math.trunc(sy) * stride + Math.trunc(sx);
        let gap = z - d[32 + n + sample];
        if (d[ids + sample] > 1.0 && gap >= -0.015 && gap < 1.5) {
          // Refine the first crossing to avoid bands on a glossy floor.
          let lo = previous;
          let hi = distance;
          let k = 0;
          while (k < 4) {
            let mid = (lo + hi) * 0.5;
            let mz = depth + mid * rz;
            let mx = w * (0.5 + (1.27 * u * (depth + mid)) / mz);
            let my = w * (0.385 + (1.27 * (v * depth + ry * mid)) / mz);
            let probe = Math.trunc(my) * stride + Math.trunc(mx);
            if (d[ids + probe] > 1.0 && mz >= d[32 + n + probe] - 0.015) {
              sample = probe;
              hi = mid;
            } else {
              lo = mid;
            }
            k += 1;
          }
          distance = hi;
          let strength = d[19] * (1.0 - distance / 3.5);
          let p = 32 + 2 * n + 3 * id;
          let q = 32 + 2 * n + 3 * sample;
          d[p] += strength * (d[q] - d[p]);
          d[p + 1] += strength * (d[q + 1] - d[p + 1]);
          d[p + 2] += strength * (d[q + 2] - d[p + 2]);
          d[24] += 1.0;
          break;
        }
      }
    }
  }
}

// Screen-space approximation of subsurface scattering on the wax sphere.
// Diffuse red farther than blue, renormalizing at silhouettes and depth edges.
function diffuse(d, n, ids) {
  if (d[20] <= 0.0) {
    return;
  }
  let scratch = ids + n;
  let stride = Math.trunc(d[0]);
  let axis = 0;
  while (axis < 2) {
    let from = 32 + 2 * n;
    let to = scratch;
    let delta = 1;
    if (axis == 1) {
      from = scratch;
      to = 32 + 2 * n;
      delta = stride;
    }
    let i = 0;
    while (i < n) {
      let id = i;
      i += 1;
      if (d[ids + id] != 2.0) {
        continue;
      }
      let pos = id % stride;
      if (axis == 1) {
        pos = Math.trunc(id / stride);
      }
      let k = 0;
      while (k < 3) {
        let p = from + 3 * id + k;
        let sum = d[p];
        let weight = 1.0;
        let radius = d[20] * d[0] * 0.012 * (3.0 - k);
        let j = 1;
        while (j <= 5) {
          let offset = Math.trunc(0.5 + (radius * j) / 5.0);
          let w = 1.0 - j / 6.0;
          if (offset <= pos) {
            let left = id - offset * delta;
            if (d[ids + left] == 2.0 && Math.abs(d[32 + n + left] - d[32 + n + id]) < 0.3) {
              sum += w * d[from + 3 * left + k];
              weight += w;
            }
          }
          if (pos + offset < stride) {
            let right = id + offset * delta;
            if (d[ids + right] == 2.0 && Math.abs(d[32 + n + right] - d[32 + n + id]) < 0.3) {
              sum += w * d[from + 3 * right + k];
              weight += w;
            }
          }
          j += 1;
        }
        d[to + 3 * id + k] = sum / weight;
        k += 1;
      }
    }
    axis += 1;
  }
}

// Layout: 32 controls/temporary values, light depth, camera depth, RGB, xyz+normal triangles, sphere records, material IDs, diffusion scratch.
// Pass zero rasterizes an orthographic light view. Pass one uses reciprocal depth.
function step(d, n) {
  const [width, sinYaw, cosYaw, sinPitch, cosPitch, lightX, lightZ] = d;
  const stride = Math.trunc(width);
  const cameraDepth = 32 + n;
  const colors = cameraDepth + n;
  const firstTriangle = colors + 3 * n;
  const specOffset = 0.6 * cosPitch * (sinYaw * lightX + cosYaw * lightZ);
  const end = firstTriangle + 18 * Math.trunc(d[7]);
  const objects = end,
    ids = end + 64;
  d[23] = d[24] = 0;
  d[objects] = d[21];
  d[objects + 2] = d[22];
  let i = 0;
  while (i < n) {
    d[ids + i] = 0;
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
      // Shade the floor last so foreground samples reject it before PCF.
      const cursor = base;
      if (pass == 1) {
        base += 36;
        if (base >= end) {
          base -= end - firstTriangle;
        }
      }
      const material = base < firstTriangle + 36 ? 1 : 2 + Math.trunc((base - firstTriangle - 36) / 23040);
      const moveX = material === 2 ? d[21] : 0,
        moveZ = material === 2 ? d[22] : 0;
      let minX = width;
      let minY = width;
      let maxX = 0.0;
      let maxY = 0.0;
      let j = 0;
      while (j < 3) {
        const p = base + 6 * j;
        const x = d[p] + moveX;
        const y = d[p + 1];
        const z = d[p + 2] + moveZ;
        let u, v;
        let q = 1;
        if (pass === 0) {
          const h = x * lightX + z * lightZ;
          u = (x * lightZ - z * lightX) * 0.16;
          v = (h * 0.8 - y * 0.6) * 0.16;
        } else {
          const h = x * sinYaw + z * cosYaw;
          q = 1.0 / (5.0 - h * cosPitch - y * sinPitch);
          u = (x * cosYaw - z * sinYaw) * q * 1.27;
          v = (h * sinPitch - y * cosPitch) * q * 1.27;
        }
        u = (u + 0.5) * width;
        if (pass == 1) {
          v -= 0.115;
        }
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
      const originX = d[10],
        originY = d[13];
      const ax = d[8] - originX;
      const ay = d[11] - originY;
      const bx = d[9] - originX;
      const by = d[12] - originY;
      const det = ax * by - ay * bx;
      // Only the closed, outward-wound spheres can discard back faces.
      if ((material > 1 && det > 0.0) || Math.abs(det) < 0.000001) {
        base = cursor + 18;
        continue;
      }
      // Clip once per triangle and keep the edge terms constant along a scanline.
      maxX = Math.min(maxX, width - 1);
      maxY = Math.min(maxY, width - 1);
      const firstX = Math.max(0, Math.floor(minX));
      const qa = d[14],
        qb = d[15],
        qc = d[16];
      let row = Math.max(0, Math.floor(minY));
      while (row <= maxY) {
        let col = firstX;
        const dy = row + 0.5 - originY;
        const dyBx = dy * bx,
          axDy = ax * dy;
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
          const x = a * d[base] + b * d[base + 6] + c * d[base + 12] + moveX;
          const y = a * d[base + 1] + b * d[base + 7] + c * d[base + 13];
          const z = a * d[base + 2] + b * d[base + 8] + c * d[base + 14] + moveZ;
          const h = x * lightX + z * lightZ;
          const ld = -0.6 * h - 0.8 * y;
          if (pass === 0) {
            d[32 + id] = Math.min(ld, d[32 + id]);
            continue;
          }
          d[cameraDepth + id] = depth;
          // Shadowed pixels need neither an interpolated normal nor a specular highlight.
          let light = 0,
            spec = 0;
          const sx = (0.5 + 0.16 * (x * lightZ - z * lightX)) * width;
          const sy = (0.5 + 0.16 * (h * 0.8 - y * 0.6)) * width;
          const shadow =
            sx >= 0 &&
            sy >= 0 &&
            sx < width &&
            sy < width &&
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
          let shade = 0.52 + 0.53 * Math.max(light, 0.0);
          if (material == 1 && sx >= 1.0 && sy >= 1.0 && sx < width - 1.0 && sy < width - 1.0) {
            let visibility = 0.0;
            let column = Math.trunc(sx);
            let line = Math.trunc(sy) - 1;
            let endLine = line + 3;
            while (line < endLine) {
              let mid = 32 + line * stride + column;
              let receiver = ld - ((line + 0.5 - sy) * 4.6875) / width;
              if (receiver <= d[mid - 1] + 0.015) {
                visibility += 1.0;
              }
              if (receiver <= d[mid] + 0.015) {
                visibility += 1.0;
              }
              if (receiver <= d[mid + 1] + 0.015) {
                visibility += 1.0;
              }
              line += 1;
            }
            shade = 0.52 + (0.424 * visibility) / 9.0;
          }
          d[ids + id] = material;
          const albedo = objects + 7 * (material - 2) + 4;
          let red = material === 1 ? 176 : d[albedo];
          let green = material === 1 ? 193 : d[albedo + 1];
          const blue = material === 1 ? 215 : d[albedo + 2];
          if (material == 2 && d[20] > 0.0) {
            const thickness = Math.max(
              0.0,
              -2.0 * (0.6 * ((x - moveX) * lightX + (z - moveZ) * lightZ) + 0.8 * (y + 0.24)),
            );
            const transmitted = (d[20] * 0.11 * thickness) / (0.08 + thickness * thickness);
            red += 140.0 * transmitted;
            green += 32.0 * transmitted;
          }
          const pixel = colors + 3 * id;
          d[pixel] = red * shade + 90.0 * spec;
          d[pixel + 1] = green * shade + 90.0 * spec;
          d[pixel + 2] = blue * shade + 90.0 * spec;
        }
        row += 1.0;
      }
      base = cursor + 18;
    }
    pass += 1;
  }
  diffuse(d, n, ids);
  mirrors(d, n, objects, ids);
  floorReflection(d, n, ids);
  fog(d, n);
}

// Four 32 x 20 sphere grids, two triangles per cell, plus the floor.
const triangleWords = 36 + 4 * 23040;
export const materials = (n) => 32 + 5 * n + triangleWords + 64;
export const sceneDefinition = lab({
  name: 'example-rasterizer',
  title: 'CPU lighting and reflections',
  step,
  entityLabel: 'pixels',
  counts: [16384, 65536, 147456, 262144, 589824],
  defaultCount: 65536,
  length: (n) => materials(n) + 4 * n,
  init(d, n) {
    d.set([Math.sqrt(n), 0, 1, 0.45, Math.sqrt(1 - 0.45 ** 2), -0.6, 0.8]);
    // fog, bounce limit, SSR strength, wax radius, sphere x/z, two counters
    d.set([0.12, 3, 0.48, 1.6, -0.56, 0], 17);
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
    const spheres = [
      [0, -0.24, 0, 0.76, 255, 119, 95],
      [0.42, -0.52, -1.03, 0.48, 83, 197, 174],
      [0.78, -0.46, 0.24, 0.54, 156, 170, 225],
      [-0.12, -0.7, 1.06, 0.3, 249, 189, 96],
    ];
    d.set(spheres.flat(), 32 + 5 * n + triangleWords);
    for (const [cx, cy, cz, r0] of spheres) {
      function vertex(i, j) {
        let a = (i * Math.PI) / 16,
          b = (j * Math.PI) / 20,
          r = Math.sin(b),
          x = r * Math.cos(a),
          z = r * Math.sin(a),
          y = Math.cos(b);
        return [cx + r0 * x, cy + r0 * y, cz + r0 * z, x, y, z];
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
    }
  },
});
