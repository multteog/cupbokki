// camera_rays.js: the mirror of camera_rays.bokki; a camera is a Float32Array of twelve floats.
export const CAMERA_FLOATS = 12;

export function setLookAt(camera, eyeX, eyeY, eyeZ, targetX, targetY, targetZ, tangentOfHalfAngle, width, height) {
    let forwardX = targetX - eyeX;
    let forwardY = targetY - eyeY;
    let forwardZ = targetZ - eyeZ;
    const inverseLength = 1 / Math.sqrt(forwardX * forwardX + forwardY * forwardY + forwardZ * forwardZ);
    forwardX *= inverseLength;
    forwardY *= inverseLength;
    forwardZ *= inverseLength;
    const inverseSide = 1 / Math.sqrt(forwardZ * forwardZ + forwardX * forwardX);
    const rightX = -forwardZ * inverseSide;
    const rightZ = forwardX * inverseSide;
    const upX = -rightZ * forwardY;
    const upY = rightZ * forwardX - rightX * forwardZ;
    const upZ = rightX * forwardY;
    const halfHeight = tangentOfHalfAngle;
    const halfWidth = (tangentOfHalfAngle * width) / height;
    const columnStep = (2 * halfWidth) / width;
    const rowStep = (2 * halfHeight) / height;
    const toLeft = halfWidth - 0.5 * columnStep;
    const toTop = halfHeight - 0.5 * rowStep;
    camera[0] = eyeX;
    camera[1] = eyeY;
    camera[2] = eyeZ;
    camera[3] = forwardX - rightX * toLeft + upX * toTop;
    camera[4] = forwardY + upY * toTop;
    camera[5] = forwardZ - rightZ * toLeft + upZ * toTop;
    camera[6] = rightX * columnStep;
    camera[7] = 0;
    camera[8] = rightZ * columnStep;
    camera[9] = -upX * rowStep;
    camera[10] = -upY * rowStep;
    camera[11] = -upZ * rowStep;
}

export function generateRow(camera, row, count, directionX, directionY, directionZ) {
    const startX = camera[3] + camera[9] * row;
    const startY = camera[4] + camera[10] * row;
    const startZ = camera[5] + camera[11] * row;
    const stepX = camera[6];
    const stepY = camera[7];
    const stepZ = camera[8];
    for (let index = 0; index < count; index += 1) {
        directionX[index] = startX + stepX * index;
        directionY[index] = startY + stepY * index;
        directionZ[index] = startZ + stepZ * index;
    }
}

export function fillOrigins(camera, count, originX, originY, originZ) {
    originX.fill(camera[0], 0, count);
    originY.fill(camera[1], 0, count);
    originZ.fill(camera[2], 0, count);
}
