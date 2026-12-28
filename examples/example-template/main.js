// main.js: the page of the template example — scene setup and drawing only.
// The simulation is in scene.bokki (WASM) and scene.js (JavaScript); the loop, the
// status panel and the backend toggle are in engine/core/application.js.
//
// The "overlay" checkbox draws with the other primitives of the 2D renderer —
// lines, rectangles, triangles — so this page exercises all of them.

import { runExample } from '../engine/core/application.js';
import { Camera2d } from '../engine/core/camera2d.js';
import {
  LINE_INSTANCE_FLOATS, RECTANGLE_INSTANCE_FLOATS, createRenderer2d,
} from '../engine/render/renderer2d.js';
import { sceneDefinition } from './scene.js';

const BACKGROUND = [0.935, 0.944, 0.96];
const HOME_HALF_HEIGHT = 125;
const DISC_RADIUS = 100;
const DISC_SEGMENTS = 96;
const VELOCITY_LINE_COUNT = 400;
const VELOCITY_LINE_SECONDS = 0.6;
const LINE_COLOR = 0xe8a33d;
const MARKER_COLOR = 0xffffff;
const DISC_COLOR = 0x6f8fb5;

/**
 * The initial disc as a triangle fan around the origin, and its outline as an
 * indexed ring: the two triangle paths of the renderer.
 *
 * @returns {{ fan: Float32Array, ring: Float32Array, ringIndices: Uint16Array }}
 */
function createDiscGeometry() {
  const fan = new Float32Array(DISC_SEGMENTS * 3 * 2);
  const ring = new Float32Array(DISC_SEGMENTS * 2 * 2);
  const ringIndices = new Uint16Array(DISC_SEGMENTS * 6);
  for (let segment = 0; segment < DISC_SEGMENTS; segment += 1) {
    const angle = (segment / DISC_SEGMENTS) * 2 * Math.PI;
    const nextAngle = ((segment + 1) / DISC_SEGMENTS) * 2 * Math.PI;
    fan.set([
      0, 0,
      DISC_RADIUS * Math.cos(angle), DISC_RADIUS * Math.sin(angle),
      DISC_RADIUS * Math.cos(nextAngle), DISC_RADIUS * Math.sin(nextAngle),
    ], segment * 6);
    ring.set([
      DISC_RADIUS * Math.cos(angle), DISC_RADIUS * Math.sin(angle),
      (DISC_RADIUS + 0.8) * Math.cos(angle), (DISC_RADIUS + 0.8) * Math.sin(angle),
    ], segment * 4);
    const inner = segment * 2;
    const nextInner = ((segment + 1) % DISC_SEGMENTS) * 2;
    ringIndices.set([inner, inner + 1, nextInner + 1, inner, nextInner + 1, nextInner], segment * 6);
  }
  return { fan, ring, ringIndices };
}

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,

  setup({ canvas, input, panel }) {
    const renderer = createRenderer2d(canvas);
    const camera = new Camera2d({ halfHeight: HOME_HALF_HEIGHT });
    camera.attach(input, canvas);
    input.onKeyDown('KeyF', () => {
      camera.centerX = 0;
      camera.centerY = 0;
      camera.halfHeight = HOME_HALF_HEIGHT;
    });

    let showOverlay = false;
    panel.addCheckbox('overlay', showOverlay, (value) => { showOverlay = value; });
    const disc = createDiscGeometry();
    const velocityLines = new Float32Array(VELOCITY_LINE_COUNT * LINE_INSTANCE_FLOATS);
    const markers = new Float32Array(2 * RECTANGLE_INSTANCE_FLOATS);

    /**
     * Fills the overlay's instance arrays from the backend's state buffers.
     *
     * @param {any} backend
     * @param {number} timeSeconds
     * @returns {number} lines written
     */
    const fillOverlay = (backend, timeSeconds) => {
      const { positionX, positionY, velocityX, velocityY, mass } = backend.buffers;
      const count = backend.counts.circles;
      const lineCount = Math.min(VELOCITY_LINE_COUNT, count);
      for (let index = 0; index < lineCount; index += 1) {
        const offset = index * LINE_INSTANCE_FLOATS;
        velocityLines[offset] = positionX[index];
        velocityLines[offset + 1] = positionY[index];
        velocityLines[offset + 2] = positionX[index] + velocityX[index] * VELOCITY_LINE_SECONDS;
        velocityLines[offset + 3] = positionY[index] + velocityY[index] * VELOCITY_LINE_SECONDS;
        velocityLines[offset + 4] = LINE_COLOR;
      }
      let totalMass = 0;
      let centerX = 0;
      let centerY = 0;
      for (let index = 0; index < count; index += 1) {
        totalMass += mass[index];
        centerX += mass[index] * positionX[index];
        centerY += mass[index] * positionY[index];
      }
      // Two thin rectangles crossing at the center of mass, turning slowly.
      markers.set([centerX / totalMass, centerY / totalMass, 6, 0.35, timeSeconds * 0.5, MARKER_COLOR], 0);
      markers.set([centerX / totalMass, centerY / totalMass, 0.35, 6, timeSeconds * 0.5, MARKER_COLOR], RECTANGLE_INSTANCE_FLOATS);
      return lineCount;
    };

    return {
      render({ backend, timeSeconds }) {
        renderer.begin(camera, BACKGROUND);
        if (showOverlay) {
          renderer.drawTriangles(disc.fan, DISC_SEGMENTS * 3, DISC_COLOR, 0.10);
          renderer.drawIndexedTriangles(disc.ring, DISC_SEGMENTS * 2, disc.ringIndices, disc.ringIndices.length, DISC_COLOR, 0.8);
        }
        // The instance buffer belongs to the backend (for WASM it is a view onto
        // linear memory); nothing is copied on the way to the GPU but the upload.
        renderer.drawCircles(backend.buffers.circles, backend.counts.circles);
        if (showOverlay) {
          const lineCount = fillOverlay(backend, timeSeconds);
          renderer.drawLines(velocityLines, lineCount, { widthPixels: 1.25, opacity: 0.85 });
          renderer.drawRectangles(markers, 2, { opacity: 0.9 });
        }
        renderer.end();
      },
      onStatus() {
        panel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
