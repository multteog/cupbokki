// triangle.js: the mirror of triangle.bokki; a 2D point is two numbers, a 3D point three, vector and Weights results go to (output, offset).
// Arguments must be f32 values for results to match bit for bit.
const fround = Math.fround;

function dot(leftX, leftY, leftZ, rightX, rightY, rightZ) {
    return fround(fround(fround(leftX * rightX) + fround(leftY * rightY)) + fround(leftZ * rightZ));
}

export function signedArea(firstX, firstY, secondX, secondY, thirdX, thirdY) {
    return fround(0.5 * fround(fround(fround(secondX - firstX) * fround(thirdY - firstY)) - fround(fround(secondY - firstY) * fround(thirdX - firstX))));
}

export function containsPoint(firstX, firstY, secondX, secondY, thirdX, thirdY, pointX, pointY) {
    const sideFirst = fround(fround(fround(secondX - firstX) * fround(pointY - firstY)) - fround(fround(secondY - firstY) * fround(pointX - firstX)));
    const sideSecond = fround(fround(fround(thirdX - secondX) * fround(pointY - secondY)) - fround(fround(thirdY - secondY) * fround(pointX - secondX)));
    const sideThird = fround(fround(fround(firstX - thirdX) * fround(pointY - thirdY)) - fround(fround(firstY - thirdY) * fround(pointX - thirdX)));
    const hasNegative = sideFirst < 0 || sideSecond < 0 || sideThird < 0;
    const hasPositive = sideFirst > 0 || sideSecond > 0 || sideThird > 0;
    return hasNegative && hasPositive ? 0 : 1;
}

export function barycentric(output, offset, firstX, firstY, secondX, secondY, thirdX, thirdY, pointX, pointY) {
    const edgeSecondX = fround(secondX - firstX);
    const edgeSecondY = fround(secondY - firstY);
    const edgeThirdX = fround(thirdX - firstX);
    const edgeThirdY = fround(thirdY - firstY);
    const offsetX = fround(pointX - firstX);
    const offsetY = fround(pointY - firstY);
    const denominator = fround(fround(edgeSecondX * edgeThirdY) - fround(edgeSecondY * edgeThirdX));
    const weightSecond = fround(fround(fround(offsetX * edgeThirdY) - fround(offsetY * edgeThirdX)) / denominator);
    const weightThird = fround(fround(fround(edgeSecondX * offsetY) - fround(edgeSecondY * offsetX)) / denominator);
    output[offset] = fround(1 - weightSecond) - weightThird;
    output[offset + 1] = weightSecond;
    output[offset + 2] = weightThird;
}

export function normal(output, offset, firstX, firstY, firstZ, secondX, secondY, secondZ, thirdX, thirdY, thirdZ) {
    const edgeSecondX = fround(secondX - firstX);
    const edgeSecondY = fround(secondY - firstY);
    const edgeSecondZ = fround(secondZ - firstZ);
    const edgeThirdX = fround(thirdX - firstX);
    const edgeThirdY = fround(thirdY - firstY);
    const edgeThirdZ = fround(thirdZ - firstZ);
    output[offset] = fround(edgeSecondY * edgeThirdZ) - fround(edgeSecondZ * edgeThirdY);
    output[offset + 1] = fround(edgeSecondZ * edgeThirdX) - fround(edgeSecondX * edgeThirdZ);
    output[offset + 2] = fround(edgeSecondX * edgeThirdY) - fround(edgeSecondY * edgeThirdX);
}

export function unitNormal(output, offset, firstX, firstY, firstZ, secondX, secondY, secondZ, thirdX, thirdY, thirdZ) {
    normal(output, offset, firstX, firstY, firstZ, secondX, secondY, secondZ, thirdX, thirdY, thirdZ);
    const normalX = output[offset];
    const normalY = output[offset + 1];
    const normalZ = output[offset + 2];
    const magnitude = fround(Math.sqrt(dot(normalX, normalY, normalZ, normalX, normalY, normalZ)));
    if (magnitude > 0) {
        const inverse = fround(1 / magnitude);
        output[offset] = normalX * inverse;
        output[offset + 1] = normalY * inverse;
        output[offset + 2] = normalZ * inverse;
    } else {
        output[offset] = 0;
        output[offset + 1] = 0;
        output[offset + 2] = 0;
    }
}

export function area(firstX, firstY, firstZ, secondX, secondY, secondZ, thirdX, thirdY, thirdZ) {
    const edgeSecondX = fround(secondX - firstX);
    const edgeSecondY = fround(secondY - firstY);
    const edgeSecondZ = fround(secondZ - firstZ);
    const edgeThirdX = fround(thirdX - firstX);
    const edgeThirdY = fround(thirdY - firstY);
    const edgeThirdZ = fround(thirdZ - firstZ);
    const normalX = fround(fround(edgeSecondY * edgeThirdZ) - fround(edgeSecondZ * edgeThirdY));
    const normalY = fround(fround(edgeSecondZ * edgeThirdX) - fround(edgeSecondX * edgeThirdZ));
    const normalZ = fround(fround(edgeSecondX * edgeThirdY) - fround(edgeSecondY * edgeThirdX));
    return fround(0.5 * fround(Math.sqrt(dot(normalX, normalY, normalZ, normalX, normalY, normalZ))));
}

