// scalar_field.js: the mirror of scalar_field.bokki — a box of density samples filled with fractal noise; positive is solid.
import * as noise3d from './noise3d.js';

export const EMPTY = -1;

export class ScalarField {
    constructor() {
        this.sizeX = 0;
        this.sizeY = 0;
        this.sizeZ = 0;
        this.cellSize = 1;
        this.values = new Float32Array(0);
    }
}

export class FractalParameters {
    constructor() {
        this.frequency = 0.1;
        this.octaves = 4;
        this.lacunarity = 2;
        this.gain = 0.5;
        this.threshold = 0;
        this.verticalFalloff = 0.1;
        this.offsetX = 0;
        this.offsetY = 0;
        this.offsetZ = 0;
        this.seed = 1;
    }
}

// Fills every sample and returns the number of noise evaluations.
export function fillFractal(field, parameters) {
    const { sizeX, sizeY, sizeZ, cellSize, values } = field;
    const { octaves, lacunarity, gain, threshold, verticalFalloff, offsetX, offsetY, offsetZ, seed } = parameters;
    const middle = (sizeY - 1) * cellSize * 0.5;
    let evaluations = 0;
    for (let z = 0; z < sizeZ; z += 1) {
        const worldZ = z * cellSize + offsetZ;
        for (let y = 0; y < sizeY; y += 1) {
            const row = (z * sizeY + y) * sizeX;
            if (z === 0 || z + 1 === sizeZ || y + 1 === sizeY) {
                values.fill(EMPTY, row, row + sizeX);
            } else {
                const height = y * cellSize;
                values.fill(-threshold - (height - middle) * verticalFalloff, row, row + sizeX);
                const worldY = height + offsetY;
                let frequency = parameters.frequency;
                let amplitude = 1;
                for (let octave = 0; octave < octaves; octave += 1) {
                    noise3d.addRow(values, row, sizeX, offsetX * frequency, cellSize * frequency, worldY * frequency,
                        worldZ * frequency, amplitude, (seed + octave) | 0);
                    frequency *= lacunarity;
                    amplitude *= gain;
                }
                values[row] = EMPTY;
                values[row + sizeX - 1] = EMPTY;
                evaluations += sizeX * octaves;
            }
        }
    }
    return evaluations;
}
