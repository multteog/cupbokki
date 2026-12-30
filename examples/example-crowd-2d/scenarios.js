import { planCorridors } from '../engine/crowd/corridors.js';
// scenarios.js: the scenarios of the 2D crowd example — each one sizes the arena and writes walls, goals, agents and parameters into the state buffers of a backend.

import { createRandom } from '../engine/core/random.js';
import { COLOR_BY_GROUP } from '../engine/crowd/appearance.js';
import {
  OPEN, clearArena, createOccupancy, createSquareArena, fillPalette, findOpenPosition, paintDisc, paintRectangle,
} from '../engine/crowd/arena.js';
import { WALL } from '../engine/crowd/flow_field.js';
import * as crowdModule from '../engine/crowd/planar_crowd.js';

export const SCENARIO_NAMES = ['crossing-4', 'crossing-2', 'circle-swap', 'evacuation', 'flocking'];
export const SCENARIO_LABELS = {
  'crossing-4': 'four groups crossing',
  'crossing-2': 'two groups crossing',
  'circle-swap': 'circle swap',
  evacuation: 'evacuation',
  flocking: 'free flocking',
};

export const SEARCH_DISTANCE = 2.0;
export const NEIGHBORS_PER_AGENT = 8;
export const FIELD_COUNT = 4;
export const TOP_SPEED = 1.7;
const CELL_SIZE = 1.0;
const SMALLEST_RADIUS = 0.2;
const LARGEST_RADIUS = 0.32;
const SLOWEST_AGENT = 1.0;
const FASTEST_AGENT = 1.6;
const PLACEMENT_SPACING = 0.72;
const PLACEMENT_JITTER = 0.04;

/**
 * The arena a scenario uses for an agent count: its area grows with the count, so the density stays the same.
 *
 * @param {{ count: number, scenario: string }} configuration
 * @returns {import('../engine/crowd/arena.js').Arena}
 */
export function arenaFor(configuration) {
  const cellsPerAgent = configuration.scenario === 'circle-swap' ? 2.2 : configuration.scenario === 'flocking' ? 3.2 : 2.6;
  const side = Math.max(48, Math.ceil(Math.sqrt(configuration.count * cellsPerAgent) / 4) * 4);
  return createSquareArena(side, CELL_SIZE);
}

/** Parameters every scenario starts from. */
function writeCommonParameters(parameters) {
  parameters.fill(0);
  parameters[crowdModule.NEIGHBOR_DISTANCE] = 1.8;
  parameters[crowdModule.TIME_HORIZON] = 1.0;
  parameters[crowdModule.AVOIDANCE] = 1;
  parameters[crowdModule.FLOCK_RADIUS] = SEARCH_DISTANCE;
  parameters[crowdModule.GOAL_MODE] = crowdModule.GOAL_FIELD;
  parameters[crowdModule.ARRIVAL_RULE] = crowdModule.ARRIVAL_SWAP;
  parameters[crowdModule.ARRIVAL_DISTANCE] = 1.5;
  parameters[crowdModule.INFLUENCE_RADIUS] = 14;
  parameters[crowdModule.PANIC_SPEED_SCALE] = 1.6;
  parameters[crowdModule.PANIC_SECONDS] = 2.5;
  parameters[crowdModule.FIELD_INTERVAL] = 0;
  parameters[crowdModule.MAXIMUM_ACCELERATION] = 8;
  parameters[crowdModule.WALL_MARGIN] = 3;
  parameters[crowdModule.FOLLOW_GROUP] = -1;
  parameters[crowdModule.FOLLOW_OFFSET] = 2;
  parameters[crowdModule.WANDER_JITTER] = 0.25;
  parameters[crowdModule.COLOR_MODE] = COLOR_BY_GROUP;
  parameters[crowdModule.TOP_SPEED] = TOP_SPEED;
}

