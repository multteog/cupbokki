// main.js: the page of the 3D physics example — the yard, the camera, the light and the controls. The simulation is
// engine/physics, driven by scene.bokki (WASM) and scene.js (JavaScript).
//
// All boxes are one instanced draw call and all spheres another; both read the instance arrays the active backend
// packed during its step (for WASM: views onto linear memory). The static ramps, block and domes are bodies as well.

import { runExample } from '../engine/core/application.js';
import { Camera3d } from '../engine/core/camera3d.js';
import { LINE3D_INSTANCE_FLOATS, SOLID_INSTANCE_FLOATS, createRenderer3d } from '../engine/render/renderer3d.js';
import { buildScene, sceneDefinition } from './scene.js';

const SKY = [0.86, 0.91, 0.97];
const GROUND_COLOR = 0xe5e2dc;
const CURB_COLOR = 0x8d9199;
const EDGE_COLOR = 0x8895ac;
const CURB_HEIGHT = 1.0;
const CURB_WIDTH = 0.5;
const SHADOW_HEIGHT = 13;

/**
 * Four low curbs where the walls stand, as box instances.
 *
 * @param {number} halfSize
 * @returns {Float32Array}
 */
function createCurbs(halfSize) {
  const curbs = new Float32Array(4 * SOLID_INSTANCE_FLOATS);
  const outer = halfSize + CURB_WIDTH;
  const middle = halfSize + CURB_WIDTH / 2;
  [[-middle, 0, CURB_WIDTH / 2, outer], [middle, 0, CURB_WIDTH / 2, outer], [0, -middle, outer, CURB_WIDTH / 2], [0, middle, outer, CURB_WIDTH / 2]]
    .forEach(([x, z, halfX, halfZ], index) => {
      curbs.set([x, CURB_HEIGHT / 2, z, CURB_COLOR, halfX, CURB_HEIGHT / 2, halfZ, 0, 0, 0, 0, 1], index * SOLID_INSTANCE_FLOATS);
    });
  return curbs;
}

/**
 * The upper edge of the invisible walls and their four corners, as line instances.
 *
 * @param {number} halfSize
 * @param {number} height
 * @returns {Float32Array}
 */
function createWallLines(halfSize, height) {
  const corners = [[-halfSize, -halfSize], [halfSize, -halfSize], [halfSize, halfSize], [-halfSize, halfSize]];
  const lines = new Float32Array(8 * LINE3D_INSTANCE_FLOATS);
  corners.forEach(([x, z], index) => {
    const [nextX, nextZ] = corners[(index + 1) % 4];
    lines.set([x, height, z, EDGE_COLOR, nextX, height, nextZ, 0], index * 2 * LINE3D_INSTANCE_FLOATS);
    lines.set([x, CURB_HEIGHT, z, EDGE_COLOR, x, height, z, 0], (index * 2 + 1) * LINE3D_INSTANCE_FLOATS);
  });
  return lines;
}

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,

  setup({ canvas, input, panel, getBackend, reconfigure }) {
    const renderer = createRenderer3d(canvas);
    const camera = new Camera3d({ target: [0, 2, 0], distance: 50, yaw: 0.7, pitch: 0.5 });
    camera.attach(input, canvas);
    renderer.setLight({ direction: [-0.5, -1.0, -0.32], ambient: 0.38 });
    let curbs = new Float32Array(0);
    let wallLines = new Float32Array(0);
    let showWalls = true;
    const live = { iterations: sceneDefinition.configuration.iterations, gravity: sceneDefinition.configuration.gravity };

    panel.addSlider('solver iterations', { minimum: 1, maximum: 32, step: 1, value: live.iterations }, (value) => {
      live.iterations = value;
      getBackend().setIterations(value);
    });
    panel.addSlider('gravity', { minimum: 0, maximum: 30, step: 0.1, value: live.gravity }, (value) => {
      live.gravity = value;
      getBackend().setGravity(value);
    });
    panel.addSlider('boxes : spheres', { minimum: 0, maximum: 1, step: 0.05, value: sceneDefinition.configuration.boxFraction }, (value) => {
      reconfigure({ boxFraction: value });
    });
    panel.addCheckbox('wall edges', showWalls, (value) => { showWalls = value; });

    return {
      onInitialize(backend, configuration) {
        const { halfSize } = buildScene(configuration);
        const outer = halfSize + 2 * CURB_WIDTH;
        renderer.setSceneBounds([-outer, 0, -outer], [outer, SHADOW_HEIGHT, outer]);
        renderer.setGround({ height: 0, color: GROUND_COLOR });
        curbs = createCurbs(halfSize);
        wallLines = createWallLines(halfSize, 0.6 * halfSize + 3);
        camera.target[1] = 0.12 * halfSize + 1;
        camera.distance = halfSize * 3.3 + 6;
        backend.setIterations(live.iterations);
        backend.setGravity(live.gravity);
      },

      render({ backend }) {
        const { boxes, spheres } = backend.buffers;
        renderer.begin(camera, SKY);
        renderer.drawBoxes(boxes, backend.counts.boxes);
        renderer.drawSpheres(spheres, backend.counts.spheres);
        renderer.drawBoxes(curbs, 4);
        if (showWalls) {
          renderer.drawLines(wallLines, 8, { widthPixels: 1.25 });
        }
        renderer.end();
      },

      onStatus() {
        panel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
