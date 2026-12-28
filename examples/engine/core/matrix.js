// matrix.js: the 4×4 matrix and 3-vector math the renderers and cameras need.
// Matrices are Float32Array(16) in column-major order (what WebGL expects):
// element (row, column) is at index column * 4 + row. Functions write into a
// target they are given and return it, so the frame loop allocates nothing.

/**
 * @returns {Float32Array} a new identity matrix
 */
export function createMatrix() {
  const matrix = new Float32Array(16);
  matrix[0] = 1;
  matrix[5] = 1;
  matrix[10] = 1;
  matrix[15] = 1;
  return matrix;
}

/**
 * @param {Float32Array} target
 * @returns {Float32Array}
 */
export function setIdentity(target) {
  target.fill(0);
  target[0] = 1;
  target[5] = 1;
  target[10] = 1;
  target[15] = 1;
  return target;
}

/**
 * target = left × right. The target may be one of the operands.
 *
 * @param {Float32Array} target
 * @param {Float32Array} left
 * @param {Float32Array} right
 * @returns {Float32Array}
 */
export function multiplyMatrices(target, left, right) {
  const l00 = left[0], l01 = left[1], l02 = left[2], l03 = left[3];
  const l10 = left[4], l11 = left[5], l12 = left[6], l13 = left[7];
  const l20 = left[8], l21 = left[9], l22 = left[10], l23 = left[11];
  const l30 = left[12], l31 = left[13], l32 = left[14], l33 = left[15];
  for (let column = 0; column < 4; column += 1) {
    const r0 = right[column * 4];
    const r1 = right[column * 4 + 1];
    const r2 = right[column * 4 + 2];
    const r3 = right[column * 4 + 3];
    target[column * 4] = l00 * r0 + l10 * r1 + l20 * r2 + l30 * r3;
    target[column * 4 + 1] = l01 * r0 + l11 * r1 + l21 * r2 + l31 * r3;
    target[column * 4 + 2] = l02 * r0 + l12 * r1 + l22 * r2 + l32 * r3;
    target[column * 4 + 3] = l03 * r0 + l13 * r1 + l23 * r2 + l33 * r3;
  }
  return target;
}

/**
 * Perspective projection looking down −z, depth mapped to −1…1.
 *
 * @param {Float32Array} target
 * @param {number} verticalFieldOfView radians
 * @param {number} aspectRatio width / height
 * @param {number} near
 * @param {number} far
 * @returns {Float32Array}
 */
export function setPerspective(target, verticalFieldOfView, aspectRatio, near, far) {
  const focal = 1 / Math.tan(verticalFieldOfView / 2);
  target.fill(0);
  target[0] = focal / aspectRatio;
  target[5] = focal;
  target[10] = (far + near) / (near - far);
  target[11] = -1;
  target[14] = (2 * far * near) / (near - far);
  return target;
}

/**
 * Orthographic projection of the box left…right, bottom…top, −near…−far.
 *
 * @param {Float32Array} target
 * @param {number} left
 * @param {number} right
 * @param {number} bottom
 * @param {number} top
 * @param {number} near
 * @param {number} far
 * @returns {Float32Array}
 */
export function setOrthographic(target, left, right, bottom, top, near, far) {
  target.fill(0);
  target[0] = 2 / (right - left);
  target[5] = 2 / (top - bottom);
  target[10] = -2 / (far - near);
  target[12] = -(right + left) / (right - left);
  target[13] = -(top + bottom) / (top - bottom);
  target[14] = -(far + near) / (far - near);
  target[15] = 1;
  return target;
}

/**
 * View matrix of a camera at `eye` looking at `center`.
 *
 * @param {Float32Array} target
 * @param {ArrayLike<number>} eye
 * @param {ArrayLike<number>} center
 * @param {ArrayLike<number>} up
 * @returns {Float32Array}
 */
export function setLookAt(target, eye, center, up) {
  let forwardX = center[0] - eye[0];
  let forwardY = center[1] - eye[1];
  let forwardZ = center[2] - eye[2];
  const forwardLength = Math.hypot(forwardX, forwardY, forwardZ) || 1;
  forwardX /= forwardLength;
  forwardY /= forwardLength;
  forwardZ /= forwardLength;
  let sideX = forwardY * up[2] - forwardZ * up[1];
  let sideY = forwardZ * up[0] - forwardX * up[2];
  let sideZ = forwardX * up[1] - forwardY * up[0];
  const sideLength = Math.hypot(sideX, sideY, sideZ) || 1;
  sideX /= sideLength;
  sideY /= sideLength;
  sideZ /= sideLength;
  const upX = sideY * forwardZ - sideZ * forwardY;
  const upY = sideZ * forwardX - sideX * forwardZ;
  const upZ = sideX * forwardY - sideY * forwardX;
  target[0] = sideX; target[1] = upX; target[2] = -forwardX; target[3] = 0;
  target[4] = sideY; target[5] = upY; target[6] = -forwardY; target[7] = 0;
  target[8] = sideZ; target[9] = upZ; target[10] = -forwardZ; target[11] = 0;
  target[12] = -(sideX * eye[0] + sideY * eye[1] + sideZ * eye[2]);
  target[13] = -(upX * eye[0] + upY * eye[1] + upZ * eye[2]);
  target[14] = forwardX * eye[0] + forwardY * eye[1] + forwardZ * eye[2];
  target[15] = 1;
  return target;
}

