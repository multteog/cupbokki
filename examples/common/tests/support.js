// support.js: what every test of examples/common shares — compiling bokki, instantiating it, deterministic inputs and counted comparisons.
import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const testsFolder = dirname(fileURLToPath(import.meta.url));
export const commonFolder = resolve(testsFolder, "..");
const repositoryFolder = resolve(commonFolder, "..", "..");
const buildFolder = join(testsFolder, "build");
const compilerPath = join(repositoryFolder, process.platform === "win32" ? "cupbokki.exe" : "cupbokki");
const COMPILE_ATTEMPTS = 5;

function sleep(milliseconds) {
    Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, milliseconds);
}

// Compiles a .bokki file given relative to examples/common and returns the bytes of the module.
// The compiler may be rebuilt while the tests run, so a missing executable or an internal error is retried.
export function compile(relativePath, extraArguments = []) {
    const sourcePath = join(commonFolder, relativePath);
    const outputPath = join(buildFolder, relativePath.replace(/[\\/]/g, "_").replace(/\.bokki$/, ".wasm"));
    mkdirSync(buildFolder, { recursive: true });
    const commandArguments = [sourcePath, "--library", commonFolder, "--output", outputPath, "--validate", ...extraArguments];
    let lastError = null;
    for (let attempt = 0; attempt < COMPILE_ATTEMPTS; attempt += 1) {
        try {
            execFileSync(compilerPath, commandArguments, { stdio: ["ignore", "pipe", "pipe"] });
            return readFileSync(outputPath);
        } catch (error) {
            lastError = error;
            const isSourceError = error.status === 1 || error.status === 2;
            if (isSourceError) {
                break;
            }
            sleep(1500);
        }
    }
    const detail = lastError.stderr ? lastError.stderr.toString() : String(lastError);
    throw new Error(`cupbokki failed for ${relativePath} (exit ${lastError.status}):\n${detail}`);
}

// Compiles and instantiates; the result is the exports object (functions and memory).
export function instantiate(relativePath, imports = {}, extraArguments = []) {
    const module = new WebAssembly.Module(compile(relativePath, extraArguments));
    return new WebAssembly.Instance(module, imports).exports;
}

export function compilerExists() {
    return existsSync(compilerPath);
}

// Makes sure the memory of an instance holds at least byteCount bytes.
export function reserve(memory, byteCount) {
    const missing = byteCount - memory.buffer.byteLength;
    if (missing > 0) {
        memory.grow(Math.ceil(missing / 65536));
    }
}

// Inputs for the tests come from this generator, never from the module under test.
export class Inputs {
    constructor(seed) {
        this.state = seed >>> 0;
    }

    unsigned() {
        this.state = (this.state + 0x6D2B79F5) >>> 0;
        let mixed = this.state;
        mixed = Math.imul(mixed ^ (mixed >>> 15), mixed | 1);
        mixed ^= mixed + Math.imul(mixed ^ (mixed >>> 7), mixed | 61);
        return (mixed ^ (mixed >>> 14)) >>> 0;
    }

    below(limit) {
        return this.unsigned() % limit;
    }

    // An f32 value in [low, high).
    real(low, high) {
        return Math.fround(low + (high - low) * (this.unsigned() / 4294967296));
    }

    fillReals(target, low, high) {
        for (let index = 0; index < target.length; index += 1) {
            target[index] = this.real(low, high);
        }
        return target;
    }

    fillUnsigned(target, limit = 0) {
        for (let index = 0; index < target.length; index += 1) {
            target[index] = limit === 0 ? this.unsigned() : this.below(limit);
        }
        return target;
    }
}

const MAXIMUM_REPORTED_FAILURES = 8;

// Counts comparisons. exact means bit for bit (Object.is on numbers, bytes on arrays); close means within a tolerance.
export class Suite {
    constructor(name) {
        this.name = name;
        this.exactCount = 0;
        this.closeCount = 0;
        this.failureCount = 0;
        this.failures = [];
    }

    fail(label, detail) {
        this.failureCount += 1;
        if (this.failures.length < MAXIMUM_REPORTED_FAILURES) {
            this.failures.push(`${label}: ${detail}`);
        }
    }

    exact(actual, expected, label) {
        this.exactCount += 1;
        if (!Object.is(actual, expected)) {
            this.fail(label, `got ${actual}, expected ${expected}`);
        }
    }

    // Both arguments are arrays or typed arrays of the same length; numbers are compared with Object.is.
    exactList(actual, expected, label) {
        if (actual.length !== expected.length) {
            this.exactCount += 1;
            this.fail(label, `length ${actual.length}, expected ${expected.length}`);
            return;
        }
        for (let index = 0; index < expected.length; index += 1) {
            this.exactCount += 1;
            if (!Object.is(actual[index], expected[index])) {
                this.fail(label, `[${index}] got ${actual[index]}, expected ${expected[index]}`);
            }
        }
    }

    close(actual, expected, tolerance, label) {
        this.closeCount += 1;
        const difference = Math.abs(actual - expected);
        const scale = Math.max(1, Math.abs(expected));
        if (!(difference <= tolerance * scale) && !(Number.isNaN(actual) && Number.isNaN(expected)) && actual !== expected) {
            this.fail(label, `got ${actual}, expected ${expected} (tolerance ${tolerance})`);
        }
    }

    closeList(actual, expected, tolerance, label) {
        if (actual.length !== expected.length) {
            this.closeCount += 1;
            this.fail(label, `length ${actual.length}, expected ${expected.length}`);
            return;
        }
        for (let index = 0; index < expected.length; index += 1) {
            this.close(actual[index], expected[index], tolerance, `${label}[${index}]`);
        }
    }

    truthy(condition, label) {
        this.exactCount += 1;
        if (!condition) {
            this.fail(label, "condition is false");
        }
    }
}

// A multi-value result arrives as an array and a single result as a number; this makes both a list.
export function asList(result) {
    return Array.isArray(result) ? result : [result];
}

const scratchOutput = new Float32Array(16);

// Compares functions of a compiled value-struct module with their JavaScript mirrors on random f32 arguments.
// Each entry is [name, argumentCount, resultCount] or [name, argumentCount, resultCount, low, high]:
// the bokki function takes argumentCount scalars (struct parameters flattened) and returns resultCount values;
// the JavaScript function returns a number when resultCount is 1 and otherwise writes into (output, offset) given first.
export function compareRealFunctions(suite, wasm, mirror, table, inputs, rounds) {
    for (const [name, argumentCount, resultCount, low = -10, high = 10] of table) {
        const values = new Array(argumentCount);
        for (let round = 0; round < rounds; round += 1) {
            for (let index = 0; index < argumentCount; index += 1) {
                values[index] = inputs.real(low, high);
            }
            const expected = asList(wasm[name](...values));
            if (resultCount === 1) {
                suite.exact(mirror[name](...values), expected[0], name);
            } else {
                mirror[name](scratchOutput, 0, ...values);
                suite.exactList(scratchOutput.subarray(0, resultCount), expected, name);
            }
        }
    }
}
