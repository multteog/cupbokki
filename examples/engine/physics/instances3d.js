// instances3d.js: the mirror of instances3d.bokki.

import { SHAPE_BOX } from './body3d.js';

export const SOLID_FLOATS = 12;

export function pack(world, boxes, spheres, hotColor, inverseSpeedScale) {
  const {
    count, positionX, positionY, positionZ, velocityX, velocityY, velocityZ, halfExtentX, halfExtentY, halfExtentZ,
    quaternionX, quaternionY, quaternionZ, quaternionW, baseColor, shapeKind,
  } = world;
  const hotRed = hotColor >>> 16;
  const hotGreen = (hotColor >>> 8) & 255;
  const hotBlue = hotColor & 255;
  let box = 0;
  let sphere = 0;
  for (let index = 0; index < count; index += 1) {
    const speedX = velocityX[index];
    const speedY = velocityY[index];
    const speedZ = velocityZ[index];
    const weight = (Math.min(Math.sqrt(speedX * speedX + speedY * speedY + speedZ * speedZ) * inverseSpeedScale, 1) * 256) | 0;
    const rest = 256 - weight;
    const base = baseColor[index] | 0;
    const color = ((((base >>> 16) * rest + hotRed * weight) >> 8) << 16)
      | (((((base >>> 8) & 255) * rest + hotGreen * weight) >> 8) << 8)
      | (((base & 255) * rest + hotBlue * weight) >> 8);
    let solids = spheres;
    let solid = sphere;
    if (shapeKind[index] === SHAPE_BOX) {
      solids = boxes;
      solid = box;
      box += SOLID_FLOATS;
    } else {
      sphere += SOLID_FLOATS;
    }
    solids[solid] = positionX[index];
    solids[solid + 1] = positionY[index];
    solids[solid + 2] = positionZ[index];
    solids[solid + 3] = color;
    solids[solid + 4] = halfExtentX[index];
    solids[solid + 5] = halfExtentY[index];
    solids[solid + 6] = halfExtentZ[index];
    solids[solid + 7] = 0;
    solids[solid + 8] = quaternionX[index];
    solids[solid + 9] = quaternionY[index];
    solids[solid + 10] = quaternionZ[index];
    solids[solid + 11] = quaternionW[index];
  }
  return box / SOLID_FLOATS;
}