/**
 * General inverse. Returns null when the matrix cannot be inverted.
 *
 * @param {Float32Array} target
 * @param {Float32Array} matrix
 * @returns {Float32Array | null}
 */
export function invertMatrix(target, matrix) {
  const m00 = matrix[0], m01 = matrix[1], m02 = matrix[2], m03 = matrix[3];
  const m10 = matrix[4], m11 = matrix[5], m12 = matrix[6], m13 = matrix[7];
  const m20 = matrix[8], m21 = matrix[9], m22 = matrix[10], m23 = matrix[11];
  const m30 = matrix[12], m31 = matrix[13], m32 = matrix[14], m33 = matrix[15];
  const b00 = m00 * m11 - m01 * m10;
  const b01 = m00 * m12 - m02 * m10;
  const b02 = m00 * m13 - m03 * m10;
  const b03 = m01 * m12 - m02 * m11;
  const b04 = m01 * m13 - m03 * m11;
  const b05 = m02 * m13 - m03 * m12;
  const b06 = m20 * m31 - m21 * m30;
  const b07 = m20 * m32 - m22 * m30;
  const b08 = m20 * m33 - m23 * m30;
  const b09 = m21 * m32 - m22 * m31;
  const b10 = m21 * m33 - m23 * m31;
  const b11 = m22 * m33 - m23 * m32;
  const determinant = b00 * b11 - b01 * b10 + b02 * b09 + b03 * b08 - b04 * b07 + b05 * b06;
  if (determinant === 0) {
    return null;
  }
  const scale = 1 / determinant;
  target[0] = (m11 * b11 - m12 * b10 + m13 * b09) * scale;
  target[1] = (m02 * b10 - m01 * b11 - m03 * b09) * scale;
  target[2] = (m31 * b05 - m32 * b04 + m33 * b03) * scale;
  target[3] = (m22 * b04 - m21 * b05 - m23 * b03) * scale;
  target[4] = (m12 * b08 - m10 * b11 - m13 * b07) * scale;
  target[5] = (m00 * b11 - m02 * b08 + m03 * b07) * scale;
  target[6] = (m32 * b02 - m30 * b05 - m33 * b01) * scale;
  target[7] = (m20 * b05 - m22 * b02 + m23 * b01) * scale;
  target[8] = (m10 * b10 - m11 * b08 + m13 * b06) * scale;
  target[9] = (m01 * b08 - m00 * b10 - m03 * b06) * scale;
  target[10] = (m30 * b04 - m31 * b02 + m33 * b00) * scale;
  target[11] = (m21 * b02 - m20 * b04 - m23 * b00) * scale;
  target[12] = (m11 * b07 - m10 * b09 - m12 * b06) * scale;
  target[13] = (m00 * b09 - m01 * b07 + m02 * b06) * scale;
  target[14] = (m31 * b01 - m30 * b03 - m32 * b00) * scale;
  target[15] = (m20 * b03 - m21 * b01 + m22 * b00) * scale;
  return target;
}

/**
 * Transforms a point (w = 1) and divides by w.
 *
 * @param {Float32Array | number[]} target 3 numbers
 * @param {Float32Array} matrix
 * @param {number} x
 * @param {number} y
 * @param {number} z
 * @returns {Float32Array | number[]}
 */
export function transformPoint(target, matrix, x, y, z) {
  const w = matrix[3] * x + matrix[7] * y + matrix[11] * z + matrix[15] || 1;
  target[0] = (matrix[0] * x + matrix[4] * y + matrix[8] * z + matrix[12]) / w;
  target[1] = (matrix[1] * x + matrix[5] * y + matrix[9] * z + matrix[13]) / w;
  target[2] = (matrix[2] * x + matrix[6] * y + matrix[10] * z + matrix[14]) / w;
  return target;
}

/**
 * @param {ArrayLike<number>} vector
 * @returns {[number, number, number]} the vector scaled to length 1
 */
export function normalizeVector(vector) {
  const length = Math.hypot(vector[0], vector[1], vector[2]) || 1;
  return [vector[0] / length, vector[1] / length, vector[2] / length];
}

/**
 * @param {ArrayLike<number>} left
 * @param {ArrayLike<number>} right
 * @returns {[number, number, number]} left × right
 */
export function crossVectors(left, right) {
  return [
    left[1] * right[2] - left[2] * right[1],
    left[2] * right[0] - left[0] * right[2],
    left[0] * right[1] - left[1] * right[0],
  ];
}