/** Gives agent `index` a body, a top speed, a place and a home; it stands still. */
function placeAgent(buffers, random, index, x, y, group, route) {
  buffers.positionX[index] = x;
  buffers.positionY[index] = y;
  buffers.homeX[index] = x;
  buffers.homeY[index] = y;
  buffers.goalX[index] = x;
  buffers.goalY[index] = y;
  buffers.velocityX[index] = 0;
  buffers.velocityY[index] = 0;
  buffers.wanderX[index] = random.range(-1, 1);
  buffers.wanderY[index] = random.range(-1, 1);
  buffers.radii[index] = random.range(SMALLEST_RADIUS, LARGEST_RADIUS);
  buffers.maximumSpeeds[index] = random.range(SLOWEST_AGENT, FASTEST_AGENT);
  buffers.stateTimers[index] = 0;
  buffers.groups[index] = group;
  buffers.routes[index] = route;
  buffers.states[index] = crowdModule.STATE_MOVING;
}

/** Round pillars scattered over a disc in the middle of the arena. */
function scatterPillars(baseCosts, arena, random, pillarCount, spreadShare) {
  const center = arena.columns / 2;
  const spread = arena.columns * spreadShare;
  for (let pillar = 0; pillar < pillarCount; pillar += 1) {
    const angle = random.range(0, 2 * Math.PI);
    const distance = Math.sqrt(random.next()) * spread;
    paintDisc(baseCosts, arena, center + Math.cos(angle) * distance, center + Math.sin(angle) * distance,
      random.range(1.4, 3.2), WALL);
  }
}

/** The goal layer of a route. */
function goalLayer(buffers, arena, route) {
  const cellCount = arena.columns * arena.rows;
  return buffers.goals.subarray(route * cellCount, (route + 1) * cellCount);
}

/**
 * Groups start in bands along the sides and walk to the opposite side; on arrival they turn around.
 * Routes: 0 → right side, 1 → left side, 2 → top, 3 → bottom.
 */
function buildCrossing(buffers, arena, configuration, random, occupancy, groupCount) {
  const { columns, rows } = arena;
  const { parameters, baseCosts } = buffers;
  scatterPillars(baseCosts, arena, random, Math.round(columns / 5), 0.2);
  const band = Math.max(6, Math.round(columns * 0.2));
  const strip = 3;
  paintRectangle(goalLayer(buffers, arena, 0), arena, columns - 1 - strip, 1, columns - 2, rows - 2, 1);
  paintRectangle(goalLayer(buffers, arena, 1), arena, 1, 1, strip, rows - 2, 1);
  paintRectangle(goalLayer(buffers, arena, 2), arena, 1, rows - 1 - strip, columns - 2, rows - 2, 1);
  paintRectangle(goalLayer(buffers, arena, 3), arena, 1, 1, columns - 2, strip, 1);
  const width = columns * arena.cellSize;
  const inset = (strip + 2) * arena.cellSize;
  const bandDepth = band * arena.cellSize;
  // Side bands leave the corners free when four groups share the arena.
  const along = groupCount === 4 ? width - 2 * (inset + bandDepth) : width - 2 * inset;
  for (let index = 0; index < configuration.count; index += 1) {
    const group = index % groupCount;
    const [x, y] = findOpenPosition(baseCosts, arena, occupancy, random, () => {
      const depth = inset + random.next() * bandDepth - width / 2;
      const side = (random.next() - 0.5) * along;
      return group === 0 ? [depth, side] : group === 1 ? [-depth, side] : group === 2 ? [side, depth] : [side, -depth];
    });
    placeAgent(buffers, random, index, x, y, group, group);
  }
  parameters[crowdModule.FIELD_INTERVAL] = 20;
  parameters[crowdModule.CROWDING_WEIGHT] = 0.6;
}

