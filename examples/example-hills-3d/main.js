import { runExample } from '../engine/core/application.js';
import { Camera3d } from '../engine/core/camera3d.js';
import { COLOR_BY_GROUP, COLOR_BY_SPEED, COLOR_BY_STATE } from '../engine/crowd/appearance.js';
import * as flockModule from '../engine/crowd/flock3.js';
import * as crowdModule from '../engine/crowd/planar_crowd.js';
import { createTerrainMesh } from '../engine/crowd/terrain.js';
import { SOLID_INSTANCE_FLOATS, createRenderer3d } from '../engine/render/renderer3d.js';
import { sceneDefinition } from './scene.js';
import { FIELD_COUNT, population, flockBounds, terrainArena } from './scenarios.js';

const SKY = [0.86, 0.91, 0.97];
const PREDATOR_COLOR = 0x7a1d16;
const TERRAIN_BASE_COLOR = 0x6c8f4e;
const COLOR_MODES = { group: COLOR_BY_GROUP, speed: COLOR_BY_SPEED, state: COLOR_BY_STATE };

/**
 * Writes the quaternion that turns the z axis into a direction (shortest way) into four floats.
 */
function writeFacing(target, offset, directionX, directionY, directionZ) {
  const length = Math.hypot(directionX, directionY, directionZ) || 1;
  const real = 1 + directionZ / length;
  if (real < 0.0001) {
    target.set([0, 1, 0, 0], offset);
    return;
  }
  const norm = Math.hypot(directionX / length, directionY / length, real);
  target.set([-directionY / length / norm, directionX / length / norm, 0, real / norm], offset);
}

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,

  setup({ canvas, input, panel, getBackend }) {
    const renderer = createRenderer3d(canvas);
    const camera = new Camera3d({ target: [0, 12, 0], distance: 120, yaw: 0.7, pitch: 0.42, far: 4000 });
    camera.attach(input, canvas);
    const terrainMesh = renderer.createMesh();
    // The sphere the camera keeps in view: set by the scenario, fitted again when the canvas changes its shape.
    let frame = { center: [0, 12, 0], radius: 60 };
    const fitCamera = () => camera.fitSphere(frame.center, frame.radius, renderer.aspectRatio());
    let colorMode = 'group';
    const predatorSolids = new Float32Array(flockModule.MAXIMUM_PREDATORS * SOLID_INSTANCE_FLOATS);

    panel.addConfigurationSlider('predators', 'predators (flock)', { minimum: 0, maximum: flockModule.MAXIMUM_PREDATORS, step: 1 });
    panel.addSelect('color (walkers)', ['group', 'speed', 'state'], colorMode, (value) => {
      colorMode = value;
      const backend = getBackend();
      backend.buffers.parameters[crowdModule.COLOR_MODE] = COLOR_MODES[colorMode];
      backend.refresh();
    });

    const setUpTerrain = (backend, configuration) => {
      const arena = terrainArena(population(configuration.count).walkers);
      const cellCount = arena.columns * arena.rows;
      const { heights, baseCosts, goals, parameters } = backend.buffers;
      const anyGoal = new Uint8Array(cellCount);
      for (let route = 0; route < FIELD_COUNT; route += 1) {
        for (let cell = 0; cell < cellCount; cell += 1) {
          anyGoal[cell] |= goals[route * cellCount + cell];
        }
      }
      const mesh = createTerrainMesh(heights, baseCosts, anyGoal, arena, backend.buffers.corridors);
      terrainMesh.update(mesh.positions, mesh.vertexCount, mesh.indices, mesh.indexCount, mesh.colors);
      let highest = 0;
      for (let index = 0; index < heights.length; index += 1) {
        highest = Math.max(highest, heights[index]);
      }
      const half = (arena.columns * arena.cellSize) / 2;
      renderer.setSceneBounds([-half, 0, -half], [half, flockBounds(population(configuration.count).birds).high[1] + 3, half]);
      renderer.setGround(null);
      renderer.setLight({ direction: [-0.5, -1.0, -0.35], ambient: 0.38 });
      frame = { center: [0, highest * 0.2, 0], radius: half * 0.9 };
      fitCamera();
      parameters[crowdModule.COLOR_MODE] = COLOR_MODES[colorMode];
      backend.refresh();
    };

    const fillPredators = (backend) => {
      const { air_predators: predators, air_parameters: parameters } = backend.buffers;
      const count = parameters[flockModule.PREDATOR_COUNT];
      const slots = flockModule.MAXIMUM_PREDATORS;
      for (let predator = 0; predator < count; predator += 1) {
        const solid = predator * SOLID_INSTANCE_FLOATS;
        predatorSolids.set([predators[predator], predators[slots + predator], predators[slots * 2 + predator], PREDATOR_COLOR,
          0.55, 0.32, 1.5, 0], solid);
        writeFacing(predatorSolids, solid + 8, predators[slots * 3 + predator], predators[slots * 4 + predator],
          predators[slots * 5 + predator]);
      }
      return count;
    };

    return {
      onInitialize(backend, configuration) {
        setUpTerrain(backend, configuration);
      },

      onResize: fitCamera,

      render({ backend }) {
        renderer.begin(camera, SKY);
        renderer.drawMesh(terrainMesh, TERRAIN_BASE_COLOR);
        renderer.drawBoxes(backend.buffers.bodies, backend.counts.walkers);
        renderer.drawSpheres(backend.buffers.heads, backend.counts.walkers, { pattern: false });
        renderer.drawBoxes(backend.buffers.air_solids, backend.counts.boids);
        renderer.drawBoxes(predatorSolids, fillPredators(backend));
        renderer.end();
      },

      onStatus() {
        panel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
