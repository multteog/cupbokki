// scenarios.js: the two scenarios of the 3D crowd example — a flock among obstacles with predators, and four groups walking between plazas over hills — written into the state buffers of a backend.

import { packColor } from '../engine/core/color.js';
import { createRandom } from '../engine/core/random.js';
import { COLOR_BY_GROUP } from '../engine/crowd/appearance.js';
import { createOccupancy, createSquareArena, fillPalette, findOpenPosition, paintDisc } from '../engine/crowd/arena.js';
import { OBSTACLE_FLOATS } from '../engine/crowd/boids3.js';
import * as flockModule from '../engine/crowd/flock3.js';
import * as crowdModule from '../engine/crowd/planar_crowd.js';
import { fillHeights, writeSlopeCosts } from '../engine/crowd/terrain.js';

export const SCENARIO_FLOCK = 'flock';
export const SCENARIO_TERRAIN = 'terrain';
export const SCENARIO_LABELS = { flock: 'flock with predators', terrain: 'crowd on hills' };

export const FLOCK_SEARCH_DISTANCE = 2.6;
export const TERRAIN_SEARCH_DISTANCE = 2.0;
export const NEIGHBORS_PER_AGENT = 8;
export const FIELD_COUNT = 4;
const TERRAIN_TOP_SPEED = 2.6;
const FLOCK_HEIGHT = 34;
const FLOCK_FLOOR = 3;
const VOLUME_PER_BOID = 34;
const FEAR_COLOR = 0xff5a4d;
/** How far along the way to their destination the walkers of the terrain scenario start, at most (share of the way). */
const START_SPREAD = 0.9;

/**
 * The box a flock of a given size lives in.
 *
 * @param {number} count
 * @returns {{ low: number[], high: number[] }}
 */
export function flockBounds(count) {
  const half = Math.max(24, Math.sqrt((count * VOLUME_PER_BOID) / FLOCK_HEIGHT) / 2);
  return { low: [-half, FLOCK_FLOOR, -half], high: [half, FLOCK_FLOOR + FLOCK_HEIGHT, half] };
}

/**
 * The arena of the terrain scenario: its area grows with the count.
 *
 * @param {number} count
 * @returns {import('../engine/crowd/arena.js').Arena}
 */
export function terrainArena(count) {
  return createSquareArena(Math.max(64, Math.ceil(Math.sqrt(count * 3.6) / 4) * 4), 1.0);
}

/**
 * The plazas of the terrain scenario: one near the middle of each side. Groups walk between opposite plazas.
 *
 * @param {number} count
 * @returns {{ x: number, y: number, radius: number }[]} order: west, east, south, north — the homes of groups 0…3
 */
export function terrainPlazas(count) {
  const arena = terrainArena(count);
  const half = (arena.columns * arena.cellSize) / 2;
  const radius = Math.max(7, 0.26 * Math.sqrt(count));
  const reach = half - radius * 1.2 - 4;
  return [
    { x: -reach, y: 0, radius }, { x: reach, y: 0, radius }, { x: 0, y: -reach, radius }, { x: 0, y: reach, radius },
  ];
}

/**
 * Writes the flock scenario into a backend allocated for flockBounds(count).
 *
 * @param {Record<string, any>} buffers
 * @param {{ count: number, seed: number, predators?: number }} configuration
 */
