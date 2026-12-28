// flock3.js: the mirror of flock3.bokki — a whole flock in space: boids among rounded-box obstacles inside a box, hunted by a few predators.

import * as uniformGrid from '../../common/collections/uniform_grid3.js';
import * as boids from './boids3.js';
import { FAR_AWAY, PADDING } from './neighbors2.js';

export const SEPARATION_WEIGHT = 0;
export const ALIGNMENT_WEIGHT = 1;
export const COHESION_WEIGHT = 2;
export const NEIGHBOR_RADIUS = 3;
export const MINIMUM_SPEED = 4;
export const MAXIMUM_SPEED = 5;
export const MAXIMUM_ACCELERATION = 6;
export const OBSTACLE_MARGIN = 7;
export const OBSTACLE_WEIGHT = 8;
export const BOUNDS_MARGIN = 9;
export const BOUNDS_WEIGHT = 10;
export const FEAR_RADIUS = 11;
export const FEAR_WEIGHT = 12;
export const PREDATOR_SPEED = 13;
export const PREDATOR_SENSE_RADIUS = 14;
export const PREDATOR_ACCELERATION = 15;
export const OBSTACLE_COUNT = 16;
export const PREDATOR_COUNT = 17;
export const BOUNDS_LOW_X = 18;
export const BOUNDS_LOW_Y = 19;
export const BOUNDS_LOW_Z = 20;
export const BOUNDS_HIGH_X = 21;
export const BOUNDS_HIGH_Y = 22;
export const BOUNDS_HIGH_Z = 23;
export const BODY_HALF_WIDTH = 24;
export const BODY_HALF_HEIGHT = 25;
export const BODY_HALF_LENGTH = 26;
export const FEAR_COLOR = 27;
export const PARAMETER_COUNT = 32;

export const MAXIMUM_OBSTACLES = 32;
export const MAXIMUM_PREDATORS = 8;
export const COLOR_COUNT = 16;
export const SOLID_FLOATS = 12;

const GRID_CELL_MARGIN = Math.fround(1.02);
const PARKED = 1000000;
const single = Math.fround;

/** The state buffers of a flock that hold one f32 per boid. */
export const BOID_BUFFER_NAMES = ['positionX', 'positionY', 'positionZ', 'velocityX', 'velocityY', 'velocityZ'];
/** Every state buffer of a flock. */
export const STATE_BUFFER_NAMES = [...BOID_BUFFER_NAMES, 'obstacles', 'predators', 'colors', 'parameters'];

function cellsAlong(length, cellSize) {
  return Math.max(4, Math.trunc(single(single(length) / cellSize)) + 1);
}

/**
 * Creates an empty flock; allocate gives it its buffers.
 *
 * @returns {any}
 */
