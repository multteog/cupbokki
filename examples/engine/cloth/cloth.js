// cloth.js: the mirror of cloth.bokki — a rectangular cloth of particles with Verlet integration and distance constraints; state in Float32Arrays.
import * as collision from './collision.js';
import * as distanceConstraints from './distance_constraints.js';
import * as integration from './integration.js';
import * as wind from './wind.js';

export const MAXIMUM_SPHERES = 4;
export const PADDING = 4;

export class Cloth {
    constructor() {
        this.columns = 0;
        this.rows = 0;
        this.count = 0;
        this.capacity = 0;
        this.spacing = 1;
        this.structuralStiffness = 1;
        this.shearStiffness = 0.8;
        this.bendStiffness = 0.25;
        this.substeps = 8;
        this.iterations = 1;
        this.damping = 0.998;
        this.gravity = -9.8;
        this.windX = 0;
        this.windY = 0;
        this.windZ = 0;
        this.groundHeight = 0.03;
        this.groundGrip = 0.5;
        this.sphereGrip = 0.2;
        this.sphereCount = 0;
        this.sphereX = new Float32Array(MAXIMUM_SPHERES);
        this.sphereY = new Float32Array(MAXIMUM_SPHERES);
        this.sphereZ = new Float32Array(MAXIMUM_SPHERES);
        this.sphereRadius = new Float32Array(MAXIMUM_SPHERES);
        this.positionX = new Float32Array(0);
        this.positionY = new Float32Array(0);
        this.positionZ = new Float32Array(0);
        this.previousX = new Float32Array(0);
        this.previousY = new Float32Array(0);
        this.previousZ = new Float32Array(0);
        this.inverseMass = new Float32Array(0);
        this.accelerationX = new Float32Array(0);
        this.accelerationY = new Float32Array(0);
        this.accelerationZ = new Float32Array(0);
    }
}

// Lays the cloth out flat at height originY: particle (row, column) at (originX + column * spacing, originY, originZ + row * spacing).
export function initialize(cloth, columns, rows, spacing, originX, originY, originZ) {
    const count = columns * rows;
    const capacity = ((count + 3) & ~3) + PADDING;
    cloth.columns = columns;
    cloth.rows = rows;
    cloth.count = count;
    cloth.capacity = capacity;
    cloth.spacing = Math.fround(spacing);
    cloth.sphereCount = 0;
    cloth.positionX = new Float32Array(capacity);
    cloth.positionY = new Float32Array(capacity);
    cloth.positionZ = new Float32Array(capacity);
    cloth.previousX = new Float32Array(capacity);
    cloth.previousY = new Float32Array(capacity);
    cloth.previousZ = new Float32Array(capacity);
    cloth.inverseMass = new Float32Array(capacity);
    cloth.accelerationX = new Float32Array(capacity);
    cloth.accelerationY = new Float32Array(capacity);
    cloth.accelerationZ = new Float32Array(capacity);
    for (let row = 0; row < rows; row += 1) {
        for (let column = 0; column < columns; column += 1) {
            const index = row * columns + column;
            cloth.positionX[index] = originX + Math.fround(column * cloth.spacing);
            cloth.positionY[index] = originY;
            cloth.positionZ[index] = originZ + Math.fround(row * cloth.spacing);
            cloth.inverseMass[index] = 1;
        }
    }
    cloth.previousX.set(cloth.positionX);
    cloth.previousY.set(cloth.positionY);
    cloth.previousZ.set(cloth.positionZ);
}

// A particle with inverse mass 0 stays where it is.
export function setInverseMass(cloth, row, column, inverseMass) {
    cloth.inverseMass[row * cloth.columns + column] = inverseMass;
}

export function setSphere(cloth, sphere, centerX, centerY, centerZ, radius) {
    cloth.sphereX[sphere] = centerX;
    cloth.sphereY[sphere] = centerY;
    cloth.sphereZ[sphere] = centerZ;
    cloth.sphereRadius[sphere] = radius;
}

// Structural, shear and bend constraints of the whole cloth.
export function constraintCount(cloth) {
    const { columns, rows } = cloth;
    const structural = (columns - 1) * rows + columns * (rows - 1);
    const shear = 2 * (columns - 1) * (rows - 1);
    const bend = (columns - 2) * rows + columns * (rows - 2);
    return structural + shear + bend;
}

// Advances the cloth by deltaSeconds in cloth.substeps equal parts; the wind force is taken once, from the shape at the start.
export function step(cloth, deltaSeconds) {
    const substepSeconds = deltaSeconds / cloth.substeps;
    wind.computeAccelerations(cloth);
    for (let substep = 0; substep < cloth.substeps; substep += 1) {
        integration.integrate(cloth, substepSeconds);
        for (let iteration = 0; iteration < cloth.iterations; iteration += 1) {
            distanceConstraints.solveAll(cloth);
            collision.collideSpheres(cloth);
            collision.collideGround(cloth);
        }
    }
}
