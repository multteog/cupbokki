// main.js: the page of the 2D fluid example — the box, the particles as instanced circles, tilt and pointer controls.
//
// Left button: push the fluid. Right or middle button: pan. Wheel: zoom. Arrow left / right: tilt. F: fit the box.

import { runExample } from '../engine/core/application.js';
import { Camera2d } from '../engine/core/camera2d.js';
import { LINE_INSTANCE_FLOATS, RECTANGLE_INSTANCE_FLOATS, createRenderer2d } from '../engine/render/renderer2d.js';
import { sceneDefinition } from './scene.js';

const BACKGROUND = [0.935, 0.944, 0.96];
const BOX_COLOR = 0xe2e8f1;
const WALL_COLOR = 0x748aa7;
const GRAVITY_COLOR = 0xe8a33d;
const GRAVITY = 40;
const TILT_STEP_DEGREES = 15;
const MAXIMUM_TILT_DEGREES = 180;
const POINTER_VELOCITY_LIMIT = 120;
const PAN_BUTTONS = 6;
const PUSH_BUTTON = 1;

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,

  setup({ canvas, input, panel }) {
    const renderer = createRenderer2d(canvas);
    const camera = new Camera2d();
    camera.attach(input, canvas, { panButtons: PAN_BUTTONS });

    const controls = {
      gravityX: 0,
      gravityY: -GRAVITY,
      substeps: 2,
      iterations: 2,
      viscosity: 0.05,
      pointerActive: false,
      pointerX: 0,
      pointerY: 0,
      pointerVelocityX: 0,
      pointerVelocityY: 0,
    };
    let tiltDegrees = 0;
    let container = { width: 1, height: 1 };
    let previousPointer = null;

    const setTilt = (degrees) => {
      tiltDegrees = Math.min(Math.max(degrees, -MAXIMUM_TILT_DEGREES), MAXIMUM_TILT_DEGREES);
      const radians = (tiltDegrees * Math.PI) / 180;
      controls.gravityX = GRAVITY * Math.sin(radians);
      controls.gravityY = -GRAVITY * Math.cos(radians);
      tiltSlider.show(tiltDegrees);
    };
    const tiltSlider = panel.addSlider('tilt (degrees)', {
      minimum: -MAXIMUM_TILT_DEGREES, maximum: MAXIMUM_TILT_DEGREES, step: 1, value: 0,
    }, setTilt);
    panel.addSlider('substeps', { minimum: 1, maximum: 4, step: 1, value: controls.substeps }, (value) => { controls.substeps = value; });
    panel.addSlider('solver iterations', { minimum: 1, maximum: 6, step: 1, value: controls.iterations }, (value) => { controls.iterations = value; });
    panel.addSlider('viscosity', { minimum: 0, maximum: 0.5, step: 0.01, value: controls.viscosity }, (value) => { controls.viscosity = value; });
    input.onKeyDown('ArrowLeft', () => setTilt(tiltDegrees - TILT_STEP_DEGREES));
    input.onKeyDown('ArrowRight', () => setTilt(tiltDegrees + TILT_STEP_DEGREES));

    const fitCamera = () => {
      camera.fit(0, 0, container.width, container.height, canvas.clientWidth / Math.max(1, canvas.clientHeight), 1.08);
    };
    input.onKeyDown('KeyF', fitCamera);

    const box = new Float32Array(RECTANGLE_INSTANCE_FLOATS);
    const lines = new Float32Array(5 * LINE_INSTANCE_FLOATS);
    const fillOutline = () => {
      const { width, height } = container;
      box.set([width / 2, height / 2, width / 2, height / 2, 0, BOX_COLOR]);
      const corners = [[0, 0], [width, 0], [width, height], [0, height]];
      corners.forEach(([x, y], index) => {
        const [nextX, nextY] = corners[(index + 1) % 4];
        lines.set([x, y, nextX, nextY, WALL_COLOR], index * LINE_INSTANCE_FLOATS);
      });
    };

    return {
      onInitialize(backend, configuration) {
        container = sceneDefinition.containerFor(configuration.count);
        fillOutline();
        fitCamera();
        previousPointer = null;
      },

      onResize: fitCamera,

      beforeStep(backend, deltaSeconds) {
        const pushing = (input.pointer.buttons & PUSH_BUTTON) !== 0;
        const [worldX, worldY] = camera.screenToWorld(input.pointer.x, input.pointer.y, canvas.clientWidth, canvas.clientHeight);
        controls.pointerActive = pushing && previousPointer !== null;
        if (controls.pointerActive) {
          const limit = POINTER_VELOCITY_LIMIT;
          controls.pointerX = worldX;
          controls.pointerY = worldY;
          controls.pointerVelocityX = Math.min(Math.max((worldX - previousPointer[0]) / deltaSeconds, -limit), limit);
          controls.pointerVelocityY = Math.min(Math.max((worldY - previousPointer[1]) / deltaSeconds, -limit), limit);
        }
        previousPointer = pushing ? [worldX, worldY] : null;
        backend.applyControls(controls);
      },

      render({ backend }) {
        const centerX = container.width / 2;
        const centerY = container.height / 2;
        const arrowLength = container.height * 0.12;
        lines.set([
          centerX, centerY,
          centerX + (controls.gravityX / GRAVITY) * arrowLength, centerY + (controls.gravityY / GRAVITY) * arrowLength,
          GRAVITY_COLOR,
        ], 4 * LINE_INSTANCE_FLOATS);
        renderer.begin(camera, BACKGROUND);
        renderer.drawRectangles(box, 1);
        renderer.drawCircles(backend.buffers.circles, backend.counts.circles);
        renderer.drawLines(lines, 5, { widthPixels: 2 });
        renderer.end();
      },

      onStatus() {
        panel.setValue('container', `${container.width} × ${container.height}`);
        panel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
