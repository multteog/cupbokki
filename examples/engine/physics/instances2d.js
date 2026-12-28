// instances2d.js: the mirror of instances2d.bokki.

import { SHAPE_BOX } from './body2d.js';

export const RECTANGLE_FLOATS = 6;
export const CIRCLE_FLOATS = 4;

export function pack(world, rectangles, circles, hotColor, inverseSpeedScale) {
  const { count, positionX, positionY, velocityX, velocityY, halfWidth, halfHeight, angle, baseColor, shapeKind } = world;
  const hotRed = hotColor >>> 16;
  const hotGreen = (hotColor >>> 8) & 255;
  const hotBlue = hotColor & 255;
  let rectangle = 0;
  let circle = 0;
  for (let index = 0; index < count; index += 1) {
    const speedX = velocityX[index];
    const speedY = velocityY[index];
    const weight = (Math.min(Math.sqrt(speedX * speedX + speedY * speedY) * inverseSpeedScale, 1) * 256) | 0;
    const rest = 256 - weight;
    const base = baseColor[index] | 0;
    const color = ((((base >>> 16) * rest + hotRed * weight) >> 8) << 16)
      | (((((base >>> 8) & 255) * rest + hotGreen * weight) >> 8) << 8)
      | (((base & 255) * rest + hotBlue * weight) >> 8);
    if (shapeKind[index] === SHAPE_BOX) {
      rectangles[rectangle] = positionX[index];
      rectangles[rectangle + 1] = positionY[index];
      rectangles[rectangle + 2] = halfWidth[index];
      rectangles[rectangle + 3] = halfHeight[index];
      rectangles[rectangle + 4] = angle[index];
      rectangles[rectangle + 5] = color;
      rectangle += RECTANGLE_FLOATS;
    } else {
      circles[circle] = positionX[index];
      circles[circle + 1] = positionY[index];
      circles[circle + 2] = halfWidth[index];
      circles[circle + 3] = color;
      circle += CIRCLE_FLOATS;
    }
  }
  return rectangle / RECTANGLE_FLOATS;
}
