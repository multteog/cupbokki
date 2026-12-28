// body3d.js: the mirror of body3d.bokki — a World3 is a plain object of typed arrays with the same names and layouts.

import * as uniformGrid from '../../common/collections/uniform_grid3.js';
import * as contactColoring from './contact_coloring.js';

export const SHAPE_SPHERE = 0;
export const SHAPE_BOX = 1;
export const TRANSFORM_FLOATS = 16;
export const BOUND_FLOATS = 8;
export const CONTACT_FLOATS = 8;
export const BATCH_FLOATS = 224;
export const BATCH_BODIES = 8;
export const SOLVER_BODY_FLOATS = 8;
export const PLANE_FLOATS = 4;
export const PLANE_LIMIT = 8;

/** The state buffers in the order of the BUFFER_ numbers of body3d.bokki. */
export const STATE_BUFFER_NAMES = [
  'positionX', 'positionY', 'positionZ', 'quaternionX', 'quaternionY', 'quaternionZ', 'quaternionW',
  'velocityX', 'velocityY', 'velocityZ', 'angularVelocityX', 'angularVelocityY', 'angularVelocityZ',
  'halfExtentX', 'halfExtentY', 'halfExtentZ', 'density', 'friction', 'restitution', 'baseColor', 'shapeKind',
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
 * @param {number} originZ
 * @param {number} cellSize
 * @param {number} columns cells along x
 * @param {number} rows cells along y
 * @param {number} layers cells along z
 * @returns {any} a World3
 */
export function create(capacity, originX, originY, originZ, cellSize, columns, rows, layers) {
  const slots = slotsFor(capacity);
  const proxyCapacity = capacity * 16 + 4096;
  const pairCapacity = capacity * 16 + 1024;
  const contactCapacity = capacity * 12 + 1024;
  const batchCapacity = contactColoring.slotCapacity(contactCapacity) / contactColoring.LANE_COUNT;
  const grid = new uniformGrid.UniformGrid3();
  uniformGrid.initialize(grid, originX, originY, originZ, cellSize, columns, rows, layers,
    new Uint32Array(columns * rows * layers + 1), new Uint32Array(proxyCapacity), new Uint32Array(proxyCapacity), proxyCapacity);
  const world = {
    capacity,
    slots,
    count: 0,
    worldBody: capacity,

    inverseMass: new Float32Array(slots),
    inverseInertiaX: new Float32Array(slots),
    inverseInertiaY: new Float32Array(slots),
    inverseInertiaZ: new Float32Array(slots),
    transforms: new Float32Array(slots * TRANSFORM_FLOATS),
    bounds: new Float32Array(slots * BOUND_FLOATS),
    cells: new Uint32Array(slots * BOUND_FLOATS),

    grid,
    cellSize,
    proxyCapacity,
    proxyCount: 0,
    proxyX: new Float32Array(proxyCapacity),
    proxyY: new Float32Array(proxyCapacity),
    proxyZ: new Float32Array(proxyCapacity),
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
    gravityZ: 0,
    iterations: 8,
    baumgarte: 0.2,
    penetrationSlop: 0.01,
    maximumBias: 4,
    restitutionThreshold: 1,
    damping: 0,
    angularDamping: 0,
  };
  for (const name of STATE_BUFFER_NAMES) {
    world[name] = name === 'shapeKind' ? new Uint32Array(slots) : new Float32Array(slots);
  }
  return world;
}

export function clearPlanes(world) {
  world.planeCount = 0;
}

export function addPlane(world, normalX, normalY, normalZ, offset) {
  if (world.planeCount >= PLANE_LIMIT) {
    return;
  }
  const plane = world.planeCount * PLANE_FLOATS;
  world.planes[plane] = normalX;
  world.planes[plane + 1] = normalY;
  world.planes[plane + 2] = normalZ;
  world.planes[plane + 3] = offset;
  world.planeCount += 1;
}

export function refreshMassProperties(world) {
  const { count, halfExtentX, halfExtentY, halfExtentZ, density, shapeKind, inverseMass, inverseInertiaX, inverseInertiaY, inverseInertiaZ } = world;
  for (let index = 0; index < count; index += 1) {
    const halfX = halfExtentX[index];
    const halfY = halfExtentY[index];
    const halfZ = halfExtentZ[index];
    let inverse = 0;
    let inverseX = 0;
    let inverseY = 0;
    let inverseZ = 0;
    if (density[index] > 0) {
      if (shapeKind[index] === SHAPE_SPHERE) {
        const sphereMass = density[index] * (4 / 3) * Math.PI * halfX * halfX * halfX;
        inverse = 1 / sphereMass;
        inverseX = 1 / (0.4 * sphereMass * halfX * halfX);
        inverseY = inverseX;
        inverseZ = inverseX;
      } else {
        const boxMass = density[index] * 8 * halfX * halfY * halfZ;
        inverse = 1 / boxMass;
        inverseX = 3 / (boxMass * (halfY * halfY + halfZ * halfZ));
        inverseY = 3 / (boxMass * (halfX * halfX + halfZ * halfZ));
        inverseZ = 3 / (boxMass * (halfX * halfX + halfY * halfY));
      }
    }
    inverseMass[index] = inverse;
    inverseInertiaX[index] = inverseX;
    inverseInertiaY[index] = inverseY;
    inverseInertiaZ[index] = inverseZ;
  }
  inverseMass[world.worldBody] = 0;
  inverseInertiaX[world.worldBody] = 0;
  inverseInertiaY[world.worldBody] = 0;
  inverseInertiaZ[world.worldBody] = 0;
}

export function refreshTransforms(world) {
  const {
    count, grid, transforms, bounds, cells, shapeKind, positionX, positionY, positionZ,
    quaternionX, quaternionY, quaternionZ, quaternionW, halfExtentX, halfExtentY, halfExtentZ,
  } = world;
  const { originX, originY, originZ, inverseCellSize } = grid;
  const lastColumn = grid.columns - 1;
  const lastRow = grid.rows - 1;
  const lastLayer = grid.layers - 1;
  for (let index = 0, transform = 0, bound = 0; index < count; index += 1, transform += TRANSFORM_FLOATS, bound += BOUND_FLOATS) {
    const halfX = halfExtentX[index];
    const halfY = halfExtentY[index];
    const halfZ = halfExtentZ[index];
    const centerX = positionX[index];
    const centerY = positionY[index];
    const centerZ = positionZ[index];
    let extentX = halfX;
    let extentY = halfX;
    let extentZ = halfX;
    transforms[transform + 3] = halfX;
    transforms[transform + 7] = halfY;
    transforms[transform + 11] = halfZ;
    transforms[transform + 12] = centerX;
    transforms[transform + 13] = centerY;
    transforms[transform + 14] = centerZ;
    transforms[transform + 15] = halfX;
    if (shapeKind[index] === SHAPE_BOX) {
      const x = quaternionX[index];
      const y = quaternionY[index];
      const z = quaternionZ[index];
      const w = quaternionW[index];
      const axisXX = 1 - 2 * (y * y + z * z);
      const axisXY = 2 * (x * y + w * z);
      const axisXZ = 2 * (x * z - w * y);
      const axisYX = 2 * (x * y - w * z);
      const axisYY = 1 - 2 * (x * x + z * z);
      const axisYZ = 2 * (y * z + w * x);
      const axisZX = 2 * (x * z + w * y);
      const axisZY = 2 * (y * z - w * x);
      const axisZZ = 1 - 2 * (x * x + y * y);
      transforms[transform] = axisXX;
      transforms[transform + 1] = axisXY;
      transforms[transform + 2] = axisXZ;
      transforms[transform + 4] = axisYX;
      transforms[transform + 5] = axisYY;
      transforms[transform + 6] = axisYZ;
      transforms[transform + 8] = axisZX;
      transforms[transform + 9] = axisZY;
      transforms[transform + 10] = axisZZ;
      transforms[transform + 15] = Math.sqrt(halfX * halfX + halfY * halfY + halfZ * halfZ);
      extentX = Math.abs(axisXX) * halfX + Math.abs(axisYX) * halfY + Math.abs(axisZX) * halfZ;
      extentY = Math.abs(axisXY) * halfX + Math.abs(axisYY) * halfY + Math.abs(axisZY) * halfZ;
      extentZ = Math.abs(axisXZ) * halfX + Math.abs(axisYZ) * halfY + Math.abs(axisZZ) * halfZ;
    }
    bounds[bound] = centerX - extentX;
    bounds[bound + 1] = centerY - extentY;
    bounds[bound + 2] = centerZ - extentZ;
    bounds[bound + 4] = centerX + extentX;
    bounds[bound + 5] = centerY + extentY;
    bounds[bound + 6] = centerZ + extentZ;
    cells[bound] = Math.min(Math.max((centerX - extentX - originX) * inverseCellSize, 0), lastColumn);
    cells[bound + 1] = Math.min(Math.max((centerY - extentY - originY) * inverseCellSize, 0), lastRow);
    cells[bound + 2] = Math.min(Math.max((centerZ - extentZ - originZ) * inverseCellSize, 0), lastLayer);
    cells[bound + 4] = Math.min(Math.max((centerX + extentX - originX) * inverseCellSize, 0), lastColumn);
    cells[bound + 5] = Math.min(Math.max((centerY + extentY - originY) * inverseCellSize, 0), lastRow);
    cells[bound + 6] = Math.min(Math.max((centerZ + extentZ - originZ) * inverseCellSize, 0), lastLayer);
  }
}
