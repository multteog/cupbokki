import { t } from '../engine/core/i18n.js';
// main.js: the page of the 3D cloth example — the cloth as a smooth dynamic mesh, the spheres, light and shadow, controls.

import { runExample } from '../engine/core/application.js';
import { Camera3d } from '../engine/core/camera3d.js';
import { createRenderer3d } from '../engine/render/renderer3d.js';
import { sceneDefinition } from './scene.js';

const SKY = [0.86, 0.91, 0.97];
const GROUND_COLOR = 0xe5e2dc;
const CLOTH_COLOR = 0xc24a3a;
const SMALLEST_SUBSTEPS = 8;
const LARGEST_SUBSTEPS = 32;
const PARTICLES_PER_SUBSTEP = 16;

/**
 * A finer cloth has more constraints between its pinned corners, and one pass moves a correction by one of them:
 * it needs more substeps to stay as stiff. 8 up to 128 × 128, 16 at 256 × 256, 32 at 512 × 512.
 *
 * @param {number} side particles along one edge
 * @returns {number}
 */
function substepsFor(side) {
  return Math.max(SMALLEST_SUBSTEPS, Math.min(LARGEST_SUBSTEPS, Math.round(side / PARTICLES_PER_SUBSTEP)));
}

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,

  setup({ canvas, input, panel, getBackend }) {
    const renderer = createRenderer3d(canvas);
    const camera = new Camera3d({ target: [0, 2.8, 0], distance: 18.5, yaw: 0.55, pitch: 0.52 });
    camera.attach(input, canvas);
    renderer.setLight({ direction: [-0.45, -1.0, -0.3], ambient: 0.38 });
    const extent = sceneDefinition.clothSize * 0.9;
    renderer.setSceneBounds([-extent, 0, -extent], [extent, sceneDefinition.clothHeight + 1.5, extent]);
    renderer.setGround({ height: 0, color: GROUND_COLOR });
    const clothMesh = renderer.createMesh();

    const controls = { substeps: 8, iterations: 1, windStrength: 6 };
    let smoothColors = new Float32Array(0);
    let pinned = true;
    let substepsChosen = false;
    const substepsSlider = panel.addSlider('substeps', { minimum: 1, maximum: LARGEST_SUBSTEPS, step: 1, value: controls.substeps }, (value) => {
      controls.substeps = value;
      substepsChosen = true;
    });
    panel.addSlider('iterations per substep', { minimum: 1, maximum: 8, step: 1, value: controls.iterations }, (value) => { controls.iterations = value; });
    panel.addSlider('wind', { minimum: 0, maximum: 20, step: 0.5, value: controls.windStrength }, (value) => { controls.windStrength = value; });
    const pinButton = panel.addButton('release corners [P]', () => togglePins());
    function togglePins() {
      pinned = !pinned;
      sceneDefinition.setCornersPinned(getBackend(), pinned);
      pinButton.textContent = t(pinned ? 'release corners [P]' : 'hold corners [P]');
    }
    input.onKeyDown('KeyP', togglePins);

    return {
      onInitialize(backend, configuration) {
        if (!substepsChosen) {
          controls.substeps = substepsFor(sceneDefinition.sideFor(configuration.count));
          substepsSlider.show(controls.substeps);
        }
        pinned = true;
        pinButton.textContent = t('release corners [P]');
      },

      beforeStep(backend) {
        backend.applyControls(controls);
      },

      render({ backend }) {
        const { vertices, colors, indices, spheres } = backend.buffers;
        // Stretch is stored at each quad's second vertex. Extend its values
        // across the unused left and bottom edges before interpolation.
        const count = backend.counts.particles;
        const side = sceneDefinition.sideFor(count);
        if (smoothColors.length !== count) { smoothColors = new Float32Array(count); }
        smoothColors.set(colors.subarray(0, count));
        for (let row = 0; row < count - side; row += side) { smoothColors[row] = smoothColors[row + 1]; }
        smoothColors.copyWithin(count - side, count - 2 * side, count - side);
        clothMesh.update(vertices, count, indices, backend.counts.indices, smoothColors);
        renderer.begin(camera, SKY);
        renderer.drawSpheres(spheres, backend.counts.spheres);
        renderer.drawMesh(clothMesh, CLOTH_COLOR);
        renderer.end();
      },

      onStatus(statusPanel, backend) {
        const side = sceneDefinition.sideFor(backend.counts.particles);
        statusPanel.setValue('cloth', `${side} × ${side}`);
        statusPanel.setValue('triangles', backend.counts.indices / 3);
        statusPanel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
