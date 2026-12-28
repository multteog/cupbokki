// solver2d.js: the mirror of solver2d.bokki — the same slots and lanes, every lane solved on its own in plain numbers.

import {
  BATCH_BIAS, BATCH_BODIES, BATCH_FLOATS, BATCH_FRICTION, BATCH_INVERSE_INERTIA_A, BATCH_INVERSE_INERTIA_B, BATCH_INVERSE_MASS_A,
  BATCH_INVERSE_MASS_B, BATCH_NORMAL_ARM_A, BATCH_NORMAL_ARM_B, BATCH_NORMAL_IMPULSE, BATCH_NORMAL_MASS, BATCH_NORMAL_X, BATCH_NORMAL_Y,
  BATCH_TANGENT_ARM_A, BATCH_TANGENT_ARM_B, BATCH_TANGENT_IMPULSE, BATCH_TANGENT_MASS, COLLIDER_FLOATS, CONTACT_FLOATS, SOLVER_BODY_FLOATS,
} from './body2d.js';
import * as contactColoring from './contact_coloring.js';

export function prepareContacts(world, timeStep) {
  const {
    count, colliders, velocityX, velocityY, angularVelocity, inverseMass, inverseInertia, friction, restitution,
    solverBodies, contactBodies, contacts, contactCount, penetrationSlop, maximumBias, restitutionThreshold,
    coloring, batches, batchBodies, worldBody,
  } = world;
  for (let index = 0, solverBody = 0; index < count; index += 1, solverBody += SOLVER_BODY_FLOATS) {
    solverBodies[solverBody] = velocityX[index];
    solverBodies[solverBody + 1] = velocityY[index];
    solverBodies[solverBody + 2] = angularVelocity[index];
  }
  solverBodies.fill(0, worldBody * SOLVER_BODY_FLOATS, (worldBody + 1) * SOLVER_BODY_FLOATS);
  colliders.fill(0, worldBody * COLLIDER_FLOATS, (worldBody + 1) * COLLIDER_FLOATS);

  contactColoring.assign(coloring, contactBodies, contactCount, inverseMass);
  const { contactSlot, paddingSlots, paddingCount } = coloring;

  const biasFactor = world.baumgarte / timeStep;
  for (let contactIndex = 0, contact = 0; contactIndex < contactCount; contactIndex += 1, contact += CONTACT_FLOATS) {
    const bodyA = contactBodies[contactIndex * 2];
    const bodyB = contactBodies[contactIndex * 2 + 1];
    const solverA = bodyA * SOLVER_BODY_FLOATS;
    const solverB = bodyB * SOLVER_BODY_FLOATS;
    const normalX = contacts[contact];
    const normalY = contacts[contact + 1];
    const colliderA = bodyA * COLLIDER_FLOATS;
    const colliderB = bodyB * COLLIDER_FLOATS;
    const anchorAX = contacts[contact + 2] - colliders[colliderA];
    const anchorAY = contacts[contact + 3] - colliders[colliderA + 1];
    const anchorBX = contacts[contact + 2] - colliders[colliderB];
    const anchorBY = contacts[contact + 3] - colliders[colliderB + 1];
    const inverseMassA = inverseMass[bodyA];
    const inverseMassB = inverseMass[bodyB];
    const inverseMassSum = inverseMassA + inverseMassB;
    const inverseInertiaA = inverseInertia[bodyA];
    const inverseInertiaB = inverseInertia[bodyB];
    const normalArmA = anchorAX * normalY - anchorAY * normalX;
    const normalArmB = anchorBX * normalY - anchorBY * normalX;
    const tangentArmA = anchorAX * normalX + anchorAY * normalY;
    const tangentArmB = anchorBX * normalX + anchorBY * normalY;
    const approach = (solverBodies[solverB] - solverBodies[solverA]) * normalX + (solverBodies[solverB + 1] - solverBodies[solverA + 1]) * normalY
      + solverBodies[solverB + 2] * normalArmB - solverBodies[solverA + 2] * normalArmA;
    let bias = Math.min(Math.max(contacts[contact + 4] - penetrationSlop, 0) * biasFactor, maximumBias);
    if (approach < -restitutionThreshold) {
      bias = Math.max(bias, -approach * Math.max(restitution[bodyA], restitution[bodyB]));
    }
    const slot = contactSlot[contactIndex];
    const group = slot >>> 2;
    const laneIndex = slot & 3;
    const laneBodies = group * BATCH_BODIES + laneIndex;
    const lane = group * BATCH_FLOATS + laneIndex;
    batchBodies[laneBodies] = bodyA;
    batchBodies[laneBodies + 4] = bodyB;
    batches[lane + BATCH_NORMAL_X] = normalX;
    batches[lane + BATCH_NORMAL_Y] = normalY;
    batches[lane + BATCH_NORMAL_ARM_A] = normalArmA;
    batches[lane + BATCH_NORMAL_ARM_B] = normalArmB;
    batches[lane + BATCH_TANGENT_ARM_A] = tangentArmA;
    batches[lane + BATCH_TANGENT_ARM_B] = tangentArmB;
    batches[lane + BATCH_INVERSE_MASS_A] = inverseMassA;
    batches[lane + BATCH_INVERSE_INERTIA_A] = inverseInertiaA;
    batches[lane + BATCH_INVERSE_MASS_B] = inverseMassB;
    batches[lane + BATCH_INVERSE_INERTIA_B] = inverseInertiaB;
    batches[lane + BATCH_NORMAL_MASS] = 1 / (inverseMassSum + inverseInertiaA * normalArmA * normalArmA + inverseInertiaB * normalArmB * normalArmB);
    batches[lane + BATCH_TANGENT_MASS] = 1 / (inverseMassSum + inverseInertiaA * tangentArmA * tangentArmA + inverseInertiaB * tangentArmB * tangentArmB);
    batches[lane + BATCH_BIAS] = bias;
    batches[lane + BATCH_FRICTION] = 0.5 * (friction[bodyA] + friction[bodyB]);
    batches[lane + BATCH_NORMAL_IMPULSE] = 0;
    batches[lane + BATCH_TANGENT_IMPULSE] = 0;
  }

  for (let paddingIndex = 0; paddingIndex < paddingCount; paddingIndex += 1) {
    const emptySlot = paddingSlots[paddingIndex];
    const emptyBodies = (emptySlot >>> 2) * BATCH_BODIES + (emptySlot & 3);
    const emptyLane = (emptySlot >>> 2) * BATCH_FLOATS + (emptySlot & 3);
    batchBodies[emptyBodies] = worldBody;
    batchBodies[emptyBodies + 4] = worldBody;
    for (let field = 0; field < BATCH_FLOATS; field += contactColoring.LANE_COUNT) {
      batches[emptyLane + field] = 0;
    }
  }
}

