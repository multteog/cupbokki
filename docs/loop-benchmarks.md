# Loop optimizations in bokki script

`--optimize 2` adds two experimental passes to the default size optimizations. It requires a build from this source tree. The v0.1.0-rc.1 downloads predate this flag. The Go equivalent is `options.OptimizeLoops = true`. The WAT assembler does not run either pass.

```bokki
export void mix(f32* dst, f32* x, f32* y, u32 n, f32 a, f32 b) {
    u32 i = 0;
    while (i < n) {
        dst[i] = x[i] * (a * b) + y[i];
        i += 1;
    }
}
```

Save as `mix.bokki` and inspect the generated instructions with `cupbokki mix.bokki --optimize 2 --wat --validate`. The compiler computes `a * b` before the loop. The vector path uses `f32x4.mul` and `f32x4.add` for four elements per iteration without combining them into a fused operation.

* **Loop-invariant code motion** moves pure scalar expressions whose inputs stay fixed. Calls block motion of global reads. Loads, integer division and other potentially trapping operations stay in place even if their inputs are constant.
* **Automatic vectorization** recognizes a unit increment, signed or unsigned less-than test and a single contiguous array store. The expression may combine several same-width arrays with scalar constants and parameters. Supported lanes include 8-, 16-, 32- and 64-bit integers and 32- and 64-bit floats. Only operations that preserve the lane result are eligible. For example, an 8-bit XOR is eligible and an integer divide is not.
* **Fallback** uses the scalar loop for remaining elements, negative starts, possible address wrap, out-of-memory-range accesses and unsafe overlap. The guard checks the full memory extent in 64 bits. It cannot check the length of an individual allocation. Branches, reductions, non-unit strides and stores lowered through a temporary address can prevent vectorization. Analysis covers innermost loops of up to 512 instructions, with a per-function transformation budget.

A module containing SIMD needs a SIMD-capable host even when its runtime guards take the scalar path. Use the default level 1 when targeting hosts without SIMD and avoid explicit SIMD in the source.

## Example measurements

The baseline is the default compiler at `466cd4d`. Each trial compares two Wasm builds of the same source on Windows x64, AMD Ryzen AI Max+ 395, Node.js 26.12.1. We used the first configured benchmark size per variant, seed 1, 50 warm-up steps and 200 timed steps. The two engines alternate first position every 10 steps. Initialization and rendering are excluded. We checked equality of the exported state at the end of each trial. After tuning the cost model we repeated the trials for every changed binary.

Each time is the median of three per-run medians in milliseconds. **Ratio** divides the baseline time by the level 2 time. Higher than 1 means level 2 finished sooner. The median across 43 ratios was **1.000×**. Total Wasm size across 25 distinct modules grew from **180,929 to 181,813 bytes** (+0.49%). Six modules were byte-identical. Timing variation on those rows illustrates measurement noise. [All three trials](loop-benchmarks.json)

The additional vector stores appeared in crowd-2d, crowd-3d and terrain-3d. Most scenes use complex control flow or existing explicit SIMD. The largest improvement, reaction, came from invariant motion. The initial pass moved even simple boundary comparisons in voxels and measured 0.93×, 0.93× and 0.96×. Keeping comparisons and simple integer offsets in place restored the original voxel binary.

