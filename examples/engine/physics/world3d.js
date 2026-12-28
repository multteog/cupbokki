// world3d.js: the mirror of world3d.bokki.

import { refreshTransforms } from './body3d.js';
import { integratePositions, integrateVelocities } from './integration3d.js';
import { findPairs } from './broadphase3d.js';
import { collidePairs, collidePlanes } from './narrowphase3d.js';
import { prepareContacts, solveVelocities, storeVelocities } from './solver3d.js';

export function step(world, timeStep) {
  integrateVelocities(world, timeStep);
  refreshTransforms(world);
  findPairs(world);
  world.contactCount = 0;
  collidePlanes(world);
  collidePairs(world);
  prepareContacts(world, timeStep);
  for (let iteration = 0; iteration < world.iterations; iteration += 1) {
    solveVelocities(world);
  }
  storeVelocities(world);
  integratePositions(world, timeStep);
}

export function kineticEnergy(world) {
  const { count, inverseMass, velocityX, velocityY, velocityZ } = world;
  let total = 0;
  for (let index = 0; index < count; index += 1) {
    if (inverseMass[index] > 0) {
      total += 0.5 * (velocityX[index] * velocityX[index] + velocityY[index] * velocityY[index] + velocityZ[index] * velocityZ[index]) / inverseMass[index];
    }
  }
  return total;
}
