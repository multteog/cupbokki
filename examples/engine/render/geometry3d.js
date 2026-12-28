// geometry3d.js: the unit shapes the 3D renderer instances — a box from −1 to 1 with
// one normal per face, and a sphere of radius 1 made by subdividing an icosahedron.
// Triangles are counterclockwise seen from outside.

/**
 * @returns {{ positions: Float32Array, normals: Float32Array, indices: Uint16Array }}
 */
export function createBoxGeometry() {
  const positions = [];
  const normals = [];
  const indices = [];
  // Each face: its normal axis and sign, then two tangent axes chosen so that
  // tangentA × tangentB points along the normal.
  const faces = [
    [0, 1, 1, 2], [0, -1, 2, 1],
    [1, 1, 2, 0], [1, -1, 0, 2],
    [2, 1, 0, 1], [2, -1, 1, 0],
  ];
  for (const [axis, sign, tangentA, tangentB] of faces) {
    const base = positions.length / 3;
    for (const [a, b] of [[-1, -1], [1, -1], [1, 1], [-1, 1]]) {
      const corner = [0, 0, 0];
      corner[axis] = sign;
      corner[tangentA] = a;
      corner[tangentB] = b;
      positions.push(...corner);
      const normal = [0, 0, 0];
      normal[axis] = sign;
      normals.push(...normal);
    }
    indices.push(base, base + 1, base + 2, base, base + 2, base + 3);
  }
  return { positions: new Float32Array(positions), normals: new Float32Array(normals), indices: new Uint16Array(indices) };
}

/**
 * @param {number} [subdivisions] 2 gives 320 triangles
 * @returns {{ positions: Float32Array, normals: Float32Array, indices: Uint16Array }}
 */
export function createSphereGeometry(subdivisions = 2) {
  const golden = (1 + Math.sqrt(5)) / 2;
  let vertices = [
    [-1, golden, 0], [1, golden, 0], [-1, -golden, 0], [1, -golden, 0],
    [0, -1, golden], [0, 1, golden], [0, -1, -golden], [0, 1, -golden],
    [golden, 0, -1], [golden, 0, 1], [-golden, 0, -1], [-golden, 0, 1],
  ];
  let triangles = [
    [0, 11, 5], [0, 5, 1], [0, 1, 7], [0, 7, 10], [0, 10, 11],
    [1, 5, 9], [5, 11, 4], [11, 10, 2], [10, 7, 6], [7, 1, 8],
    [3, 9, 4], [3, 4, 2], [3, 2, 6], [3, 6, 8], [3, 8, 9],
    [4, 9, 5], [2, 4, 11], [6, 2, 10], [8, 6, 7], [9, 8, 1],
  ];
  const normalize = (vertex) => {
    const length = Math.hypot(vertex[0], vertex[1], vertex[2]);
    return [vertex[0] / length, vertex[1] / length, vertex[2] / length];
  };
  vertices = vertices.map(normalize);
  for (let level = 0; level < subdivisions; level += 1) {
    const midpoints = new Map();
    const midpoint = (first, second) => {
      const key = first < second ? `${first}:${second}` : `${second}:${first}`;
      let index = midpoints.get(key);
      if (index === undefined) {
        const a = vertices[first];
        const b = vertices[second];
        index = vertices.length;
        vertices.push(normalize([a[0] + b[0], a[1] + b[1], a[2] + b[2]]));
        midpoints.set(key, index);
      }
      return index;
    };
    const next = [];
    for (const [a, b, c] of triangles) {
      const ab = midpoint(a, b);
      const bc = midpoint(b, c);
      const ca = midpoint(c, a);
      next.push([a, ab, ca], [b, bc, ab], [c, ca, bc], [ab, bc, ca]);
    }
    triangles = next;
  }
  const positions = new Float32Array(vertices.flat());
  return { positions, normals: positions.slice(), indices: new Uint16Array(triangles.flat()) };
}

// A shared vertex receives the area-weighted normal of its incident faces.
// Normalize in the vertex shader. Split vertices at intentional hard edges.
export function accumulateNormals(positions, vertexCount, indices, indexCount, normals) {
  normals.fill(0, 0, vertexCount * 3);
  for (let index = 0; index < indexCount; index += 3) {
    const a = indices[index] * 3;
    const b = indices[index + 1] * 3;
    const c = indices[index + 2] * 3;
    const x = positions[b] - positions[a];
    const y = positions[b + 1] - positions[a + 1];
    const z = positions[b + 2] - positions[a + 2];
    const u = positions[c] - positions[a];
    const v = positions[c + 1] - positions[a + 1];
    const w = positions[c + 2] - positions[a + 2];
    const nx = y * w - z * v;
    const ny = z * u - x * w;
    const nz = x * v - y * u;
    for (let corner = index; corner < index + 3; corner++) {
      const start = indices[corner] * 3;
      normals[start] += nx;
      normals[start + 1] += ny;
      normals[start + 2] += nz;
    }
  }
}
