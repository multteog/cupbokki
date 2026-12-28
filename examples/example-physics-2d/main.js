// main.js: the page of the 2D physics example — the container, the pointer and the controls. The simulation is
// engine/physics, driven by scene.bokki (WASM) and scene.js (JavaScript).
//
// All boxes are one instanced draw call and all circles another; both read the instance arrays the active backend
// packed during its step (for WASM: views onto linear memory).

import { runExample } from '../engine/core/application.js';
import { Camera2d } from '../engine/core/camera2d.js';
import { RECTANGLE_INSTANCE_FLOATS, createRenderer2d } from '../engine/render/renderer2d.js';
import { buildScene, sceneDefinition } from './scene.js';

const BACKGROUND = [0.935, 0.944, 0.96];
const WALL_COLOR = 0x8593ac;
const WALL_THICKNESS = 1.5;
const BURST_AMOUNT = 160;
const LEFT_BUTTON = 1;
const RIGHT_BUTTON = 2;
const MIDDLE_BUTTON = 4;

/**
 * Floor and side walls as rectangle instances.
 *
 * @param {number} width inner width of the container
 * @param {number} height how high the walls are drawn
 * @returns {Float32Array}
 */
function createWalls(width, height) {
  const walls = new Float32Array(3 * RECTANGLE_INSTANCE_FLOATS);
  const half = width / 2;
  walls.set([0, -WALL_THICKNESS / 2, half + WALL_THICKNESS, WALL_THICKNESS / 2, 0, WALL_COLOR], 0);
  walls.set([-half - WALL_THICKNESS / 2, height / 2, WALL_THICKNESS / 2, height / 2, 0, WALL_COLOR], RECTANGLE_INSTANCE_FLOATS);
  walls.set([half + WALL_THICKNESS / 2, height / 2, WALL_THICKNESS / 2, height / 2, 0, WALL_COLOR], 2 * RECTANGLE_INSTANCE_FLOATS);
  return walls;
}

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,

  setup({ canvas, input, panel, getBackend, reconfigure }) {
    const renderer = createRenderer2d(canvas);
    const camera = new Camera2d();
    camera.attach(input, canvas, { panButtons: MIDDLE_BUTTON });
    let walls = new Float32Array(0);
    let home = [0, 0, 1, 1];
    const live = { iterations: sceneDefinition.configuration.iterations, gravity: sceneDefinition.configuration.gravity };

    const fitCamera = () => {
      camera.fit(home[0], home[1], home[2], home[3], canvas.clientWidth / Math.max(1, canvas.clientHeight), 1.03);
    };
    const pointerInWorld = () => camera.screenToWorld(input.pointer.x, input.pointer.y, canvas.clientWidth, canvas.clientHeight);

    input.onKeyDown('KeyF', fitCamera);
    input.onPointerDown((pointer) => {
      if ((pointer.buttons & RIGHT_BUTTON) !== 0) {
        const [x, y] = pointerInWorld();
        getBackend().burst(x, y, BURST_AMOUNT);
      }
    });

    panel.addSlider('solver iterations', { minimum: 1, maximum: 32, step: 1, value: live.iterations }, (value) => {
      live.iterations = value;
      getBackend().setIterations(value);
    });
    panel.addSlider('gravity', { minimum: 0, maximum: 30, step: 0.1, value: live.gravity }, (value) => {
      live.gravity = value;
      getBackend().setGravity(value);
    });
    panel.addSlider('boxes : circles', { minimum: 0, maximum: 1, step: 0.05, value: sceneDefinition.configuration.boxFraction }, (value) => {
      reconfigure({ boxFraction: value });
    });
    panel.setValue('pointer', 'drag stirs · right click bursts');

    return {
      onInitialize(backend, configuration) {
        const scene = buildScene(configuration);
        const height = Math.max(scene.height, scene.width * 0.45);
        walls = createWalls(scene.width, height);
        home = [-scene.width / 2 - WALL_THICKNESS, -WALL_THICKNESS, scene.width / 2 + WALL_THICKNESS, height];
        fitCamera();
        backend.setIterations(live.iterations);
        backend.setGravity(live.gravity);
      },

      onResize: fitCamera,

      beforeStep(backend, deltaSeconds) {
        const [x, y] = pointerInWorld();
        backend.setPointer(x, y, (input.pointer.buttons & LEFT_BUTTON) !== 0, deltaSeconds);
      },

      render({ backend }) {
        const { rectangles, circles } = backend.buffers;
        renderer.begin(camera, BACKGROUND);
        renderer.drawRectangles(walls, 3);
        renderer.drawRectangles(rectangles, backend.counts.rectangles);
        renderer.drawCircles(circles, backend.counts.circles);
        renderer.end();
      },

      onStatus() {
        panel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