| Example | Variant | Count | Before ms | Level 2 ms | Ratio | Δ bytes |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| cloth-3d | default | 4096 | 0.24890 | 0.25010 | 0.995× | 44 |
| compression | rle | 16384 | 0.01130 | 0.01130 | 1.000× | 4 |
| compression | lz | 16384 | 0.03330 | 0.03330 | 1.000× | 4 |
| crowd-2d | crossing-4 | 5000 | 1.22365 | 1.22355 | 1.000× | 142 |
| crowd-2d | crossing-2 | 5000 | 1.30185 | 1.30450 | 0.998× | 142 |
| crowd-2d | circle-swap | 5000 | 1.28695 | 1.28575 | 1.001× | 142 |
| crowd-2d | evacuation | 5000 | 1.14905 | 1.15020 | 0.999× | 142 |
| crowd-2d | flocking | 5000 | 0.32210 | 0.32185 | 1.001× | 142 |
| crowd-3d | flock | 4000 | 0.40810 | 0.40760 | 1.001× | 136 |
| crowd-3d | terrain | 4000 | 1.61785 | 1.60945 | 1.005× | 136 |
| fft | default | 2048 | 0.02290 | 0.02290 | 1.000× | 0 |
| fluid-2d | default | 4000 | 1.11345 | 1.11485 | 0.999× | 0 |
| fractal | default | 14400 | 0.13340 | 0.13670 | 0.976× | 0 |
| image | scalar | 921600 | 9.38290 | 9.38075 | 1.000× | 12 |
| image | simd | 921600 | 2.42105 | 2.43085 | 0.996× | 12 |
| neural | default | 128 | 0.00840 | 0.00840 | 1.000× | 10 |
| pathfinding-2d | grid | 16 | 5.59690 | 5.63320 | 0.994× | 42 |
| pathfinding-2d | jump | 64 | 8.44285 | 8.44850 | 0.999× | 42 |
| pathfinding-2d | mesh | 256 | 5.13885 | 5.12805 | 1.002× | 42 |
| pathfinding-3d | default | 256 | 1.79695 | 1.78245 | 1.008× | 30 |
| pathtracing | default | 9216 | 0.88870 | 0.88700 | 1.002× | 4 |
| physics-2d | default | 2500 | 0.55935 | 0.56385 | 0.992× | 26 |
| physics-3d | default | 2000 | 1.11265 | 1.13895 | 0.977× | 110 |
| rasterizer | default | 16384 | 0.98050 | 0.97965 | 1.001× | 12 |
| raycasting-2d | brute-force | 8192 | 14.11140 | 14.11140 | 1.000× | 42 |
| raycasting-2d | grid | 32768 | 0.90615 | 0.91015 | 0.996× | 42 |
| raycasting-2d | hierarchy | 32768 | 2.17860 | 2.19385 | 0.993× | 42 |
| raycasting-2d | tile-map | 32768 | 0.94915 | 0.97460 | 0.974× | 42 |
| raycasting-3d | moving | 32400 | 5.46390 | 5.49710 | 0.994× | 78 |
| raycasting-3d | still | 32400 | 3.98425 | 3.90295 | 1.021× | 78 |
| raycasting-3d | moving-4k | 32400 | 3.42250 | 3.46850 | 0.987× | 78 |
| raycasting-3d | moving-64k | 32400 | 16.12890 | 15.79740 | 1.021× | 78 |
| raycasting-3d | moving-256k | 32400 | 44.57235 | 44.49975 | 1.002× | 78 |
| raycasting-3d | still-256k | 32400 | 5.47550 | 5.35650 | 1.022× | 78 |
| raytracing | default | 9216 | 0.33380 | 0.33420 | 0.999× | 4 |
| reaction | default | 16384 | 0.09540 | 0.08420 | 1.133× | 22 |
| smoke | default | 4096 | 0.12910 | 0.12520 | 1.031× | 96 |
| sorting | radix | 4096 | 0.02120 | 0.02110 | 1.005× | 0 |
| sorting | merge | 4096 | 0.13135 | 0.13145 | 0.999× | 0 |
| template | default | 1000 | 0.40320 | 0.40340 | 1.000× | 0 |
| template-3d | default | 4000 | 0.02580 | 0.02570 | 1.004× | 4 |
| terrain-3d | default | 131072 | 2.61780 | 2.61685 | 1.000× | 66 |
| voxels | default | 8192 | 0.01810 | 0.01810 | 1.000× | 0 |

### Isolated array loop

The `mix` function above took 0.01998 ms at level 1 and 0.00507 ms at level 2 for 65,536 elements (3.94×). Size increased from 115 to 278 bytes. This small, contiguous workload shows what the vector path can do. It is excluded from the scene statistics.

<details>
<summary>Reproduce the array measurement</summary>

Compile the source above twice, save the script below as `mix.mjs` and run `node mix.mjs`.

```sh
cupbokki mix.bokki --optimize 1 --memory-pages 16 --validate --output mix1.wasm
cupbokki mix.bokki --optimize 2 --memory-pages 16 --validate --output mix2.wasm
```

```js
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
const n = 65536;
const engines = [1, 2].map(level => {
  const binary = readFileSync('mix' + level + '.wasm');
  const { mix, memory } = new WebAssembly.Instance(new WebAssembly.Module(binary)).exports;
  const data = new Float32Array(memory.buffer, 0, 3*n);
  for (let i = n; i < data.length; i++) data[i] = (i % 113) / 51;
  return { data, step() { mix(0, 4*n, 8*n, n, 1.25, 0.75); } };
});
for (let trial = 0; trial < 3; trial++) {
  const times = [[], []];
  for (let round = -50; round < 200; round++) {
    for (const i of (round % 2 ? [1, 0] : [0, 1])) {
      const start = performance.now();
      for (let j = 0; j < 20; j++) engines[i].step();
      if (round >= 0) times[i].push((performance.now() - start) / 20);
    }
  }
  assert.deepStrictEqual(engines[0].data, engines[1].data);
  const medians = times.map(t => t.sort((a,b) => a-b)[99]);
  console.log(medians, medians[0]/medians[1]);
}
```

</details>

## Reproduction

From the repository root, build the current CLI. Level 1 was also checked against the previous compiler for all 25 binaries. Use an empty baseline directory.

```sh
export CGO_ENABLED=0
export CUPBOKKI="$PWD/cupbokki"
go build -trimpath -o "$CUPBOKKI" ./command/cupbokki
mkdir baseline
CUPBOKKI_FLAGS="--optimize 1" node examples/tools/build.js
for path in examples/example-*/scene.wasm; do
  cp "$path" "baseline/$(basename "$(dirname "$path")").wasm"
done
CUPBOKKI_FLAGS="--optimize 2" node examples/tools/build.js
for run in 1 2 3; do
  node examples/tools/compare.mjs baseline > "comparison-$run.json"
done
node examples/tools/build.js
```

## Deployment considerations

For a controlled deployment, pin the compiler revision and flags. Keep a tested level 1 artifact for rollback and compare output and timings in each target runtime before enabling level 2. The Node measurements do not establish browser, mobile or server performance.

The language [documents unchecked array indices, null pointers and stack recovery](language.md#14-memory). Validate lengths and pointers at the host boundary. A memory limit alone cannot protect adjacent objects. Discard a trapped instance or follow the documented stack recovery procedure. Bound compilation and execution separately when accepting external input.

This is a pre-release. The current download set covers Linux x64, Windows x64 and macOS Intel. Native macOS verification is separate. An application depending on stable compiler behavior across upgrades should maintain its own compatibility tests and review changes before upgrading.
