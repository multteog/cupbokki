// steering2.js: the mirror of steering2.bokki — steering behaviors for one agent; a vector parameter is two numbers, a vector result goes to (output, offset).

const NOISE_SCALE = 0.00000011920928955078125;
const SMALLEST_LENGTH_SQUARED = 0.00000001;

export function noise(index, sequence) {
  let mixed = (Math.imul(index, 0x9E3779B9) ^ (Math.imul(sequence, 0x85EBCA6B) + 0xC2B2AE35)) >>> 0;
  mixed = Math.imul(mixed ^ (mixed >>> 15), 0x2C1B3C6D) >>> 0;
  mixed = Math.imul(mixed ^ (mixed >>> 12), 0x297A2D39) >>> 0;
  mixed = (mixed ^ (mixed >>> 15)) >>> 0;
  return (mixed >>> 8) * NOISE_SCALE - 1;
}

export function withLength(output, offset, valueX, valueY, length) {
  const squared = valueX * valueX + valueY * valueY;
  if (squared < SMALLEST_LENGTH_SQUARED) {
    output[offset] = 0;
    output[offset + 1] = 0;
    return;
  }
  const factor = length / Math.sqrt(squared);
  output[offset] = valueX * factor;
  output[offset + 1] = valueY * factor;
}

export function limit(output, offset, valueX, valueY, maximumLength) {
  const squared = valueX * valueX + valueY * valueY;
  if (squared <= maximumLength * maximumLength) {
    output[offset] = valueX;
    output[offset + 1] = valueY;
    return;
  }
  const factor = maximumLength / Math.sqrt(squared);
  output[offset] = valueX * factor;
  output[offset + 1] = valueY * factor;
}

export function seek(output, offset, positionX, positionY, targetX, targetY, speed) {
  withLength(output, offset, targetX - positionX, targetY - positionY, speed);
}

export function flee(output, offset, positionX, positionY, threatX, threatY, speed) {
  withLength(output, offset, positionX - threatX, positionY - threatY, speed);
}

export function arrive(output, offset, positionX, positionY, targetX, targetY, speed, slowingDistance) {
  const offsetX = targetX - positionX;
  const offsetY = targetY - positionY;
  const squared = offsetX * offsetX + offsetY * offsetY;
  if (squared < SMALLEST_LENGTH_SQUARED) {
    output[offset] = 0;
    output[offset + 1] = 0;
    return;
  }
  const distance = Math.sqrt(squared);
  const factor = speed * Math.min(distance / slowingDistance, 1) / distance;
  output[offset] = offsetX * factor;
  output[offset + 1] = offsetY * factor;
}

export function wanderStep(output, offset, wanderPointX, wanderPointY, jitterX, jitterY, wanderRadius) {
  withLength(output, offset, wanderPointX + jitterX, wanderPointY + jitterY, wanderRadius);
  if (output[offset] === 0 && output[offset + 1] === 0) {
    output[offset] = wanderRadius;
  }
}

export function wander(output, offset, velocityX, velocityY, wanderPointX, wanderPointY, wanderDistance, speed) {
  withLength(output, offset, velocityX, velocityY, wanderDistance);
  withLength(output, offset, output[offset] + wanderPointX, output[offset + 1] + wanderPointY, speed);
}

export function avoidWall(output, offset, towardWallX, towardWallY, clearance, margin, speed) {
  const urgency = Math.min(Math.max((margin - clearance) / margin, 0), 1) * speed;
  output[offset] = -towardWallX * urgency;
  output[offset + 1] = -towardWallY * urgency;
}

export function followWall(output, offset, velocityX, velocityY, towardWallX, towardWallY, clearance, wallOffset, speed) {
  let tangentX = -towardWallY;
  let tangentY = towardWallX;
  if (tangentX * velocityX + tangentY * velocityY < 0) {
    tangentX = -tangentX;
    tangentY = -tangentY;
  }
  const correction = Math.min(Math.max((clearance - wallOffset) / wallOffset, -1), 1);
  withLength(output, offset, tangentX + towardWallX * correction, tangentY + towardWallY * correction, speed);
}
