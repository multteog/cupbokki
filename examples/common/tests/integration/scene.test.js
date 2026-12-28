// scene.test.js: the miniature example of scene.harness.bokki and its JavaScript twin, stepped side by side and compared
// bit for bit, including a switch of backend in the middle. This is the pattern every example follows.
import { instantiate } from "../support.js";
import * as arena from "../../memory/arena.js";
import * as random from "../../random/random.js";
import * as uniformGrid2 from "../../collections/uniform_grid2.js";
import * as vector2 from "../../math/vector2.js";
import * as simd from "../../math/simd.js";

const fround = Math.fround;
const POSITION_X = 0;
const POSITION_Y = 1;
const VELOCITY_X = 2;
const VELOCITY_Y = 3;
const STATE_BUFFERS = [POSITION_X, POSITION_Y, VELOCITY_X, VELOCITY_Y];

const WORLD_SIZE = 32;
const CELL_SIZE = 1;
const CELLS_PER_SIDE = 32;
const REACH = fround(0.75);
const STIFFNESS = 40;
const NEIGHBOR_LIMIT = 64;

// The JavaScript backend: the same state in the same layout, in views of one arena.
class Scene {
    constructor(count, seedValue) {
        const storage = arena.createArena(count * 4 * 8 + CELLS_PER_SIDE * CELLS_PER_SIDE * 4 + 4096);
        this.storage = storage;
        this.particleCount = count;
        this.positionX = arena.allocateFloats(storage, count);
        this.positionY = arena.allocateFloats(storage, count);
        this.velocityX = arena.allocateFloats(storage, count);
        this.velocityY = arena.allocateFloats(storage, count);
        this.accelerationX = arena.allocateFloats(storage, count);
        this.accelerationY = arena.allocateFloats(storage, count);
        this.neighbors = arena.allocateUnsigned(storage, NEIGHBOR_LIMIT);
        this.grid = new uniformGrid2.UniformGrid2();
        const cellCount = CELLS_PER_SIDE * CELLS_PER_SIDE;
        uniformGrid2.initialize(this.grid, 0, 0, CELL_SIZE, CELLS_PER_SIDE, CELLS_PER_SIDE,
            arena.allocateUnsigned(storage, cellCount + 1), arena.allocateUnsigned(storage, count), arena.allocateUnsigned(storage, count), count);
        arena.register(storage, POSITION_X, this.positionX);
        arena.register(storage, POSITION_Y, this.positionY);
        arena.register(storage, VELOCITY_X, this.velocityX);
        arena.register(storage, VELOCITY_Y, this.velocityY);
        this.scratch = new Float32Array(2);

        const generator = random.createGenerator(seedValue);
        for (let index = 0; index < count; index += 1) {
            this.positionX[index] = random.range(generator, 0, WORLD_SIZE);
            this.positionY[index] = random.range(generator, 0, WORLD_SIZE);
            random.direction2(this.scratch, 0, generator);
            this.velocityX[index] = this.scratch[0] * 2;
            this.velocityY[index] = this.scratch[1] * 2;
        }
    }

    step(timeStep) {
        const { positionX, positionY, neighbors, grid, particleCount } = this;
        uniformGrid2.build(grid, positionX, positionY, particleCount);
        for (let index = 0; index < particleCount; index += 1) {
            const placeX = positionX[index];
            const placeY = positionY[index];
            let pushX = 0;
            let pushY = 0;
            const found = uniformGrid2.queryCircle(grid, placeX, placeY, REACH, positionX, positionY, neighbors, NEIGHBOR_LIMIT);
            for (let slot = 0; slot < found; slot += 1) {
                const other = neighbors[slot];
                if (other !== index) {
                    const apartX = fround(placeX - positionX[other]);
                    const apartY = fround(placeY - positionY[other]);
                    const gap = vector2.length(apartX, apartY);
                    if (gap > 0) {
                        const factor = fround(fround(STIFFNESS * fround(REACH - gap)) / gap);
                        pushX = fround(pushX + fround(apartX * factor));
                        pushY = fround(pushY + fround(apartY * factor));
                    }
                }
            }
            this.accelerationX[index] = pushX;
            this.accelerationY[index] = pushY;
        }
        simd.integrate(positionX, this.velocityX, this.accelerationX, timeStep, particleCount);
        simd.integrate(positionY, this.velocityY, this.accelerationY, timeStep, particleCount);
        bounce(positionX, this.velocityX, particleCount);
        bounce(positionY, this.velocityY, particleCount);
    }
}

function bounce(positions, velocities, count) {
    for (let index = 0; index < count; index += 1) {
        const position = positions[index];
        if (position < 0) {
            positions[index] = -position;
            velocities[index] = -velocities[index];
        } else if (position > WORLD_SIZE) {
            positions[index] = WORLD_SIZE - fround(position - WORLD_SIZE);
            velocities[index] = -velocities[index];
        }
    }
}

export default function run(suite) {
    const COUNT = 3000;
    const TIME_STEP = fround(1 / 120);
    const wasm = instantiate("tests/integration/scene.harness.bokki");
    wasm.initialize(COUNT, 42);
    // Views are made after initialize, which is the only place where the memory grows.
    const wasmViews = STATE_BUFFERS.map((identifier) => arena.wasmBuffer(wasm, identifier, Float32Array));
    const scene = new Scene(COUNT, 42);
    const mirrorViews = STATE_BUFFERS.map((identifier) => arena.buffer(scene.storage, identifier));

    const compare = (label) => {
        for (const identifier of STATE_BUFFERS) {
            suite.exactList(wasmViews[identifier], mirrorViews[identifier], `${label}, buffer ${identifier}`);
        }
    };
    compare("after initialize");
    for (let round = 0; round < 40; round += 1) {
        wasm.step(TIME_STEP);
        scene.step(TIME_STEP);
    }
    compare("after 40 steps in both");

    // A switch of backend: WebAssembly runs alone, its state is copied to JavaScript, JavaScript carries on alone,
    // and the result equals WebAssembly having run the whole way.
    for (let round = 0; round < 10; round += 1) {
        wasm.step(TIME_STEP);
    }
    arena.copyBuffers(mirrorViews, wasmViews, STATE_BUFFERS);
    for (let round = 0; round < 10; round += 1) {
        wasm.step(TIME_STEP);
        scene.step(TIME_STEP);
    }
    compare("after a switch of backend");

    let moved = 0;
    for (let index = 0; index < COUNT; index += 1) {
        const x = wasmViews[POSITION_X][index];
        const y = wasmViews[POSITION_Y][index];
        if (x >= 0 && x <= WORLD_SIZE && y >= 0 && y <= WORLD_SIZE) {
            moved += 1;
        }
    }
    suite.exact(moved, COUNT, "every particle stays inside the world");
}
