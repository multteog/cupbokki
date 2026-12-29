// collision.js: the mirror of collision.bokki — pushes the cloth's particles out of the spheres and up onto the ground; a touching particle loses a share of its motion.

const SMALLEST_DISTANCE = 1e-6;

export function collideSpheres(cloth) {
    const { positionX, positionY, positionZ, previousX, previousY, previousZ, inverseMass, count } = cloth;
    const slide = 1 - cloth.sphereGrip;
    for (let sphere = 0; sphere < cloth.sphereCount; sphere += 1) {
        const centerX = cloth.sphereX[sphere];
        const centerY = cloth.sphereY[sphere];
        const centerZ = cloth.sphereZ[sphere];
        const radius = cloth.sphereRadius[sphere];
        const radiusSquared = radius * radius;
        for (let index = 0; index < count; index += 1) {
            const differenceX = positionX[index] - centerX;
            const differenceY = positionY[index] - centerY;
            const differenceZ = positionZ[index] - centerZ;
            const distanceSquared = differenceX * differenceX + differenceY * differenceY + differenceZ * differenceZ;
            if (distanceSquared < radiusSquared && inverseMass[index] > 0) {
                const scale = radius / Math.max(Math.sqrt(distanceSquared), SMALLEST_DISTANCE);
                positionX[index] = centerX + differenceX * scale;
                positionY[index] = centerY + differenceY * scale;
                positionZ[index] = centerZ + differenceZ * scale;
                previousX[index] = positionX[index] - (positionX[index] - previousX[index]) * slide;
                previousY[index] = positionY[index] - (positionY[index] - previousY[index]) * slide;
                previousZ[index] = positionZ[index] - (positionZ[index] - previousZ[index]) * slide;
            }
        }
    }
}

// A movable particle below the ground is lifted onto it and loses the share groundGrip of its sideways motion.
export function collideGround(cloth) {
    const { positionX, positionY, positionZ, previousX, previousZ, inverseMass, count, groundHeight } = cloth;
    const slide = 1 - cloth.groundGrip;
    for (let index = 0; index < count; index += 1) {
        if (positionY[index] < groundHeight && inverseMass[index] > 0) {
            positionY[index] = groundHeight;
            previousX[index] = positionX[index] - (positionX[index] - previousX[index]) * slide;
            previousZ[index] = positionZ[index] - (positionZ[index] - previousZ[index]) * slide;
        }
    }
}
