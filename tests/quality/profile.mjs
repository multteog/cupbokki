// Collect BigInt counters only from instrumented instances. Sum all variants
// before serializing so no counter passes through a lossy Number conversion.
import { createConfiguration, resolveVariant } from '../../examples/engine/core/backend.js';
import { loadWasmModule } from '../../examples/engine/core/wasm_loader.js';
import { variantNamesOf } from '../../examples/tools/benchmark_runner.js';

export function collectCounters(exports, counts = new Map()) {
  for (const [name, counter] of Object.entries(exports)) {
    if (!name.startsWith('cupbokki.profile.v1.')) continue;
    const count = BigInt.asUintN(64, counter.value) + (counts.get(name) ?? 0n);
    if (count >= 1n << 64n) throw Error('Profile count overflow');
    counts.set(name, count);
  }
  if (!counts.size) throw Error('Build with --profile-generate first');
  return counts;
}

export function serializeProfile(counts) {
  return '{\n' + Array.from(counts, ([key, n]) => JSON.stringify(key) + ': ' + n).join(',\n') + '\n}\n';
}

// Train on the smallest scene with a separate seed. Initialization is
// included in the profile but training is never timed as optimized code.
export async function trainScene(scene, bytes) {
  const counts = new Map();
  for (const variant of variantNamesOf(scene)) {
    const def = resolveVariant(scene, variant);
    const count = (def.benchmarkCounts ?? def.counts)[0];
    const loaded = await loadWasmModule(bytes);
    const engine = await scene.createWasmBackend(loaded);
    try {
      engine.initialize(createConfiguration(def, {count, seed: 2}));
      for (let i = 0; i < 12; i++) engine.step(def.fixedDeltaSeconds ?? 1 / 60);
      collectCounters(loaded.exports, counts);
    } finally {
      engine.dispose?.();
    }
  }
  return serializeProfile(counts);
}
