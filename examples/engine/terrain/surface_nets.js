// surface_nets.js: the mirror of surface_nets.bokki — the surface of a scalar field as an indexed triangle mesh (naive surface nets).

export const NO_VERTEX = 0xffffffff;
export const PALETTE_SIZE = 16;

export class SurfaceMesh {
    constructor() {
        this.vertexCount = 0;
        this.indexCount = 0;
        this.vertexCapacity = 0;
        this.indexCapacity = 0;
        this.vertices = new Float32Array(0);
        this.colors = new Float32Array(0);
        this.indices = new Uint32Array(0);
        this.cellVertex = new Uint32Array(0);
    }
}

function createPalette() {
    const stops = [[0xc9, 0xb7, 0x7d], [0x7d, 0xa8, 0x4f], [0x4f, 0x86, 0x45], [0x8a, 0x83, 0x78], [0xf2, 0xf2, 0xee]];
    const colors = new Float32Array(PALETTE_SIZE);
    for (let index = 0; index < PALETTE_SIZE; index += 1) {
        const place = (index / (PALETTE_SIZE - 1)) * (stops.length - 1);
        const lower = Math.min(Math.floor(place), stops.length - 2);
        const fraction = place - lower;
        const channel = (number) => Math.round(stops[lower][number] + (stops[lower + 1][number] - stops[lower][number]) * fraction);
        colors[index] = channel(0) * 65536 + channel(1) * 256 + channel(2);
    }
    return colors;
}

export const palette = createPalette();

// Buffers for a field of sampleCount samples: one possible vertex per sample, four indices per sample.
export function initialize(mesh, sampleCount) {
    mesh.vertexCount = 0;
    mesh.indexCount = 0;
    mesh.vertexCapacity = sampleCount;
    mesh.indexCapacity = sampleCount * 4;
    mesh.vertices = new Float32Array(mesh.vertexCapacity * 3);
    mesh.colors = new Float32Array(mesh.vertexCapacity);
    mesh.indices = new Uint32Array(mesh.indexCapacity);
    mesh.cellVertex = new Uint32Array(sampleCount);
}

