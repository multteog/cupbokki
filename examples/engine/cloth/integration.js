// integration.js: the mirror of integration.bokki — one Verlet step: the distance moved last time, damped, plus the acceleration.

export function integrate(cloth, deltaSeconds) {
    const { positionX, positionY, positionZ, previousX, previousY, previousZ, inverseMass, accelerationX, accelerationY, accelerationZ, count, damping } = cloth;
    const deltaSquared = deltaSeconds * deltaSeconds;
    const gravityStep = cloth.gravity * deltaSquared;
    for (let index = 0; index < count; index += 1) {
        const x = positionX[index];
        const y = positionY[index];
        const z = positionZ[index];
        if (inverseMass[index] > 0) {
            positionX[index] = x + (x - previousX[index]) * damping + accelerationX[index] * deltaSquared;
            positionY[index] = y + (y - previousY[index]) * damping + (accelerationY[index] * deltaSquared + gravityStep);
            positionZ[index] = z + (z - previousZ[index]) * damping + accelerationZ[index] * deltaSquared;
        }
        previousX[index] = x;
        previousY[index] = y;
        previousZ[index] = z;
    }
}
