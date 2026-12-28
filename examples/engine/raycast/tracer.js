// tracer.js: the mirror of tracer.bokki; a tracer is an object of typed arrays with the same layouts.
import { TRIANGLE_FLOATS } from './hierarchy3.js';
import { anyHit, castRays } from './traversal3.js';
import { CAMERA_FLOATS, fillOrigins, generateRow } from './camera_rays.js';

const ROW_ARRAYS = 8;
const OPAQUE = 0xFF000000;

export function createTracer(width, height) {
    const rowStride = (width + 3) & ~3;
    const rowRays = new Float32Array(rowStride * ROW_ARRAYS);
    const row = (array) => rowRays.subarray(array * rowStride, (array + 1) * rowStride);
    return {
        width,
        height,
        pixels: new Uint32Array(width * height),
        pixelTriangle: new Int32Array(width * height),
        camera: new Float32Array(CAMERA_FLOATS),
        rowStride,
        originX: row(0),
        originY: row(1),
        originZ: row(2),
        directionX: row(3),
        directionY: row(4),
        directionZ: row(5),
        distances: row(6),
        triangles: new Int32Array(rowRays.buffer, 7 * rowStride * 4, rowStride),
        lightX: 0,
        lightY: 1,
        lightZ: 0,
        ambient: 0.3,
        surfaceOffset: Math.fround(0.001),
        skyTop: 0,
        skyBottom: 0,
        shadowRays: 0,
    };
}

export function setLight(tracer, towardX, towardY, towardZ, ambient, skyTop, skyBottom) {
    const inverseLength = Math.fround(1 / Math.sqrt(towardX * towardX + towardY * towardY + towardZ * towardZ));
    tracer.lightX = Math.fround(towardX * inverseLength);
    tracer.lightY = Math.fround(towardY * inverseLength);
    tracer.lightZ = Math.fround(towardZ * inverseLength);
    tracer.ambient = Math.fround(ambient);
    tracer.skyTop = skyTop;
    tracer.skyBottom = skyBottom;
}

function skyColor(tracer, row) {
    const ratio = row / tracer.height;
    const top = tracer.skyTop;
    const bottom = tracer.skyBottom;
    const red = ((top >> 16) & 255) + (((bottom >> 16) & 255) - ((top >> 16) & 255)) * ratio;
    const green = ((top >> 8) & 255) + (((bottom >> 8) & 255) - ((top >> 8) & 255)) * ratio;
    const blue = (top & 255) + ((bottom & 255) - (top & 255)) * ratio;
    return (OPAQUE | (blue << 16) | (green << 8) | red) >>> 0;
}

function shadeRow(tracer, hierarchy, triangleColor, row) {
    const { width, directionX, directionY, directionZ, distances, triangles, pixels, pixelTriangle } = tracer;
    const vertices = hierarchy.vertices;
    const eyeX = tracer.camera[0];
    const eyeY = tracer.camera[1];
    const eyeZ = tracer.camera[2];
    const lightX = tracer.lightX;
    const lightY = tracer.lightY;
    const lightZ = tracer.lightZ;
    const ambient = tracer.ambient;
    const direct = 1 - ambient;
    const surfaceOffset = tracer.surfaceOffset;
    const sky = skyColor(tracer, row);
    const rowStart = row * width;
    let shadowRays = 0;
    for (let column = 0; column < width; column += 1) {
        const triangle = triangles[column];
        pixelTriangle[rowStart + column] = triangle;
        if (triangle < 0) {
            pixels[rowStart + column] = sky;
            continue;
        }
        const vertex = triangle * TRIANGLE_FLOATS;
        const secondX = vertices[vertex + 3] - vertices[vertex];
        const secondY = vertices[vertex + 4] - vertices[vertex + 1];
        const secondZ = vertices[vertex + 5] - vertices[vertex + 2];
        const thirdX = vertices[vertex + 6] - vertices[vertex];
        const thirdY = vertices[vertex + 7] - vertices[vertex + 1];
        const thirdZ = vertices[vertex + 8] - vertices[vertex + 2];
        let normalX = secondY * thirdZ - secondZ * thirdY;
        let normalY = secondZ * thirdX - secondX * thirdZ;
        let normalZ = secondX * thirdY - secondY * thirdX;
        const alongX = directionX[column];
        const alongY = directionY[column];
        const alongZ = directionZ[column];
        let scale = 1 / Math.sqrt(normalX * normalX + normalY * normalY + normalZ * normalZ);
        if (normalX * alongX + normalY * alongY + normalZ * alongZ > 0) {
            scale = -scale;
        }
        normalX *= scale;
        normalY *= scale;
        normalZ *= scale;
        let shade = ambient * (0.75 + 0.25 * normalY);
        const facing = normalX * lightX + normalY * lightY + normalZ * lightZ;
        if (facing > 0) {
            const distance = distances[column];
            shadowRays += 1;
            if (anyHit(hierarchy,
                       eyeX + alongX * distance + normalX * surfaceOffset,
                       eyeY + alongY * distance + normalY * surfaceOffset,
                       eyeZ + alongZ * distance + normalZ * surfaceOffset,
                       lightX, lightY, lightZ, Infinity) === 0) {
                shade += direct * facing;
            }
        }
        const color = triangleColor[triangle];
        pixels[rowStart + column] = (OPAQUE | (((color & 255) * shade) << 16) | ((((color >> 8) & 255) * shade) << 8)
                                     | (((color >> 16) & 255) * shade)) >>> 0;
    }
    tracer.shadowRays += shadowRays;
}

export function render(tracer, hierarchy, triangleColor) {
    const { width, height } = tracer;
    tracer.shadowRays = 0;
    fillOrigins(tracer.camera, width, tracer.originX, tracer.originY, tracer.originZ);
    for (let row = 0; row < height; row += 1) {
        generateRow(tracer.camera, row, width, tracer.directionX, tracer.directionY, tracer.directionZ);
        castRays(hierarchy, width, tracer.originX, tracer.originY, tracer.originZ,
                 tracer.directionX, tracer.directionY, tracer.directionZ, Infinity, tracer.distances, tracer.triangles);
        shadeRow(tracer, hierarchy, triangleColor, row);
    }
}
