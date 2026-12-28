// matrix3.js: the mirror of matrix3.bokki; a matrix is (Float32Array, index of its first number), nine numbers column by column.
// Every sum is taken in the same order as in the bokki file, so results match bit for bit.
const fround = Math.fround;

export function identity(target, targetOffset) {
    target[targetOffset] = 1;
    target[targetOffset + 1] = 0;
    target[targetOffset + 2] = 0;
    target[targetOffset + 3] = 0;
    target[targetOffset + 4] = 1;
    target[targetOffset + 5] = 0;
    target[targetOffset + 6] = 0;
    target[targetOffset + 7] = 0;
    target[targetOffset + 8] = 1;
}

export function copy(target, targetOffset, source, sourceOffset) {
    const element0 = source[sourceOffset];
    const element1 = source[sourceOffset + 1];
    const element2 = source[sourceOffset + 2];
    const element3 = source[sourceOffset + 3];
    const element4 = source[sourceOffset + 4];
    const element5 = source[sourceOffset + 5];
    const element6 = source[sourceOffset + 6];
    const element7 = source[sourceOffset + 7];
    const element8 = source[sourceOffset + 8];
    target[targetOffset] = element0;
    target[targetOffset + 1] = element1;
    target[targetOffset + 2] = element2;
    target[targetOffset + 3] = element3;
    target[targetOffset + 4] = element4;
    target[targetOffset + 5] = element5;
    target[targetOffset + 6] = element6;
    target[targetOffset + 7] = element7;
    target[targetOffset + 8] = element8;
}

export function multiply(target, targetOffset, left, leftOffset, right, rightOffset) {
    const leftElement0 = left[leftOffset];
    const leftElement1 = left[leftOffset + 1];
    const leftElement2 = left[leftOffset + 2];
    const leftElement3 = left[leftOffset + 3];
    const leftElement4 = left[leftOffset + 4];
    const leftElement5 = left[leftOffset + 5];
    const leftElement6 = left[leftOffset + 6];
    const leftElement7 = left[leftOffset + 7];
    const leftElement8 = left[leftOffset + 8];
    const rightElement0 = right[rightOffset];
    const rightElement1 = right[rightOffset + 1];
    const rightElement2 = right[rightOffset + 2];
    const rightElement3 = right[rightOffset + 3];
    const rightElement4 = right[rightOffset + 4];
    const rightElement5 = right[rightOffset + 5];
    const rightElement6 = right[rightOffset + 6];
    const rightElement7 = right[rightOffset + 7];
    const rightElement8 = right[rightOffset + 8];
    target[targetOffset] = fround(fround(leftElement0 * rightElement0) + fround(leftElement3 * rightElement1)) + fround(leftElement6 * rightElement2);
    target[targetOffset + 1] = fround(fround(leftElement1 * rightElement0) + fround(leftElement4 * rightElement1)) + fround(leftElement7 * rightElement2);
    target[targetOffset + 2] = fround(fround(leftElement2 * rightElement0) + fround(leftElement5 * rightElement1)) + fround(leftElement8 * rightElement2);
    target[targetOffset + 3] = fround(fround(leftElement0 * rightElement3) + fround(leftElement3 * rightElement4)) + fround(leftElement6 * rightElement5);
    target[targetOffset + 4] = fround(fround(leftElement1 * rightElement3) + fround(leftElement4 * rightElement4)) + fround(leftElement7 * rightElement5);
    target[targetOffset + 5] = fround(fround(leftElement2 * rightElement3) + fround(leftElement5 * rightElement4)) + fround(leftElement8 * rightElement5);
    target[targetOffset + 6] = fround(fround(leftElement0 * rightElement6) + fround(leftElement3 * rightElement7)) + fround(leftElement6 * rightElement8);
    target[targetOffset + 7] = fround(fround(leftElement1 * rightElement6) + fround(leftElement4 * rightElement7)) + fround(leftElement7 * rightElement8);
    target[targetOffset + 8] = fround(fround(leftElement2 * rightElement6) + fround(leftElement5 * rightElement7)) + fround(leftElement8 * rightElement8);
}

