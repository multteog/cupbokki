// mesh.js: the mirror of mesh.bokki — the cloth as an indexed triangle mesh: vertices from the particles, one color per quad from its stretch.
export const PALETTE_SIZE = 16;

function createPalette() {
    const stops = [[0xc2, 0x4a, 0x3a], [0xe0, 0x7a, 0x3c], [0xf2, 0xc1, 0x4e], [0xff, 0xf4, 0xc8]];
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

export function indexCount(cloth) {
    return (cloth.columns - 1) * (cloth.rows - 1) * 6;
}

// Two triangles per quad, both ending on the quad's second corner, whose color the renderer gives to the whole quad.
export function writeIndices(cloth, indices) {
    const { columns, rows } = cloth;
    let cursor = 0;
    for (let row = 0; row + 1 < rows; row += 1) {
        for (let column = 0; column + 1 < columns; column += 1) {
            const corner = row * columns + column;
            indices[cursor] = corner;
            indices[cursor + 1] = corner + columns;
            indices[cursor + 2] = corner + 1;
            indices[cursor + 3] = corner + columns;
            indices[cursor + 4] = corner + columns + 1;
            indices[cursor + 5] = corner + 1;
            cursor += 6;
        }
    }
}

// vertices: x y z per particle. colors: for the quad whose first corner is particle i, at element i + 1, from how far its two
// edges at that corner are stretched; stretchScale is palette steps per unit of relative stretch.
export function writeVertices(cloth, vertices, colors, stretchScale) {
    const { positionX, positionY, positionZ, columns, rows, count } = cloth;
    for (let index = 0; index < count; index += 1) {
        vertices[index * 3] = positionX[index];
        vertices[index * 3 + 1] = positionY[index];
        vertices[index * 3 + 2] = positionZ[index];
    }
    const inverseSpacingSquared = 1 / (cloth.spacing * cloth.spacing);
    const lastColor = PALETTE_SIZE - 1;
    for (let row = 0; row + 1 < rows; row += 1) {
        const rowEnd = row * columns + columns - 1;
        for (let index = row * columns; index < rowEnd; index += 1) {
            const x = positionX[index];
            const y = positionY[index];
            const z = positionZ[index];
            const alongX = positionX[index + 1] - x;
            const alongY = positionY[index + 1] - y;
            const alongZ = positionZ[index + 1] - z;
            const acrossX = positionX[index + columns] - x;
            const acrossY = positionY[index + columns] - y;
            const acrossZ = positionZ[index + columns] - z;
            const longest = Math.max(alongX * alongX + alongY * alongY + alongZ * alongZ, acrossX * acrossX + acrossY * acrossY + acrossZ * acrossZ);
            const stretch = Math.max(Math.sqrt(longest * inverseSpacingSquared) - 1, 0);
            colors[index + 1] = palette[Math.min(stretch * stretchScale, lastColor) | 0];
        }
    }
}
