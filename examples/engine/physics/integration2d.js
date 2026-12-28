// integration2d.js: the mirror of integration2d.bokki.

export function integrateVelocities(world, timeStep) {
  const { count, velocityX, velocityY, angularVelocity, inverseMass } = world;
  const gravityStepX = world.gravityX * timeStep;
  const gravityStepY = world.gravityY * timeStep;
  const keep = 1 / (1 + world.damping * timeStep);
  for (let index = 0; index < count; index += 1) {
    if (inverseMass[index] > 0) {
      velocityX[index] = (velocityX[index] + gravityStepX) * keep;
      velocityY[index] = (velocityY[index] + gravityStepY) * keep;
      angularVelocity[index] *= keep;
    }
  }
}

export function integratePositions(world, timeStep) {
  const { count, positionX, positionY, angle, velocityX, velocityY, angularVelocity } = world;
  for (let index = 0; index < count; index += 1) {
    positionX[index] += velocityX[index] * timeStep;
    positionY[index] += velocityY[index] * timeStep;
    angle[index] += angularVelocity[index] * timeStep;
  }
}