export function transpose(target, targetOffset, source, sourceOffset) {
    const element0 = source[sourceOffset];
    const element1 = source[sourceOffset + 1];
    const element2 = source[sourceOffset + 2];
    const element3 = source[sourceOffset + 3];
    const element4 = source[sourceOffset + 4];
    const element5 = source[sourceOffset + 5];
    const element6 = source[sourceOffset + 6];
    const element7 = source[sourceOffset + 7];
    const element8 = source[sourceOffset + 8];
    target[targetOffset] = element0;
    target[targetOffset + 1] = element3;
    target[targetOffset + 2] = element6;
    target[targetOffset + 3] = element1;
    target[targetOffset + 4] = element4;
    target[targetOffset + 5] = element7;
    target[targetOffset + 6] = element2;
    target[targetOffset + 7] = element5;
    target[targetOffset + 8] = element8;
}

export function determinant(source, sourceOffset) {
    const element0 = source[sourceOffset];
    const element1 = source[sourceOffset + 1];
    const element2 = source[sourceOffset + 2];
    const element3 = source[sourceOffset + 3];
    const element4 = source[sourceOffset + 4];
    const element5 = source[sourceOffset + 5];
    const element6 = source[sourceOffset + 6];
    const element7 = source[sourceOffset + 7];
    const element8 = source[sourceOffset + 8];
    const cofactor0 = fround(fround(element4 * element8) - fround(element7 * element5));
    const cofactor1 = fround(fround(element7 * element2) - fround(element1 * element8));
    const cofactor2 = fround(fround(element1 * element5) - fround(element4 * element2));
    return fround(fround(fround(element0 * cofactor0) + fround(element3 * cofactor1)) + fround(element6 * cofactor2));
}

export function inverse(target, targetOffset, source, sourceOffset) {
    const element0 = source[sourceOffset];
    const element1 = source[sourceOffset + 1];
    const element2 = source[sourceOffset + 2];
    const element3 = source[sourceOffset + 3];
    const element4 = source[sourceOffset + 4];
    const element5 = source[sourceOffset + 5];
    const element6 = source[sourceOffset + 6];
    const element7 = source[sourceOffset + 7];
    const element8 = source[sourceOffset + 8];
    const cofactor0 = fround(fround(element4 * element8) - fround(element7 * element5));
    const cofactor1 = fround(fround(element7 * element2) - fround(element1 * element8));
    const cofactor2 = fround(fround(element1 * element5) - fround(element4 * element2));
    const volume = fround(fround(fround(element0 * cofactor0) + fround(element3 * cofactor1)) + fround(element6 * cofactor2));
    if (volume === 0) {
        return 0;
    }
    const reciprocal = fround(1 / volume);
    target[targetOffset] = cofactor0 * reciprocal;
    target[targetOffset + 1] = cofactor1 * reciprocal;
    target[targetOffset + 2] = cofactor2 * reciprocal;
    target[targetOffset + 3] = fround(fround(element6 * element5) - fround(element3 * element8)) * reciprocal;
    target[targetOffset + 4] = fround(fround(element0 * element8) - fround(element6 * element2)) * reciprocal;
    target[targetOffset + 5] = fround(fround(element3 * element2) - fround(element0 * element5)) * reciprocal;
    target[targetOffset + 6] = fround(fround(element3 * element7) - fround(element6 * element4)) * reciprocal;
    target[targetOffset + 7] = fround(fround(element6 * element1) - fround(element0 * element7)) * reciprocal;
    target[targetOffset + 8] = fround(fround(element0 * element4) - fround(element3 * element1)) * reciprocal;
    return 1;
}

