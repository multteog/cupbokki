// height_field.js: the mirror of height_field.bokki — the height of a terrain grid under any point, and the renderer's instances for walkers standing on it.

import { colorOf } from './appearance.js';

export const SOLID_FLOATS = 12;
const BODY_HALF_WIDTH = 0.85;
const BODY_HALF_HEIGHT = 1.9;
const BODY_HALF_DEPTH = 0.6;
const HEAD_RADIUS = 0.75;
const STANDING_SPEED_SQUARED = 0.0001;

export function sample(layout, heights, x, y) {
  const column = Math.min(Math.max((x - layout.originX) * layout.inverseCellSize, 0), layout.columns - 0.001);
  const row = Math.min(Math.max((y - layout.originY) * layout.inverseCellSize, 0), layout.rows - 0.001);
  const baseColumn = column | 0;
  const baseRow = row | 0;
  const shareX = column - baseColumn;
  const shareY = row - baseRow;
  const corner = baseRow * (layout.columns + 1) + baseColumn;
  const upper = corner + layout.columns + 1;
  const lower = heights[corner] + (heights[corner + 1] - heights[corner]) * shareX;
  const higher = heights[upper] + (heights[upper + 1] - heights[upper]) * shareX;
  return lower + (higher - lower) * shareY;
}

export function writeWalkers(bodies, heads, layout, heights, positionX, positionY, velocityX, velocityY, radius, group, state,
  palette, colorMode, inverseTopSpeed, headColor, count) {
  for (let agent = 0; agent < count; agent += 1) {
    const solid = agent * SOLID_FLOATS;
    const x = positionX[agent];
    const z = positionY[agent];
    const ground = sample(layout, heights, x, z);
    const width = radius[agent];
    const directionX = velocityX[agent];
    const directionZ = velocityY[agent];
    const speedSquared = directionX * directionX + directionZ * directionZ;
    const speed = Math.sqrt(speedSquared);
    const halfHeight = width * BODY_HALF_HEIGHT;
    bodies[solid] = x;
    bodies[solid + 1] = ground + halfHeight;
    bodies[solid + 2] = z;
    bodies[solid + 3] = colorOf(palette, colorMode, group[agent], state[agent], speed, inverseTopSpeed);
    bodies[solid + 4] = width * BODY_HALF_WIDTH;
    bodies[solid + 5] = halfHeight;
    bodies[solid + 6] = width * BODY_HALF_DEPTH;
    bodies[solid + 7] = 0;
    let turn = 0;
    let real = 1;
    if (speedSquared > STANDING_SPEED_SQUARED) {
      turn = directionX / speed;
      real = 1 + directionZ / speed;
      if (real < 0.0001) {
        turn = 1;
        real = 0;
      }
      const inverseLength = 1 / Math.sqrt(turn * turn + real * real);
      turn *= inverseLength;
      real *= inverseLength;
    }
    bodies[solid + 8] = 0;
    bodies[solid + 9] = turn;
    bodies[solid + 10] = 0;
    bodies[solid + 11] = real;
    const headRadius = width * HEAD_RADIUS;
    heads[solid] = x;
    heads[solid + 1] = ground + halfHeight * 2 + headRadius * 0.8;
    heads[solid + 2] = z;
    heads[solid + 3] = headColor;
    heads[solid + 4] = headRadius;
    heads[solid + 5] = headRadius;
    heads[solid + 6] = headRadius;
    heads[solid + 7] = 0;
    heads[solid + 8] = 0;
    heads[solid + 9] = 0;
    heads[solid + 10] = 0;
    heads[solid + 11] = 1;
  }
}
