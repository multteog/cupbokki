// boids3.js: the mirror of boids3.bokki — the three boids rules over a common 3D grid, steering around rounded boxes, staying inside a box, fleeing, and moving with a speed range.

const MINIMUM_DISTANCE_SQUARED = 0.000001;

export const OBSTACLE_FLOATS = 8;

export function accumulate(cells, sortedX, sortedY, sortedZ, sortedVelocityX, sortedVelocityY, sortedVelocityZ, radius,
  separationWeight, alignmentWeight, cohesionWeight, accelerationX, accelerationY, accelerationZ, neighborTotal) {
  const total = cells.itemCount;
  const columns = cells.columns;
  const rows = cells.rows;
  const cellStart = cells.cellStart;
  const cellItems = cells.cellItems;
  const originX = cells.originX;
  const originY = cells.originY;
  const originZ = cells.originZ;
  const inverseCellSize = cells.inverseCellSize;
  const lastColumnLimit = columns - 1;
  const lastRowLimit = rows - 1;
  const lastLayerLimit = cells.layers - 1;
  const radiusSquared = radius * radius;
  let examined = 0;
  let found = 0;
  for (let slot = 0; slot < total; slot += 1) {
    const x = sortedX[slot];
    const y = sortedY[slot];
    const z = sortedZ[slot];
    const firstColumn = Math.min(Math.max((x - radius - originX) * inverseCellSize, 0), lastColumnLimit) | 0;
    const lastColumn = Math.min(Math.max((x + radius - originX) * inverseCellSize, 0), lastColumnLimit) | 0;
    const firstRow = Math.min(Math.max((y - radius - originY) * inverseCellSize, 0), lastRowLimit) | 0;
    const lastRow = Math.min(Math.max((y + radius - originY) * inverseCellSize, 0), lastRowLimit) | 0;
    const firstLayer = Math.min(Math.max((z - radius - originZ) * inverseCellSize, 0), lastLayerLimit) | 0;
    const lastLayer = Math.min(Math.max((z + radius - originZ) * inverseCellSize, 0), lastLayerLimit) | 0;
    let separationX = 0;
    let separationY = 0;
    let separationZ = 0;
    let headingX = 0;
    let headingY = 0;
    let headingZ = 0;
    let offsetX = 0;
    let offsetY = 0;
    let offsetZ = 0;
    let neighbors = 0;
    for (let layer = firstLayer; layer <= lastLayer; layer += 1) {
      for (let row = firstRow; row <= lastRow; row += 1) {
        const rowStart = (layer * rows + row) * columns;
        const begin = cellStart[rowStart + firstColumn];
        const end = cellStart[rowStart + lastColumn + 1];
        examined += end - begin;
        for (let cursor = begin; cursor < end; cursor += 1) {
          const differenceX = sortedX[cursor] - x;
          const differenceY = sortedY[cursor] - y;
          const differenceZ = sortedZ[cursor] - z;
          const distanceSquared = differenceX * differenceX + differenceY * differenceY + differenceZ * differenceZ;
          if (distanceSquared < radiusSquared && distanceSquared > MINIMUM_DISTANCE_SQUARED) {
            const inverse = 1 / distanceSquared;
            separationX -= differenceX * inverse;
            separationY -= differenceY * inverse;
            separationZ -= differenceZ * inverse;
            headingX += sortedVelocityX[cursor];
            headingY += sortedVelocityY[cursor];
            headingZ += sortedVelocityZ[cursor];
            offsetX += differenceX;
            offsetY += differenceY;
            offsetZ += differenceZ;
            neighbors += 1;
          }
        }
      }
    }
    const agent = cellItems[slot];
    let resultX = separationWeight * separationX;
    let resultY = separationWeight * separationY;
    let resultZ = separationWeight * separationZ;
    if (neighbors > 0) {
      const share = 1 / neighbors;
      resultX += alignmentWeight * (headingX * share - sortedVelocityX[slot]) + cohesionWeight * offsetX * share;
      resultY += alignmentWeight * (headingY * share - sortedVelocityY[slot]) + cohesionWeight * offsetY * share;
      resultZ += alignmentWeight * (headingZ * share - sortedVelocityZ[slot]) + cohesionWeight * offsetZ * share;
      found += neighbors;
    }
    accelerationX[agent] = resultX;
    accelerationY[agent] = resultY;
    accelerationZ[agent] = resultZ;
  }
  neighborTotal[0] = found;
  return examined;
}

export function avoidObstacles(positionX, positionY, positionZ, accelerationX, accelerationY, accelerationZ,
  obstacles, obstacleCount, margin, weight, urgency, capacity) {
  const inverseMargin = 1 / margin;
  for (let obstacle = 0; obstacle < obstacleCount; obstacle += 1) {
    const shape = obstacle * OBSTACLE_FLOATS;
    const centerX = obstacles[shape];
    const centerY = obstacles[shape + 1];
    const centerZ = obstacles[shape + 2];
    const halfX = obstacles[shape + 3];
    const halfY = obstacles[shape + 4];
    const halfZ = obstacles[shape + 5];
    const reach = obstacles[shape + 6] + margin;
    for (let index = 0; index < capacity; index += 1) {
      const localX = positionX[index] - centerX;
      const localY = positionY[index] - centerY;
      const localZ = positionZ[index] - centerZ;
      const awayX = localX - Math.min(Math.max(localX, -halfX), halfX);
      const awayY = localY - Math.min(Math.max(localY, -halfY), halfY);
      const awayZ = localZ - Math.min(Math.max(localZ, -halfZ), halfZ);
      const squared = awayX * awayX + awayY * awayY + awayZ * awayZ;
      // Most agents are far from most obstacles: the square root is only taken within reach.
      if (squared < reach * reach) {
        const distance = Math.sqrt(Math.max(squared, MINIMUM_DISTANCE_SQUARED));
        const share = Math.min((reach - distance) * inverseMargin, 1);
        const push = (share * weight) / distance;
        accelerationX[index] += awayX * push;
        accelerationY[index] += awayY * push;
        accelerationZ[index] += awayZ * push;
        if (urgency !== null && share > urgency[index]) {
          urgency[index] = share;
        }
      }
    }
  }
}