export function transform(output, offset, matrix, matrixOffset, valueX, valueY, valueZ) {
    const result0 = fround(fround(fround(matrix[matrixOffset] * valueX) + fround(matrix[matrixOffset + 3] * valueY)) + fround(matrix[matrixOffset + 6] * valueZ));
    const result1 = fround(fround(fround(matrix[matrixOffset + 1] * valueX) + fround(matrix[matrixOffset + 4] * valueY)) + fround(matrix[matrixOffset + 7] * valueZ));
    const result2 = fround(fround(fround(matrix[matrixOffset + 2] * valueX) + fround(matrix[matrixOffset + 5] * valueY)) + fround(matrix[matrixOffset + 8] * valueZ));
    output[offset] = result0;
    output[offset + 1] = result1;
    output[offset + 2] = result2;
}

export function transformTranspose(output, offset, matrix, matrixOffset, valueX, valueY, valueZ) {
    const result0 = fround(fround(fround(matrix[matrixOffset] * valueX) + fround(matrix[matrixOffset + 1] * valueY)) + fround(matrix[matrixOffset + 2] * valueZ));
    const result1 = fround(fround(fround(matrix[matrixOffset + 3] * valueX) + fround(matrix[matrixOffset + 4] * valueY)) + fround(matrix[matrixOffset + 5] * valueZ));
    const result2 = fround(fround(fround(matrix[matrixOffset + 6] * valueX) + fround(matrix[matrixOffset + 7] * valueY)) + fround(matrix[matrixOffset + 8] * valueZ));
    output[offset] = result0;
    output[offset + 1] = result1;
    output[offset + 2] = result2;
}

export function fromQuaternion(target, targetOffset, rotationX, rotationY, rotationZ, rotationW) {
    const twiceX = fround(rotationX + rotationX);
    const twiceY = fround(rotationY + rotationY);
    const twiceZ = fround(rotationZ + rotationZ);
    const productXX = fround(rotationX * twiceX);
    const productXY = fround(rotationX * twiceY);
    const productXZ = fround(rotationX * twiceZ);
    const productYY = fround(rotationY * twiceY);
    const productYZ = fround(rotationY * twiceZ);
    const productZZ = fround(rotationZ * twiceZ);
    const productWX = fround(rotationW * twiceX);
    const productWY = fround(rotationW * twiceY);
    const productWZ = fround(rotationW * twiceZ);
    target[targetOffset] = 1 - fround(productYY + productZZ);
    target[targetOffset + 1] = productXY + productWZ;
    target[targetOffset + 2] = productXZ - productWY;
    target[targetOffset + 3] = productXY - productWZ;
    target[targetOffset + 4] = 1 - fround(productXX + productZZ);
    target[targetOffset + 5] = productYZ + productWX;
    target[targetOffset + 6] = productXZ + productWY;
    target[targetOffset + 7] = productYZ - productWX;
    target[targetOffset + 8] = 1 - fround(productXX + productYY);
}

export function fromRotationTranslation(target, targetOffset, cosine, sine, translationX, translationY) {
    target[targetOffset] = cosine;
    target[targetOffset + 1] = sine;
    target[targetOffset + 2] = 0;
    target[targetOffset + 3] = -sine;
    target[targetOffset + 4] = cosine;
    target[targetOffset + 5] = 0;
    target[targetOffset + 6] = translationX;
    target[targetOffset + 7] = translationY;
    target[targetOffset + 8] = 1;
}

export function transformPoint(output, offset, matrix, matrixOffset, valueX, valueY) {
    const result0 = fround(fround(fround(matrix[matrixOffset] * valueX) + fround(matrix[matrixOffset + 3] * valueY)) + matrix[matrixOffset + 6]);
    const result1 = fround(fround(fround(matrix[matrixOffset + 1] * valueX) + fround(matrix[matrixOffset + 4] * valueY)) + matrix[matrixOffset + 7]);
    output[offset] = result0;
    output[offset + 1] = result1;
}

export function transformDirection(output, offset, matrix, matrixOffset, valueX, valueY) {
    const result0 = fround(fround(matrix[matrixOffset] * valueX) + fround(matrix[matrixOffset + 3] * valueY));
    const result1 = fround(fround(matrix[matrixOffset + 1] * valueX) + fround(matrix[matrixOffset + 4] * valueY));
    output[offset] = result0;
    output[offset + 1] = result1;
}
