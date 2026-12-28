// main.js: the page of the 3D ray casting example — shows the image the active backend traced and turns the camera.
// The scene, the hierarchy and the tracer are in scene.bokki (WASM) and scene.js (JavaScript).
//
// The traced image is an RGBA buffer the backend owns; the engine's image renderer uploads it as a texture and
// draws it over the canvas (engine/render/image_blit.js), so the page needs no drawing code of its own.

import { runExample } from '../engine/core/application.js';
import { FILTER_LINEAR, FILTER_NEAREST, createImageRenderer } from '../engine/render/image_blit.js';
import { sceneDefinition } from './scene.js';

const PITCH_LIMITS = [0.08, 1.45];
const DISTANCE_LIMITS = [12, 220];
const DRAG_RADIANS_PER_PIXEL = 0.006;
const SURROUND_COLOR = [0.043, 0.047, 0.055];

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,

  setup({ canvas, input, panel, getBackend }) {
    const renderer = createImageRenderer(canvas);
    const view = { ...sceneDefinition.defaultView };
    let viewChanged = false;
    let filter = FILTER_LINEAR;

    input.onDrag((deltaX, deltaY) => {
      view.yaw -= deltaX * DRAG_RADIANS_PER_PIXEL;
      view.pitch = Math.max(PITCH_LIMITS[0], Math.min(PITCH_LIMITS[1], view.pitch + deltaY * DRAG_RADIANS_PER_PIXEL));
      viewChanged = true;
    });
    input.onWheel((deltaY) => {
      view.distance = Math.max(DISTANCE_LIMITS[0], Math.min(DISTANCE_LIMITS[1], view.distance * Math.exp(deltaY * 0.0012)));
      viewChanged = true;
    });

    // Moving or still and the common triangle counts are the scene's variants; these two controls set the same
    // configuration fields one by one.
    panel.addConfigurationSelect(
      'triangles', 'triangles',
      sceneDefinition.triangleBudgets.map((budget) => ({ value: budget, label: `about ${budget.toLocaleString('en')}` })),
    );
    panel.addConfigurationSelect(
      'dynamic', 'scene',
      [{ value: 1, label: 'moving · rebuilt' }, { value: 0, label: 'still · built once' }],
    );
    panel.addCheckbox('smooth scaling', true, (value) => { filter = value ? FILTER_LINEAR : FILTER_NEAREST; });

    return {
      onInitialize(backend) {
        backend.setView(view);
      },
      onBackendChange(backend) {
        backend.setView(view);
      },
      beforeStep(backend) {
        if (viewChanged) {
          backend.setView(view);
          viewChanged = false;
        }
      },
      render({ backend }) {
        renderer.draw(backend.buffers.pixels, backend.counts.width, backend.counts.height, { filter, clearColor: SURROUND_COLOR });
      },
      onStatus() {
        const backend = getBackend();
        panel.setValue('image', `${backend.counts.width} × ${backend.counts.height}`);
        panel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
