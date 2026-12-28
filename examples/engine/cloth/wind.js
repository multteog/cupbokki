// wind.js: the mirror of wind.bokki — the wind pushes every inner particle along its surface normal, by how squarely the wind hits the surface.

const SMALLEST_AREA = 1e-12;

// acceleration = normal * (normal · wind) / |normal|², the normal being the cross product of the differences across the two neighbors on each axis.
export function computeAccelerations(cloth) {
    const { positionX, positionY, positionZ, accelerationX, accelerationY, accelerationZ, columns, rows, windX, windY, windZ } = cloth;
    for (let row = 1; row + 1 < rows; row += 1) {
        const rowEnd = row * columns + columns - 1;
        for (let index = row * columns + 1; index < rowEnd; index += 1) {
            const alongX = positionX[index + 1] - positionX[index - 1];
            const alongY = positionY[index + 1] - positionY[index - 1];
            const alongZ = positionZ[index + 1] - positionZ[index - 1];
            const acrossX = positionX[index + columns] - positionX[index - columns];
            const acrossY = positionY[index + columns] - positionY[index - columns];
            const acrossZ = positionZ[index + columns] - positionZ[index - columns];
            const normalX = alongY * acrossZ - alongZ * acrossY;
            const normalY = alongZ * acrossX - alongX * acrossZ;
            const normalZ = alongX * acrossY - alongY * acrossX;
            const facing = (normalX * windX + normalY * windY + normalZ * windZ)
                / Math.max(normalX * normalX + normalY * normalY + normalZ * normalZ, SMALLEST_AREA);
            accelerationX[index] = normalX * facing;
            accelerationY[index] = normalY * facing;
            accelerationZ[index] = normalZ * facing;
        }
    }
}
