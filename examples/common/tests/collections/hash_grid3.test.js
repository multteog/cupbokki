// hash_grid3.test.js: hash_grid3.bokki against hash_grid3.js bit for bit, and queries against a search over all points.
import { Inputs, instantiate, reserve } from "../support.js";
import * as hashGrid3 from "../../collections/hash_grid3.js";

const HEADER = 1 << 20;
const CAPACITY = 4000;
const TABLE_SIZE = 512;
const CELL_START = HEADER + 64;
const CELL_ITEMS = CELL_START + (TABLE_SIZE + 1) * 4;
const ITEM_CELL = CELL_ITEMS + CAPACITY * 4;
const POSITIONS_X = ITEM_CELL + CAPACITY * 4;
const POSITIONS_Y = POSITIONS_X + CAPACITY * 4;
const POSITIONS_Z = POSITIONS_Y + CAPACITY * 4;
const RESULTS = POSITIONS_Z + CAPACITY * 4;
const GATHERED = RESULTS + CAPACITY * 4;

export default function run(suite) {
    const wasm = instantiate("collections/hash_grid3.bokki");
    reserve(wasm.memory, GATHERED + CAPACITY * 4);
    const buffer = wasm.memory.buffer;
    const inputs = new Inputs(18);
    const memoryX = new Float32Array(buffer, POSITIONS_X, CAPACITY);
    const memoryY = new Float32Array(buffer, POSITIONS_Y, CAPACITY);
    const memoryZ = new Float32Array(buffer, POSITIONS_Z, CAPACITY);
    const memoryResults = new Uint32Array(buffer, RESULTS, CAPACITY);
    const grid = new hashGrid3.HashGrid3();
    const results = new Uint32Array(CAPACITY);
    const gathered = new Float32Array(CAPACITY);
    hashGrid3.initialize(grid, 2, TABLE_SIZE, new Uint32Array(TABLE_SIZE + 1), new Uint32Array(CAPACITY), new Uint32Array(CAPACITY), CAPACITY);
    wasm.initialize(HEADER, 2, TABLE_SIZE, CELL_START, CELL_ITEMS, ITEM_CELL, CAPACITY);
    const header = new Uint32Array(buffer, HEADER, 7);
    suite.exactList(Array.from(header.subarray(1)), [TABLE_SIZE - 1, CAPACITY, 0, CELL_START, CELL_ITEMS, ITEM_CELL], "header layout");

    for (const count of [0, 1, 3, 4, 5, 1001, CAPACITY]) {
        inputs.fillReals(memoryX.subarray(0, count), -15, 15);
        inputs.fillReals(memoryY.subarray(0, count), -10, 20);
        inputs.fillReals(memoryZ.subarray(0, count), -25, 5);
        wasm.build(HEADER, POSITIONS_X, POSITIONS_Y, POSITIONS_Z, count);
        hashGrid3.build(grid, memoryX, memoryY, memoryZ, count);
        suite.exactList(new Uint32Array(buffer, CELL_START, TABLE_SIZE + 1), grid.cellStart, "cellStart");
        suite.exactList(new Uint32Array(buffer, CELL_ITEMS, count), grid.cellItems.subarray(0, count), "cellItems");
        suite.exactList(new Uint32Array(buffer, ITEM_CELL, count), grid.itemCell.subarray(0, count), "itemCell");

        let ordered = true;
        for (let bucket = 0; bucket < TABLE_SIZE; bucket += 1) {
            for (let slot = wasm.bucketBegin(HEADER, bucket); slot < wasm.bucketEnd(HEADER, bucket); slot += 1) {
                const item = wasm.cellItem(HEADER, slot);
                const itemBucket = wasm.bucketOf(HEADER, wasm.cellCoordinate(HEADER, memoryX[item]),
                    wasm.cellCoordinate(HEADER, memoryY[item]), wasm.cellCoordinate(HEADER, memoryZ[item]));
                ordered = ordered && itemBucket === bucket;
                ordered = ordered && (slot === wasm.bucketBegin(HEADER, bucket) || wasm.cellItem(HEADER, slot - 1) < item);
            }
        }
        suite.truthy(ordered, "every point is in its bucket, ascending");

        for (let round = 0; round < 300; round += 1) {
            const x = inputs.real(-15, 15);
            const y = inputs.real(-10, 20);
            const z = inputs.real(-25, 5);
            const cellX = wasm.cellCoordinate(HEADER, x);
            const cellY = wasm.cellCoordinate(HEADER, y);
            const cellZ = wasm.cellCoordinate(HEADER, z);
            suite.exact(cellZ, hashGrid3.cellCoordinate(grid, z), "cellCoordinate");
            suite.exact(wasm.bucketOf(HEADER, cellX, cellY, cellZ), hashGrid3.bucketOf(grid, cellX, cellY, cellZ), "bucketOf");
            const radius = inputs.real(0.1, 5);
            const found = wasm.querySphere(HEADER, x, y, z, radius, POSITIONS_X, POSITIONS_Y, POSITIONS_Z, RESULTS, CAPACITY);
            suite.exact(found, hashGrid3.querySphere(grid, x, y, z, radius, memoryX, memoryY, memoryZ, results, CAPACITY), "querySphere count");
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
            suite.exact(boxFound, hashGrid3.queryBox(grid, x, y, z, maximumX, maximumY, maximumZ, memoryX, memoryY, memoryZ, results, CAPACITY), "queryBox count");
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
        hashGrid3.gather(grid, memoryZ, gathered);
        suite.exactList(new Float32Array(buffer, GATHERED, count), gathered.subarray(0, count), "gather");
    }
}
