// distance_constraints.js: the mirror of distance_constraints.bokki — Gauss-Seidel over the cloth's distance constraints in the order that
// lets WebAssembly solve four at a time (see distance_constraints.bokki); here the same order, one constraint at a time.

const SMALLEST = 1e-12;

function solvePair(positionX, positionY, positionZ, inverseMass, first, second, restLength, stiffness) {
    const differenceX = positionX[second] - positionX[first];
    const differenceY = positionY[second] - positionY[first];
    const differenceZ = positionZ[second] - positionZ[first];
    const length = Math.sqrt(differenceX * differenceX + differenceY * differenceY + differenceZ * differenceZ);
    const firstMass = inverseMass[first];
    const secondMass = inverseMass[second];
    const correction = stiffness * (length - restLength) / (Math.max(length, SMALLEST) * Math.max(firstMass + secondMass, SMALLEST));
    const firstScale = correction * firstMass;
    const secondScale = correction * secondMass;
    positionX[first] += differenceX * firstScale;
    positionY[first] += differenceY * firstScale;
    positionZ[first] += differenceZ * firstScale;
    positionX[second] -= differenceX * secondScale;
    positionY[second] -= differenceY * secondScale;
    positionZ[second] -= differenceZ * secondScale;
}

// The constraints (first + k, first + k + shift) for k = 0 … constraintCount - 1, in ascending k; shift is at least 4.
export function solveShifted(cloth, first, shift, constraintCount, restLength, stiffness) {
    const { positionX, positionY, positionZ, inverseMass } = cloth;
    const end = first + constraintCount;
    for (let index = first; index < end; index += 1) {
        const other = index + shift;
        const differenceX = positionX[other] - positionX[index];
        const differenceY = positionY[other] - positionY[index];
        const differenceZ = positionZ[other] - positionZ[index];
        const length = Math.sqrt(differenceX * differenceX + differenceY * differenceY + differenceZ * differenceZ);
        const firstMass = inverseMass[index];
        const secondMass = inverseMass[other];
        const correction = stiffness * (length - restLength) / (Math.max(length, SMALLEST) * Math.max(firstMass + secondMass, SMALLEST));
        const firstScale = correction * firstMass;
        const secondScale = correction * secondMass;
        positionX[index] += differenceX * firstScale;
        positionY[index] += differenceY * firstScale;
        positionZ[index] += differenceZ * firstScale;
        positionX[other] -= differenceX * secondScale;
        positionY[other] -= differenceY * secondScale;
        positionZ[other] -= differenceZ * secondScale;
    }
}

// The constraints between neighbors in a run of particles: first the pairs (0,1) (2,3) …, then the pairs (1,2) (3,4) ….
export function solveAdjacent(cloth, first, particleCount, restLength, stiffness) {
    const { positionX, positionY, positionZ, inverseMass } = cloth;
    const end = first + particleCount;
    for (let index = first; index + 1 < end; index += 2) {
        solvePair(positionX, positionY, positionZ, inverseMass, index, index + 1, restLength, stiffness);
    }
    for (let index = first + 1; index + 1 < end; index += 2) {
        solvePair(positionX, positionY, positionZ, inverseMass, index, index + 1, restLength, stiffness);
    }
}

// One color of the constraints across one particle: from base, groups of eight particles give the pairs (0,2) (1,3) (4,6) (5,7).
function solveSkipColor(positionX, positionY, positionZ, inverseMass, start, end, restLength, stiffness) {
    for (let base = start; base + 2 < end; base += 8) {
        solvePair(positionX, positionY, positionZ, inverseMass, base, base + 2, restLength, stiffness);
        if (base + 3 < end) {
            solvePair(positionX, positionY, positionZ, inverseMass, base + 1, base + 3, restLength, stiffness);
        }
        if (base + 6 < end) {
            solvePair(positionX, positionY, positionZ, inverseMass, base + 4, base + 6, restLength, stiffness);
        }
        if (base + 7 < end) {
            solvePair(positionX, positionY, positionZ, inverseMass, base + 5, base + 7, restLength, stiffness);
        }
    }
}

// The constraints between every particle of a run and the one two places on, in two colors: groups from 0, then groups from 2.
export function solveSkip(cloth, first, particleCount, restLength, stiffness) {
    const { positionX, positionY, positionZ, inverseMass } = cloth;
    const end = first + particleCount;
    solveSkipColor(positionX, positionY, positionZ, inverseMass, first, end, restLength, stiffness);
    solveSkipColor(positionX, positionY, positionZ, inverseMass, first + 2, end, restLength, stiffness);
}

// One Gauss-Seidel pass over every constraint: structural, shear, bend.
export function solveAll(cloth) {
    const { columns, rows, spacing } = cloth;
    const diagonal = spacing * Math.SQRT2;
    for (let row = 0; row < rows; row += 1) {
        solveAdjacent(cloth, row * columns, columns, spacing, cloth.structuralStiffness);
    }
    solveShifted(cloth, 0, columns, columns * (rows - 1), spacing, cloth.structuralStiffness);
    for (let row = 0; row + 1 < rows; row += 1) {
        solveShifted(cloth, row * columns, columns + 1, columns - 1, diagonal, cloth.shearStiffness);
        solveShifted(cloth, row * columns + 1, columns - 1, columns - 1, diagonal, cloth.shearStiffness);
    }
    for (let row = 0; row < rows; row += 1) {
        solveSkip(cloth, row * columns, columns, spacing * 2, cloth.bendStiffness);
    }
    solveShifted(cloth, 0, columns * 2, columns * (rows - 2), spacing * 2, cloth.bendStiffness);
}
