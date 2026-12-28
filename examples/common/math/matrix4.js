// matrix4.js: the mirror of matrix4.bokki; a matrix is (Float32Array, index of its first number), sixteen numbers column by column.
// Every sum is taken in the same order as in the bokki file, so results match bit for bit.
const fround = Math.fround;

export function identity(target, targetOffset) {
    target[targetOffset] = 1;
    target[targetOffset + 1] = 0;
    target[targetOffset + 2] = 0;
    target[targetOffset + 3] = 0;
    target[targetOffset + 4] = 0;
    target[targetOffset + 5] = 1;
    target[targetOffset + 6] = 0;
    target[targetOffset + 7] = 0;
    target[targetOffset + 8] = 0;
    target[targetOffset + 9] = 0;
    target[targetOffset + 10] = 1;
    target[targetOffset + 11] = 0;
    target[targetOffset + 12] = 0;
    target[targetOffset + 13] = 0;
    target[targetOffset + 14] = 0;
    target[targetOffset + 15] = 1;
}

export function copy(target, targetOffset, source, sourceOffset) {
    target.copyWithin(targetOffset, sourceOffset, sourceOffset + 16);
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
    const leftElement9 = left[leftOffset + 9];
    const leftElement10 = left[leftOffset + 10];
    const leftElement11 = left[leftOffset + 11];
    const leftElement12 = left[leftOffset + 12];
    const leftElement13 = left[leftOffset + 13];
    const leftElement14 = left[leftOffset + 14];
    const leftElement15 = left[leftOffset + 15];
    const rightElement0 = right[rightOffset];
    const rightElement1 = right[rightOffset + 1];
    const rightElement2 = right[rightOffset + 2];
    const rightElement3 = right[rightOffset + 3];
    const rightElement4 = right[rightOffset + 4];
    const rightElement5 = right[rightOffset + 5];
    const rightElement6 = right[rightOffset + 6];
    const rightElement7 = right[rightOffset + 7];
    const rightElement8 = right[rightOffset + 8];
    const rightElement9 = right[rightOffset + 9];
    const rightElement10 = right[rightOffset + 10];
    const rightElement11 = right[rightOffset + 11];
    const rightElement12 = right[rightOffset + 12];
    const rightElement13 = right[rightOffset + 13];
    const rightElement14 = right[rightOffset + 14];
    const rightElement15 = right[rightOffset + 15];
    target[targetOffset] = fround(fround(fround(leftElement0 * rightElement0) + fround(leftElement4 * rightElement1)) + fround(leftElement8 * rightElement2)) + fround(leftElement12 * rightElement3);
    target[targetOffset + 1] = fround(fround(fround(leftElement1 * rightElement0) + fround(leftElement5 * rightElement1)) + fround(leftElement9 * rightElement2)) + fround(leftElement13 * rightElement3);
    target[targetOffset + 2] = fround(fround(fround(leftElement2 * rightElement0) + fround(leftElement6 * rightElement1)) + fround(leftElement10 * rightElement2)) + fround(leftElement14 * rightElement3);
    target[targetOffset + 3] = fround(fround(fround(leftElement3 * rightElement0) + fround(leftElement7 * rightElement1)) + fround(leftElement11 * rightElement2)) + fround(leftElement15 * rightElement3);
    target[targetOffset + 4] = fround(fround(fround(leftElement0 * rightElement4) + fround(leftElement4 * rightElement5)) + fround(leftElement8 * rightElement6)) + fround(leftElement12 * rightElement7);
    target[targetOffset + 5] = fround(fround(fround(leftElement1 * rightElement4) + fround(leftElement5 * rightElement5)) + fround(leftElement9 * rightElement6)) + fround(leftElement13 * rightElement7);
    target[targetOffset + 6] = fround(fround(fround(leftElement2 * rightElement4) + fround(leftElement6 * rightElement5)) + fround(leftElement10 * rightElement6)) + fround(leftElement14 * rightElement7);
    target[targetOffset + 7] = fround(fround(fround(leftElement3 * rightElement4) + fround(leftElement7 * rightElement5)) + fround(leftElement11 * rightElement6)) + fround(leftElement15 * rightElement7);
    target[targetOffset + 8] = fround(fround(fround(leftElement0 * rightElement8) + fround(leftElement4 * rightElement9)) + fround(leftElement8 * rightElement10)) + fround(leftElement12 * rightElement11);
    target[targetOffset + 9] = fround(fround(fround(leftElement1 * rightElement8) + fround(leftElement5 * rightElement9)) + fround(leftElement9 * rightElement10)) + fround(leftElement13 * rightElement11);
    target[targetOffset + 10] = fround(fround(fround(leftElement2 * rightElement8) + fround(leftElement6 * rightElement9)) + fround(leftElement10 * rightElement10)) + fround(leftElement14 * rightElement11);
    target[targetOffset + 11] = fround(fround(fround(leftElement3 * rightElement8) + fround(leftElement7 * rightElement9)) + fround(leftElement11 * rightElement10)) + fround(leftElement15 * rightElement11);
    target[targetOffset + 12] = fround(fround(fround(leftElement0 * rightElement12) + fround(leftElement4 * rightElement13)) + fround(leftElement8 * rightElement14)) + fround(leftElement12 * rightElement15);
    target[targetOffset + 13] = fround(fround(fround(leftElement1 * rightElement12) + fround(leftElement5 * rightElement13)) + fround(leftElement9 * rightElement14)) + fround(leftElement13 * rightElement15);
    target[targetOffset + 14] = fround(fround(fround(leftElement2 * rightElement12) + fround(leftElement6 * rightElement13)) + fround(leftElement10 * rightElement14)) + fround(leftElement14 * rightElement15);
    target[targetOffset + 15] = fround(fround(fround(leftElement3 * rightElement12) + fround(leftElement7 * rightElement13)) + fround(leftElement11 * rightElement14)) + fround(leftElement15 * rightElement15);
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
    const element9 = source[sourceOffset + 9];
    const element10 = source[sourceOffset + 10];
    const element11 = source[sourceOffset + 11];
    const element12 = source[sourceOffset + 12];
    const element13 = source[sourceOffset + 13];
    const element14 = source[sourceOffset + 14];
    const element15 = source[sourceOffset + 15];
    target[targetOffset] = element0;
    target[targetOffset + 1] = element4;
    target[targetOffset + 2] = element8;
    target[targetOffset + 3] = element12;
    target[targetOffset + 4] = element1;
    target[targetOffset + 5] = element5;
    target[targetOffset + 6] = element9;
    target[targetOffset + 7] = element13;
    target[targetOffset + 8] = element2;
    target[targetOffset + 9] = element6;
    target[targetOffset + 10] = element10;
    target[targetOffset + 11] = element14;
    target[targetOffset + 12] = element3;
    target[targetOffset + 13] = element7;
    target[targetOffset + 14] = element11;
    target[targetOffset + 15] = element15;
}

