// random.test.js: the same sequence from random.bokki and random.js, and rough checks that the numbers are spread evenly.
import { asList, instantiate, reserve } from "../support.js";
import * as random from "../../random/random.js";

const STATE = 1024;
const BUFFER = 4096;
const COUNT = 20000;

export default function run(suite) {
    const wasm = instantiate("random/random.bokki");
    reserve(wasm.memory, BUFFER + COUNT * 4);
    const wasmState = new Uint32Array(wasm.memory.buffer, STATE, 4);
    const output = new Float32Array(4);

    for (const seedValue of [0, 1, 12345, 0xFFFFFFFF, 0x9E3779B9]) {
        const generator = random.createGenerator(seedValue);
        wasm.seed(STATE, seedValue);
        suite.exactList(generator, wasmState, "seed");
        suite.truthy((generator[0] | generator[1] | generator[2] | generator[3]) !== 0, "state is not zero");
        for (let round = 0; round < 2000; round += 1) {
            suite.exact(random.nextUnsigned(generator), wasm.nextUnsigned(STATE) >>> 0, "nextUnsigned");
            suite.exact(random.below(generator, 1 + round), wasm.below(STATE, 1 + round) >>> 0, "below");
            suite.exact(random.nextFloat(generator), wasm.nextFloat(STATE), "nextFloat");
            suite.exact(random.signedUnit(generator), wasm.signedUnit(STATE), "signedUnit");
            suite.exact(random.range(generator, -3.5, 12.25), wasm.range(STATE, -3.5, 12.25), "range");
            random.pointInCircle(output, 0, generator);
            suite.exactList(output.subarray(0, 2), asList(wasm.pointInCircle(STATE)), "pointInCircle");
            random.direction2(output, 0, generator);
            suite.exactList(output.subarray(0, 2), asList(wasm.direction2(STATE)), "direction2");
            random.pointInSphere(output, 0, generator);
            suite.exactList(output.subarray(0, 3), asList(wasm.pointInSphere(STATE)), "pointInSphere");
            random.direction3(output, 0, generator);
            suite.exactList(output.subarray(0, 3), asList(wasm.direction3(STATE)), "direction3");
        }
        suite.exactList(generator, wasmState, "state after the sequence");
    }

    const generator = random.createGenerator(7);
    wasm.seed(STATE, 7);
    const mirrorFloats = new Float32Array(COUNT);
    random.fillFloats(generator, mirrorFloats, COUNT, -2, 6);
    wasm.fillFloats(STATE, BUFFER, COUNT, -2, 6);
    suite.exactList(mirrorFloats, new Float32Array(wasm.memory.buffer, BUFFER, COUNT), "fillFloats");
    const mirrorUnsigned = new Uint32Array(COUNT);
    random.fillUnsigned(generator, mirrorUnsigned, COUNT);
    wasm.fillUnsigned(STATE, BUFFER, COUNT);
    suite.exactList(mirrorUnsigned, new Uint32Array(wasm.memory.buffer, BUFFER, COUNT), "fillUnsigned");

    let total = 0;
    let lowest = 1;
    let highest = 0;
    const buckets = new Uint32Array(16);
    const SAMPLES = 200000;
    for (let round = 0; round < SAMPLES; round += 1) {
        const value = wasm.nextFloat(STATE);
        total += value;
        lowest = Math.min(lowest, value);
        highest = Math.max(highest, value);
        buckets[Math.floor(value * 16)] += 1;
    }
    suite.truthy(lowest >= 0 && highest < 1, "nextFloat stays in [0, 1)");
    suite.close(total / SAMPLES, 0.5, 0.005, "mean of nextFloat");
    for (let bucket = 0; bucket < 16; bucket += 1) {
        suite.close(buckets[bucket] / SAMPLES, 1 / 16, 0.003, "bucket share");
    }
    const direction = asList(wasm.direction3(STATE));
    suite.close(Math.hypot(...direction), 1, 1e-6, "direction3 is a unit vector");
}
