// integration2d.js: the mirror of integration2d.bokki — prediction under gravity, the pointer's push, the container walls, velocities from the solved positions.

// Moves every particle by its velocity and keeps it inside the container; the velocity becomes the distance really moved.
export function predict(fluid, deltaSeconds) {
    const { positionX, positionY, velocityX, velocityY, count, maximumSpeed } = fluid;
    const gravityStepX = fluid.gravityX * deltaSeconds;
    const gravityStepY = fluid.gravityY * deltaSeconds;
    const inverseDelta = 1 / deltaSeconds;
    const minimumX = fluid.wallMargin;
    const minimumY = fluid.wallMargin;
    const maximumX = fluid.width - fluid.wallMargin;
    const maximumY = fluid.height - fluid.wallMargin;
    for (let index = 0; index < count; index += 1) {
        const speedX = Math.min(Math.max(velocityX[index] + gravityStepX, -maximumSpeed), maximumSpeed);
        const speedY = Math.min(Math.max(velocityY[index] + gravityStepY, -maximumSpeed), maximumSpeed);
        const oldX = positionX[index];
        const oldY = positionY[index];
        const newX = Math.min(Math.max(oldX + speedX * deltaSeconds, minimumX), maximumX);
        const newY = Math.min(Math.max(oldY + speedY * deltaSeconds, minimumY), maximumY);
        positionX[index] = newX;
        positionY[index] = newY;
        velocityX[index] = (newX - oldX) * inverseDelta;
        velocityY[index] = (newY - oldY) * inverseDelta;
    }
}

// Drags the particles near the pointer toward the pointer's velocity, strongest at its center.
export function applyPointer(fluid) {
    const { positionX, positionY, velocityX, velocityY, count, pointerX, pointerY, pointerVelocityX, pointerVelocityY } = fluid;
    const radiusSquared = fluid.pointerRadius * fluid.pointerRadius;
    const inverseRadiusSquared = 1 / radiusSquared;
    const strength = fluid.pointerStrength;
    for (let index = 0; index < count; index += 1) {
        const differenceX = positionX[index] - pointerX;
        const differenceY = positionY[index] - pointerY;
        const distanceSquared = differenceX * differenceX + differenceY * differenceY;
        if (distanceSquared < radiusSquared) {
            const blend = strength * (1 - distanceSquared * inverseRadiusSquared);
            velocityX[index] += (pointerVelocityX - velocityX[index]) * blend;
            velocityY[index] += (pointerVelocityY - velocityY[index]) * blend;
        }
    }
}

// Writes the solved positions back in particle order and adds the correction to the velocities.
export function finish(fluid, deltaSeconds) {
    const { positionX, positionY, velocityX, velocityY, sortedX, sortedY, count } = fluid;
    const cellItems = fluid.grid.cellItems;
    const inverseDelta = 1 / deltaSeconds;
    for (let slot = 0; slot < count; slot += 1) {
        const item = cellItems[slot];
        const newX = sortedX[slot];
        const newY = sortedY[slot];
        velocityX[item] += (newX - positionX[item]) * inverseDelta;
        velocityY[item] += (newY - positionY[item]) * inverseDelta;
        positionX[item] = newX;
        positionY[item] = newY;
    }
}