export function transformPoint(output, offset, matrix, matrixOffset, valueX, valueY, valueZ) {
    const result0 = fround(fround(fround(fround(matrix[matrixOffset] * valueX) + fround(matrix[matrixOffset + 4] * valueY)) + fround(matrix[matrixOffset + 8] * valueZ)) + matrix[matrixOffset + 12]);
    const result1 = fround(fround(fround(fround(matrix[matrixOffset + 1] * valueX) + fround(matrix[matrixOffset + 5] * valueY)) + fround(matrix[matrixOffset + 9] * valueZ)) + matrix[matrixOffset + 13]);
    const result2 = fround(fround(fround(fround(matrix[matrixOffset + 2] * valueX) + fround(matrix[matrixOffset + 6] * valueY)) + fround(matrix[matrixOffset + 10] * valueZ)) + matrix[matrixOffset + 14]);
    output[offset] = result0;
    output[offset + 1] = result1;
    output[offset + 2] = result2;
}

export function transformDirection(output, offset, matrix, matrixOffset, valueX, valueY, valueZ) {
    const result0 = fround(fround(fround(matrix[matrixOffset] * valueX) + fround(matrix[matrixOffset + 4] * valueY)) + fround(matrix[matrixOffset + 8] * valueZ));
    const result1 = fround(fround(fround(matrix[matrixOffset + 1] * valueX) + fround(matrix[matrixOffset + 5] * valueY)) + fround(matrix[matrixOffset + 9] * valueZ));
    const result2 = fround(fround(fround(matrix[matrixOffset + 2] * valueX) + fround(matrix[matrixOffset + 6] * valueY)) + fround(matrix[matrixOffset + 10] * valueZ));
    output[offset] = result0;
    output[offset + 1] = result1;
    output[offset + 2] = result2;
}

