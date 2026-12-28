// main.js: the page of the 3D template — scene setup and drawing only. It uses every
// primitive of engine/render/renderer3d.js once: instanced boxes and spheres, a
// triangle mesh, lines, the ground, the light and its shadow.

import { runExample } from '../engine/core/application.js';
import { Camera3d } from '../engine/core/camera3d.js';
import { LINE3D_INSTANCE_FLOATS, createRenderer3d } from '../engine/render/renderer3d.js';
import { sceneDefinition } from './scene.js';

const SKY = [0.86, 0.91, 0.97];
const GROUND_COLOR = 0xe5e2dc;
const RIM_COLOR = 0x8a8f98;
const EDGE_COLOR = 0x2b2e33;
const MAXIMUM_HEIGHT = 15;
const RIM_WIDTH = 1.6;
const RIM_HEIGHT = 1.1;

/**
 * A sloped rim around the arena: four trapezoids from the floor at the arena's
 * edge up to an outer ring.
 *
 * @param {number} halfSize
 * @returns {{ positions: Float32Array, indices: Uint16Array }}
 */
function createRimGeometry(halfSize) {
  const outer = halfSize + RIM_WIDTH;
  const positions = new Float32Array([
    -halfSize, 0, -halfSize, halfSize, 0, -halfSize, halfSize, 0, halfSize, -halfSize, 0, halfSize,
    -outer, RIM_HEIGHT, -outer, outer, RIM_HEIGHT, -outer, outer, RIM_HEIGHT, outer, -outer, RIM_HEIGHT, outer,
  ]);
  const indices = [];
  for (let side = 0; side < 4; side += 1) {
    const next = (side + 1) % 4;
    indices.push(side, next, next + 4, side, next + 4, side + 4);
  }
  return { positions, indices: new Uint16Array(indices) };
}

/**
 * The upper edges of the box the bodies stay in, as line instances.
 *
 * @param {number} halfSize
 * @returns {Float32Array}
 */
function createEdgeLines(halfSize) {
  const corners = [[-halfSize, -halfSize], [halfSize, -halfSize], [halfSize, halfSize], [-halfSize, halfSize]];
  const lines = new Float32Array(8 * LINE3D_INSTANCE_FLOATS);
  corners.forEach(([x, z], index) => {
    const [nextX, nextZ] = corners[(index + 1) % 4];
    lines.set([x, MAXIMUM_HEIGHT, z, EDGE_COLOR, nextX, MAXIMUM_HEIGHT, nextZ, 0], index * 2 * LINE3D_INSTANCE_FLOATS);
    lines.set([x, RIM_HEIGHT * 0, z, EDGE_COLOR, x, MAXIMUM_HEIGHT, z, 0], (index * 2 + 1) * LINE3D_INSTANCE_FLOATS);
  });
  return lines;
}

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,

  setup({ canvas, input, panel }) {
    const renderer = createRenderer3d(canvas);
    const camera = new Camera3d({ target: [0, 3, 0], distance: 60, yaw: 0.65, pitch: 0.48 });
    camera.attach(input, canvas);
    renderer.setLight({ direction: [-0.55, -1.0, -0.35], ambient: 0.36 });
    const rim = renderer.createMesh();
    let edgeLines = new Float32Array(0);
    let showEdges = true;
    panel.addCheckbox('arena edges', showEdges, (value) => { showEdges = value; });

    return {
      onInitialize(backend, configuration) {
        const halfSize = sceneDefinition.arenaHalfSizeFor(configuration.count);
        const outer = halfSize + RIM_WIDTH;
        renderer.setSceneBounds([-outer, 0, -outer], [outer, MAXIMUM_HEIGHT, outer]);
        renderer.setGround({ height: 0, color: GROUND_COLOR });
        const geometry = createRimGeometry(halfSize);
        rim.update(geometry.positions, 8, geometry.indices, geometry.indices.length);
        edgeLines = createEdgeLines(halfSize);
        camera.distance = halfSize * 3.4 + 8;
      },

      render({ backend }) {
        const { solids } = backend.buffers;
        const { boxes, spheres } = backend.counts;
        renderer.begin(camera, SKY);
        // One buffer holds boxes first, spheres after: two draw calls, no copying.
        renderer.drawBoxes(solids, boxes);
        renderer.drawSpheres(solids, spheres, { first: boxes });
        renderer.drawMesh(rim, RIM_COLOR);
        if (showEdges) {
          renderer.drawLines(edgeLines, 8, { widthPixels: 1.25 });
        }
        renderer.end();
      },

      onStatus() {
        panel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