/** Agents fill a ring and walk to the point opposite the center; on arrival they turn around. */
function buildCircleSwap(buffers, arena, configuration, random, occupancy) {
  const { parameters, baseCosts } = buffers;
  const outer = (arena.columns * arena.cellSize) / 2 - 3;
  const inner = outer * 0.62;
  for (let index = 0; index < configuration.count; index += 1) {
    const [x, y] = findOpenPosition(baseCosts, arena, occupancy, random, () => {
      const angle = random.range(0, 2 * Math.PI);
      const distance = Math.sqrt(random.range(inner * inner, outer * outer));
      return [Math.cos(angle) * distance, Math.sin(angle) * distance];
    });
    const sector = Math.floor(((Math.atan2(y, x) + Math.PI) / (2 * Math.PI)) * 8) % 8;
    placeAgent(buffers, random, index, x, y, sector, 0);
    buffers.goalX[index] = -x;
    buffers.goalY[index] = -y;
  }
  parameters[crowdModule.GOAL_MODE] = crowdModule.GOAL_POINT;
  parameters[crowdModule.ARRIVAL_DISTANCE] = 1.0;
}

/** A building of rooms with doors; exits in its outer wall lead outside, where agents arrive and start over at home. */
function buildEvacuation(buffers, arena, configuration, random, occupancy) {
  const { columns, rows } = arena;
  const { parameters, baseCosts } = buffers;
  const margin = 5;
  const roomsPerSide = Math.max(2, Math.round((columns - 2 * margin) / 26));
  const roomSize = Math.floor((columns - 2 * margin - 1) / roomsPerSide);
  const first = margin;
  const last = first + roomsPerSide * roomSize;
  const doorHalfWidth = 2;
  for (let line = 0; line <= roomsPerSide; line += 1) {
    const wall = first + line * roomSize;
    paintRectangle(baseCosts, arena, wall, first, wall, last, WALL);
    paintRectangle(baseCosts, arena, first, wall, last, wall, WALL);
  }
  const goalCells = goalLayer(buffers, arena, 0);
  for (let line = 0; line <= roomsPerSide; line += 1) {
    const wall = first + line * roomSize;
    const isOuter = line === 0 || line === roomsPerSide;
    for (let room = 0; room < roomsPerSide; room += 1) {
      // Outer walls get an exit for every second room, inner walls a door for every room.
      if (isOuter && (room + line) % 2 === 1 && roomsPerSide > 2) {
        continue;
      }
      const middle = first + room * roomSize + Math.floor(roomSize / 2);
      paintRectangle(baseCosts, arena, wall, middle - doorHalfWidth, wall, middle + doorHalfWidth, OPEN);
      paintRectangle(baseCosts, arena, middle - doorHalfWidth, wall, middle + doorHalfWidth, wall, OPEN);
      if (isOuter) {
        const outside = line === 0 ? wall - 3 : wall + 3;
        paintRectangle(goalCells, arena, outside, middle - doorHalfWidth, outside, middle + doorHalfWidth, 1);
        paintRectangle(goalCells, arena, middle - doorHalfWidth, outside, middle + doorHalfWidth, outside, 1);
      }
    }
  }
  const span = (roomsPerSide * roomSize - 1) * arena.cellSize;
  const low = arena.originX + (first + 1) * arena.cellSize;
  for (let index = 0; index < configuration.count; index += 1) {
    const [x, y] = findOpenPosition(baseCosts, arena, occupancy, random, () => [low + random.next() * span, low + random.next() * span]);
    const roomColumn = Math.floor((x - low + arena.cellSize) / (roomSize * arena.cellSize));
    const roomRow = Math.floor((y - low + arena.cellSize) / (roomSize * arena.cellSize));
    placeAgent(buffers, random, index, x, y, (roomColumn + roomRow * 3) % 8, 0);
  }
  parameters[crowdModule.ARRIVAL_RULE] = crowdModule.ARRIVAL_RESPAWN;
  parameters[crowdModule.ARRIVAL_DISTANCE] = 0.5;
  parameters[crowdModule.FIELD_INTERVAL] = 30;
  parameters[crowdModule.CROWDING_WEIGHT] = 1.0;
}