export function transform(output, offset, matrix, matrixOffset, valueX, valueY, valueZ, valueW) {
    const result0 = fround(fround(fround(fround(matrix[matrixOffset] * valueX) + fround(matrix[matrixOffset + 4] * valueY)) + fround(matrix[matrixOffset + 8] * valueZ)) + fround(matrix[matrixOffset + 12] * valueW));
    const result1 = fround(fround(fround(fround(matrix[matrixOffset + 1] * valueX) + fround(matrix[matrixOffset + 5] * valueY)) + fround(matrix[matrixOffset + 9] * valueZ)) + fround(matrix[matrixOffset + 13] * valueW));
    const result2 = fround(fround(fround(fround(matrix[matrixOffset + 2] * valueX) + fround(matrix[matrixOffset + 6] * valueY)) + fround(matrix[matrixOffset + 10] * valueZ)) + fround(matrix[matrixOffset + 14] * valueW));
    const result3 = fround(fround(fround(fround(matrix[matrixOffset + 3] * valueX) + fround(matrix[matrixOffset + 7] * valueY)) + fround(matrix[matrixOffset + 11] * valueZ)) + fround(matrix[matrixOffset + 15] * valueW));
    output[offset] = result0;
    output[offset + 1] = result1;
    output[offset + 2] = result2;
    output[offset + 3] = result3;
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
    const element9 = source[sourceOffset + 9];
    const element10 = source[sourceOffset + 10];
    const element11 = source[sourceOffset + 11];
    const element12 = source[sourceOffset + 12];
    const element13 = source[sourceOffset + 13];
    const element14 = source[sourceOffset + 14];
    const element15 = source[sourceOffset + 15];
    const minor0 = fround(fround(element0 * element5) - fround(element1 * element4));
    const minor1 = fround(fround(element0 * element6) - fround(element2 * element4));
    const minor2 = fround(fround(element0 * element7) - fround(element3 * element4));
    const minor3 = fround(fround(element1 * element6) - fround(element2 * element5));
    const minor4 = fround(fround(element1 * element7) - fround(element3 * element5));
    const minor5 = fround(fround(element2 * element7) - fround(element3 * element6));
    const minor6 = fround(fround(element8 * element13) - fround(element9 * element12));
    const minor7 = fround(fround(element8 * element14) - fround(element10 * element12));
    const minor8 = fround(fround(element8 * element15) - fround(element11 * element12));
    const minor9 = fround(fround(element9 * element14) - fround(element10 * element13));
    const minor10 = fround(fround(element9 * element15) - fround(element11 * element13));
    const minor11 = fround(fround(element10 * element15) - fround(element11 * element14));
    return fround(fround(fround(fround(fround(fround(minor0 * minor11) - fround(minor1 * minor10)) + fround(minor2 * minor9)) + fround(minor3 * minor8)) - fround(minor4 * minor7)) + fround(minor5 * minor6));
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
    const element9 = source[sourceOffset + 9];
    const element10 = source[sourceOffset + 10];
    const element11 = source[sourceOffset + 11];
    const element12 = source[sourceOffset + 12];
    const element13 = source[sourceOffset + 13];
    const element14 = source[sourceOffset + 14];
    const element15 = source[sourceOffset + 15];
    const minor0 = fround(fround(element0 * element5) - fround(element1 * element4));
    const minor1 = fround(fround(element0 * element6) - fround(element2 * element4));
    const minor2 = fround(fround(element0 * element7) - fround(element3 * element4));
    const minor3 = fround(fround(element1 * element6) - fround(element2 * element5));
    const minor4 = fround(fround(element1 * element7) - fround(element3 * element5));
    const minor5 = fround(fround(element2 * element7) - fround(element3 * element6));
    const minor6 = fround(fround(element8 * element13) - fround(element9 * element12));
    const minor7 = fround(fround(element8 * element14) - fround(element10 * element12));
    const minor8 = fround(fround(element8 * element15) - fround(element11 * element12));
    const minor9 = fround(fround(element9 * element14) - fround(element10 * element13));
    const minor10 = fround(fround(element9 * element15) - fround(element11 * element13));
    const minor11 = fround(fround(element10 * element15) - fround(element11 * element14));
    const volume = fround(fround(fround(fround(fround(fround(minor0 * minor11) - fround(minor1 * minor10)) + fround(minor2 * minor9)) + fround(minor3 * minor8)) - fround(minor4 * minor7)) + fround(minor5 * minor6));
    if (volume === 0) {
        return 0;
    }
    const reciprocal = fround(1 / volume);
    target[targetOffset] = fround(fround(fround(element5 * minor11) - fround(element6 * minor10)) + fround(element7 * minor9)) * reciprocal;
    target[targetOffset + 1] = fround(fround(fround(element2 * minor10) - fround(element1 * minor11)) - fround(element3 * minor9)) * reciprocal;
    target[targetOffset + 2] = fround(fround(fround(element13 * minor5) - fround(element14 * minor4)) + fround(element15 * minor3)) * reciprocal;
    target[targetOffset + 3] = fround(fround(fround(element10 * minor4) - fround(element9 * minor5)) - fround(element11 * minor3)) * reciprocal;
    target[targetOffset + 4] = fround(fround(fround(element6 * minor8) - fround(element4 * minor11)) - fround(element7 * minor7)) * reciprocal;
    target[targetOffset + 5] = fround(fround(fround(element0 * minor11) - fround(element2 * minor8)) + fround(element3 * minor7)) * reciprocal;
    target[targetOffset + 6] = fround(fround(fround(element14 * minor2) - fround(element12 * minor5)) - fround(element15 * minor1)) * reciprocal;
    target[targetOffset + 7] = fround(fround(fround(element8 * minor5) - fround(element10 * minor2)) + fround(element11 * minor1)) * reciprocal;
    target[targetOffset + 8] = fround(fround(fround(element4 * minor10) - fround(element5 * minor8)) + fround(element7 * minor6)) * reciprocal;
    target[targetOffset + 9] = fround(fround(fround(element1 * minor8) - fround(element0 * minor10)) - fround(element3 * minor6)) * reciprocal;
    target[targetOffset + 10] = fround(fround(fround(element12 * minor4) - fround(element13 * minor2)) + fround(element15 * minor0)) * reciprocal;
    target[targetOffset + 11] = fround(fround(fround(element9 * minor2) - fround(element8 * minor4)) - fround(element11 * minor0)) * reciprocal;
    target[targetOffset + 12] = fround(fround(fround(element5 * minor7) - fround(element4 * minor9)) - fround(element6 * minor6)) * reciprocal;
    target[targetOffset + 13] = fround(fround(fround(element0 * minor9) - fround(element1 * minor7)) + fround(element2 * minor6)) * reciprocal;
    target[targetOffset + 14] = fround(fround(fround(element13 * minor1) - fround(element12 * minor3)) - fround(element14 * minor0)) * reciprocal;
    target[targetOffset + 15] = fround(fround(fround(element8 * minor3) - fround(element9 * minor1)) + fround(element10 * minor0)) * reciprocal;
    return 1;
}

