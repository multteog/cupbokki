// world2d.js: the mirror of world2d.bokki.

import { refreshBounds } from './body2d.js';
import { integratePositions, integrateVelocities } from './integration2d.js';
import { findPairs } from './broadphase2d.js';
import { collidePairs, collidePlanes } from './narrowphase2d.js';
import { prepareContacts, solveVelocities, storeVelocities } from './solver2d.js';

export function step(world, timeStep) {
  integrateVelocities(world, timeStep);
  refreshBounds(world);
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
  const { count, inverseMass, inverseInertia, velocityX, velocityY, angularVelocity } = world;
  let total = 0;
  for (let index = 0; index < count; index += 1) {
    if (inverseMass[index] > 0) {
      total += 0.5 * (velocityX[index] * velocityX[index] + velocityY[index] * velocityY[index]) / inverseMass[index]
        + 0.5 * angularVelocity[index] * angularVelocity[index] / inverseInertia[index];
    }
  }
  return total;
}
