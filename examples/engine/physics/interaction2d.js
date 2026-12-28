// interaction2d.js: the mirror of interaction2d.bokki.

const GOLDEN_ANGLE = 2.3999632;

export function follow(world, body, targetX, targetY, timeStep, maximumSpeed) {
  let wantedX = (targetX - world.positionX[body]) / timeStep;
  let wantedY = (targetY - world.positionY[body]) / timeStep;
  const speed = Math.sqrt(wantedX * wantedX + wantedY * wantedY);
  if (speed > maximumSpeed) {
    wantedX = wantedX * maximumSpeed / speed;
    wantedY = wantedY * maximumSpeed / speed;
  }
  world.velocityX[body] = wantedX;
  world.velocityY[body] = wantedY;
  world.angularVelocity[body] = 0;
}

export function park(world, body, x, y) {
  world.positionX[body] = x;
  world.positionY[body] = y;
  world.velocityX[body] = 0;
  world.velocityY[body] = 0;
  world.angularVelocity[body] = 0;
}

export function burst(world, first, amount, x, y, spacing, speed) {
  for (let placed = 0; placed < amount; placed += 1) {
    const body = first + placed;
    const angle = placed * GOLDEN_ANGLE;
    const distance = spacing * Math.sqrt(placed + 0.5);
    world.positionX[body] = x + Math.cos(angle) * distance;
    world.positionY[body] = y + Math.sin(angle) * distance;
    world.velocityX[body] = Math.cos(angle) * speed;
    world.velocityY[body] = Math.sin(angle) * speed;
    world.angularVelocity[body] = 0;
  }
}