export function inverseAffine(target, targetOffset, source, sourceOffset) {
    const element0 = source[sourceOffset];
    const element1 = source[sourceOffset + 1];
    const element2 = source[sourceOffset + 2];
    const element4 = source[sourceOffset + 4];
    const element5 = source[sourceOffset + 5];
    const element6 = source[sourceOffset + 6];
    const element8 = source[sourceOffset + 8];
    const element9 = source[sourceOffset + 9];
    const element10 = source[sourceOffset + 10];
    const element12 = source[sourceOffset + 12];
    const element13 = source[sourceOffset + 13];
    const element14 = source[sourceOffset + 14];
    const cofactor0 = fround(fround(element5 * element10) - fround(element9 * element6));
    const cofactor1 = fround(fround(element9 * element2) - fround(element1 * element10));
    const cofactor2 = fround(fround(element1 * element6) - fround(element5 * element2));
    const volume = fround(fround(fround(element0 * cofactor0) + fround(element4 * cofactor1)) + fround(element8 * cofactor2));
    if (volume === 0) {
        return 0;
    }
    const reciprocal = fround(1 / volume);
    const inverse0 = fround(cofactor0 * reciprocal);
    const inverse1 = fround(cofactor1 * reciprocal);
    const inverse2 = fround(cofactor2 * reciprocal);
    const inverse4 = fround(fround(fround(element8 * element6) - fround(element4 * element10)) * reciprocal);
    const inverse5 = fround(fround(fround(element0 * element10) - fround(element8 * element2)) * reciprocal);
    const inverse6 = fround(fround(fround(element4 * element2) - fround(element0 * element6)) * reciprocal);
    const inverse8 = fround(fround(fround(element4 * element9) - fround(element8 * element5)) * reciprocal);
    const inverse9 = fround(fround(fround(element8 * element1) - fround(element0 * element9)) * reciprocal);
    const inverse10 = fround(fround(fround(element0 * element5) - fround(element4 * element1)) * reciprocal);
    target[targetOffset] = inverse0;
    target[targetOffset + 1] = inverse1;
    target[targetOffset + 2] = inverse2;
    target[targetOffset + 3] = 0;
    target[targetOffset + 4] = inverse4;
    target[targetOffset + 5] = inverse5;
    target[targetOffset + 6] = inverse6;
    target[targetOffset + 7] = 0;
    target[targetOffset + 8] = inverse8;
    target[targetOffset + 9] = inverse9;
    target[targetOffset + 10] = inverse10;
    target[targetOffset + 11] = 0;
    target[targetOffset + 12] = -fround(fround(fround(inverse0 * element12) + fround(inverse4 * element13)) + fround(inverse8 * element14));
    target[targetOffset + 13] = -fround(fround(fround(inverse1 * element12) + fround(inverse5 * element13)) + fround(inverse9 * element14));
    target[targetOffset + 14] = -fround(fround(fround(inverse2 * element12) + fround(inverse6 * element13)) + fround(inverse10 * element14));
    target[targetOffset + 15] = 1;
    return 1;
}

