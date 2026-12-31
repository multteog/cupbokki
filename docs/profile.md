# Profile-guided optimization

These flags are available in v0.1.0-rc.13. Run the commands in a working directory with the executable on your PATH. Training uses a separate module and a host that can read WebAssembly globals. The example uses Node.js.

## 1. Instrument the program

Save this as `score.bokki`.

```bokki
i32 mix(i32 x) {
    return (x * 31 + 1) ^ (x * 17 + 5);
}
export i32 score(i32 x) {
    return mix(x) + mix(x + 2) + mix(x + 3);
}
```

```sh
cupbokki score.bokki --optimize 2 --profile-generate --validate --output training.wasm
```

The training build skips inlining and exports one mutable i64 counter per live function. Functions with loops also export a counter ending in `#loops`. It sums loop header visits in that function, including final failed tests in top-tested loops. Each loop also records dynamic entries (`#entry`) and header visits (`#header`). Their ratio distinguishes a long run from many short ones in the same function. Each function counter increments on entry, including calls that later trap. Each direct call site records its target and invocation count (`#call.`). Each Wasm `if` records tests and true outcomes (`#test` and `#taken`). The two trailing numbers identify the counter position and group size within that function. Sites reflect the training module, including generated guards. It needs no extra imports or linear memory. Do not deploy or benchmark this instrumented module.

## 2. Exercise representative inputs

Save this as `train.mjs` and run `node train.mjs`. Replace the loop with the workload you want to optimize. Use the same initialization and imports as your application.

```js
import { readFileSync, writeFileSync } from 'node:fs';

const { instance } = await WebAssembly.instantiate(readFileSync('training.wasm'));
const api = instance.exports;
for (let i = 0; i < 10000; i++) api.score(i);

const counts = Object.entries(api)
  .filter(([key]) => key.startsWith('cupbokki.profile.v1.'))
  .map(([key, counter]) => JSON.stringify(key) + ':' + BigInt.asUintN(64, counter.value));
writeFileSync('counts.json', '{' + counts.join(',') + '}\n');
```

Keep every key, including zero counts. The keys include a fingerprint of the program and its imported sources. Treat the profile as build data. It contains function names and activity counts. Regenerate it after source or dependency changes.

## 3. Build and measure

```sh
cupbokki score.bokki --optimize 2 --profile-use counts.json --validate --output score.wasm
```

This produces a normal module without counters. Use the same flags without `--profile-use` for a control build. Compare outputs, byte sizes and execution times on inputs held out of training. For Go callers, set `Options.ProfileGenerate` for the training build and pass the collected `map[string]uint64` in `Options.Profile` for a separate compilation.

Train at the same optimization level as the final build. If the loop count changes during optimization, the compiler discards positional feedback for that function. Site counts are hints and never justify skipping a correctness check.

The compiler uses site counts as profitability hints. It does not assume that instruction offsets survive optimization. Counters do not measure elapsed time or cache misses. Automatic inlining still respects recursion, frame, loop, depth and inline-size constraints. A function with at least 256 loop visits, at least four visits per call and at least 1% of the maximum loop count (rounded down) is treated as hot. At level 2, up to four simple counted loops per such function can keep the initial guard and move the repeated condition to the back edge, adding three instruction bytes per loop. Breaks, continues and bodies exceeding the 192-byte rotation budget prevent this rewrite. For a single loop or a legacy profile, a branch with at least 256 tests, at least 75% as many tests as total loop visits and both outcomes above 25% also suppresses rotation for the function. Invocation-only profiles still work without this feedback. Other cold functions (at most 1% of the highest count) lose speed-only duplication. Frequently called helpers (at least 64 calls and at least one tenth of the peak, rounded down) may use a shared estimated 128-byte duplication budget. For helpers with direct calls, at least one call site must reach one tenth of the peak to qualify through call frequency. The final encoded size can vary with local numbering and subsequent optimizations. Explicit inline markers remain authoritative in the final build.

With per-loop feedback, rotation additionally requires at least 256 header visits, at least 1% of the busiest sibling’s header count (rounded down) and an average of eight visits per entry. SIMD and floating-point loads suppress this rewrite. A separate pass can process four consecutive 32-bit integers at once when scanning for a mismatch against a repeated value or another array. It requires 4,096 header visits and an average of 16 visits per entry. The scalar loop handles a partial group, a page edge or the first unequal group. Each function admits up to two such fast paths. They add code and require Wasm SIMD support. The loop report describes the earlier optimization stage, before this final layout pass.

## Indirect memory access

In a hot function with at least 4,096 visits to a single loop, the final pass also looks for repeated address scales and dynamic SIMD lane selection. It can shorten the back edge of a paired insertion shift without moving loads across stores. For sparse candidate loops averaging fewer than two header visits per entry, a private vector initializer with at least three lane writes can move behind the entry test. If the outer guard already proves the first pair exists, an inner scan can start without repeating that test. A nested search that signals success through a flag can branch directly to its continuation. The pass checks instruction shape and uses loop counts for the sparse cases. Existing profiles with per-loop counts work without retraining if sources and settings match.

These transformations leave array layouts and access order intact. They cannot eliminate the latency of following a dependent chain of indices. Compare the same input with and without `--profile-use` and check larger inputs separately.

Use one bokki input with `--profile-use`. It requires automatic inlining and cannot be combined with `--profile-generate`, `--inline-limit 0`, `--optimize 0` or `--shrink`. Malformed, empty, incompatible and entirely unobserved profiles are rejected.

## Reproduce the gallery comparison

From the repository root, run `node tests/quality/examples.mjs ./reference ./cupbokki --paired --pgo`. Both compilers must support profiling. The harness trains each example at level 2 on its smallest configuration for 12 steps with seed 2 for each compiler separately, pooling counts across its variants. Timed comparisons use the middle configuration and seed 1. Training and rendering are excluded. The JSON output separates default, level 2 and profile-guided level 2 binaries. Use `--smoke --pgo` for correctness checks at the two extreme sizes.

## Optional measured selection

From a checkout, use the same executable twice to evaluate the gallery on one compiler version. Supply a new output directory.

```sh
node tests/quality/examples.mjs ./cupbokki ./cupbokki --paired --pgo --select=chosen > measurements.json
```

After output checks, the harness writes one Wasm file per example. It keeps gallery defaults unless a candidate wins at least five of six trials and its median speed ratio exceeds 1 by more than both 2% and twice the median absolute deviation. Each trial weights modes equally by geometric mean. A candidate is excluded if any mode's median paired ratio implies over 2% more time, or if raw or gzip growth exceeds the size budget. The budget is half the speed gain, bounded between 5% and 10%. Byte-identical candidates are collapsed. Among eligible builds within 1% of the fastest, the smallest gzip wins. The JSON records each decision under `modules[].choice`. Recheck on independent inputs and your target engine before deployment. This optional Node tool leaves the CLI defaults unchanged.
