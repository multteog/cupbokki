// body2d.js: the mirror of body2d.bokki — a World2 is a plain object of typed arrays with the same names and layouts.

import * as uniformGrid from '../../common/collections/uniform_grid2.js';
import * as contactColoring from './contact_coloring.js';

export const SHAPE_CIRCLE = 0;
export const SHAPE_BOX = 1;
export const COLLIDER_FLOATS = 8;
export const BOUND_FLOATS = 4;
export const CONTACT_FLOATS = 8;
export const SOLVER_BODY_FLOATS = 4;
export const BATCH_FLOATS = 64;
export const BATCH_BODIES = 8;
export const BATCH_NORMAL_X = 0;
export const BATCH_NORMAL_Y = 4;
export const BATCH_NORMAL_ARM_A = 8;
export const BATCH_NORMAL_ARM_B = 12;
export const BATCH_TANGENT_ARM_A = 16;
export const BATCH_TANGENT_ARM_B = 20;
export const BATCH_INVERSE_MASS_A = 24;
export const BATCH_INVERSE_INERTIA_A = 28;
export const BATCH_INVERSE_MASS_B = 32;
export const BATCH_INVERSE_INERTIA_B = 36;
export const BATCH_NORMAL_MASS = 40;
export const BATCH_TANGENT_MASS = 44;
export const BATCH_BIAS = 48;
export const BATCH_FRICTION = 52;
export const BATCH_NORMAL_IMPULSE = 56;
export const BATCH_TANGENT_IMPULSE = 60;
export const PLANE_FLOATS = 4;
export const PLANE_LIMIT = 8;

/** The state buffers in the order of the BUFFER_ numbers of body2d.bokki. */
export const STATE_BUFFER_NAMES = [
  'positionX', 'positionY', 'angle', 'velocityX', 'velocityY', 'angularVelocity',
  'halfWidth', 'halfHeight', 'density', 'friction', 'restitution', 'baseColor', 'shapeKind',
];

/**
 * @param {number} capacity
 * @returns {number} the length of every body array
 */
export function slotsFor(capacity) {
  return (capacity + 4) & ~3;
}

/**
 * @param {number} capacity bodies that fit
 * @param {number} originX
 * @param {number} originY
 * @param {number} cellSize
 * @param {number} columns
 * @param {number} rows
 * @returns {any} a World2
 */
export function create(capacity, originX, originY, cellSize, columns, rows) {
  const slots = slotsFor(capacity);
  const proxyCapacity = capacity * 6 + 1024;
  const pairCapacity = capacity * 8 + 1024;
  const contactCapacity = capacity * 8 + 1024;
  const batchCapacity = contactColoring.slotCapacity(contactCapacity) / contactColoring.LANE_COUNT;
  const floats = () => new Float32Array(slots);
  const grid = new uniformGrid.UniformGrid2();
  uniformGrid.initialize(grid, originX, originY, cellSize, columns, rows,
    new Uint32Array(columns * rows + 1), new Uint32Array(proxyCapacity), new Uint32Array(proxyCapacity), proxyCapacity);
  return {
    capacity,
    slots,
    count: 0,
    worldBody: capacity,

    positionX: floats(),
    positionY: floats(),
    angle: floats(),
    velocityX: floats(),
    velocityY: floats(),
    angularVelocity: floats(),
    halfWidth: floats(),
    halfHeight: floats(),
    density: floats(),
    friction: floats(),
    restitution: floats(),
    baseColor: floats(),
    shapeKind: new Uint32Array(slots),

    inverseMass: floats(),
    inverseInertia: floats(),
    colliders: new Float32Array(slots * COLLIDER_FLOATS),
    bounds: new Float32Array(slots * BOUND_FLOATS),
    cells: new Uint32Array(slots * BOUND_FLOATS),

    grid,
    cellSize,
    proxyCapacity,
    proxyCount: 0,
    proxyX: new Float32Array(proxyCapacity),
    proxyY: new Float32Array(proxyCapacity),
    proxyBody: new Uint32Array(proxyCapacity),
    slotBody: new Uint32Array(proxyCapacity),
    pairCapacity,
    pairCount: 0,
    pairs: new Uint32Array(pairCapacity * 2),

    contactCapacity,
    contactCount: 0,
    contacts: new Float32Array(contactCapacity * CONTACT_FLOATS),
    contactBodies: new Uint32Array(contactCapacity * 2),
    solverBodies: new Float32Array(slots * SOLVER_BODY_FLOATS),
    coloring: contactColoring.create(slots, contactCapacity),
    batches: new Float32Array(batchCapacity * BATCH_FLOATS),
    batchBodies: new Uint32Array(batchCapacity * BATCH_BODIES),

    planeCount: 0,
    planes: new Float32Array(PLANE_LIMIT * PLANE_FLOATS),

    gravityX: 0,
    gravityY: -9.8,
    iterations: 8,
    baumgarte: 0.2,
    penetrationSlop: 0.01,
    maximumBias: 4,
    restitutionThreshold: 1,
    damping: 0,
  };
}

