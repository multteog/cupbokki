// main.js: the page of the 3D terrain example — the generated surface as a flat-shaded mesh with light and shadow over water, and the noise controls.

import { runExample } from '../engine/core/application.js';
import { Camera3d } from '../engine/core/camera3d.js';
import { createRenderer3d } from '../engine/render/renderer3d.js';
import { sceneDefinition } from './scene.js';

const SKY = [0.86, 0.91, 0.97];
const WATER_COLOR = 0x70afd1;
const TERRAIN_COLOR = 0x7da84f;
const WATER_HEIGHT_SHARE = 0.3;

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,

  setup({ canvas, input, panel }) {
    const renderer = createRenderer3d(canvas);
    const size = sceneDefinition.worldSize;
    const camera = new Camera3d({ target: [size / 2, size * 0.2, size / 2], distance: size * 1.8, yaw: 0.6, pitch: 0.55 });
    camera.attach(input, canvas);
    renderer.setLight({ direction: [-0.5, -0.8, -0.35], ambient: 0.36 });
    renderer.setSceneBounds([0, 0, 0], [size, size / 2, size]);
    const terrain = renderer.createMesh();

    const controls = { ...sceneDefinition.defaultControls };
    const flight = { speed: Math.hypot(controls.flightSpeedX, controls.flightSpeedZ), heading: Math.atan2(controls.flightSpeedZ, controls.flightSpeedX) };
    const setFlight = () => {
      controls.flightSpeedX = flight.speed * Math.cos(flight.heading);
      controls.flightSpeedZ = flight.speed * Math.sin(flight.heading);
    };
    panel.addSlider('frequency', { minimum: 0.02, maximum: 0.25, step: 0.005, value: controls.frequency }, (value) => { controls.frequency = value; });
    panel.addSlider('octaves', { minimum: 1, maximum: 8, step: 1, value: controls.octaves }, (value) => { controls.octaves = value; });
    panel.addSlider('threshold', { minimum: -0.6, maximum: 0.6, step: 0.02, value: controls.threshold }, (value) => { controls.threshold = value; });
    panel.addSlider('height falloff', { minimum: 0, maximum: 0.25, step: 0.005, value: controls.verticalFalloff }, (value) => { controls.verticalFalloff = value; });
    panel.addSlider('flight speed', { minimum: 0, maximum: 20, step: 0.5, value: flight.speed }, (value) => { flight.speed = value; setFlight(); });
    panel.addSlider('morph speed', { minimum: 0, maximum: 4, step: 0.1, value: controls.morphSpeed }, (value) => { controls.morphSpeed = value; });

    return {
      onInitialize() {
        renderer.setGround({ height: (size / 2) * WATER_HEIGHT_SHARE, color: WATER_COLOR });
      },

      beforeStep(backend) {
        backend.applyControls(controls);
      },

      render({ backend }) {
        const { vertices, colors, indices } = backend.buffers;
        terrain.update(vertices, backend.counts.vertices, indices, backend.counts.indices, colors);
        renderer.begin(camera, SKY);
        renderer.drawMesh(terrain, TERRAIN_COLOR);
        renderer.end();
      },

      onStatus(statusPanel, backend) {
        const { sizeX, sizeY, sizeZ } = sceneDefinition.dimensionsFor(backend.buffers.field.length);
        statusPanel.setValue('field', `${sizeX} × ${sizeY} × ${sizeZ}`);
        statusPanel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
