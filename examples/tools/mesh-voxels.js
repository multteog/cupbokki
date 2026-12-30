// Run after build.js. Redirect stdout to save a reproducible measurement.
import { readFileSync } from 'node:fs';
import { cpus } from 'node:os';
import { compare } from '../example-mesh-voxels/compare.js';
import { sceneDefinition } from '../example-mesh-voxels/scene.js';

const bytes = readFileSync(new URL('../example-mesh-voxels/scene.wasm', import.meta.url));
const warmup = 12,
  steps = 50,
  measurements = [];
for (const count of sceneDefinition.counts) {
  const rows = await compare(bytes, count, warmup, steps);
  measurements.push({ count, rows });
}
console.log(
  JSON.stringify(
    {
      node: process.version,
      platform: process.platform,
      arch: process.arch,
      cpu: cpus()[0].model.trim(),
      wasmBytes: bytes.length,
      warmup,
      steps,
      measurements,
    },
    null,
    2,
  ),
);