export function closestPoint(output, offset, firstX, firstY, firstZ, secondX, secondY, secondZ, thirdX, thirdY, thirdZ, pointX, pointY, pointZ) {
    const edgeSecondX = fround(secondX - firstX);
    const edgeSecondY = fround(secondY - firstY);
    const edgeSecondZ = fround(secondZ - firstZ);
    const edgeThirdX = fround(thirdX - firstX);
    const edgeThirdY = fround(thirdY - firstY);
    const edgeThirdZ = fround(thirdZ - firstZ);
    const firstAlongSecond = dot(edgeSecondX, edgeSecondY, edgeSecondZ, fround(pointX - firstX), fround(pointY - firstY), fround(pointZ - firstZ));
    const firstAlongThird = dot(edgeThirdX, edgeThirdY, edgeThirdZ, fround(pointX - firstX), fround(pointY - firstY), fround(pointZ - firstZ));
    if (firstAlongSecond <= 0 && firstAlongThird <= 0) {
        output[offset] = firstX;
        output[offset + 1] = firstY;
        output[offset + 2] = firstZ;
        return;
    }
    const secondAlongSecond = dot(edgeSecondX, edgeSecondY, edgeSecondZ, fround(pointX - secondX), fround(pointY - secondY), fround(pointZ - secondZ));
    const secondAlongThird = dot(edgeThirdX, edgeThirdY, edgeThirdZ, fround(pointX - secondX), fround(pointY - secondY), fround(pointZ - secondZ));
    if (secondAlongSecond >= 0 && secondAlongThird <= secondAlongSecond) {
        output[offset] = secondX;
        output[offset + 1] = secondY;
        output[offset + 2] = secondZ;
        return;
    }
    const regionThird = fround(fround(firstAlongSecond * secondAlongThird) - fround(secondAlongSecond * firstAlongThird));
    if (regionThird <= 0 && firstAlongSecond >= 0 && secondAlongSecond <= 0) {
        const ratio = fround(firstAlongSecond / fround(firstAlongSecond - secondAlongSecond));
        output[offset] = firstX + fround(edgeSecondX * ratio);
        output[offset + 1] = firstY + fround(edgeSecondY * ratio);
        output[offset + 2] = firstZ + fround(edgeSecondZ * ratio);
        return;
    }
    const thirdAlongSecond = dot(edgeSecondX, edgeSecondY, edgeSecondZ, fround(pointX - thirdX), fround(pointY - thirdY), fround(pointZ - thirdZ));
    const thirdAlongThird = dot(edgeThirdX, edgeThirdY, edgeThirdZ, fround(pointX - thirdX), fround(pointY - thirdY), fround(pointZ - thirdZ));
    if (thirdAlongThird >= 0 && thirdAlongSecond <= thirdAlongThird) {
        output[offset] = thirdX;
        output[offset + 1] = thirdY;
        output[offset + 2] = thirdZ;
        return;
    }
    const regionSecond = fround(fround(thirdAlongSecond * firstAlongThird) - fround(firstAlongSecond * thirdAlongThird));
    if (regionSecond <= 0 && firstAlongThird >= 0 && thirdAlongThird <= 0) {
        const ratio = fround(firstAlongThird / fround(firstAlongThird - thirdAlongThird));
        output[offset] = firstX + fround(edgeThirdX * ratio);
        output[offset + 1] = firstY + fround(edgeThirdY * ratio);
        output[offset + 2] = firstZ + fround(edgeThirdZ * ratio);
        return;
    }
    const regionFirst = fround(fround(secondAlongSecond * thirdAlongThird) - fround(thirdAlongSecond * secondAlongThird));
    const towardThird = fround(secondAlongThird - secondAlongSecond);
    const towardSecond = fround(thirdAlongSecond - thirdAlongThird);
    if (regionFirst <= 0 && towardThird >= 0 && towardSecond >= 0) {
        const ratio = fround(towardThird / fround(towardThird + towardSecond));
        output[offset] = secondX + fround(fround(thirdX - secondX) * ratio);
        output[offset + 1] = secondY + fround(fround(thirdY - secondY) * ratio);
        output[offset + 2] = secondZ + fround(fround(thirdZ - secondZ) * ratio);
        return;
    }
    const inverse = fround(1 / fround(fround(regionFirst + regionSecond) + regionThird));
    const weightSecond = fround(regionSecond * inverse);
    const weightThird = fround(regionThird * inverse);
    output[offset] = fround(firstX + fround(edgeSecondX * weightSecond)) + fround(edgeThirdX * weightThird);
    output[offset + 1] = fround(firstY + fround(edgeSecondY * weightSecond)) + fround(edgeThirdY * weightThird);
    output[offset + 2] = fround(firstZ + fround(edgeSecondZ * weightSecond)) + fround(edgeThirdZ * weightThird);
}