// One vertex in every cell the surface passes through, at the mean of the crossings on the cell's edges; one quad around
// every lattice edge whose ends lie on different sides. colorScale is palette steps per unit of height.
export function build(mesh, field, colorScale) {
    const { sizeX, sizeY, sizeZ, cellSize, values } = field;
    const { vertices, colors, indices, cellVertex, indexCapacity } = mesh;
    const strideZ = sizeX * sizeY;
    const lastColor = PALETTE_SIZE - 1;
    let vertexCount = 0;
    let indexCount = 0;
    for (let z = 0; z + 1 < sizeZ; z += 1) {
        for (let y = 0; y + 1 < sizeY; y += 1) {
            let cell = (z * sizeY + y) * sizeX;
            for (let x = 0; x + 1 < sizeX; x += 1, cell += 1) {
                const value0 = values[cell];
                const value1 = values[cell + 1];
                const value2 = values[cell + sizeX];
                const value3 = values[cell + sizeX + 1];
                const value4 = values[cell + strideZ];
                const value5 = values[cell + strideZ + 1];
                const value6 = values[cell + strideZ + sizeX];
                const value7 = values[cell + strideZ + sizeX + 1];
                const mask = (value0 > 0 ? 1 : 0) | (value1 > 0 ? 2 : 0) | (value2 > 0 ? 4 : 0) | (value3 > 0 ? 8 : 0)
                    | (value4 > 0 ? 16 : 0) | (value5 > 0 ? 32 : 0) | (value6 > 0 ? 64 : 0) | (value7 > 0 ? 128 : 0);
                if (mask === 0 || mask === 255) {
                    cellVertex[cell] = NO_VERTEX;
                    continue;
                }
                const alongX = (mask ^ (mask >> 1)) & 0x55;
                const alongY = (mask ^ (mask >> 2)) & 0x33;
                const alongZ = (mask ^ (mask >> 4)) & 0x0f;
                let sumX = 0;
                let sumY = 0;
                let sumZ = 0;
                let crossings = 0;
                if ((alongX & 1) !== 0) { sumX += value0 / (value0 - value1); crossings += 1; }
                if ((alongX & 4) !== 0) { sumX += value2 / (value2 - value3); sumY += 1; crossings += 1; }
                if ((alongX & 16) !== 0) { sumX += value4 / (value4 - value5); sumZ += 1; crossings += 1; }
                if ((alongX & 64) !== 0) { sumX += value6 / (value6 - value7); sumY += 1; sumZ += 1; crossings += 1; }
                if ((alongY & 1) !== 0) { sumY += value0 / (value0 - value2); crossings += 1; }
                if ((alongY & 2) !== 0) { sumY += value1 / (value1 - value3); sumX += 1; crossings += 1; }
                if ((alongY & 16) !== 0) { sumY += value4 / (value4 - value6); sumZ += 1; crossings += 1; }
                if ((alongY & 32) !== 0) { sumY += value5 / (value5 - value7); sumX += 1; sumZ += 1; crossings += 1; }
                if ((alongZ & 1) !== 0) { sumZ += value0 / (value0 - value4); crossings += 1; }
                if ((alongZ & 2) !== 0) { sumZ += value1 / (value1 - value5); sumX += 1; crossings += 1; }
                if ((alongZ & 4) !== 0) { sumZ += value2 / (value2 - value6); sumY += 1; crossings += 1; }
                if ((alongZ & 8) !== 0) { sumZ += value3 / (value3 - value7); sumX += 1; sumY += 1; crossings += 1; }
                const share = 1 / crossings;
                const height = (y + sumY * share) * cellSize;
                vertices[vertexCount * 3] = (x + sumX * share) * cellSize;
                vertices[vertexCount * 3 + 1] = height;
                vertices[vertexCount * 3 + 2] = (z + sumZ * share) * cellSize;
                colors[vertexCount] = palette[Math.min(Math.max(height * colorScale, 0), lastColor) | 0];
                cellVertex[cell] = vertexCount;
                if (indexCount + 18 <= indexCapacity) {
                    const solid = (mask & 1) !== 0;
                    if ((alongX & 1) !== 0 && y > 0 && z > 0) {
                        const second = solid ? cellVertex[cell - strideZ] : cellVertex[cell - sizeX];
                        const fourth = solid ? cellVertex[cell - sizeX] : cellVertex[cell - strideZ];
                        const third = cellVertex[cell - sizeX - strideZ];
                        indices[indexCount] = vertexCount;
                        indices[indexCount + 1] = second;
                        indices[indexCount + 2] = third;
                        indices[indexCount + 3] = vertexCount;
                        indices[indexCount + 4] = third;
                        indices[indexCount + 5] = fourth;
                        indexCount += 6;
                    }
                    if ((alongY & 1) !== 0 && x > 0 && z > 0) {
                        const second = solid ? cellVertex[cell - 1] : cellVertex[cell - strideZ];
                        const fourth = solid ? cellVertex[cell - strideZ] : cellVertex[cell - 1];
                        const third = cellVertex[cell - 1 - strideZ];
                        indices[indexCount] = vertexCount;
                        indices[indexCount + 1] = second;
                        indices[indexCount + 2] = third;
                        indices[indexCount + 3] = vertexCount;
                        indices[indexCount + 4] = third;
                        indices[indexCount + 5] = fourth;
                        indexCount += 6;
                    }
                    if ((alongZ & 1) !== 0 && x > 0 && y > 0) {
                        const second = solid ? cellVertex[cell - sizeX] : cellVertex[cell - 1];
                        const fourth = solid ? cellVertex[cell - 1] : cellVertex[cell - sizeX];
                        const third = cellVertex[cell - 1 - sizeX];
                        indices[indexCount] = vertexCount;
                        indices[indexCount + 1] = second;
                        indices[indexCount + 2] = third;
                        indices[indexCount + 3] = vertexCount;
                        indices[indexCount + 4] = third;
                        indices[indexCount + 5] = fourth;
                        indexCount += 6;
                    }
                }
                vertexCount += 1;
            }
        }
    }
    mesh.vertexCount = vertexCount;
    mesh.indexCount = indexCount;
}