export function buildFlock(buffers, configuration) {
  const random = createRandom(configuration.seed);
  const { low, high } = flockBounds(configuration.count);
  const { parameters, obstacles, predators, colors } = buffers;
  parameters.fill(0);
  parameters[flockModule.SEPARATION_WEIGHT] = 5.0;
  parameters[flockModule.ALIGNMENT_WEIGHT] = 2.2;
  parameters[flockModule.COHESION_WEIGHT] = 1.4;
  parameters[flockModule.NEIGHBOR_RADIUS] = 2.5;
  parameters[flockModule.MINIMUM_SPEED] = 4;
  parameters[flockModule.MAXIMUM_SPEED] = 9;
  parameters[flockModule.MAXIMUM_ACCELERATION] = 40;
  parameters[flockModule.OBSTACLE_MARGIN] = 5;
  parameters[flockModule.OBSTACLE_WEIGHT] = 45;
  parameters[flockModule.BOUNDS_MARGIN] = 6;
  parameters[flockModule.BOUNDS_WEIGHT] = 4;
  parameters[flockModule.FEAR_RADIUS] = 13;
  parameters[flockModule.FEAR_WEIGHT] = 60;
  parameters[flockModule.PREDATOR_SPEED] = 10.5;
  parameters[flockModule.PREDATOR_SENSE_RADIUS] = 16;
  parameters[flockModule.PREDATOR_ACCELERATION] = 14;
  parameters[flockModule.BOUNDS_LOW_X] = low[0];
  parameters[flockModule.BOUNDS_LOW_Y] = low[1];
  parameters[flockModule.BOUNDS_LOW_Z] = low[2];
  parameters[flockModule.BOUNDS_HIGH_X] = high[0];
  parameters[flockModule.BOUNDS_HIGH_Y] = high[1];
  parameters[flockModule.BOUNDS_HIGH_Z] = high[2];
  parameters[flockModule.BODY_HALF_WIDTH] = 0.16;
  parameters[flockModule.BODY_HALF_HEIGHT] = 0.09;
  parameters[flockModule.BODY_HALF_LENGTH] = 0.46;
  parameters[flockModule.FEAR_COLOR] = FEAR_COLOR;
  for (let index = 0; index < flockModule.COLOR_COUNT; index += 1) {
    const share = index / (flockModule.COLOR_COUNT - 1);
    colors[index] = packColor(0.16 + 0.78 * share, 0.30 + 0.56 * share, 0.52 + 0.40 * share);
  }

  // Towers that stand on the ground, and balls that float.
  obstacles.fill(0);
  const half = high[0];
  const obstacleCount = Math.min(flockModule.MAXIMUM_OBSTACLES, Math.max(8, Math.round(half / 3)));
  for (let obstacle = 0; obstacle < obstacleCount; obstacle += 1) {
    const shape = obstacle * OBSTACLE_FLOATS;
    const x = random.range(-half * 0.8, half * 0.8);
    const z = random.range(-half * 0.8, half * 0.8);
    if (obstacle % 2 === 0) {
      const halfHeight = random.range(7, 15);
      obstacles.set([x, halfHeight, z, random.range(1.8, 3.6), halfHeight, random.range(1.8, 3.6), 0, 0], shape);
    } else {
      const radius = random.range(2.5, 5);
      obstacles.set([x, random.range(low[1] + radius + 3, high[1] - radius), z, 0, 0, 0, radius, 0], shape);
    }
  }
  parameters[flockModule.OBSTACLE_COUNT] = obstacleCount;

  const predatorCount = Math.min(flockModule.MAXIMUM_PREDATORS, configuration.predators ?? 3);
  predators.fill(0);
  for (let predator = 0; predator < predatorCount; predator += 1) {
    const angle = (predator / Math.max(1, predatorCount)) * 2 * Math.PI;
    predators[predator] = Math.cos(angle) * half * 0.7;
    predators[flockModule.MAXIMUM_PREDATORS + predator] = (low[1] + high[1]) / 2;
    predators[flockModule.MAXIMUM_PREDATORS * 2 + predator] = Math.sin(angle) * half * 0.7;
    predators[flockModule.MAXIMUM_PREDATORS * 3 + predator] = -Math.sin(angle) * 6;
    predators[flockModule.MAXIMUM_PREDATORS * 5 + predator] = Math.cos(angle) * 6;
  }
  parameters[flockModule.PREDATOR_COUNT] = predatorCount;

  for (let boid = 0; boid < configuration.count; boid += 1) {
    buffers.positionX[boid] = random.range(low[0] + 3, high[0] - 3);
    buffers.positionY[boid] = random.range(low[1] + 3, high[1] - 3);
    buffers.positionZ[boid] = random.range(low[2] + 3, high[2] - 3);
    // A random direction: a point on the unit sphere from a height and an angle.
    const height = random.range(-0.5, 0.5);
    const angle = random.range(0, 2 * Math.PI);
    const flat = Math.sqrt(1 - height * height);
    buffers.velocityX[boid] = Math.cos(angle) * flat * 6;
    buffers.velocityY[boid] = height * 6;
    buffers.velocityZ[boid] = Math.sin(angle) * flat * 6;
  }
}

/**
 * Writes the terrain scenario into a backend allocated for terrainArena(count); buffers.heights receives the ground.
 *
 * @param {Record<string, any>} buffers
 * @param {{ count: number, seed: number }} configuration
 */
