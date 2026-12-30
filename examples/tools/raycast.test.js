import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { compilerPath, libraryFolders } from './paths.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';

const probe = `import heap "heap.bokki";
import tree "raycast/hierarchy3.bokki";
import rays "raycast/traversal3.bokki";
tree.Hierarchy3 h;

export f32* allocate(u32 count) {
    heap.reset();
    tree.allocate(&h, count);
    return h.vertices;
}
export u32 build(u32 count) {
    tree.build(&h, count);
    return h.nodeCount;
}
export i32 hit(f32 x, f32 y, f32 z, f32 dx, f32 dy, f32 dz, f32 limit) {
    rays.Hit nearest = rays.closestHit(&h, x, y, z, dx, dy, dz, limit);
    i32 shadow = rays.anyHit(&h, x, y, z, dx, dy, dz, limit);
    if (nearest.slot < 0) {
        return -1 - shadow;
    }
    if (shadow == 0) {
        return -3;
    }
    return cast(i32, h.order[cast(u32, nearest.slot)]);
}`;

test('BVH handles collapsed axes, signed zero, shared slab boundaries and finite limits', async () => {
  const dir = mkdtempSync(join(tmpdir(), 'cupbokki-ray-'));
  try {
    const src = join(dir, 'probe.bokki');
    const out = join(dir, 'probe.wasm');
    writeFileSync(src, probe);
    for (const flags of [[], ['--optimize', '2'], ['--shrink'], ['--safe', '--optimize', '2']]) {
      execFileSync(compilerPath(), [src, ...libraryFolders.flatMap(path => ['--library', path]),
        ...flags, '--validate', '--output', out]);
      const { exports: w } = await loadWasmModule(readFileSync(out));
      const address = w.allocate(16);
      const vertices = new Float32Array(w.memory.buffer, address, 16 * 9);
      for (const gap of [0, 2]) {
        for (let i = 0; i < 16; i++) {
          const x = gap * i;
          vertices.set([x, 0, 0, x + 1, 0, 0, x, 1, 0], 9 * i);
        }
        assert.ok(w.build(16) > 1);
        for (const zero of [0, -0]) {
          for (const side of [-1, 1]) {
            for (const x of [0, 1, 0.25]) {
              const hit = w.hit(x, 0, side, zero, zero, -side, 2);
              assert.ok(hit >= 0 && hit < 16);
              if (gap) assert.equal(hit, 0);
              assert.equal(w.hit(x, 0, side, zero, zero, -side, 0.5), -1);
            }
            assert.equal(w.hit(-1, 0, side, zero, zero, -side, 2), -1);
            if (gap) {
              // Visit both child references at every level. Primary and
              // shadow rays must agree at the strict distance cutoff.
              for (let i = 0; i < 16; i++) {
                const x = gap * i + 0.25;
                assert.equal(w.hit(x, 0.25, side, zero, zero, -side, 2), i);
                assert.equal(w.hit(x, 0.25, side, zero, zero, -side, 1), -1);
                assert.equal(w.hit(x + 1, 0.25, side, zero, zero, -side, 2), -1);
              }
            }
          }
        }
      }
    }
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});
