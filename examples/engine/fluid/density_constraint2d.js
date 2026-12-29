// density_constraint2d.js: the mirror of density_constraint2d.bokki — one Jacobi iteration of the density constraint over the sorted particles.
//
// kernel      weight = 1 - distance / radius inside the radius; density = sum of weight², gradient = 2 weight / radius toward the neighbor
// constraint  C = max(density / restDensity - 1, 0);  lambda = -C / (sum of squared gradients + relaxation)
// correction  delta = sum over neighbors of (lambda + neighbor lambda) * gradient

import { GROUP_WORDS } from './neighbor_runs.js';

const MINIMUM_DISTANCE = 1e-6;

// lambdas[slot] for every particle, and the number of neighbor pairs within the radius in fluid.pairCount.
export function computeLambdas(fluid) {
    const { sortedX, sortedY, lambdas, groups, count, restDensity } = fluid;
    const inverseRadius = 1 / fluid.radius;
    const radiusSquared = fluid.radius * fluid.radius;
    const gradientScale = 2 / (fluid.radius * restDensity);
    const gradientScaleSquared = gradientScale * gradientScale;
    const inverseRestDensity = 1 / restDensity;
    const relaxation = fluid.relaxation;
    let inRange = 0;
    let slot = 0;
    for (let group = 0; slot < count; group += GROUP_WORDS) {
        const slotEnd = groups[group];
        for (; slot < slotEnd; slot += 1) {
            const centerX = sortedX[slot];
            const centerY = sortedY[slot];
            let density = 0;
            let gradientX = 0;
            let gradientY = 0;
            let squares = 0;
            for (let run = group + 1; run < group + GROUP_WORDS; run += 2) {
                const end = groups[run + 1];
                for (let neighbor = groups[run]; neighbor < end; neighbor += 1) {
                    const differenceX = centerX - sortedX[neighbor];
                    const differenceY = centerY - sortedY[neighbor];
                    const distanceSquared = differenceX * differenceX + differenceY * differenceY;
                    if (distanceSquared < radiusSquared) {
                        const distance = Math.sqrt(distanceSquared);
                        const weight = 1 - distance * inverseRadius;
                        const directionWeight = weight / Math.max(distance, MINIMUM_DISTANCE);
                        const pullX = differenceX * directionWeight;
                        const pullY = differenceY * directionWeight;
                        density += weight * weight;
                        gradientX += pullX;
                        gradientY += pullY;
                        squares += pullX * pullX + pullY * pullY;
                        inRange += 1;
                    }
                }
            }
            const constraint = Math.max(density * inverseRestDensity - 1, 0);
            const gradientSum = gradientScaleSquared * (squares + gradientX * gradientX + gradientY * gradientY);
            lambdas[slot] = -constraint / (gradientSum + relaxation);
        }
    }
    fluid.pairCount = (inRange - fluid.count) / 2;
}

// deltaX[slot], deltaY[slot]: the position correction of every particle from the lambdas.
export function computeDeltas(fluid) {
    const { sortedX, sortedY, lambdas, deltaX, deltaY, groups, count } = fluid;
    const inverseRadius = 1 / fluid.radius;
    const radiusSquared = fluid.radius * fluid.radius;
    const gradientScale = 2 / (fluid.radius * fluid.restDensity);
    let slot = 0;
    for (let group = 0; slot < count; group += GROUP_WORDS) {
        const slotEnd = groups[group];
        for (; slot < slotEnd; slot += 1) {
            const centerX = sortedX[slot];
            const centerY = sortedY[slot];
            const centerLambda = lambdas[slot];
            let sumX = 0;
            let sumY = 0;
            for (let run = group + 1; run < group + GROUP_WORDS; run += 2) {
                const end = groups[run + 1];
                for (let neighbor = groups[run]; neighbor < end; neighbor += 1) {
                    const differenceX = centerX - sortedX[neighbor];
                    const differenceY = centerY - sortedY[neighbor];
                    const distanceSquared = differenceX * differenceX + differenceY * differenceY;
                    if (distanceSquared < radiusSquared) {
                        const distance = Math.sqrt(distanceSquared);
                        const weight = 1 - distance * inverseRadius;
                        const push = (centerLambda + lambdas[neighbor]) * weight / Math.max(distance, MINIMUM_DISTANCE);
                        sumX += differenceX * push;
                        sumY += differenceY * push;
                    }
                }
            }
            deltaX[slot] = -sumX * gradientScale;
            deltaY[slot] = -sumY * gradientScale;
        }
    }
}

// Adds the corrections to the sorted positions and keeps them inside the container.
export function applyDeltas(fluid) {
    const { sortedX, sortedY, deltaX, deltaY, count } = fluid;
    const minimumX = fluid.wallMargin;
    const minimumY = fluid.wallMargin;
    const maximumX = fluid.width - fluid.wallMargin;
    const maximumY = fluid.height - fluid.wallMargin;
    const limit = fluid.maximumCorrection;
    for (let slot = 0; slot < count; slot += 1) {
        const moveX = Math.min(Math.max(deltaX[slot], -limit), limit);
        const moveY = Math.min(Math.max(deltaY[slot], -limit), limit);
        sortedX[slot] = Math.min(Math.max(sortedX[slot] + moveX, minimumX), maximumX);
        sortedY[slot] = Math.min(Math.max(sortedY[slot] + moveY, minimumY), maximumY);
    }
}
