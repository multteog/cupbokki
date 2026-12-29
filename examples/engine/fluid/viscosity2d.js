// viscosity2d.js: the mirror of viscosity2d.bokki — every velocity moves toward the weighted mean velocity of its neighbors (XSPH).
import { GROUP_WORDS } from './neighbor_runs.js';
import * as uniformGrid2 from '../../common/collections/uniform_grid2.js';

export function apply(fluid) {
    const { sortedX, sortedY, sortedVelocityX, sortedVelocityY, velocityX, velocityY, groups, count, viscosity } = fluid;
    const cellItems = fluid.grid.cellItems;
    const inverseRadius = 1 / fluid.radius;
    const radiusSquared = fluid.radius * fluid.radius;
    uniformGrid2.gather(fluid.grid, velocityX, sortedVelocityX);
    uniformGrid2.gather(fluid.grid, velocityY, sortedVelocityY);
    let slot = 0;
    for (let group = 0; slot < count; group += GROUP_WORDS) {
        const slotEnd = groups[group];
        for (; slot < slotEnd; slot += 1) {
            const centerX = sortedX[slot];
            const centerY = sortedY[slot];
            let weightSum = 0;
            let sumX = 0;
            let sumY = 0;
            for (let run = group + 1; run < group + GROUP_WORDS; run += 2) {
                const end = groups[run + 1];
                for (let neighbor = groups[run]; neighbor < end; neighbor += 1) {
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