export function buildTerrain(buffers, configuration) {
  const random = createRandom(configuration.seed);
  const arena = terrainArena(configuration.count);
  const plazas = terrainPlazas(configuration.count);
  const { parameters, baseCosts, goals } = buffers;
  const cellCount = arena.columns * arena.rows;
  fillPalette(buffers.palette);
  fillHeights(buffers.heights, arena, {
    seed: configuration.seed, amplitude: 16, featureSize: Math.max(26, arena.columns * 0.17), plazas,
  });
  writeSlopeCosts(baseCosts, buffers.heights, arena, { steepestSlope: 0.62, costPerSlope: 9 });

  // Route r leads to the plaza opposite the home of group r: 0 → east, 1 → west, 2 → north, 3 → south.
  goals.fill(0);
  const destinations = [plazas[1], plazas[0], plazas[3], plazas[2]];
  destinations.forEach((plaza, route) => {
    paintDisc(goals.subarray(route * cellCount, (route + 1) * cellCount), arena,
      (plaza.x - arena.originX) / arena.cellSize, (plaza.y - arena.originY) / arena.cellSize,
      (plaza.radius * 0.45) / arena.cellSize, 1, baseCosts);
  });

  parameters.fill(0);
  parameters[crowdModule.NEIGHBOR_DISTANCE] = 1.8;
  parameters[crowdModule.TIME_HORIZON] = 1.0;
  parameters[crowdModule.AVOIDANCE] = 1;
  parameters[crowdModule.FLOCK_RADIUS] = TERRAIN_SEARCH_DISTANCE;
  parameters[crowdModule.GOAL_MODE] = crowdModule.GOAL_FIELD;
  parameters[crowdModule.ARRIVAL_RULE] = crowdModule.ARRIVAL_SWAP;
  parameters[crowdModule.ARRIVAL_DISTANCE] = 1.5;
  parameters[crowdModule.PANIC_SPEED_SCALE] = 1.6;
  parameters[crowdModule.PANIC_SECONDS] = 2.5;
  parameters[crowdModule.FIELD_INTERVAL] = 20;
  parameters[crowdModule.CROWDING_WEIGHT] = 0.6;
  parameters[crowdModule.MAXIMUM_ACCELERATION] = 10;
  parameters[crowdModule.WALL_MARGIN] = 3;
  parameters[crowdModule.FOLLOW_GROUP] = -1;
  parameters[crowdModule.FOLLOW_OFFSET] = 2;
  parameters[crowdModule.COLOR_MODE] = COLOR_BY_GROUP;
  parameters[crowdModule.TOP_SPEED] = TERRAIN_TOP_SPEED;

  // Every agent has a home in its group's plaza, but starts somewhere on the way to the opposite plaza: the four
  // streams meet in the middle from the first second on and the first walkers arrive within a few seconds, instead
  // of four packed plazas that take a minute to drain.
  const occupancy = createOccupancy(arena, 0.72, 0.04);
  const homeOccupancy = createOccupancy(arena, 0.72, 0.04);
  for (let index = 0; index < configuration.count; index += 1) {
    const group = index % 4;
    const plaza = plazas[group];
    const destination = destinations[group];
    const aroundPlaza = (centerX, centerY) => {
      const angle = random.range(0, 2 * Math.PI);
      const distance = Math.sqrt(random.next()) * plaza.radius * 1.2;
      return [centerX + Math.cos(angle) * distance, centerY + Math.sin(angle) * distance];
    };
    const [homeX, homeY] = findOpenPosition(baseCosts, arena, homeOccupancy, random, () => aroundPlaza(plaza.x, plaza.y));
    const [x, y] = findOpenPosition(baseCosts, arena, occupancy, random, () => {
      const share = random.range(0, START_SPREAD);
      return aroundPlaza(plaza.x + (destination.x - plaza.x) * share, plaza.y + (destination.y - plaza.y) * share);
    });
    buffers.positionX[index] = x;
    buffers.positionY[index] = y;
    buffers.homeX[index] = homeX;
    buffers.homeY[index] = homeY;
    buffers.goalX[index] = x;
    buffers.goalY[index] = y;
    buffers.velocityX[index] = 0;
    buffers.velocityY[index] = 0;
    buffers.wanderX[index] = 1;
    buffers.wanderY[index] = 0;
    buffers.radii[index] = random.range(0.2, 0.32);
    buffers.maximumSpeeds[index] = random.range(1.6, 2.4);
    buffers.stateTimers[index] = 0;
    buffers.groups[index] = group;
    buffers.routes[index] = group;
    buffers.states[index] = crowdModule.STATE_MOVING;
  }
}
