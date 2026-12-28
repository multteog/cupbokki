// triangle_transform.js: the mirror of triangle_transform.bokki; triangles are 9 floats each in Float32Arrays.
const TRIANGLE_FLOATS = 9;

export function turnAndMove(source, target, firstTriangle, triangleCount, cosine, sine, moveX, moveY, moveZ) {
    const end = (firstTriangle + triangleCount) * TRIANGLE_FLOATS;
    for (let vertex = firstTriangle * TRIANGLE_FLOATS; vertex < end; vertex += 3) {
        const x = source[vertex];
        const z = source[vertex + 2];
        target[vertex] = moveX + cosine * x + sine * z;
        target[vertex + 1] = moveY + source[vertex + 1];
        target[vertex + 2] = moveZ + cosine * z - sine * x;
    }
}

export function copy(source, target, firstTriangle, triangleCount) {
    const start = firstTriangle * TRIANGLE_FLOATS;
    target.set(source.subarray(start, start + triangleCount * TRIANGLE_FLOATS), start);
}
