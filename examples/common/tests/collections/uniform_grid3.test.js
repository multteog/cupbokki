// uniform_grid3.test.js: uniform_grid3.bokki against uniform_grid3.js bit for bit, and queries against a search over all points.
import { Inputs, instantiate, reserve } from "../support.js";
import * as uniformGrid3 from "../../collections/uniform_grid3.js";

const HEADER = 1 << 20;
const CAPACITY = 4000;
const COLUMNS = 13;
const ROWS = 9;
const LAYERS = 7;
const CELL_COUNT = COLUMNS * ROWS * LAYERS;
const CELL_START = HEADER + 64;
const CELL_ITEMS = CELL_START + (CELL_COUNT + 1) * 4;
const ITEM_CELL = CELL_ITEMS + CAPACITY * 4;
const POSITIONS_X = ITEM_CELL + CAPACITY * 4;
const POSITIONS_Y = POSITIONS_X + CAPACITY * 4;
const POSITIONS_Z = POSITIONS_Y + CAPACITY * 4;
const RESULTS = POSITIONS_Z + CAPACITY * 4;
const GATHERED = RESULTS + CAPACITY * 4;

export default function run(suite) {
    const wasm = instantiate("collections/uniform_grid3.bokki");
    reserve(wasm.memory, GATHERED + CAPACITY * 4);
    const buffer = wasm.memory.buffer;
    const inputs = new Inputs(16);
    const memoryX = new Float32Array(buffer, POSITIONS_X, CAPACITY);
    const memoryY = new Float32Array(buffer, POSITIONS_Y, CAPACITY);
    const memoryZ = new Float32Array(buffer, POSITIONS_Z, CAPACITY);
    const memoryResults = new Uint32Array(buffer, RESULTS, CAPACITY);
    const grid = new uniformGrid3.UniformGrid3();
    const results = new Uint32Array(CAPACITY);
    const gathered = new Float32Array(CAPACITY);
    // The grid spans x -5 … 21, y 0 … 18, z 3 … 17.
    uniformGrid3.initialize(grid, -5, 0, 3, 2, COLUMNS, ROWS, LAYERS, new Uint32Array(CELL_COUNT + 1), new Uint32Array(CAPACITY), new Uint32Array(CAPACITY), CAPACITY);
    wasm.initialize(HEADER, -5, 0, 3, 2, COLUMNS, ROWS, LAYERS, CELL_START, CELL_ITEMS, ITEM_CELL, CAPACITY);
    const header = new Uint32Array(buffer, HEADER, 13);
    suite.exactList(Array.from(header.subarray(4)), [COLUMNS, ROWS, LAYERS, CELL_COUNT, CAPACITY, 0, CELL_START, CELL_ITEMS, ITEM_CELL], "header layout");

    for (const count of [0, 1, 3, 4, 5, 1001, CAPACITY]) {
        inputs.fillReals(memoryX.subarray(0, count), -8, 24);
        inputs.fillReals(memoryY.subarray(0, count), -3, 21);
        inputs.fillReals(memoryZ.subarray(0, count), 0, 20);
        wasm.build(HEADER, POSITIONS_X, POSITIONS_Y, POSITIONS_Z, count);
        uniformGrid3.build(grid, memoryX, memoryY, memoryZ, count);
        suite.exactList(new Uint32Array(buffer, CELL_START, CELL_COUNT + 1), grid.cellStart, "cellStart");
        suite.exactList(new Uint32Array(buffer, CELL_ITEMS, count), grid.cellItems.subarray(0, count), "cellItems");
        suite.exactList(new Uint32Array(buffer, ITEM_CELL, count), grid.itemCell.subarray(0, count), "itemCell");

        let ordered = true;
        for (let cell = 0; cell < CELL_COUNT; cell += 1) {
            for (let slot = wasm.cellBegin(HEADER, cell); slot < wasm.cellEnd(HEADER, cell); slot += 1) {
                const item = wasm.cellItem(HEADER, slot);
                ordered = ordered && wasm.cellOf(HEADER, memoryX[item], memoryY[item], memoryZ[item]) === cell;
                ordered = ordered && (slot === wasm.cellBegin(HEADER, cell) || wasm.cellItem(HEADER, slot - 1) < item);
            }
        }
        suite.truthy(ordered, "every point is in its cell, ascending");

        for (let round = 0; round < 300; round += 1) {
            const x = inputs.real(-8, 24);
            const y = inputs.real(-3, 21);
            const z = inputs.real(0, 20);
            suite.exact(wasm.cellColumn(HEADER, x), uniformGrid3.cellColumn(grid, x), "cellColumn");
            suite.exact(wasm.cellRow(HEADER, y), uniformGrid3.cellRow(grid, y), "cellRow");
            suite.exact(wasm.cellLayer(HEADER, z), uniformGrid3.cellLayer(grid, z), "cellLayer");
            suite.exact(wasm.cellOf(HEADER, x, y, z), uniformGrid3.cellOf(grid, x, y, z), "cellOf");
            suite.exact(wasm.cellIndex(HEADER, 3, 2, 1), uniformGrid3.cellIndex(grid, 3, 2, 1), "cellIndex");
            const radius = inputs.real(0.1, 5);
            const found = wasm.querySphere(HEADER, x, y, z, radius, POSITIONS_X, POSITIONS_Y, POSITIONS_Z, RESULTS, CAPACITY);
            suite.exact(found, uniformGrid3.querySphere(grid, x, y, z, radius, memoryX, memoryY, memoryZ, results, CAPACITY), "querySphere count");
            suite.exactList(memoryResults.subarray(0, found), results.subarray(0, found), "querySphere results");
            const radiusSquared = Math.fround(radius * radius);
            const expected = [];
            for (let item = 0; item < count; item += 1) {
                const differenceX = Math.fround(memoryX[item] - x);
                const differenceY = Math.fround(memoryY[item] - y);
                const differenceZ = Math.fround(memoryZ[item] - z);
                const distanceSquared = Math.fround(Math.fround(Math.fround(differenceX * differenceX) + Math.fround(differenceY * differenceY)) + Math.fround(differenceZ * differenceZ));
                if (distanceSquared <= radiusSquared) {
                    expected.push(item);
                }
            }
            suite.exactList(Array.from(memoryResults.subarray(0, found)).sort((left, right) => left - right), expected, "querySphere against all points");

            const maximumX = Math.fround(x + radius);
            const maximumY = Math.fround(y + inputs.real(0, 5));
            const maximumZ = Math.fround(z + inputs.real(0, 5));
            const boxFound = wasm.queryBox(HEADER, x, y, z, maximumX, maximumY, maximumZ, POSITIONS_X, POSITIONS_Y, POSITIONS_Z, RESULTS, CAPACITY);
            suite.exact(boxFound, uniformGrid3.queryBox(grid, x, y, z, maximumX, maximumY, maximumZ, memoryX, memoryY, memoryZ, results, CAPACITY), "queryBox count");
            suite.exactList(memoryResults.subarray(0, boxFound), results.subarray(0, boxFound), "queryBox results");
            let boxExpected = 0;
            for (let item = 0; item < count; item += 1) {
                if (memoryX[item] >= x && memoryX[item] <= maximumX && memoryY[item] >= y && memoryY[item] <= maximumY
                    && memoryZ[item] >= z && memoryZ[item] <= maximumZ) {
                    boxExpected += 1;
                }
            }
            suite.exact(boxFound, boxExpected, "queryBox against all points");
        }
        wasm.gather(HEADER, POSITIONS_Z, GATHERED);
        uniformGrid3.gather(grid, memoryZ, gathered);
        suite.exactList(new Float32Array(buffer, GATHERED, count), gathered.subarray(0, count), "gather");
    }
}