export function fromRotationTranslation(target, targetOffset, rotationX, rotationY, rotationZ, rotationW, translationX, translationY, translationZ) {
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
    target[targetOffset + 3] = 0;
    target[targetOffset + 4] = productXY - productWZ;
    target[targetOffset + 5] = 1 - fround(productXX + productZZ);
    target[targetOffset + 6] = productYZ + productWX;
    target[targetOffset + 7] = 0;
    target[targetOffset + 8] = productXZ + productWY;
    target[targetOffset + 9] = productYZ - productWX;
    target[targetOffset + 10] = 1 - fround(productXX + productYY);
    target[targetOffset + 11] = 0;
    target[targetOffset + 12] = translationX;
    target[targetOffset + 13] = translationY;
    target[targetOffset + 14] = translationZ;
    target[targetOffset + 15] = 1;
}

export function fromTranslationRotationScale(target, targetOffset, translationX, translationY, translationZ, rotationX, rotationY, rotationZ, rotationW, scalingX, scalingY, scalingZ) {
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
    target[targetOffset] = fround(1 - fround(productYY + productZZ)) * scalingX;
    target[targetOffset + 1] = fround(productXY + productWZ) * scalingX;
    target[targetOffset + 2] = fround(productXZ - productWY) * scalingX;
    target[targetOffset + 3] = 0;
    target[targetOffset + 4] = fround(productXY - productWZ) * scalingY;
    target[targetOffset + 5] = fround(1 - fround(productXX + productZZ)) * scalingY;
    target[targetOffset + 6] = fround(productYZ + productWX) * scalingY;
    target[targetOffset + 7] = 0;
    target[targetOffset + 8] = fround(productXZ + productWY) * scalingZ;
    target[targetOffset + 9] = fround(productYZ - productWX) * scalingZ;
    target[targetOffset + 10] = fround(1 - fround(productXX + productYY)) * scalingZ;
    target[targetOffset + 11] = 0;
    target[targetOffset + 12] = translationX;
    target[targetOffset + 13] = translationY;
    target[targetOffset + 14] = translationZ;
    target[targetOffset + 15] = 1;
}
