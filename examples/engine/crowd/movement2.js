// movement2.js: the mirror of movement2.bokki — velocities approach their targets, positions advance, circles are pushed out of wall cells.

import { WALL } from './flow_field.js';

const SMALLEST_LENGTH_SQUARED = 0.000000000001;
const CLEARANCE_NEAR_WALL = 1.5;

export function approach(velocityX, velocityY, targetX, targetY, maximumChange, capacity) {
  const limitSquared = maximumChange * maximumChange;
  for (let index = 0; index < capacity; index += 1) {
    const currentX = velocityX[index];
    const currentY = velocityY[index];
    const changeX = targetX[index] - currentX;
    const changeY = targetY[index] - currentY;
    const squared = changeX * changeX + changeY * changeY;
    const factor = squared > limitSquared ? maximumChange / Math.sqrt(squared) : 1;
    velocityX[index] = currentX + changeX * factor;
    velocityY[index] = currentY + changeY * factor;
  }
}

export function advance(positionX, positionY, velocityX, velocityY, deltaSeconds, capacity) {
  for (let index = 0; index < capacity; index += 1) {
    positionX[index] += velocityX[index] * deltaSeconds;
    positionY[index] += velocityY[index] * deltaSeconds;
  }
}

export function collideWalls(layout, baseCosts, clearance, positionX, positionY, velocityX, velocityY, radius, count) {
  const columns = layout.columns;
  const originX = layout.originX;
  const originY = layout.originY;
  const inverseCellSize = layout.inverseCellSize;
  const cellSize = 1 / inverseCellSize;
  const lastInnerColumn = columns - 2;
  const lastInnerRow = layout.rows - 2;
  let contacts = 0;
  for (let agent = 0; agent < count; agent += 1) {
    let x = positionX[agent];
    let y = positionY[agent];
    const column = Math.min(Math.max((x - originX) * inverseCellSize, 1), lastInnerColumn) | 0;
    const row = Math.min(Math.max((y - originY) * inverseCellSize, 1), lastInnerRow) | 0;
    if (clearance[row * columns + column] < CLEARANCE_NEAR_WALL) {
      const ownRadius = radius[agent];
      for (let neighborRow = row - 1; neighborRow <= row + 1; neighborRow += 1) {
        for (let neighborColumn = column - 1; neighborColumn <= column + 1; neighborColumn += 1) {
          if (baseCosts[neighborRow * columns + neighborColumn] === WALL) {
            const lowX = originX + neighborColumn * cellSize;
            const lowY = originY + neighborRow * cellSize;
            const awayX = x - Math.min(Math.max(x, lowX), lowX + cellSize);
            const awayY = y - Math.min(Math.max(y, lowY), lowY + cellSize);
            const squared = awayX * awayX + awayY * awayY;
            if (squared < ownRadius * ownRadius && squared > SMALLEST_LENGTH_SQUARED) {
              const distance = Math.sqrt(squared);
              const normalX = awayX / distance;
              const normalY = awayY / distance;
              x += normalX * (ownRadius - distance);
              y += normalY * (ownRadius - distance);
              const inward = velocityX[agent] * normalX + velocityY[agent] * normalY;
              if (inward < 0) {
                velocityX[agent] -= inward * normalX;
                velocityY[agent] -= inward * normalY;
              }
              contacts += 1;
            }
          }
        }
      }
      positionX[agent] = x;
      positionY[agent] = y;
    }
  }
  return contacts;
}