export function clearPlanes(world) {
  world.planeCount = 0;
}

export function addPlane(world, normalX, normalY, offset) {
  if (world.planeCount >= PLANE_LIMIT) {
    return;
  }
  const plane = world.planeCount * PLANE_FLOATS;
  world.planes[plane] = normalX;
  world.planes[plane + 1] = normalY;
  world.planes[plane + 2] = offset;
  world.planes[plane + 3] = 0;
  world.planeCount += 1;
}

export function refreshMassProperties(world) {
  const { count, halfWidth, halfHeight, density, shapeKind, inverseMass, inverseInertia } = world;
  for (let index = 0; index < count; index += 1) {
    const width = halfWidth[index];
    const height = halfHeight[index];
    let mass = 0;
    let inertia = 0;
    if (shapeKind[index] === SHAPE_CIRCLE) {
      mass = density[index] * Math.PI * width * width;
      inertia = 0.5 * mass * width * width;
    } else {
      mass = density[index] * 4 * width * height;
      inertia = mass * (width * width + height * height) * (1 / 3);
    }
    inverseMass[index] = mass > 0 ? 1 / mass : 0;
    inverseInertia[index] = mass > 0 ? 1 / inertia : 0;
  }
  inverseMass[world.worldBody] = 0;
  inverseInertia[world.worldBody] = 0;
}

export function refreshBounds(world) {
  const { count, angle, shapeKind, positionX, positionY, halfWidth, halfHeight, colliders, bounds, cells, grid } = world;
  const { originX, originY, inverseCellSize } = grid;
  const lastColumn = grid.columns - 1;
  const lastRow = grid.rows - 1;
  for (let index = 0, collider = 0, bound = 0; index < count; index += 1, collider += COLLIDER_FLOATS, bound += BOUND_FLOATS) {
    const centerX = positionX[index];
    const centerY = positionY[index];
    const width = halfWidth[index];
    const height = halfHeight[index];
    let extentX = width;
    let extentY = width;
    let cosine = 1;
    let sine = 0;
    let radius = width;
    if (shapeKind[index] === SHAPE_BOX) {
      cosine = Math.cos(angle[index]);
      sine = Math.sin(angle[index]);
      extentX = Math.abs(cosine) * width + Math.abs(sine) * height;
      extentY = Math.abs(sine) * width + Math.abs(cosine) * height;
      radius = Math.sqrt(width * width + height * height);
    }
    colliders[collider] = centerX;
    colliders[collider + 1] = centerY;
    colliders[collider + 2] = cosine;
    colliders[collider + 3] = sine;
    colliders[collider + 4] = width;
    colliders[collider + 5] = height;
    colliders[collider + 6] = radius;
    bounds[bound] = centerX - extentX;
    bounds[bound + 1] = centerY - extentY;
    bounds[bound + 2] = centerX + extentX;
    bounds[bound + 3] = centerY + extentY;
    cells[bound] = Math.min(Math.max((centerX - extentX - originX) * inverseCellSize, 0), lastColumn);
    cells[bound + 1] = Math.min(Math.max((centerY - extentY - originY) * inverseCellSize, 0), lastRow);
    cells[bound + 2] = Math.min(Math.max((centerX + extentX - originX) * inverseCellSize, 0), lastColumn);
    cells[bound + 3] = Math.min(Math.max((centerY + extentY - originY) * inverseCellSize, 0), lastRow);
  }
}