export function contain(position, acceleration, low, high, margin, weight, capacity) {
  const lowest = low + margin;
  const highest = high - margin;
  for (let index = 0; index < capacity; index += 1) {
    const place = position[index];
    if (place < lowest) {
      acceleration[index] += (lowest - place) * weight;
    } else if (place > highest) {
      acceleration[index] -= (place - highest) * weight;
    }
  }
}

export function integrate(positionX, positionY, positionZ, velocityX, velocityY, velocityZ,
  accelerationX, accelerationY, accelerationZ, maximumAcceleration, minimumSpeed, maximumSpeed, deltaSeconds, capacity) {
  for (let index = 0; index < capacity; index += 1) {
    const pushX = accelerationX[index];
    const pushY = accelerationY[index];
    const pushZ = accelerationZ[index];
    const strength = Math.sqrt(Math.max(pushX * pushX + pushY * pushY + pushZ * pushZ, MINIMUM_DISTANCE_SQUARED));
    const step = Math.min(maximumAcceleration / strength, 1) * deltaSeconds;
    let newX = velocityX[index] + pushX * step;
    let newY = velocityY[index] + pushY * step;
    let newZ = velocityZ[index] + pushZ * step;
    const speed = Math.sqrt(Math.max(newX * newX + newY * newY + newZ * newZ, MINIMUM_DISTANCE_SQUARED));
    const factor = Math.min(Math.max(speed, minimumSpeed), maximumSpeed) / speed;
    newX *= factor;
    newY *= factor;
    newZ *= factor;
    velocityX[index] = newX;
    velocityY[index] = newY;
    velocityZ[index] = newZ;
    positionX[index] += newX * deltaSeconds;
    positionY[index] += newY * deltaSeconds;
    positionZ[index] += newZ * deltaSeconds;
  }
}

export function sumNear(positionX, positionY, positionZ, x, y, z, radius, sum, capacity) {
  const radiusSquared = radius * radius;
  let totalX = 0;
  let totalY = 0;
  let totalZ = 0;
  let count = 0;
  for (let index = 0; index < capacity; index += 1) {
    const differenceX = positionX[index] - x;
    const differenceY = positionY[index] - y;
    const differenceZ = positionZ[index] - z;
    if (differenceX * differenceX + differenceY * differenceY + differenceZ * differenceZ < radiusSquared) {
      totalX += positionX[index];
      totalY += positionY[index];
      totalZ += positionZ[index];
      count += 1;
    }
  }
  sum[0] = totalX;
  sum[1] = totalY;
  sum[2] = totalZ;
  sum[3] = count;
}

export function writeSolids(solids, positionX, positionY, positionZ, velocityX, velocityY, velocityZ, urgency, colors, colorCount,
  fearColor, minimumSpeed, maximumSpeed, halfWidth, halfHeight, halfLength, count) {
  const colorScale = (colorCount - 1) / Math.max(maximumSpeed - minimumSpeed, 0.0001);
  for (let agent = 0; agent < count; agent += 1) {
    const solid = agent * 12;
    let directionX = velocityX[agent];
    let directionY = velocityY[agent];
    let directionZ = velocityZ[agent];
    const speed = Math.sqrt(Math.max(directionX * directionX + directionY * directionY + directionZ * directionZ, MINIMUM_DISTANCE_SQUARED));
    const inverseSpeed = 1 / speed;
    directionX *= inverseSpeed;
    directionY *= inverseSpeed;
    directionZ *= inverseSpeed;
    solids[solid] = positionX[agent];
    solids[solid + 1] = positionY[agent];
    solids[solid + 2] = positionZ[agent];
    solids[solid + 3] = urgency[agent] <= 0.1
      ? colors[Math.min(Math.max((speed - minimumSpeed) * colorScale, 0), colorCount - 1) | 0] : fearColor;
    solids[solid + 4] = halfWidth;
    solids[solid + 5] = halfHeight;
    solids[solid + 6] = halfLength;
    solids[solid + 7] = 0;
    const real = 1 + directionZ;
    if (real < 0.0001) {
      solids[solid + 8] = 0;
      solids[solid + 9] = 1;
      solids[solid + 10] = 0;
      solids[solid + 11] = 0;
    } else {
      const inverseLength = 1 / Math.sqrt(directionX * directionX + directionY * directionY + real * real);
      solids[solid + 8] = -directionY * inverseLength;
      solids[solid + 9] = directionX * inverseLength;
      solids[solid + 10] = 0;
      solids[solid + 11] = real * inverseLength;
    }
  }
}
