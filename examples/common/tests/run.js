// run.js: runs every *.test.js below this folder and prints one line for each; node examples/common/tests/run.js [filter]
import { readdirSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { Suite, compilerExists } from "./support.js";

const testsFolder = dirname(fileURLToPath(import.meta.url));

function findTests(folder, found) {
    for (const entry of readdirSync(folder, { withFileTypes: true })) {
        const path = join(folder, entry.name);
        if (entry.isDirectory() && entry.name !== "build") {
            findTests(path, found);
        } else if (entry.name.endsWith(".test.js")) {
            found.push(path);
        }
    }
    return found;
}

if (!compilerExists()) {
    console.error("cupbokki executable not found at the repository root");
    process.exit(3);
}

// The filter is a part of the test name with forward slashes, such as math/ or collections/sort.
const filter = (process.argv[2] ?? "").replace(/\\/g, "/");
const paths = findTests(testsFolder, []).sort().filter((path) => relative(testsFolder, path).replace(/\\/g, "/").includes(filter));
let exactTotal = 0;
let closeTotal = 0;
let failureTotal = 0;
for (const path of paths) {
    const name = relative(testsFolder, path).replace(/\\/g, "/").replace(/\.test\.js$/, "");
    const suite = new Suite(name);
    try {
        const testModule = await import(pathToFileURL(path).href);
        await testModule.default(suite);
    } catch (error) {
        suite.fail("exception", error.stack ?? String(error));
    }
    exactTotal += suite.exactCount;
    closeTotal += suite.closeCount;
    failureTotal += suite.failureCount;
    const verdict = suite.failureCount === 0 ? "ok  " : "FAIL";
    console.log(`${verdict} ${name.padEnd(28)} exact ${String(suite.exactCount).padStart(8)}  tolerance ${String(suite.closeCount).padStart(7)}  failed ${suite.failureCount}`);
    for (const failure of suite.failures) {
        console.log(`       ${failure}`);
    }
}
console.log(`${paths.length} modules, ${exactTotal} exact comparisons, ${closeTotal} tolerance comparisons, ${failureTotal} failed`);
process.exit(failureTotal === 0 ? 0 : 1);
