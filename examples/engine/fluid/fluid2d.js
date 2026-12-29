// fluid2d.js: the mirror of fluid2d.bokki — a 2D particle fluid solved as position-based density constraints; state in Float32Arrays.
import * as runs from './neighbor_runs.js';
import * as uniformGrid2 from '../../common/collections/uniform_grid2.js';
import * as densityConstraint2d from './density_constraint2d.js';
import * as integration2d from './integration2d.js';
import * as viscosity2d from './viscosity2d.js';

export const SORTED_PADDING = 4;
export const REST_SPACING = 0.5;

export class Fluid2 {
    constructor() {
        this.count = 0;
        this.capacity = 0;
        this.width = 1;
        this.height = 1;
        this.radius = 1;
        this.restDensity = 2.3;
        this.relaxation = 1;
        this.viscosity = 0.05;
        this.gravityX = 0;
        this.gravityY = -40;
        this.maximumSpeed = 60;
        this.wallMargin = 0.25;
        this.maximumCorrection = 0.1;
        this.iterations = 2;
        this.substeps = 2;
        this.pointerActive = 0;
        this.pointerX = 0;
        this.pointerY = 0;
        this.pointerVelocityX = 0;
        this.pointerVelocityY = 0;
        this.pointerRadius = 6;
        this.pointerStrength = 0.6;
        this.pairCount = 0;
        this.columns = 1;
        this.rows = 1;
        this.groups = new Uint32Array(0);
        this.grid = new uniformGrid2.UniformGrid2();
        this.positionX = new Float32Array(0);
        this.positionY = new Float32Array(0);
        this.velocityX = new Float32Array(0);
        this.velocityY = new Float32Array(0);
        this.sortedX = new Float32Array(0);
        this.sortedY = new Float32Array(0);
        this.sortedVelocityX = new Float32Array(0);
        this.sortedVelocityY = new Float32Array(0);
        this.lambdas = new Float32Array(0);
        this.deltaX = new Float32Array(0);
        this.deltaY = new Float32Array(0);
    }
}

// Gives the fluid its container and its buffers; the particles start at the origin with no velocity.
export function initialize(fluid, count, width, height) {
    const capacity = (count + 3) & ~3;
    fluid.count = count;
    fluid.capacity = capacity;
    fluid.width = Math.fround(width);
    fluid.height = Math.fround(height);
    fluid.columns = Math.ceil(fluid.width / fluid.radius);
    fluid.rows = Math.ceil(fluid.height / fluid.radius);
    fluid.pairCount = 0;
    fluid.positionX = new Float32Array(capacity);
    fluid.positionY = new Float32Array(capacity);
    fluid.velocityX = new Float32Array(capacity);
    fluid.velocityY = new Float32Array(capacity);
    const sortedLength = capacity + SORTED_PADDING;
    fluid.sortedX = new Float32Array(sortedLength);
    fluid.sortedY = new Float32Array(sortedLength);
    fluid.sortedVelocityX = new Float32Array(sortedLength);
    fluid.sortedVelocityY = new Float32Array(sortedLength);
    fluid.lambdas = new Float32Array(sortedLength);
    fluid.deltaX = new Float32Array(sortedLength);
    fluid.deltaY = new Float32Array(sortedLength);
    const cellCount = fluid.columns * fluid.rows;
    // Per-item cell indices are scratch during build. The runs reuse their storage.
    fluid.groups = new Uint32Array(Math.max(capacity, Math.min(capacity, cellCount) * runs.GROUP_WORDS));
    uniformGrid2.initialize(fluid.grid, 0, 0, fluid.radius, fluid.columns, fluid.rows,
        new Uint32Array(cellCount + 1), new Uint32Array(capacity), fluid.groups, capacity);
}

// Sorts the particles into the grid and copies their positions into cell order.
export function rebuildNeighbors(fluid) {
    uniformGrid2.build(fluid.grid, fluid.positionX, fluid.positionY, fluid.count);
    uniformGrid2.gather(fluid.grid, fluid.positionX, fluid.sortedX);
    uniformGrid2.gather(fluid.grid, fluid.positionY, fluid.sortedY);

    runs.build(fluid.groups, fluid.grid.cellStart, fluid.columns, fluid.rows);
}

function substep(fluid, deltaSeconds) {
    if (fluid.pointerActive !== 0) {
        integration2d.applyPointer(fluid);
    }
    integration2d.predict(fluid, deltaSeconds);
    rebuildNeighbors(fluid);
    for (let iteration = 0; iteration < fluid.iterations; iteration += 1) {
        densityConstraint2d.computeLambdas(fluid);
        densityConstraint2d.computeDeltas(fluid);
        densityConstraint2d.applyDeltas(fluid);
    }
    integration2d.finish(fluid, deltaSeconds);
    if (fluid.viscosity > 0) {
        viscosity2d.apply(fluid);
    }
}

// Advances the fluid by deltaSeconds in fluid.substeps equal parts.
export function step(fluid, deltaSeconds) {
    const substepSeconds = deltaSeconds / fluid.substeps;
    for (let index = 0; index < fluid.substeps; index += 1) {
        substep(fluid, substepSeconds);
    }
}
