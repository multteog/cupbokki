// planar_crowd.js: the mirror of planar_crowd.bokki — a whole crowd in the plane: agents as structure of arrays, the step that strings the crowd modules together, the rules for agent states.

import * as uniformGrid from '../../common/collections/uniform_grid2.js';
import * as indexedHeap from '../../common/collections/indexed_heap.js';
import * as neighbors from './neighbors2.js';
import * as boids from './boids2.js';
import * as steering from './steering2.js';
import * as avoidance from './avoidance2.js';
import * as flowField from './flow_field.js';
import * as movement from './movement2.js';

export const NEIGHBOR_DISTANCE = 0;
export const TIME_HORIZON = 1;
export const AVOIDANCE = 2;
export const SEPARATION_WEIGHT = 3;
export const ALIGNMENT_WEIGHT = 4;
export const COHESION_WEIGHT = 5;
export const FLOCK_RADIUS = 6;
export const WANDER_WEIGHT = 7;
export const GOAL_MODE = 8;
export const ARRIVAL_RULE = 9;
export const ARRIVAL_DISTANCE = 10;
export const INFLUENCE_X = 11;
export const INFLUENCE_Y = 12;
export const INFLUENCE_RADIUS = 13;
export const INFLUENCE_STRENGTH = 14;
export const PANIC_SPEED_SCALE = 15;
export const PANIC_SECONDS = 16;
export const FIELD_INTERVAL = 17;
export const CROWDING_WEIGHT = 18;
export const MAXIMUM_ACCELERATION = 19;
export const WALL_WEIGHT = 20;
export const WALL_MARGIN = 21;
export const FOLLOW_GROUP = 22;
export const FOLLOW_OFFSET = 23;
export const WANDER_JITTER = 24;
export const COLOR_MODE = 25;
export const TOP_SPEED = 26;
export const PARAMETER_COUNT = 32;

export const GOAL_NONE = 0;
export const GOAL_POINT = 1;
export const GOAL_FIELD = 2;

export const ARRIVAL_STOP = 0;
export const ARRIVAL_SWAP = 1;
export const ARRIVAL_RESPAWN = 2;

export const STATE_IDLE = 0;
export const STATE_MOVING = 1;
export const STATE_ARRIVED = 2;
export const STATE_PANICKED = 3;

const GRID_CELL_MARGIN = Math.fround(1.02);
const IDLE_SPEED_SQUARED = 0.0004;
const SLOWING_DISTANCES = 3.0;
const FLOCK_RESPONSE_SECONDS = 0.5;
const SLOWEST_FLOCK_SHARE = 0.4;
const WANDER_DISTANCE = 2.0;
const WANDER_RADIUS = 1.0;
const WEAKEST_BLEND_SQUARED = 0.09;

/** The state buffers of a planar crowd that hold one f32 per agent. */
export const AGENT_FLOAT_BUFFER_NAMES = [
  'positionX', 'positionY', 'velocityX', 'velocityY', 'goalX', 'goalY', 'homeX', 'homeY', 'wanderX', 'wanderY',
  'radii', 'maximumSpeeds', 'stateTimers',
];
/** The state buffers of a planar crowd that hold one u32 per agent. */
export const AGENT_UNSIGNED_BUFFER_NAMES = ['groups', 'routes', 'states'];
/** Every state buffer of a planar crowd. */
export const STATE_BUFFER_NAMES = [...AGENT_FLOAT_BUFFER_NAMES, ...AGENT_UNSIGNED_BUFFER_NAMES, 'baseCosts', 'goals', 'parameters', 'integration'];

/**
 * @param {number} count
 * @returns {number} the length of the per-agent buffers
 */
export function capacityFor(count) {
  return ((count + 3) & ~3) + neighbors.PADDING;
}

/**
 * Creates an empty crowd; allocate gives it its buffers.
 *
 * @returns {any}
 */