export function solveVelocities(world) {
  const { solverBodies, batches, batchBodies } = world;
  const { slotCount } = world.coloring;
  for (let slot = 0; slot < slotCount; slot += 1) {
    const laneIndex = slot & 3;
    const laneBodies = (slot >>> 2) * BATCH_BODIES + laneIndex;
    const lane = (slot >>> 2) * BATCH_FLOATS + laneIndex;
    const solverA = batchBodies[laneBodies] * SOLVER_BODY_FLOATS;
    const solverB = batchBodies[laneBodies + 4] * SOLVER_BODY_FLOATS;
    let velocityAX = solverBodies[solverA];
    let velocityAY = solverBodies[solverA + 1];
    let spinA = solverBodies[solverA + 2];
    let velocityBX = solverBodies[solverB];
    let velocityBY = solverBodies[solverB + 1];
    let spinB = solverBodies[solverB + 2];
    const normalX = batches[lane + BATCH_NORMAL_X];
    const normalY = batches[lane + BATCH_NORMAL_Y];
    const inverseMassA = batches[lane + BATCH_INVERSE_MASS_A];
    const inverseInertiaA = batches[lane + BATCH_INVERSE_INERTIA_A];
    const inverseMassB = batches[lane + BATCH_INVERSE_MASS_B];
    const inverseInertiaB = batches[lane + BATCH_INVERSE_INERTIA_B];

    const normalArmA = batches[lane + BATCH_NORMAL_ARM_A];
    const normalArmB = batches[lane + BATCH_NORMAL_ARM_B];
    const oldNormalImpulse = batches[lane + BATCH_NORMAL_IMPULSE];
    const normalImpulse = Math.max(oldNormalImpulse + batches[lane + BATCH_NORMAL_MASS] * (batches[lane + BATCH_BIAS]
      - ((velocityBX - velocityAX) * normalX + (velocityBY - velocityAY) * normalY + spinB * normalArmB - spinA * normalArmA)), 0);
    batches[lane + BATCH_NORMAL_IMPULSE] = normalImpulse;
    const appliedNormal = normalImpulse - oldNormalImpulse;
    velocityAX -= normalX * inverseMassA * appliedNormal;
    velocityAY -= normalY * inverseMassA * appliedNormal;
    spinA -= normalArmA * inverseInertiaA * appliedNormal;
    velocityBX += normalX * inverseMassB * appliedNormal;
    velocityBY += normalY * inverseMassB * appliedNormal;
    spinB += normalArmB * inverseInertiaB * appliedNormal;

    const tangentArmA = batches[lane + BATCH_TANGENT_ARM_A];
    const tangentArmB = batches[lane + BATCH_TANGENT_ARM_B];
    const limit = batches[lane + BATCH_FRICTION] * normalImpulse;
    const oldTangentImpulse = batches[lane + BATCH_TANGENT_IMPULSE];
    const tangentImpulse = Math.min(Math.max(oldTangentImpulse - batches[lane + BATCH_TANGENT_MASS]
      * ((velocityBY - velocityAY) * normalX - (velocityBX - velocityAX) * normalY + spinB * tangentArmB - spinA * tangentArmA), -limit), limit);
    batches[lane + BATCH_TANGENT_IMPULSE] = tangentImpulse;
    const appliedTangent = tangentImpulse - oldTangentImpulse;
    solverBodies[solverA] = velocityAX + normalY * inverseMassA * appliedTangent;
    solverBodies[solverA + 1] = velocityAY - normalX * inverseMassA * appliedTangent;
    solverBodies[solverA + 2] = spinA - tangentArmA * inverseInertiaA * appliedTangent;
    solverBodies[solverB] = velocityBX - normalY * inverseMassB * appliedTangent;
    solverBodies[solverB + 1] = velocityBY + normalX * inverseMassB * appliedTangent;
    solverBodies[solverB + 2] = spinB + tangentArmB * inverseInertiaB * appliedTangent;
  }
}

export function storeVelocities(world) {
  const { count, velocityX, velocityY, angularVelocity, solverBodies } = world;
  for (let index = 0, solverBody = 0; index < count; index += 1, solverBody += SOLVER_BODY_FLOATS) {
    velocityX[index] = solverBodies[solverBody];
    velocityY[index] = solverBodies[solverBody + 1];
    angularVelocity[index] = solverBodies[solverBody + 2];
  }
}
