// solver3d.js: the mirror of solver3d.bokki — the same slots and lanes, every lane solved on its own in plain numbers.

import { BATCH_BODIES, BATCH_FLOATS, CONTACT_FLOATS, SHAPE_BOX, SOLVER_BODY_FLOATS, TRANSFORM_FLOATS } from './body3d.js';
import * as contactColoring from './contact_coloring.js';

const ROW_FLOATS = 64;
const ROW_COUNT = 3;
const ROW_ARM_A = 12;
const ROW_ARM_B = 24;
const ROW_TURN_A = 36;
const ROW_TURN_B = 48;
const ROW_MASS = 60;
const BATCH_INVERSE_MASS_A = 192;
const BATCH_INVERSE_MASS_B = 196;
const BATCH_BIAS = 200;
const BATCH_FRICTION = 204;
const BATCH_IMPULSES = 208;
const ONE_OVER_ROOT_THREE = 0.57735;
const UNLIMITED = 1.0e30;

function writeArm(batches, arm, turn, world, body, anchorX, anchorY, anchorZ, directionX, directionY, directionZ) {
  const armX = anchorY * directionZ - anchorZ * directionY;
  const armY = anchorZ * directionX - anchorX * directionZ;
  const armZ = anchorX * directionY - anchorY * directionX;
  const inverseX = world.inverseInertiaX[body];
  let turnX = armX * inverseX;
  let turnY = armY * inverseX;
  let turnZ = armZ * inverseX;
  if (world.shapeKind[body] === SHAPE_BOX) {
    const { transforms } = world;
    const transform = body * TRANSFORM_FLOATS;
    const aroundX = inverseX * (transforms[transform] * armX + transforms[transform + 1] * armY + transforms[transform + 2] * armZ);
    const aroundY = world.inverseInertiaY[body] * (transforms[transform + 4] * armX + transforms[transform + 5] * armY + transforms[transform + 6] * armZ);
    const aroundZ = world.inverseInertiaZ[body] * (transforms[transform + 8] * armX + transforms[transform + 9] * armY + transforms[transform + 10] * armZ);
    turnX = transforms[transform] * aroundX + transforms[transform + 4] * aroundY + transforms[transform + 8] * aroundZ;
    turnY = transforms[transform + 1] * aroundX + transforms[transform + 5] * aroundY + transforms[transform + 9] * aroundZ;
    turnZ = transforms[transform + 2] * aroundX + transforms[transform + 6] * aroundY + transforms[transform + 10] * aroundZ;
  }
  batches[arm] = armX;
  batches[arm + 4] = armY;
  batches[arm + 8] = armZ;
  batches[turn] = turnX;
  batches[turn + 4] = turnY;
  batches[turn + 8] = turnZ;
  return armX * turnX + armY * turnY + armZ * turnZ;
}

function writeRow(batches, row, world, bodyA, bodyB, inverseMassSum,
  anchorAX, anchorAY, anchorAZ, anchorBX, anchorBY, anchorBZ, directionX, directionY, directionZ) {
  batches[row] = directionX;
  batches[row + 4] = directionY;
  batches[row + 8] = directionZ;
  const resistance = inverseMassSum
    + writeArm(batches, row + ROW_ARM_A, row + ROW_TURN_A, world, bodyA, anchorAX, anchorAY, anchorAZ, directionX, directionY, directionZ)
    + writeArm(batches, row + ROW_ARM_B, row + ROW_TURN_B, world, bodyB, anchorBX, anchorBY, anchorBZ, directionX, directionY, directionZ);
  batches[row + ROW_MASS] = 1 / resistance;
}

