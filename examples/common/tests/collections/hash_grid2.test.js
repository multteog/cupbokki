// hash_grid2.test.js: hash_grid2.bokki against hash_grid2.js bit for bit, and queries against a search over all points.
import { Inputs, instantiate, reserve } from "../support.js";
import * as hashGrid2 from "../../collections/hash_grid2.js";

const HEADER = 1 << 20;
const CAPACITY = 5000;
const TABLE_SIZE = 1024;
const CELL_START = HEADER + 64;
const CELL_ITEMS = CELL_START + (TABLE_SIZE + 1) * 4;
const ITEM_CELL = CELL_ITEMS + CAPACITY * 4;
const POSITIONS_X = ITEM_CELL + CAPACITY * 4;
const POSITIONS_Y = POSITIONS_X + CAPACITY * 4;
const RESULTS = POSITIONS_Y + CAPACITY * 4;
const GATHERED = RESULTS + CAPACITY * 4;

export default function run(suite) {
    const wasm = instantiate("collections/hash_grid2.bokki");
    reserve(wasm.memory, GATHERED + CAPACITY * 4);
    const buffer = wasm.memory.buffer;
    const inputs = new Inputs(17);
    const memoryX = new Float32Array(buffer, POSITIONS_X, CAPACITY);
    const memoryY = new Float32Array(buffer, POSITIONS_Y, CAPACITY);
    const memoryResults = new Uint32Array(buffer, RESULTS, CAPACITY);
    const grid = new hashGrid2.HashGrid2();
    const results = new Uint32Array(CAPACITY);
    const gathered = new Float32Array(CAPACITY);
    hashGrid2.initialize(grid, 1.5, TABLE_SIZE, new Uint32Array(TABLE_SIZE + 1), new Uint32Array(CAPACITY), new Uint32Array(CAPACITY), CAPACITY);
    wasm.initialize(HEADER, 1.5, TABLE_SIZE, CELL_START, CELL_ITEMS, ITEM_CELL, CAPACITY);
    const header = new Uint32Array(buffer, HEADER, 7);
    suite.exactList(Array.from(header.subarray(1)), [TABLE_SIZE - 1, CAPACITY, 0, CELL_START, CELL_ITEMS, ITEM_CELL], "header layout");

    for (const count of [0, 1, 3, 4, 5, 1001, CAPACITY]) {
        inputs.fillReals(memoryX.subarray(0, count), -60, 60);
        inputs.fillReals(memoryY.subarray(0, count), -40, 90);
        wasm.build(HEADER, POSITIONS_X, POSITIONS_Y, count);
        hashGrid2.build(grid, memoryX, memoryY, count);
        suite.exactList(new Uint32Array(buffer, CELL_START, TABLE_SIZE + 1), grid.cellStart, "cellStart");
        suite.exactList(new Uint32Array(buffer, CELL_ITEMS, count), grid.cellItems.subarray(0, count), "cellItems");
        suite.exactList(new Uint32Array(buffer, ITEM_CELL, count), grid.itemCell.subarray(0, count), "itemCell");

        let ordered = true;
        for (let bucket = 0; bucket < TABLE_SIZE; bucket += 1) {
            for (let slot = wasm.bucketBegin(HEADER, bucket); slot < wasm.bucketEnd(HEADER, bucket); slot += 1) {
                const item = wasm.cellItem(HEADER, slot);
                const itemBucket = wasm.bucketOf(HEADER, wasm.cellCoordinate(HEADER, memoryX[item]), wasm.cellCoordinate(HEADER, memoryY[item]));
                ordered = ordered && itemBucket === bucket;
                ordered = ordered && (slot === wasm.bucketBegin(HEADER, bucket) || wasm.cellItem(HEADER, slot - 1) < item);
            }
        }
        suite.truthy(ordered, "every point is in its bucket, ascending");

        for (let round = 0; round < 300; round += 1) {
            const x = inputs.real(-60, 60);
            const y = inputs.real(-40, 90);
            const cellX = wasm.cellCoordinate(HEADER, x);
            const cellY = wasm.cellCoordinate(HEADER, y);
            suite.exact(cellX, hashGrid2.cellCoordinate(grid, x), "cellCoordinate");
            suite.exact(cellX, Math.floor(Math.fround(x * grid.inverseCellSize)), "cellCoordinate reference");
            suite.exact(wasm.bucketOf(HEADER, cellX, cellY), hashGrid2.bucketOf(grid, cellX, cellY), "bucketOf");
            const radius = inputs.real(0.1, 6);
            const found = wasm.queryCircle(HEADER, x, y, radius, POSITIONS_X, POSITIONS_Y, RESULTS, CAPACITY);
            suite.exact(found, hashGrid2.queryCircle(grid, x, y, radius, memoryX, memoryY, results, CAPACITY), "queryCircle count");
            suite.exactList(memoryResults.subarray(0, found), results.subarray(0, found), "queryCircle results");
            const radiusSquared = Math.fround(radius * radius);
            const expected = [];
            for (let item = 0; item < count; item += 1) {
                const differenceX = Math.fround(memoryX[item] - x);
                const differenceY = Math.fround(memoryY[item] - y);
                if (Math.fround(Math.fround(differenceX * differenceX) + Math.fround(differenceY * differenceY)) <= radiusSquared) {
                    expected.push(item);
                }
            }
            suite.exactList(Array.from(memoryResults.subarray(0, found)).sort((left, right) => left - right), expected, "queryCircle against all points");
            suite.exact(wasm.queryCircle(HEADER, x, y, radius, POSITIONS_X, POSITIONS_Y, RESULTS, 3), Math.min(found, 3), "queryCircle limit");

            const maximumX = Math.fround(x + radius);
            const maximumY = Math.fround(y + inputs.real(0, 5));
            const boxFound = wasm.queryBox(HEADER, x, y, maximumX, maximumY, POSITIONS_X, POSITIONS_Y, RESULTS, CAPACITY);
            suite.exact(boxFound, hashGrid2.queryBox(grid, x, y, maximumX, maximumY, memoryX, memoryY, results, CAPACITY), "queryBox count");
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
        hashGrid2.gather(grid, memoryX, gathered);
        suite.exactList(new Float32Array(buffer, GATHERED, count), gathered.subarray(0, count), "gather");
    }
}
