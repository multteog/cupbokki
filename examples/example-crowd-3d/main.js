// main.js: the page of the 3D crowd example — drawing the flock with its obstacles and predators, or the terrain with its walkers, and the scenario controls.

import { runExample } from '../engine/core/application.js';
import { Camera3d } from '../engine/core/camera3d.js';
import { COLOR_BY_GROUP, COLOR_BY_SPEED, COLOR_BY_STATE } from '../engine/crowd/appearance.js';
import { OBSTACLE_FLOATS } from '../engine/crowd/boids3.js';
import * as flockModule from '../engine/crowd/flock3.js';
import * as crowdModule from '../engine/crowd/planar_crowd.js';
import { createTerrainMesh } from '../engine/crowd/terrain.js';
import { SOLID_INSTANCE_FLOATS, createRenderer3d } from '../engine/render/renderer3d.js';
import { sceneDefinition } from './scene.js';
import { FIELD_COUNT, SCENARIO_TERRAIN, flockBounds, terrainArena } from './scenarios.js';

const SKY = [0.86, 0.91, 0.97];
const GROUND_COLOR = 0xe5e2dc;
const TOWER_COLOR = 0x8d8577;
const BALL_COLOR = 0xb9a27a;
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
    let isFlock = true;
    // The sphere the camera keeps in view: set by the scenario, fitted again when the canvas changes its shape.
    let frame = { center: [0, 12, 0], radius: 60 };
    const fitCamera = () => camera.fitSphere(frame.center, frame.radius, renderer.aspectRatio());
    let towers = new Float32Array(0);
    let towerCount = 0;
    let balls = new Float32Array(0);
    let ballCount = 0;
    let colorMode = 'group';
    const predatorSolids = new Float32Array(flockModule.MAXIMUM_PREDATORS * SOLID_INSTANCE_FLOATS);

    // The scenario is the scene's variant: the engine's panel offers it and ?variant=… chooses it.
    panel.addConfigurationSlider('predators', 'predators (flock)', { minimum: 0, maximum: flockModule.MAXIMUM_PREDATORS, step: 1 });
    panel.addSelect('color (walkers)', ['group', 'speed', 'state'], colorMode, (value) => {
      colorMode = value;
      const backend = getBackend();
      if (!isFlock) {
        backend.buffers.parameters[crowdModule.COLOR_MODE] = COLOR_MODES[colorMode];
        backend.refresh();
      }
    });

    const setUpFlock = (backend, configuration) => {
      const { low, high } = flockBounds(configuration.count);
      const { obstacles, parameters } = backend.buffers;
      const obstacleCount = parameters[flockModule.OBSTACLE_COUNT];
      towers = new Float32Array(obstacleCount * SOLID_INSTANCE_FLOATS);
      balls = new Float32Array(obstacleCount * SOLID_INSTANCE_FLOATS);
      towerCount = 0;
      ballCount = 0;
      for (let obstacle = 0; obstacle < obstacleCount; obstacle += 1) {
        const shape = obstacle * OBSTACLE_FLOATS;
        const radius = obstacles[shape + 6];
        if (radius > 0) {
          balls.set([obstacles[shape], obstacles[shape + 1], obstacles[shape + 2], BALL_COLOR, radius, radius, radius, 0, 0, 0, 0, 1],
            ballCount * SOLID_INSTANCE_FLOATS);
          ballCount += 1;
        } else {
          towers.set([obstacles[shape], obstacles[shape + 1], obstacles[shape + 2], TOWER_COLOR,
            obstacles[shape + 3], obstacles[shape + 4], obstacles[shape + 5], 0, 0, 0, 0, 1], towerCount * SOLID_INSTANCE_FLOATS);
          towerCount += 1;
        }
      }
      renderer.setSceneBounds([low[0] - 4, 0, low[2] - 4], [high[0] + 4, high[1] + 2, high[2] + 4]);
      renderer.setGround({ height: 0, color: GROUND_COLOR });
      renderer.setLight({ direction: [-0.45, -1.0, -0.3], ambient: 0.4 });
      frame = { center: [0, (low[1] + high[1]) * 0.35, 0], radius: Math.hypot(high[0], high[2], (high[1] - low[1]) / 2) * 0.82 };
      fitCamera();
    };

    const setUpTerrain = (backend, configuration) => {
      const arena = terrainArena(configuration.count);
      const cellCount = arena.columns * arena.rows;
      const { heights, baseCosts, goals, parameters } = backend.buffers;
      const anyGoal = new Uint8Array(cellCount);
      for (let route = 0; route < FIELD_COUNT; route += 1) {
        for (let cell = 0; cell < cellCount; cell += 1) {
          anyGoal[cell] |= goals[route * cellCount + cell];
        }
      }
      const mesh = createTerrainMesh(heights, baseCosts, anyGoal, arena);
      terrainMesh.update(mesh.positions, mesh.vertexCount, mesh.indices, mesh.indexCount, mesh.colors);
      let highest = 0;
      for (let index = 0; index < heights.length; index += 1) {
        highest = Math.max(highest, heights[index]);
      }
      const half = (arena.columns * arena.cellSize) / 2;
      renderer.setSceneBounds([-half, 0, -half], [half, highest + 3, half]);
      renderer.setGround(null);
      renderer.setLight({ direction: [-0.5, -1.0, -0.35], ambient: 0.38 });
      frame = { center: [0, highest * 0.2, 0], radius: half * 0.9 };
      fitCamera();
      parameters[crowdModule.COLOR_MODE] = COLOR_MODES[colorMode];
      backend.refresh();
    };

    const fillPredators = (backend) => {
      const { predators, parameters } = backend.buffers;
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
        isFlock = configuration.scenario !== SCENARIO_TERRAIN;
        if (isFlock) {
          setUpFlock(backend, configuration);
        } else {
          setUpTerrain(backend, configuration);
        }
      },

      onResize: fitCamera,

      render({ backend }) {
        renderer.begin(camera, SKY);
        if (isFlock) {
          renderer.drawBoxes(backend.buffers.solids, backend.counts.boids);
          renderer.drawBoxes(towers, towerCount);
          renderer.drawSpheres(balls, ballCount, { pattern: false });
          renderer.drawBoxes(predatorSolids, fillPredators(backend));
        } else {
          renderer.drawMesh(terrainMesh, TERRAIN_BASE_COLOR);
          renderer.drawBoxes(backend.buffers.bodies, backend.counts.walkers);
          renderer.drawSpheres(backend.buffers.heads, backend.counts.walkers, { pattern: false });
        }
        renderer.end();
      },

      onStatus() {
        panel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
