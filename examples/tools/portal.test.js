import test from 'node:test';
import assert from 'node:assert/strict';
import * as searches from '../engine/navigation/mesh_search.js';
import * as funnels from '../engine/navigation/funnel.js';

test('A* and funnel use the same inset after a mesh replacement or generation reset', () => {
  const search = new searches.MeshSearch();
  const funnel = new funnels.Funnel();
  funnels.initialize(funnel, 2);
  const mesh = {
    polygonCount: 2, linkCount: 1,
    polygonFirstLink: new Uint32Array([0, 1, 1]),
    linkTargets: new Uint32Array([1]),
    linkPortals: new Float32Array(6),
  };
  for (const span of [3, 0.25, 0, 1]) {
    searches.initialize(search, mesh, 0, 0.25);
    // Like the Wasm host, fill portal coordinates after reserving the arrays.
    mesh.linkPortals.set([1, 0, 0, 1, span, 2]);
    const inset = Math.min(0.25 / span, 0.5);
    for (const generation of [0, 1, 0x7ffffff0]) {
      search.generation = generation;
      assert.equal(searches.findCorridor(search, mesh, 0, 0, 0, 0, 1, 2, 0, 0), 1);
      assert.equal(search.entryY[1], span * inset);
      assert.equal(search.entryHeight[1], 2 * inset);
      funnels.buildPortals(funnel, mesh, search.corridorLinks, search.corridorLength,
        0, 0, 0, 2, 0, 0, search.margins);
      assert.deepEqual([...funnel.portals.slice(6, 12)],
        [1, span * inset, 2 * inset, 1, span * (1 - inset), 2 * (1 - inset)]);
    }
  }
});
