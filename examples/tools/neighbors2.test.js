import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { buildNearest } from '../engine/crowd/neighbors2.js';
import { loadWasmModule } from '../engine/core/wasm_loader.js';

test('nearest lists retain cell order on ties and ignore stale distances', () => {
  // Five agents share one cell. The sixth has no neighbors.
  const cells = {
    columns: 4, rows: 1, originX: 0, originY: 0, inverseCellSize: 0.25,
    itemCount: 6, cellStart: [0, 5, 5, 5, 6], cellItems: [0, 1, 3, 4, 5, 2],
  };
  const x = [1, 3, 2, 2, 2, 13];
  const y = [2, 2, 2, 1, 3, 2];
  for (const limit of [0, 1, 2, 4, 8]) {
    const counts = new Uint32Array(6).fill(99);
    const indices = new Uint32Array(6 * limit);
    const scratch = new Float32Array(limit).fill(-1);
    buildNearest(cells, x, y, 2, limit, counts, indices, scratch);
    for (const [slot, agent] of cells.cellItems.entries()) {
      const expected = cells.cellItems.map((id, i) => ({
        id, distance: (x[i] - x[slot]) ** 2 + (y[i] - y[slot]) ** 2,
      })).filter(item => item.id !== agent && item.distance < 4)
        .sort((a, b) => a.distance - b.distance).slice(0, limit).map(item => item.id);
      assert.equal(counts[agent], expected.length);
      assert.deepEqual(Array.from(indices.subarray(agent * limit, agent * limit + counts[agent])), expected);
    }
  }
});

test('Wasm stores one index per neighbor slot and shares distance scratch', async () => {
  const bytes = readFileSync(new URL('../example-crowd-2d/scene.wasm', import.meta.url));
  const { exports: api } = await loadWasmModule(bytes);
  const count = 4096;
  function endOfAgentStorage(limit) {
    api.allocate(count, 0, 0, 1, 64, 64, 4, 2, limit);
    return api.getBaseCosts();
  }
  // Doubling the limit adds eight indices per agent and bounded solver scratch.
  const growth = endOfAgentStorage(16) - endOfAgentStorage(8);
  const indices = count * 8 * Uint32Array.BYTES_PER_ELEMENT;
  assert.ok(growth >= indices && growth < indices + 1024, String(growth));
});
