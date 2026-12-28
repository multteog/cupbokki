// uniform_grid2.test.js: uniform_grid2.bokki against uniform_grid2.js bit for bit, and queries against a search over all points.
import { Inputs, instantiate, reserve } from "../support.js";
import * as uniformGrid2 from "../../collections/uniform_grid2.js";

const HEADER = 1 << 20;
const CAPACITY = 5000;
const COLUMNS = 37;
const ROWS = 23;
const CELL_COUNT = COLUMNS * ROWS;
const CELL_START = HEADER + 64;
const CELL_ITEMS = CELL_START + (CELL_COUNT + 1) * 4;
const ITEM_CELL = CELL_ITEMS + CAPACITY * 4;
const POSITIONS_X = ITEM_CELL + CAPACITY * 4;
const POSITIONS_Y = POSITIONS_X + CAPACITY * 4;
const RESULTS = POSITIONS_Y + CAPACITY * 4;
const GATHERED = RESULTS + CAPACITY * 4;

export default function run(suite) {
    const wasm = instantiate("collections/uniform_grid2.bokki");
    reserve(wasm.memory, GATHERED + CAPACITY * 4);
    const buffer = wasm.memory.buffer;
    const inputs = new Inputs(15);
    const memoryX = new Float32Array(buffer, POSITIONS_X, CAPACITY);
    const memoryY = new Float32Array(buffer, POSITIONS_Y, CAPACITY);
    const memoryResults = new Uint32Array(buffer, RESULTS, CAPACITY);
    const grid = new uniformGrid2.UniformGrid2();
    const results = new Uint32Array(CAPACITY);
    const gathered = new Float32Array(CAPACITY);
    uniformGrid2.initialize(grid, -10, 5, 1.5, COLUMNS, ROWS, new Uint32Array(CELL_COUNT + 1), new Uint32Array(CAPACITY), new Uint32Array(CAPACITY), CAPACITY);
    wasm.initialize(HEADER, -10, 5, 1.5, COLUMNS, ROWS, CELL_START, CELL_ITEMS, ITEM_CELL, CAPACITY);
    const header = new Uint32Array(buffer, HEADER, 11);
    suite.exactList(Array.from(header.subarray(3)), [COLUMNS, ROWS, CELL_COUNT, CAPACITY, 0, CELL_START, CELL_ITEMS, ITEM_CELL], "header layout");
    suite.exact(new Float32Array(buffer, HEADER, 3)[2], grid.inverseCellSize, "inverseCellSize");

    for (const count of [0, 1, 3, 4, 5, 1001, CAPACITY]) {
        // Some points lie outside the grid, which spans x -10 … 45.5 and y 5 … 39.5.
        inputs.fillReals(memoryX.subarray(0, count), -14, 50);
        inputs.fillReals(memoryY.subarray(0, count), 0, 44);
        wasm.build(HEADER, POSITIONS_X, POSITIONS_Y, count);
        uniformGrid2.build(grid, memoryX, memoryY, count);
        suite.exactList(new Uint32Array(buffer, CELL_START, CELL_COUNT + 1), grid.cellStart, "cellStart");
        suite.exactList(new Uint32Array(buffer, CELL_ITEMS, count), grid.cellItems.subarray(0, count), "cellItems");
        suite.exactList(new Uint32Array(buffer, ITEM_CELL, count), grid.itemCell.subarray(0, count), "itemCell");
        suite.exact(header[7], count, "itemCount");

        let ordered = true;
        for (let cell = 0; cell < CELL_COUNT; cell += 1) {
            for (let slot = wasm.cellBegin(HEADER, cell); slot < wasm.cellEnd(HEADER, cell); slot += 1) {
                const item = wasm.cellItem(HEADER, slot);
                ordered = ordered && wasm.cellOf(HEADER, memoryX[item], memoryY[item]) === cell;
                ordered = ordered && (slot === wasm.cellBegin(HEADER, cell) || wasm.cellItem(HEADER, slot - 1) < item);
            }
        }
        suite.truthy(ordered, "every point is in its cell, ascending");

        for (let round = 0; round < 300; round += 1) {
            const x = inputs.real(-14, 50);
            const y = inputs.real(0, 44);
            suite.exact(wasm.cellColumn(HEADER, x), uniformGrid2.cellColumn(grid, x), "cellColumn");
            suite.exact(wasm.cellRow(HEADER, y), uniformGrid2.cellRow(grid, y), "cellRow");
            suite.exact(wasm.cellOf(HEADER, x, y), uniformGrid2.cellOf(grid, x, y), "cellOf");
            if (x < -10 || x > 45.5 || y < 5 || y > 39.5) {
                continue;
            }
            const radius = inputs.real(0.1, 6);
            const found = wasm.queryCircle(HEADER, x, y, radius, POSITIONS_X, POSITIONS_Y, RESULTS, CAPACITY);
            suite.exact(found, uniformGrid2.queryCircle(grid, x, y, radius, memoryX, memoryY, results, CAPACITY), "queryCircle count");
            suite.exactList(memoryResults.subarray(0, found), results.subarray(0, found), "queryCircle results");
            const radiusSquared = Math.fround(radius * radius);
            const expected = [];
            for (let item = 0; item < count; item += 1) {
                const differenceX = Math.fround(memoryX[item] - x);
                const differenceY = Math.fround(memoryY[item] - y);
                const inside = memoryX[item] >= -10 && memoryX[item] <= 45.5 && memoryY[item] >= 5 && memoryY[item] <= 39.5;
                if (inside && Math.fround(Math.fround(differenceX * differenceX) + Math.fround(differenceY * differenceY)) <= radiusSquared) {
                    expected.push(item);
                }
            }
            const insideFound = Array.from(memoryResults.subarray(0, found)).filter((item) =>
                memoryX[item] >= -10 && memoryX[item] <= 45.5 && memoryY[item] >= 5 && memoryY[item] <= 39.5);
            suite.exactList(insideFound.sort((left, right) => left - right), expected, "queryCircle against all points");

            const limited = wasm.queryCircle(HEADER, x, y, radius, POSITIONS_X, POSITIONS_Y, RESULTS, 3);
            suite.exact(limited, Math.min(found, 3), "queryCircle limit");

            const maximumX = Math.fround(x + radius);
            const maximumY = Math.fround(y + inputs.real(0, 5));
            const boxFound = wasm.queryBox(HEADER, x, y, maximumX, maximumY, POSITIONS_X, POSITIONS_Y, RESULTS, CAPACITY);
            suite.exact(boxFound, uniformGrid2.queryBox(grid, x, y, maximumX, maximumY, memoryX, memoryY, results, CAPACITY), "queryBox count");
            suite.exactList(memoryResults.subarray(0, boxFound), results.subarray(0, boxFound), "queryBox results");
            let boxExpected = 0;
            for (let item = 0; item < count; item += 1) {
                if (memoryX[item] >= x && memoryX[item] <= maximumX && memoryY[item] >= y && memoryY[item] <= maximumY) {
                    boxExpected += 1;
                }
            }
            suite.exact(boxFound, boxExpected, "queryBox against all points");
        }
        wasm.gather(HEADER, POSITIONS_X, GATHERED);
        uniformGrid2.gather(grid, memoryX, gathered);
        suite.exactList(new Float32Array(buffer, GATHERED, count), gathered.subarray(0, count), "gather");
    }
}