export function createFlock() {
  const flock = {
    boidCount: 0,
    capacity: 0,
    parameters: new Float32Array(PARAMETER_COUNT),
    colors: new Float32Array(COLOR_COUNT),
    obstacles: new Float32Array(MAXIMUM_OBSTACLES * boids.OBSTACLE_FLOATS),
    predators: new Float32Array(MAXIMUM_PREDATORS * 6),
    solids: new Float32Array(0),
    urgency: new Float32Array(0),
    pairsExamined: 0,
    neighborLinks: 0,
    frightened: 0,
  };
  for (const name of BOID_BUFFER_NAMES) {
    flock[name] = new Float32Array(0);
  }
  const cells = new uniformGrid.UniformGrid3();
  const neighborTotal = new Uint32Array(1);
  const predatorShapes = new Float32Array(MAXIMUM_PREDATORS * boids.OBSTACLE_FLOATS);
  const predatorAcceleration = new Float32Array(MAXIMUM_PREDATORS * 3);
  const nearSum = new Float64Array(4);
  let accelerationX = new Float32Array(0);
  let accelerationY = new Float32Array(0);
  let accelerationZ = new Float32Array(0);
  let sorted = [];
  let predatorViews = [];
  let predatorPulls = [];

  flock.allocate = (count, lowX, lowY, lowZ, highX, highY, highZ, searchDistance) => {
    const capacity = (count + 3) & ~3;
    flock.boidCount = count;
    flock.capacity = capacity;
    flock.pairsExamined = 0;
    flock.neighborLinks = 0;
    flock.frightened = 0;
    flock.parameters = new Float32Array(PARAMETER_COUNT);
    flock.colors = new Float32Array(COLOR_COUNT);
    flock.obstacles = new Float32Array(MAXIMUM_OBSTACLES * boids.OBSTACLE_FLOATS);
    flock.predators = new Float32Array(MAXIMUM_PREDATORS * 6);
    for (const name of BOID_BUFFER_NAMES) {
      flock[name] = new Float32Array(capacity);
    }
    accelerationX = new Float32Array(capacity);
    accelerationY = new Float32Array(capacity);
    accelerationZ = new Float32Array(capacity);
    flock.urgency = new Float32Array(capacity);
    sorted = BOID_BUFFER_NAMES.map(() => new Float32Array(capacity + PADDING));
    flock.solids = new Float32Array(capacity * SOLID_FLOATS);
    predatorViews = [0, 1, 2, 3, 4, 5].map((part) => flock.predators.subarray(part * MAXIMUM_PREDATORS, (part + 1) * MAXIMUM_PREDATORS));
    predatorPulls = [0, 1, 2].map((part) => predatorAcceleration.subarray(part * MAXIMUM_PREDATORS, (part + 1) * MAXIMUM_PREDATORS));
    const cellSize = single(single(searchDistance) * GRID_CELL_MARGIN);
    const columns = cellsAlong(single(highX) - single(lowX), cellSize);
    const rows = cellsAlong(single(highY) - single(lowY), cellSize);
    const layers = cellsAlong(single(highZ) - single(lowZ), cellSize);
    uniformGrid.initialize(cells, lowX, lowY, lowZ, cellSize, columns, rows, layers,
      new Uint32Array(columns * rows * layers + 1), new Uint32Array(capacity), new Uint32Array(capacity), count);
  };

  const gatherPadded = (source, target) => {
    uniformGrid.gather(cells, source, target);
    target.fill(FAR_AWAY, cells.itemCount, cells.itemCount + PADDING);
  };

  flock.parkUnused = () => {
    const { predators } = flock;
    for (const name of BOID_BUFFER_NAMES) {
      flock[name].fill(name.startsWith('position') ? PARKED : 0, flock.boidCount, flock.capacity);
    }
    for (let predator = flock.parameters[PREDATOR_COUNT] | 0; predator < MAXIMUM_PREDATORS; predator += 1) {
      for (let part = 0; part < 6; part += 1) {
        predators[part * MAXIMUM_PREDATORS + predator] = part < 3 ? PARKED : 0;
      }
    }
  };

  flock.refreshSolids = () => {
    const { parameters } = flock;
    boids.writeSolids(flock.solids, flock.positionX, flock.positionY, flock.positionZ, flock.velocityX, flock.velocityY,
      flock.velocityZ, flock.urgency, flock.colors, COLOR_COUNT, parameters[FEAR_COLOR], parameters[MINIMUM_SPEED],
      parameters[MAXIMUM_SPEED], parameters[BODY_HALF_WIDTH], parameters[BODY_HALF_HEIGHT], parameters[BODY_HALF_LENGTH],
      flock.boidCount);
  };

  const containAll = (x, y, z, pullX, pullY, pullZ, length) => {
    const { parameters } = flock;
    const margin = parameters[BOUNDS_MARGIN];
    const weight = parameters[BOUNDS_WEIGHT];
    boids.contain(x, pullX, parameters[BOUNDS_LOW_X], parameters[BOUNDS_HIGH_X], margin, weight, length);
    boids.contain(y, pullY, parameters[BOUNDS_LOW_Y], parameters[BOUNDS_HIGH_Y], margin, weight, length);
    boids.contain(z, pullZ, parameters[BOUNDS_LOW_Z], parameters[BOUNDS_HIGH_Z], margin, weight, length);
  };

  const movePredators = (deltaSeconds, predatorCount, obstacleCount) => {
    const { parameters } = flock;
    const [x, y, z, speedX, speedY, speedZ] = predatorViews;
    const [pullX, pullY, pullZ] = predatorPulls;
    const chase = parameters[PREDATOR_ACCELERATION];
    for (let predator = 0; predator < MAXIMUM_PREDATORS; predator += 1) {
      pullX[predator] = 0;
      pullY[predator] = 0;
      pullZ[predator] = 0;
      if (predator < predatorCount) {
        boids.sumNear(flock.positionX, flock.positionY, flock.positionZ, x[predator], y[predator], z[predator],
          parameters[PREDATOR_SENSE_RADIUS], nearSum, flock.capacity);
        if (nearSum[3] > 0) {
          const towardX = nearSum[0] / nearSum[3] - x[predator];
          const towardY = nearSum[1] / nearSum[3] - y[predator];
          const towardZ = nearSum[2] / nearSum[3] - z[predator];
          const pull = chase / Math.sqrt(Math.max(towardX * towardX + towardY * towardY + towardZ * towardZ, 0.0001));
          pullX[predator] = towardX * pull;
          pullY[predator] = towardY * pull;
          pullZ[predator] = towardZ * pull;
        }
      }
    }
    boids.avoidObstacles(x, y, z, pullX, pullY, pullZ, flock.obstacles, obstacleCount, parameters[OBSTACLE_MARGIN],
      parameters[OBSTACLE_WEIGHT], null, MAXIMUM_PREDATORS);
    containAll(x, y, z, pullX, pullY, pullZ, MAXIMUM_PREDATORS);
    boids.integrate(x, y, z, speedX, speedY, speedZ, pullX, pullY, pullZ, chase * 4, parameters[PREDATOR_SPEED] * 0.5,
      parameters[PREDATOR_SPEED], deltaSeconds, MAXIMUM_PREDATORS);
  };

  flock.step = (deltaSeconds) => {
    const { parameters, positionX, positionY, positionZ, velocityX, velocityY, velocityZ, urgency, predators, capacity } = flock;
    const obstacleCount = parameters[OBSTACLE_COUNT] | 0;
    const predatorCount = parameters[PREDATOR_COUNT] | 0;
    uniformGrid.build(cells, positionX, positionY, positionZ, flock.boidCount);
    gatherPadded(positionX, sorted[0]);
    gatherPadded(positionY, sorted[1]);
    gatherPadded(positionZ, sorted[2]);
    gatherPadded(velocityX, sorted[3]);
    gatherPadded(velocityY, sorted[4]);
    gatherPadded(velocityZ, sorted[5]);
    flock.pairsExamined = boids.accumulate(cells, sorted[0], sorted[1], sorted[2], sorted[3], sorted[4], sorted[5],
      parameters[NEIGHBOR_RADIUS], parameters[SEPARATION_WEIGHT], parameters[ALIGNMENT_WEIGHT], parameters[COHESION_WEIGHT],
      accelerationX, accelerationY, accelerationZ, neighborTotal);
    flock.neighborLinks = neighborTotal[0];

    boids.avoidObstacles(positionX, positionY, positionZ, accelerationX, accelerationY, accelerationZ, flock.obstacles,
      obstacleCount, parameters[OBSTACLE_MARGIN], parameters[OBSTACLE_WEIGHT], null, capacity);
    for (let predator = 0; predator < predatorCount; predator += 1) {
      const shape = predator * boids.OBSTACLE_FLOATS;
      predatorShapes[shape] = predators[predator];
      predatorShapes[shape + 1] = predators[MAXIMUM_PREDATORS + predator];
      predatorShapes[shape + 2] = predators[MAXIMUM_PREDATORS * 2 + predator];
    }
    urgency.fill(0);
    boids.avoidObstacles(positionX, positionY, positionZ, accelerationX, accelerationY, accelerationZ, predatorShapes,
      predatorCount, parameters[FEAR_RADIUS], parameters[FEAR_WEIGHT], urgency, capacity);
    containAll(positionX, positionY, positionZ, accelerationX, accelerationY, accelerationZ, capacity);
    boids.integrate(positionX, positionY, positionZ, velocityX, velocityY, velocityZ, accelerationX, accelerationY, accelerationZ,
      parameters[MAXIMUM_ACCELERATION], parameters[MINIMUM_SPEED], parameters[MAXIMUM_SPEED], deltaSeconds, capacity);
    movePredators(deltaSeconds, predatorCount, obstacleCount);
    flock.parkUnused();

    let afraid = 0;
    const count = flock.boidCount;
    for (let boid = 0; boid < count; boid += 1) {
      if (urgency[boid] > 0.1) {
        afraid += 1;
      }
    }
    flock.frightened = afraid;
    flock.refreshSolids();
  };

  return flock;
}