export function createPlanarCrowd() {
  const crowd = {
    agentCount: 0,
    capacity: 0,
    neighborLimit: 0,
    fieldCount: 0,
    cellCount: 0,
    layout: new flowField.Layout(0, 0, 1, 1, 1),
    parameters: new Float32Array(PARAMETER_COUNT),
    pairsExamined: 0,
    neighborLinks: 0,
    cellsUpdated: 0,
    wallContacts: 0,
    arrivals: 0,
    stepIndex: 0,
    fieldCursor: 0,
  };
  const cells = new uniformGrid.UniformGrid2();
  const frontier = new indexedHeap.IndexedHeap();
  const neighborTotal = new Uint32Array(1);
  const pair = new Float64Array(2);
  const other = new Float64Array(2);
  let nextX = new Float32Array(0);
  let nextY = new Float32Array(0);
  let accelerationX = new Float32Array(0);
  let accelerationY = new Float32Array(0);
  let sortedX = new Float32Array(0);
  let sortedY = new Float32Array(0);
  let sortedVelocityX = new Float32Array(0);
  let sortedVelocityY = new Float32Array(0);
  let neighborCount = new Uint32Array(0);
  let neighborIndex = new Uint32Array(0);
  let distanceScratch = new Float32Array(0);
  let costs = new Float32Array(0);
  let density = new Float32Array(0);
  let wallGoals = new Uint8Array(0);
  let orcaScratch = new Float64Array(0);
  let integrationOfField = [];
  let directionXOfField = [];
  let directionYOfField = [];
  let goalsOfField = [];

  crowd.allocate = (count, originX, originY, cellSize, columns, rows, fields, searchDistance, neighborsPerAgent) => {
    const capacity = capacityFor(count);
    const cellCount = columns * rows;
    crowd.agentCount = count;
    crowd.capacity = capacity;
    crowd.neighborLimit = neighborsPerAgent;
    crowd.fieldCount = fields;
    crowd.cellCount = cellCount;
    crowd.layout = new flowField.Layout(originX, originY, cellSize, columns, rows);
    crowd.parameters = new Float32Array(PARAMETER_COUNT);
    crowd.stepIndex = 0;
    crowd.fieldCursor = 0;
    crowd.pairsExamined = 0;
    crowd.neighborLinks = 0;
    crowd.cellsUpdated = 0;
    crowd.wallContacts = 0;
    crowd.arrivals = 0;
    for (const name of AGENT_FLOAT_BUFFER_NAMES) {
      crowd[name] = new Float32Array(capacity);
    }
    for (const name of AGENT_UNSIGNED_BUFFER_NAMES) {
      crowd[name] = new Uint32Array(capacity);
    }
    crowd.preferredX = new Float32Array(capacity);
    crowd.preferredY = new Float32Array(capacity);
    crowd.speedLimits = new Float32Array(capacity);
    nextX = new Float32Array(capacity);
    nextY = new Float32Array(capacity);
    accelerationX = new Float32Array(capacity);
    accelerationY = new Float32Array(capacity);
    sortedX = new Float32Array(capacity);
    sortedY = new Float32Array(capacity);
    sortedVelocityX = new Float32Array(capacity);
    sortedVelocityY = new Float32Array(capacity);
    neighborCount = new Uint32Array(capacity);
    neighborIndex = new Uint32Array(capacity * neighborsPerAgent);
    distanceScratch = new Float32Array(neighborsPerAgent);
    orcaScratch = new Float64Array(neighborsPerAgent * avoidance.SCRATCH_FLOATS_PER_NEIGHBOR);

    crowd.baseCosts = new Uint8Array(cellCount);
    wallGoals = new Uint8Array(cellCount);
    crowd.goals = new Uint8Array(cellCount * fields + 16);
    costs = new Float32Array(cellCount);
    density = new Float32Array(cellCount);
    crowd.clearance = new Float32Array(cellCount);
    crowd.wallDirectionX = new Float32Array(cellCount);
    crowd.wallDirectionY = new Float32Array(cellCount);
    crowd.integration = new Float32Array(cellCount * fields + 4);
    crowd.fieldDirectionX = new Float32Array(cellCount * fields + 4);
    crowd.fieldDirectionY = new Float32Array(cellCount * fields + 4);
    integrationOfField = [];
    directionXOfField = [];
    directionYOfField = [];
    goalsOfField = [];
    for (let field = 0; field < fields; field += 1) {
      integrationOfField.push(crowd.integration.subarray(field * cellCount, (field + 1) * cellCount));
      directionXOfField.push(crowd.fieldDirectionX.subarray(field * cellCount, (field + 1) * cellCount));
      directionYOfField.push(crowd.fieldDirectionY.subarray(field * cellCount, (field + 1) * cellCount));
      goalsOfField.push(crowd.goals.subarray(field * cellCount, (field + 1) * cellCount));
    }
    indexedHeap.initialize(frontier, new Float32Array(cellCount), new Uint32Array(cellCount), new Uint32Array(cellCount),
      cellCount, cellCount);

    const gridCellSize = Math.fround(Math.fround(searchDistance) * GRID_CELL_MARGIN);
    const single = Math.fround;
    const gridColumns = Math.max(4, Math.trunc(single(single(columns * single(cellSize)) / gridCellSize)) + 1);
    const gridRows = Math.trunc(single(single(rows * single(cellSize)) / gridCellSize)) + 1;
    uniformGrid.initialize(cells, originX, originY, gridCellSize, gridColumns, gridRows,
      new Uint32Array(gridColumns * gridRows + 1), new Uint32Array(capacity), new Uint32Array(capacity), count);
  };

  const rebuildField = (field, crowded) => {
    const crowdingWeight = crowd.parameters[CROWDING_WEIGHT];
    let crowdDensity = null;
    if (crowded && crowdingWeight > 0) {
      flowField.countDensity(crowd.layout, crowd.positionX, crowd.positionY, crowd.agentCount, density);
      crowdDensity = density;
    }
    flowField.buildCosts(costs, crowd.baseCosts, crowdDensity, crowdingWeight, crowd.cellCount);
    const reached = flowField.integrate(frontier, costs, goalsOfField[field], integrationOfField[field],
      crowd.layout.columns, crowd.layout.rows);
    if (reached !== 0) {
      crowd.cellsUpdated = reached;
    }
    flowField.directions(integrationOfField[field], directionXOfField[field], directionYOfField[field],
      crowd.layout.columns, crowd.layout.rows);
  };

  crowd.rebuildWalls = () => {
    const { baseCosts, cellCount } = crowd;
    for (let cell = 0; cell < cellCount; cell += 1) {
      wallGoals[cell] = baseCosts[cell] === flowField.WALL ? 1 : 0;
      costs[cell] = 1;
    }
    flowField.integrate(frontier, costs, wallGoals, crowd.clearance, crowd.layout.columns, crowd.layout.rows);
    flowField.directions(crowd.clearance, crowd.wallDirectionX, crowd.wallDirectionY, crowd.layout.columns, crowd.layout.rows);
  };

  crowd.rebuildFields = () => {
    crowd.rebuildWalls();
    for (let field = 0; field < crowd.fieldCount; field += 1) {
      rebuildField(field, true);
    }
  };

  // Preserve the per-route integration snapshots across backend switches.
  crowd.restoreFields = () => {
    crowd.rebuildWalls();
    for (let field = 0; field < crowd.fieldCount; field += 1) {
      flowField.directions(integrationOfField[field], directionXOfField[field], directionYOfField[field],
        crowd.layout.columns, crowd.layout.rows);
    }
  };

  const choosePreferredVelocities = (deltaSeconds, flocking) => {
    const {
      parameters, layout, agentCount, cellCount, positionX, positionY, velocityX, velocityY, goalX, goalY, homeX, homeY,
      wanderX, wanderY, maximumSpeeds, stateTimers, groups, routes, states, preferredX, preferredY, speedLimits,
      clearance, wallDirectionX, wallDirectionY, integration, stepIndex,
    } = crowd;
    const goalMode = parameters[GOAL_MODE] | 0;
    const arrivalRule = parameters[ARRIVAL_RULE] | 0;
    const arrivalDistance = parameters[ARRIVAL_DISTANCE];
    const influenceX = parameters[INFLUENCE_X];
    const influenceY = parameters[INFLUENCE_Y];
    const influenceRadiusSquared = parameters[INFLUENCE_RADIUS] * parameters[INFLUENCE_RADIUS];
    const influenceStrength = parameters[INFLUENCE_STRENGTH];
    const panicSpeedScale = parameters[PANIC_SPEED_SCALE];
    const panicSeconds = parameters[PANIC_SECONDS];
    const wanderWeight = parameters[WANDER_WEIGHT];
    const wanderJitter = parameters[WANDER_JITTER];
    const wallWeight = parameters[WALL_WEIGHT];
    const wallMargin = parameters[WALL_MARGIN];
    const followGroup = parameters[FOLLOW_GROUP] | 0;
    const followOffset = parameters[FOLLOW_OFFSET];
    const cellSize = 1 / layout.inverseCellSize;
    let arrivals = crowd.arrivals;
    for (let agent = 0; agent < agentCount; agent += 1) {
      const x = positionX[agent];
      const y = positionY[agent];
      const ownVelocityX = velocityX[agent];
      const ownVelocityY = velocityY[agent];
      let topSpeed = maximumSpeeds[agent];
      let timer = stateTimers[agent];
      let mood = STATE_MOVING;
      let wishX = 0;
      let wishY = 0;
      let arrived = false;
      const cell = flowField.cellAt(layout, x, y);

      if (goalMode === GOAL_FIELD) {
        const field = routes[agent];
        if (integration[field * cellCount + cell] <= arrivalDistance) {
          arrived = true;
        } else {
          flowField.sample(pair, 0, layout, directionXOfField[field], directionYOfField[field], x, y);
          if (pair[0] * pair[0] + pair[1] * pair[1] < WEAKEST_BLEND_SQUARED) {
            pair[0] = directionXOfField[field][cell];
            pair[1] = directionYOfField[field][cell];
          }
          steering.withLength(pair, 0, pair[0], pair[1], topSpeed);
          wishX = pair[0];
          wishY = pair[1];
        }
      } else if (goalMode === GOAL_POINT) {
        const offsetX = goalX[agent] - x;
        const offsetY = goalY[agent] - y;
        if (offsetX * offsetX + offsetY * offsetY <= arrivalDistance * arrivalDistance) {
          arrived = true;
        } else {
          steering.arrive(pair, 0, x, y, goalX[agent], goalY[agent], topSpeed, arrivalDistance * SLOWING_DISTANCES);
          wishX = pair[0];
          wishY = pair[1];
        }
      } else {
        steering.wanderStep(other, 0, wanderX[agent], wanderY[agent],
          steering.noise(agent, stepIndex * 2) * wanderJitter, steering.noise(agent, stepIndex * 2 + 1) * wanderJitter, WANDER_RADIUS);
        wanderX[agent] = other[0];
        wanderY[agent] = other[1];
        steering.wander(pair, 0, ownVelocityX, ownVelocityY, wanderX[agent], wanderY[agent], WANDER_DISTANCE, topSpeed);
        wishX = ownVelocityX + (pair[0] - ownVelocityX) * wanderWeight * deltaSeconds;
        wishY = ownVelocityY + (pair[1] - ownVelocityY) * wanderWeight * deltaSeconds;
      }

      if (arrived) {
        if (arrivalRule === ARRIVAL_SWAP) {
          const formerGoalX = goalX[agent];
          const formerGoalY = goalY[agent];
          goalX[agent] = homeX[agent];
          goalY[agent] = homeY[agent];
          homeX[agent] = formerGoalX;
          homeY[agent] = formerGoalY;
          routes[agent] ^= 1;
          arrivals += 1;
        } else if (arrivalRule === ARRIVAL_RESPAWN) {
          positionX[agent] = homeX[agent];
          positionY[agent] = homeY[agent];
          velocityX[agent] = 0;
          velocityY[agent] = 0;
          arrivals += 1;
        } else {
          mood = STATE_ARRIVED;
          if (states[agent] !== STATE_ARRIVED) {
            arrivals += 1;
          }
        }
      }

      if (flocking) {
        const response = goalMode !== GOAL_NONE ? FLOCK_RESPONSE_SECONDS : deltaSeconds;
        wishX += accelerationX[agent] * response;
        wishY += accelerationY[agent] * response;
      }

      if (groups[agent] === followGroup) {
        flowField.sample(pair, 0, layout, wallDirectionX, wallDirectionY, x, y);
        steering.followWall(pair, 0, ownVelocityX, ownVelocityY, pair[0], pair[1], clearance[cell] * cellSize, followOffset, topSpeed);
        wishX = pair[0];
        wishY = pair[1];
      } else if (wallWeight > 0) {
        steering.withLength(pair, 0, ownVelocityX, ownVelocityY, wallMargin);
        const probeX = x + pair[0];
        const probeY = y + pair[1];
        flowField.sample(pair, 0, layout, wallDirectionX, wallDirectionY, probeX, probeY);
        steering.avoidWall(pair, 0, pair[0], pair[1], clearance[flowField.cellAt(layout, probeX, probeY)] * cellSize, wallMargin, topSpeed);
        wishX += pair[0] * wallWeight;
        wishY += pair[1] * wallWeight;
      }

      if (influenceStrength !== 0) {
        const offsetX = x - influenceX;
        const offsetY = y - influenceY;
        if (offsetX * offsetX + offsetY * offsetY < influenceRadiusSquared) {
          if (influenceStrength > 0) {
            steering.seek(pair, 0, x, y, influenceX, influenceY, topSpeed);
            const share = Math.min(influenceStrength, 1);
            wishX += (pair[0] - wishX) * share;
            wishY += (pair[1] - wishY) * share;
            if (mood === STATE_ARRIVED) {
              mood = STATE_MOVING;
            }
          } else {
            timer = panicSeconds;
            steering.flee(pair, 0, x, y, influenceX, influenceY, topSpeed);
            wishX = pair[0];
            wishY = pair[1];
          }
        }
      }

      if (timer > 0) {
        timer -= deltaSeconds;
        mood = STATE_PANICKED;
        topSpeed *= panicSpeedScale;
        steering.withLength(pair, 0, wishX, wishY, topSpeed);
        wishX = pair[0];
        wishY = pair[1];
      } else if (goalMode === GOAL_NONE) {
        const slowest = topSpeed * SLOWEST_FLOCK_SHARE;
        if (wishX * wishX + wishY * wishY < slowest * slowest) {
          steering.withLength(pair, 0, wishX, wishY, slowest);
          wishX = pair[0];
          wishY = pair[1];
        }
      }
      const squared = wishX * wishX + wishY * wishY;
      if (squared > topSpeed * topSpeed) {
        const factor = topSpeed / Math.sqrt(squared);
        wishX *= factor;
        wishY *= factor;
      }
      if (mood === STATE_MOVING && wishX * wishX + wishY * wishY < IDLE_SPEED_SQUARED) {
        mood = STATE_IDLE;
      }
      preferredX[agent] = wishX;
      preferredY[agent] = wishY;
      speedLimits[agent] = topSpeed;
      stateTimers[agent] = timer;
      states[agent] = mood;
    }
    crowd.arrivals = arrivals;
  };

  crowd.step = (deltaSeconds) => {
    const { parameters, agentCount, positionX, positionY, velocityX, velocityY, preferredX, preferredY } = crowd;
    const interval = parameters[FIELD_INTERVAL] | 0;
    if (interval !== 0 && crowd.fieldCount !== 0 && (crowd.stepIndex + 1) % interval === 0) {
      rebuildField(crowd.fieldCursor, true);
      crowd.fieldCursor = (crowd.fieldCursor + 1) % crowd.fieldCount;
    }

    uniformGrid.build(cells, positionX, positionY, agentCount);
    neighbors.gatherPadded(cells, positionX, sortedX);
    neighbors.gatherPadded(cells, positionY, sortedY);
    let examined = 0;
    let links = 0;
    const flocking = parameters[SEPARATION_WEIGHT] !== 0 || parameters[ALIGNMENT_WEIGHT] !== 0 || parameters[COHESION_WEIGHT] !== 0;
    if (flocking) {
      neighbors.gatherPadded(cells, velocityX, sortedVelocityX);
      neighbors.gatherPadded(cells, velocityY, sortedVelocityY);
      examined += boids.accumulate(cells, sortedX, sortedY, sortedVelocityX, sortedVelocityY, parameters[FLOCK_RADIUS],
        parameters[SEPARATION_WEIGHT], parameters[ALIGNMENT_WEIGHT], parameters[COHESION_WEIGHT],
        accelerationX, accelerationY, neighborTotal);
      links += neighborTotal[0];
    }
    const avoiding = parameters[AVOIDANCE] !== 0;
    if (avoiding) {
      examined += neighbors.buildNearest(cells, sortedX, sortedY, parameters[NEIGHBOR_DISTANCE], crowd.neighborLimit,
                                          neighborCount, neighborIndex, distanceScratch);
    }

    choosePreferredVelocities(deltaSeconds, flocking);

    const movingCapacity = crowd.capacity - neighbors.PADDING;
    if (avoiding) {
      avoidance.setScratch(orcaScratch, crowd.neighborLimit);
      links += avoidance.solve(agentCount, positionX, positionY, velocityX, velocityY, preferredX, preferredY, crowd.radii,
        crowd.speedLimits, neighborCount, neighborIndex, crowd.neighborLimit, parameters[TIME_HORIZON], deltaSeconds, nextX, nextY);
      velocityX.set(nextX.subarray(0, agentCount));
      velocityY.set(nextY.subarray(0, agentCount));
    } else {
      movement.approach(velocityX, velocityY, preferredX, preferredY, parameters[MAXIMUM_ACCELERATION] * deltaSeconds, movingCapacity);
    }
    movement.advance(positionX, positionY, velocityX, velocityY, deltaSeconds, movingCapacity);
    crowd.wallContacts = movement.collideWalls(crowd.layout, crowd.baseCosts, crowd.clearance, positionX, positionY,
      velocityX, velocityY, crowd.radii, agentCount);

    crowd.pairsExamined = examined;
    crowd.neighborLinks = links;
    crowd.stepIndex += 1;
  };

  return crowd;
}
