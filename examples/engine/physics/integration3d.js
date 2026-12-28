// integration3d.js: the mirror of integration3d.bokki.

export function integrateVelocities(world, timeStep) {
  const { count, velocityX, velocityY, velocityZ, angularVelocityX, angularVelocityY, angularVelocityZ, inverseMass } = world;
  const gravityStepX = world.gravityX * timeStep;
  const gravityStepY = world.gravityY * timeStep;
  const gravityStepZ = world.gravityZ * timeStep;
  const keep = 1 / (1 + world.damping * timeStep);
  const keepSpin = 1 / (1 + world.angularDamping * timeStep);
  for (let index = 0; index < count; index += 1) {
    if (inverseMass[index] > 0) {
      velocityX[index] = (velocityX[index] + gravityStepX) * keep;
      velocityY[index] = (velocityY[index] + gravityStepY) * keep;
      velocityZ[index] = (velocityZ[index] + gravityStepZ) * keep;
    }
    angularVelocityX[index] *= keepSpin;
    angularVelocityY[index] *= keepSpin;
    angularVelocityZ[index] *= keepSpin;
  }
}

export function integratePositions(world, timeStep) {
  const {
    count, positionX, positionY, positionZ, quaternionX, quaternionY, quaternionZ, quaternionW,
    velocityX, velocityY, velocityZ, angularVelocityX, angularVelocityY, angularVelocityZ,
  } = world;
  const halfStep = 0.5 * timeStep;
  for (let index = 0; index < count; index += 1) {
    positionX[index] += velocityX[index] * timeStep;
    positionY[index] += velocityY[index] * timeStep;
    positionZ[index] += velocityZ[index] * timeStep;
    const x = quaternionX[index];
    const y = quaternionY[index];
    const z = quaternionZ[index];
    const w = quaternionW[index];
    const spinX = angularVelocityX[index] * halfStep;
    const spinY = angularVelocityY[index] * halfStep;
    const spinZ = angularVelocityZ[index] * halfStep;
    const newX = x + spinX * w + spinY * z - spinZ * y;
    const newY = y + spinY * w + spinZ * x - spinX * z;
    const newZ = z + spinZ * w + spinX * y - spinY * x;
    const newW = w - spinX * x - spinY * y - spinZ * z;
    const inverseLength = 1 / Math.sqrt(newX * newX + newY * newY + newZ * newZ + newW * newW);
    quaternionX[index] = newX * inverseLength;
    quaternionY[index] = newY * inverseLength;
    quaternionZ[index] = newZ * inverseLength;
    quaternionW[index] = newW * inverseLength;
  }
}
