// viscosity2d.js: the mirror of viscosity2d.bokki — every velocity moves toward the weighted mean velocity of its neighbors (XSPH).
import * as uniformGrid2 from '../../common/collections/uniform_grid2.js';

export function apply(fluid) {
    const { sortedX, sortedY, sortedVelocityX, sortedVelocityY, velocityX, velocityY, columns, rows, viscosity } = fluid;
    const cellStart = fluid.grid.cellStart;
    const cellItems = fluid.grid.cellItems;
    const inverseRadius = 1 / fluid.radius;
    const radiusSquared = fluid.radius * fluid.radius;
    uniformGrid2.gather(fluid.grid, velocityX, sortedVelocityX);
    uniformGrid2.gather(fluid.grid, velocityY, sortedVelocityY);
    for (let row = 0; row < rows; row += 1) {
        const firstRow = row > 0 ? row - 1 : 0;
        const lastRow = row + 1 < rows ? row + 1 : row;
        for (let column = 0; column < columns; column += 1) {
            const cell = row * columns + column;
            const slotEnd = cellStart[cell + 1];
            const firstColumn = column > 0 ? column - 1 : 0;
            const lastColumn = column + 1 < columns ? column + 1 : column;
            for (let slot = cellStart[cell]; slot < slotEnd; slot += 1) {
                const centerX = sortedX[slot];
                const centerY = sortedY[slot];
                let weightSum = 0;
                let sumX = 0;
                let sumY = 0;
                for (let neighborRow = firstRow; neighborRow <= lastRow; neighborRow += 1) {
                    const rowBase = neighborRow * columns;
                    const end = cellStart[rowBase + lastColumn + 1];
                    for (let neighbor = cellStart[rowBase + firstColumn]; neighbor < end; neighbor += 1) {
                        const differenceX = centerX - sortedX[neighbor];
                        const differenceY = centerY - sortedY[neighbor];
                        const distanceSquared = differenceX * differenceX + differenceY * differenceY;
                        if (distanceSquared < radiusSquared) {
                            const weight = 1 - Math.sqrt(distanceSquared) * inverseRadius;
                            const weightSquared = weight * weight;
                            weightSum += weightSquared;
                            sumX += sortedVelocityX[neighbor] * weightSquared;
                            sumY += sortedVelocityY[neighbor] * weightSquared;
                        }
                    }
                }
                const item = cellItems[slot];
                const blend = viscosity / weightSum;
                velocityX[item] = sortedVelocityX[slot] + (sumX - sortedVelocityX[slot] * weightSum) * blend;
                velocityY[item] = sortedVelocityY[slot] + (sumY - sortedVelocityY[slot] * weightSum) * blend;
            }
        }
    }
}
