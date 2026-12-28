// boids2.js: the mirror of boids2.bokki — separation, alignment and cohesion summed over every neighbor within a radius.

const MINIMUM_DISTANCE_SQUARED = 0.000001;

export function accumulate(cells, sortedX, sortedY, sortedVelocityX, sortedVelocityY, radius,
  separationWeight, alignmentWeight, cohesionWeight, accelerationX, accelerationY, neighborTotal) {
  const total = cells.itemCount;
  const columns = cells.columns;
  const cellStart = cells.cellStart;
  const cellItems = cells.cellItems;
  const originX = cells.originX;
  const originY = cells.originY;
  const inverseCellSize = cells.inverseCellSize;
  const lastColumnLimit = columns - 1;
  const lastRowLimit = cells.rows - 1;
  const radiusSquared = radius * radius;
  let examined = 0;
  let found = 0;
  for (let slot = 0; slot < total; slot += 1) {
    const x = sortedX[slot];
    const y = sortedY[slot];
    const firstColumn = Math.min(Math.max((x - radius - originX) * inverseCellSize, 0), lastColumnLimit) | 0;
    const lastColumn = Math.min(Math.max((x + radius - originX) * inverseCellSize, 0), lastColumnLimit) | 0;
    const firstRow = Math.min(Math.max((y - radius - originY) * inverseCellSize, 0), lastRowLimit) | 0;
    const lastRow = Math.min(Math.max((y + radius - originY) * inverseCellSize, 0), lastRowLimit) | 0;
    let separationX = 0;
    let separationY = 0;
    let headingX = 0;
    let headingY = 0;
    let offsetX = 0;
    let offsetY = 0;
    let neighbors = 0;
    for (let row = firstRow; row <= lastRow; row += 1) {
      const begin = cellStart[row * columns + firstColumn];
      const end = cellStart[row * columns + lastColumn + 1];
      examined += end - begin;
      for (let cursor = begin; cursor < end; cursor += 1) {
        const differenceX = sortedX[cursor] - x;
        const differenceY = sortedY[cursor] - y;
        const distanceSquared = differenceX * differenceX + differenceY * differenceY;
        if (distanceSquared < radiusSquared && distanceSquared > MINIMUM_DISTANCE_SQUARED) {
          const inverse = 1 / distanceSquared;
          separationX -= differenceX * inverse;
          separationY -= differenceY * inverse;
          headingX += sortedVelocityX[cursor];
          headingY += sortedVelocityY[cursor];
          offsetX += differenceX;
          offsetY += differenceY;
          neighbors += 1;
        }
      }
    }
    const agent = cellItems[slot];
    let resultX = separationWeight * separationX;
    let resultY = separationWeight * separationY;
    if (neighbors > 0) {
      const share = 1 / neighbors;
      resultX += alignmentWeight * (headingX * share - sortedVelocityX[slot]) + cohesionWeight * offsetX * share;
      resultY += alignmentWeight * (headingY * share - sortedVelocityY[slot]) + cohesionWeight * offsetY * share;
      found += neighbors;
    }
    accelerationX[agent] = resultX;
    accelerationY[agent] = resultY;
  }
  neighborTotal[0] = found;
  return examined;
}
