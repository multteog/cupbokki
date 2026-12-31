# Profile-guided optimization

These flags are available in v0.1.0-rc.10. Run the commands in a working directory with the executable on your PATH. Training uses a separate module and a host that can read WebAssembly globals. The example uses Node.js.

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
cupbokki score.bokki --profile-generate --validate --output training.wasm
```

The training build skips inlining and exports one mutable i64 counter per live function. Functions with loops also export a counter ending in `#loops`. It sums loop header visits in that function, including final failed tests in top-tested loops. It increments the counter on entry, including calls that later trap. It needs no extra imports or linear memory. Do not deploy or benchmark this instrumented module.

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

The profile measures calls and loop header visits. It cannot measure elapsed time, branch frequencies or cache misses. Automatic inlining still respects recursion, frame, loop, depth and inline-size constraints. A function with at least 256 loop visits, at least four visits per call and at least 1% of the maximum loop count (rounded down) is treated as hot. At level 2, up to four simple counted loops per such function can keep the initial guard and move the repeated condition to the back edge, adding three instruction bytes per loop. Breaks and continues prevent this rewrite. Invocation-only profiles still work without this feedback. Other cold functions (at most 1% of the highest count) lose speed-only duplication. Frequently called helpers (at least 64 calls and at least one tenth of the peak, rounded down) may use a shared estimated 128-byte duplication budget. The final encoded size can vary with local numbering and subsequent optimizations. Explicit inline markers remain authoritative in the final build.

Use one bokki input with `--profile-use`. It requires automatic inlining and cannot be combined with `--profile-generate`, `--inline-limit 0`, `--optimize 0` or `--shrink`. Malformed, empty, incompatible and entirely unobserved profiles are rejected.

## Reproduce the gallery comparison

From the repository root, run `node tests/quality/examples.mjs ./reference ./cupbokki --paired --pgo`. Both compilers must support profiling. The harness trains each example on its smallest configuration for 12 steps with seed 2 for each compiler separately, pooling counts across its variants. Timed comparisons use the middle configuration and seed 1. Training and rendering are excluded. The JSON output separates default, level 2 and profile-guided level 2 binaries. Use `--smoke --pgo` for correctness checks at the two extreme sizes.