/** No goals: wandering flocks among pillars, and a share of agents that walk along the walls. */
function buildFlocking(buffers, arena, configuration, random, occupancy) {
  const { parameters, baseCosts } = buffers;
  scatterPillars(baseCosts, arena, random, Math.round(arena.columns / 4), 0.42);
  const half = (arena.columns * arena.cellSize) / 2 - 2;
  for (let index = 0; index < configuration.count; index += 1) {
    const [x, y] = findOpenPosition(baseCosts, arena, occupancy, random, () => [random.range(-half, half), random.range(-half, half)]);
    const followsWalls = index % 12 === 0;
    placeAgent(buffers, random, index, x, y, followsWalls ? 1 : 0, 0);
    const angle = random.range(0, 2 * Math.PI);
    buffers.velocityX[index] = Math.cos(angle) * buffers.maximumSpeeds[index] * 0.7;
    buffers.velocityY[index] = Math.sin(angle) * buffers.maximumSpeeds[index] * 0.7;
  }
  parameters[crowdModule.GOAL_MODE] = crowdModule.GOAL_NONE;
  parameters[crowdModule.AVOIDANCE] = 0;
  parameters[crowdModule.SEPARATION_WEIGHT] = 0.5;
  parameters[crowdModule.ALIGNMENT_WEIGHT] = 3.0;
  parameters[crowdModule.COHESION_WEIGHT] = 1.6;
  parameters[crowdModule.WANDER_WEIGHT] = 0.8;
  parameters[crowdModule.WALL_WEIGHT] = 0.35;
  parameters[crowdModule.FOLLOW_GROUP] = 1;
}

/**
 * Writes a whole scenario into the state buffers of a backend that was allocated for arenaFor(configuration).
 *
 * @param {Record<string, any>} buffers the planar crowd's state buffers and `palette`
 * @param {{ count: number, seed: number, scenario: string }} configuration
 */
export function buildScenario(buffers, configuration) {
  const arena = arenaFor(configuration);
  const random = createRandom(configuration.seed);
  const occupancy = createOccupancy(arena, PLACEMENT_SPACING, PLACEMENT_JITTER);
  writeCommonParameters(buffers.parameters);
  fillPalette(buffers.palette);
  clearArena(buffers.baseCosts, arena);
  buffers.goals.fill(0);
  if (configuration.scenario === 'crossing-2') {
    buildCrossing(buffers, arena, configuration, random, occupancy, 2);
  } else if (configuration.scenario === 'circle-swap') {
    buildCircleSwap(buffers, arena, configuration, random, occupancy);
  } else if (configuration.scenario === 'evacuation') {
    buildEvacuation(buffers, arena, configuration, random, occupancy);
  } else if (configuration.scenario === 'flocking') {
    buildFlocking(buffers, arena, configuration, random, occupancy);
  } else {
    buildCrossing(buffers, arena, configuration, random, occupancy, 4);
  }
  planCorridors(buffers, arena);
}

/**
 * Makes a disc around a world position the goal of every route and has agents walk there and stop.
 *
 * @param {Record<string, any>} buffers
 * @param {import('../engine/crowd/arena.js').Arena} arena
 * @param {number} x
 * @param {number} y
 */
export function setCommonGoal(buffers, arena, x, y) {
  // This arena has uniform open costs. Remove the previous route bias.
  for (let i = 0; i < buffers.baseCosts.length; i++) {
    if (buffers.baseCosts[i] !== WALL) buffers.baseCosts[i] = OPEN;
  }
  const column = (x - arena.originX) / arena.cellSize;
  const row = (y - arena.originY) / arena.cellSize;
  buffers.goals.fill(0);
  for (let route = 0; route < FIELD_COUNT; route += 1) {
    paintDisc(goalLayer(buffers, arena, route), arena, column, row, 2.5, 1, buffers.baseCosts);
  }
  buffers.parameters[crowdModule.GOAL_MODE] = crowdModule.GOAL_FIELD;
  buffers.parameters[crowdModule.ARRIVAL_RULE] = crowdModule.ARRIVAL_STOP;
  buffers.parameters[crowdModule.ARRIVAL_DISTANCE] = Math.max(3, Math.sqrt(buffers.positionX.length) * 0.22);
  planCorridors(buffers, arena);
}