export function prepareContacts(world, timeStep) {
  const {
    count, velocityX, velocityY, velocityZ, angularVelocityX, angularVelocityY, angularVelocityZ, inverseMass,
    friction, restitution, transforms, solverBodies, contactBodies, contacts, contactCount,
    penetrationSlop, maximumBias, restitutionThreshold, coloring, batches, batchBodies, worldBody,
  } = world;
  for (let index = 0, solverBody = 0; index < count; index += 1, solverBody += SOLVER_BODY_FLOATS) {
    solverBodies[solverBody] = velocityX[index];
    solverBodies[solverBody + 1] = velocityY[index];
    solverBodies[solverBody + 2] = velocityZ[index];
    solverBodies[solverBody + 4] = angularVelocityX[index];
    solverBodies[solverBody + 5] = angularVelocityY[index];
    solverBodies[solverBody + 6] = angularVelocityZ[index];
  }
  solverBodies.fill(0, worldBody * SOLVER_BODY_FLOATS, (worldBody + 1) * SOLVER_BODY_FLOATS);
  transforms.fill(0, worldBody * TRANSFORM_FLOATS, (worldBody + 1) * TRANSFORM_FLOATS);

  contactColoring.assign(coloring, contactBodies, contactCount, inverseMass);
  const { contactSlot, paddingSlots, paddingCount } = coloring;

  const biasFactor = world.baumgarte / timeStep;
  for (let contactIndex = 0, contact = 0; contactIndex < contactCount; contactIndex += 1, contact += CONTACT_FLOATS) {
    const bodyA = contactBodies[contactIndex * 2];
    const bodyB = contactBodies[contactIndex * 2 + 1];
    const solverA = bodyA * SOLVER_BODY_FLOATS;
    const solverB = bodyB * SOLVER_BODY_FLOATS;
    const transformA = bodyA * TRANSFORM_FLOATS;
    const transformB = bodyB * TRANSFORM_FLOATS;
    const normalX = contacts[contact];
    const normalY = contacts[contact + 1];
    const normalZ = contacts[contact + 2];
    const anchorAX = contacts[contact + 4] - transforms[transformA + 12];
    const anchorAY = contacts[contact + 5] - transforms[transformA + 13];
    const anchorAZ = contacts[contact + 6] - transforms[transformA + 14];
    const anchorBX = contacts[contact + 4] - transforms[transformB + 12];
    const anchorBY = contacts[contact + 5] - transforms[transformB + 13];
    const anchorBZ = contacts[contact + 6] - transforms[transformB + 14];
    const inverseMassA = inverseMass[bodyA];
    const inverseMassB = inverseMass[bodyB];
    const inverseMassSum = inverseMassA + inverseMassB;

    let tangentX = 0;
    let tangentY = normalZ;
    let tangentZ = -normalY;
    if (Math.abs(normalX) >= ONE_OVER_ROOT_THREE) {
      tangentX = normalY;
      tangentY = -normalX;
      tangentZ = 0;
    }
    const tangentScale = 1 / Math.sqrt(tangentX * tangentX + tangentY * tangentY + tangentZ * tangentZ);
    tangentX *= tangentScale;
    tangentY *= tangentScale;
    tangentZ *= tangentScale;

    const slot = contactSlot[contactIndex];
    const laneBodies = (slot >>> 2) * BATCH_BODIES + (slot & 3);
    const lane = (slot >>> 2) * BATCH_FLOATS + (slot & 3);
    batchBodies[laneBodies] = bodyA;
    batchBodies[laneBodies + 4] = bodyB;
    writeRow(batches, lane, world, bodyA, bodyB, inverseMassSum,
      anchorAX, anchorAY, anchorAZ, anchorBX, anchorBY, anchorBZ, normalX, normalY, normalZ);
    writeRow(batches, lane + ROW_FLOATS, world, bodyA, bodyB, inverseMassSum,
      anchorAX, anchorAY, anchorAZ, anchorBX, anchorBY, anchorBZ, tangentX, tangentY, tangentZ);
    writeRow(batches, lane + 2 * ROW_FLOATS, world, bodyA, bodyB, inverseMassSum,
      anchorAX, anchorAY, anchorAZ, anchorBX, anchorBY, anchorBZ,
      normalY * tangentZ - normalZ * tangentY, normalZ * tangentX - normalX * tangentZ, normalX * tangentY - normalY * tangentX);

    const approach = (solverBodies[solverB] - solverBodies[solverA]) * normalX + (solverBodies[solverB + 1] - solverBodies[solverA + 1]) * normalY
      + (solverBodies[solverB + 2] - solverBodies[solverA + 2]) * normalZ
      + solverBodies[solverB + 4] * batches[lane + ROW_ARM_B] + solverBodies[solverB + 5] * batches[lane + ROW_ARM_B + 4]
      + solverBodies[solverB + 6] * batches[lane + ROW_ARM_B + 8]
      - solverBodies[solverA + 4] * batches[lane + ROW_ARM_A] - solverBodies[solverA + 5] * batches[lane + ROW_ARM_A + 4]
      - solverBodies[solverA + 6] * batches[lane + ROW_ARM_A + 8];
    let bias = Math.min(Math.max(contacts[contact + 7] - penetrationSlop, 0) * biasFactor, maximumBias);
    if (approach < -restitutionThreshold) {
      bias = Math.max(bias, -approach * Math.max(restitution[bodyA], restitution[bodyB]));
    }
    batches[lane + BATCH_INVERSE_MASS_A] = inverseMassA;
    batches[lane + BATCH_INVERSE_MASS_B] = inverseMassB;
    batches[lane + BATCH_BIAS] = bias;
    batches[lane + BATCH_FRICTION] = 0.5 * (friction[bodyA] + friction[bodyB]);
    batches[lane + BATCH_IMPULSES] = 0;
    batches[lane + BATCH_IMPULSES + 4] = 0;
    batches[lane + BATCH_IMPULSES + 8] = 0;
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
    const laneBodies = (slot >>> 2) * BATCH_BODIES + (slot & 3);
    const lane = (slot >>> 2) * BATCH_FLOATS + (slot & 3);
    const solverA = batchBodies[laneBodies] * SOLVER_BODY_FLOATS;
    const solverB = batchBodies[laneBodies + 4] * SOLVER_BODY_FLOATS;
    let linearAX = solverBodies[solverA];
    let linearAY = solverBodies[solverA + 1];
    let linearAZ = solverBodies[solverA + 2];
    let angularAX = solverBodies[solverA + 4];
    let angularAY = solverBodies[solverA + 5];
    let angularAZ = solverBodies[solverA + 6];
    let linearBX = solverBodies[solverB];
    let linearBY = solverBodies[solverB + 1];
    let linearBZ = solverBodies[solverB + 2];
    let angularBX = solverBodies[solverB + 4];
    let angularBY = solverBodies[solverB + 5];
    let angularBZ = solverBodies[solverB + 6];
    const inverseMassA = batches[lane + BATCH_INVERSE_MASS_A];
    const inverseMassB = batches[lane + BATCH_INVERSE_MASS_B];
    let target = batches[lane + BATCH_BIAS];
    let lowerBound = 0;
    let upperBound = UNLIMITED;
    for (let rowIndex = 0, row = lane, impulse = lane + BATCH_IMPULSES; rowIndex < ROW_COUNT; rowIndex += 1, row += ROW_FLOATS, impulse += 4) {
      const directionX = batches[row];
      const directionY = batches[row + 4];
      const directionZ = batches[row + 8];
      const along = directionX * (linearBX - linearAX) + directionY * (linearBY - linearAY) + directionZ * (linearBZ - linearAZ)
        + batches[row + ROW_ARM_B] * angularBX + batches[row + ROW_ARM_B + 4] * angularBY + batches[row + ROW_ARM_B + 8] * angularBZ
        - batches[row + ROW_ARM_A] * angularAX - batches[row + ROW_ARM_A + 4] * angularAY - batches[row + ROW_ARM_A + 8] * angularAZ;
      const oldImpulse = batches[impulse];
      const newImpulse = Math.min(Math.max(oldImpulse + batches[row + ROW_MASS] * (target - along), lowerBound), upperBound);
      batches[impulse] = newImpulse;
      const applied = newImpulse - oldImpulse;
      const pushA = inverseMassA * applied;
      const pushB = inverseMassB * applied;
      linearAX -= directionX * pushA;
      linearAY -= directionY * pushA;
      linearAZ -= directionZ * pushA;
      angularAX -= batches[row + ROW_TURN_A] * applied;
      angularAY -= batches[row + ROW_TURN_A + 4] * applied;
      angularAZ -= batches[row + ROW_TURN_A + 8] * applied;
      linearBX += directionX * pushB;
      linearBY += directionY * pushB;
      linearBZ += directionZ * pushB;
      angularBX += batches[row + ROW_TURN_B] * applied;
      angularBY += batches[row + ROW_TURN_B + 4] * applied;
      angularBZ += batches[row + ROW_TURN_B + 8] * applied;
      if (rowIndex === 0) {
        upperBound = batches[lane + BATCH_FRICTION] * newImpulse;
        lowerBound = -upperBound;
        target = 0;
      }
    }
    solverBodies[solverA] = linearAX;
    solverBodies[solverA + 1] = linearAY;
    solverBodies[solverA + 2] = linearAZ;
    solverBodies[solverA + 4] = angularAX;
    solverBodies[solverA + 5] = angularAY;
    solverBodies[solverA + 6] = angularAZ;
    solverBodies[solverB] = linearBX;
    solverBodies[solverB + 1] = linearBY;
    solverBodies[solverB + 2] = linearBZ;
    solverBodies[solverB + 4] = angularBX;
    solverBodies[solverB + 5] = angularBY;
    solverBodies[solverB + 6] = angularBZ;
  }
}

export function storeVelocities(world) {
  const { count, velocityX, velocityY, velocityZ, angularVelocityX, angularVelocityY, angularVelocityZ, solverBodies } = world;
  for (let index = 0, solverBody = 0; index < count; index += 1, solverBody += SOLVER_BODY_FLOATS) {
    velocityX[index] = solverBodies[solverBody];
    velocityY[index] = solverBodies[solverBody + 1];
    velocityZ[index] = solverBodies[solverBody + 2];
    angularVelocityX[index] = solverBodies[solverBody + 4];
    angularVelocityY[index] = solverBodies[solverBody + 5];
    angularVelocityZ[index] = solverBodies[solverBody + 6];
  }
}
