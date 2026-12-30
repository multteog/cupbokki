# Loop optimizations in bokki script

`--optimize 2` adds experimental loop transformations to the default size optimizations. These passes are included in v0.1.0-rc.4. The Go equivalent is `options.OptimizeLoops = true`. The WAT assembler does not run these passes.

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
* **Automatic vectorization** recognizes a unit increment, signed or unsigned less-than test and a single contiguous array store or an integer reduction. The expression may combine several same-width arrays with scalar constants and parameters. Supported lanes include 8-, 16-, 32- and 64-bit integers and 32- and 64-bit floats. Only operations that preserve the lane result are eligible. For example, an 8-bit XOR is eligible and an integer divide is not.
* **Fallback** uses the scalar loop for remaining elements, negative starts, possible address wrap, out-of-memory-range accesses and unsafe overlap. The guard checks the full memory extent in 64 bits. It cannot check the length of an individual allocation. Branches, floating-point reductions, non-unit strides and nontrivial index expressions can prevent vectorization. Analysis covers innermost loops of up to 512 instructions, with a per-function transformation budget.

A module containing SIMD needs a SIMD-capable host even when its runtime guards take the scalar path. Use the default level 1 when targeting hosts without SIMD and avoid explicit SIMD in the source.

## Loop patterns

The current optimizer accepts compound updates such as `dst[i] *= a` when the temporary address is private and the index has no side effects. It can recognize reversed comparisons and full-width integer shifts. Short constant bounds are subject to a cost check. With `--safe`, the compiler can remove repeated checks with unchanged inputs and guard the vector path with range checks. The original checked loop handles failed guards and the remaining elements, preserving writes before the first trap.

Level 1 reuses a repeated full-width scalar load when the address expression and the memory are unchanged. The first read stays at its original position. A write, call or control-flow boundary ends reuse.

At level 2, the compiler can cache the base address of `a[start + i]` and use SIMD for 32-bit integer sums, dot products and bitwise AND, OR and XOR reductions. The initial value participates once. Floating-point sums retain their original order. The compiler can also lower repeated-byte stores to `memory.fill`. In the optimization report this is a bulk operation with `vectorized: false` and `reason: "memory.fill"`. These extended address, reduction and bulk paths are disabled with `--safe` or `--shrink`.

An unsigned countdown can write a repeated scalar to consecutive elements. The compiler checks each complete 16-byte batch before writing it. If the batch would exceed linear memory, the original loop handles the remaining elements in order. A changing value or a signed positive bound does not match this pattern.

```bokki
export u32 fill(u32* dst, u32 i, u32 remaining, u32 value) {
    while (remaining > 0) {
        dst[i] = value;
        i += 1;
        remaining -= 1;
    }
    return i;
}
```

Level 2 also recognizes 32-bit integer comparisons consumed immediately by a lane selection, and per-element population counts. A vector comparison produces all-one or all-zero masks, while a scalar comparison produces 1 or 0. The compiler does not substitute a mask for a numeric result. A short conditional assignment can use scalar `select` when both alternatives are free of side effects and traps. Identical invariant calculations can share one local.

Read the [loop reports](deployment.md#loop-reports) alongside a profile. A single outer loop can account for most of the work, and an explicit SIMD loop can be hot even when the automatic vectorization count is zero.

Run `node tests/quality/examples.mjs ./reference ./cupbokki --paired` with two compiler binaries to compare the same example sources at levels 1 and 2. Each variant uses its middle input, six trials and 32 timed steps after 20 warmup steps (600 for culling). The harness alternates order, checks outputs and records module sizes and per-trial medians in JSON.

## Layout and iteration order

Level 2 can change the order of independent work. These passes are disabled with `--safe` or `--shrink`. The host keeps the same field offsets and array strides.

- **Structure of arrays (SoA)**. When a loop uses several fields of a packed record, the compiler can load a batch of records and transpose them into SIMD registers. It supports two to four 32-bit fields or two 64-bit fields in a single input stream. It leaves sparse single-field reads alone. The transform requires a complete input range and a destination that cannot corrupt later input, or a supported integer reduction.
- **Loop distribution**. Two independent unit-stride updates of the same element width can run as separate SIMD loops. The dispatch checks the full accessed ranges for bounds and destructive overlap. It requires at least 64 bytes per stream. Failed guards and tails use the original interleaved scalar body, preserving writes before a fault. Additional instructions and local declarations have a 288-byte budget per function.
- **Loop interchange**. For a matched column-first traversal of a row-major matrix, walking the columns in the inner loop makes adjacent accesses contiguous. Only order-independent integer reductions and proven independent writes to bounded static storage qualify. Floating-point accumulation, unknown writes and early exits keep their original order. A power-of-two row stride can exaggerate the benefit on a particular cache.

Use `node tests/quality/game-kernels.mjs ./cupbokki` to compare the generated layouts against level 1. Pass two compiler paths to compare their level 2 results and timings. The optional third argument selects a matrix side length. These kernels isolate the transformations. Their ratios cannot predict game frame rates.

For a longer correctness check, run `node tests/quality/game-stability.mjs ./cupbokki 600`. It exercises crowd, physics and ray casting at the middle workload, with a separate seed. It compares level 1 and 2 states and exposed buffers at initialization, every 60 steps and at the end. Times cover the CPU step including cold calls and exclude drawing, input and checkpoint comparisons. The memory figures describe Wasm linear memory, not total process memory.

## Reproduce compile times

Use a new empty directory for the training data. The harness saves the current compiler's profiles before timing. Run from the repository root with a reference compiler that supports profiling.

```sh
export CGO_ENABLED=0
export CUPBOKKI_BENCH_PROFILES="$(mktemp -d)"
node tests/quality/examples.mjs ./reference ./cupbokki --paired --pgo > comparison.json
go test ./tests -run '^

Level 2 also builds typed static single assignment (SSA) values from the lowered stack instructions before final Wasm emission. A straight-line block tracks operand definitions and uses, stopping at calls, control transfers and unknown effects. A separate function-wide pass merges local definitions at branches and loop headers. It can remove a dead write while preserving any evaluation that may trap. Analysis is bounded. The function-wide pass skips bodies larger than 32 KiB or with more than 128 parameters and local slots combined.

Memory forwarding requires proof that a load names the same bytes and that intervening stores cannot overlap them. Distinct pointer parameters alone are insufficient. Address arithmetic wraps at 32 bits, whereas a Wasm memory instruction adds its immediate offset without wrapping. When one indirect index addresses several arrays, SSA can reuse the byte offset across interleaved accesses. The cost check includes the local declaration and the instructions to save and retrieve the offset. The loads remain in order. For repeated scaled indices the compiler can maintain a byte index alongside the element counter.

Superword-level parallelism (SLP) groups independent adjacent scalar stores into 128-bit operations. This can work without a loop. For example:

```bokki
export void scale(f32* x, f32 k) {
    x[0] = x[0] * k + 1.0;
    x[1] = x[1] * k + 2.0;
    x[2] = x[2] * k + 3.0;
    x[3] = x[3] * k + 4.0;
}
```

Inspect the emitted instructions with `cupbokki scale.bokki --optimize 2 --wat --validate`. A loop report describes loop lowering only. It does not count SLP packs or explicit SIMD as automatic loop vectorization. Dynamic SLP retains a scalar fallback for unsafe overlap and out-of-range accesses. The compiler skips SLP and scaled induction in checked or size-first builds. See [profile-guided optimization](profile.md) for training on an application's call and loop counts.

## Historical example measurements

We built the compiler and kernels from [0a51952](https://github.com/multteog/cupbokki/tree/0a51952) and [2284061](https://github.com/multteog/cupbokki/tree/2284061) separately. Each pair uses matching settings and the same JavaScript harness. **Default** uses level 1, **Shrink** adds `--shrink` to level 1, **Loops** uses `--optimize 2` and **Safe** uses `--safe --optimize 2`. Each example retains its own build flags. The comparison includes both compiler and kernel changes.

Windows x64, AMD Ryzen AI Max+ 395, Node.js v26.12.1, Go 1.27.5 with CGO disabled. Each of 43 variants used its first configured size and seed 1. We rotated execution order between trials and between batches of ten steps. Each trial warmed up for 30 steps and measured 80 steps. Times exclude initialization and drawing. Each time is the median of three trial medians. The **ratio** divides previous time by current time. Above 1 means faster. The summary uses the median of the 43 ratios. Gzip totals use level 9 on each of 25 unique modules. [Raw measurements](loop-benchmarks.json)

All eight builds agreed on exported state, element counts and exposed buffers after each trial. The buffers include rendered colors, hit IDs and geometry that the saved state can omit. We also checked the first and last input sizes separately for 86 cases. These checks cover the specified workloads and runtime.

| Profile | Previous B | Current B | Previous gzip B | Current gzip B | Time ratio | Identical binaries |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Default | 172188 | 168730 | 78798 | 78105 | 1.004 | 8 |
| Shrink | 164041 | 156753 | 77807 | 77316 | 1.007 | 2 |
| Loops | 172988 | 169535 | 79492 | 78795 | 1.003 | 8 |
| Safe | 312517 | 305999 | 91833 | 91051 | 1.004 | 8 |

### What changed

The default build reduced total size by 3,458 bytes and the size-oriented build by 7,288 bytes. Gzip savings were 693 and 491 bytes respectively. The largest measured slowdown was 3D crowd terrain in the checked loop build (0.970×). Even identical binaries can differ in timing. These results include example changes and cannot isolate the contribution of the compiler alone.

* **Compiler.** Integer branches can use a nonzero value directly. Size-oriented builds can reuse scaled indices, shorten exact floating-point constants and construct repeated SIMD literals outside loops with a splat.

* **Spatial queries.** The 3D ray caster reuses triangle bins, bounds of static subtrees and packed triangle edges. See the [separate BVH measurements](raycast-refit.md) for initialization and per-frame costs. The 2D hierarchy now handles rays parallel to box faces. Navigation mesh search shares portal margins with path smoothing.

* **Other examples.** The fluid solver shares cell ranges across passes. Image filters reuse overlapping pixels. Cloth constraints share endpoint calculations and keep pinned particles fixed. Planar crowds reuse one distance list across agents. See the [previous comparison](https://github.com/multteog/cupbokki/blob/2284061/docs/loop-benchmarks.md) for earlier changes.

### Wasm sizes in bytes

| Scene | Default old | Default new | Shrink old | Shrink new | Loops old | Loops new | Safe old | Safe new |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d | 9124 | 8766 | 9114 | 8459 | 9166 | 8820 | 14027 | 13175 |
| compression | 1091 | 1081 | 1089 | 1079 | 1095 | 1085 | 2003 | 1993 |
| crowd-2d | 17389 | 17317 | 14399 | 14032 | 17517 | 17445 | 29105 | 29004 |
| crowd-3d | 25261 | 25186 | 22647 | 21932 | 25385 | 25310 | 39285 | 39195 |
| fft | 766 | 766 | 764 | 758 | 766 | 766 | 1145 | 1145 |
| fluid-2d | 6679 | 6568 | 6633 | 6317 | 6679 | 6633 | 10528 | 10571 |
| fractal | 1161 | 1161 | 1159 | 1132 | 1161 | 1161 | 1562 | 1562 |
| image | 1506 | 1369 | 1504 | 1357 | 1506 | 1369 | 2014 | 2009 |
| neural | 1385 | 1382 | 1383 | 1356 | 1393 | 1390 | 2550 | 2547 |
| pathfinding-2d | 17958 | 18035 | 17568 | 17479 | 17998 | 18075 | 36461 | 36906 |
| pathfinding-3d | 9114 | 9248 | 8820 | 8794 | 9142 | 9276 | 18883 | 19386 |
| pathtracing | 3290 | 3290 | 3100 | 2948 | 3294 | 3294 | 5232 | 5232 |
| physics-2d | 15271 | 14705 | 15073 | 14364 | 15295 | 14729 | 31351 | 30413 |
| physics-3d | 21004 | 19664 | 20868 | 19076 | 21108 | 19712 | 51480 | 48763 |
| rasterizer | 2770 | 2522 | 2768 | 2249 | 2782 | 2526 | 5983 | 4548 |
| raycasting-2d | 9515 | 9463 | 9186 | 8947 | 9555 | 9503 | 16531 | 16334 |
| raycasting-3d | 11249 | 10564 | 11198 | 10186 | 11325 | 10632 | 18727 | 17578 |
| raytracing | 3290 | 3290 | 3100 | 2948 | 3294 | 3294 | 5232 | 5232 |
| reaction | 753 | 750 | 751 | 730 | 765 | 762 | 1041 | 1038 |
| smoke | 1948 | 1945 | 1946 | 1837 | 2024 | 2021 | 3924 | 3921 |
| sorting | 949 | 949 | 947 | 947 | 949 | 949 | 1558 | 1558 |
| template | 1414 | 1414 | 1408 | 1365 | 1414 | 1414 | 1804 | 1804 |
| template-3d | 2179 | 2179 | 1952 | 1952 | 2187 | 2187 | 2975 | 2975 |
| terrain-3d | 5933 | 5927 | 5477 | 5406 | 5999 | 5993 | 7346 | 7340 |
| voxels | 1189 | 1189 | 1187 | 1103 | 1189 | 1189 | 1770 | 1770 |

### Default and size-oriented builds

| Scene / variant | Count | Default old ms | Default new ms | Ratio | Shrink old ms | Shrink new ms | Ratio |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d / default | 4096 | 0.25045 | 0.23400 | 1.070 | 0.25090 | 0.23390 | 1.073 |
| compression / rle | 16384 | 0.01110 | 0.01090 | 1.018 | 0.01120 | 0.01090 | 1.028 |
| compression / lz | 16384 | 0.03270 | 0.03230 | 1.012 | 0.03270 | 0.03230 | 1.012 |
| crowd-2d / crossing-4 | 5000 | 1.16535 | 1.17055 | 0.996 | 1.16260 | 1.16915 | 0.994 |
| crowd-2d / crossing-2 | 5000 | 1.26650 | 1.27590 | 0.993 | 1.26880 | 1.27305 | 0.997 |
| crowd-2d / circle-swap | 5000 | 1.19885 | 1.20995 | 0.991 | 1.21230 | 1.22215 | 0.992 |
| crowd-2d / evacuation | 5000 | 0.93805 | 0.94205 | 0.996 | 0.94145 | 0.94585 | 0.995 |
| crowd-2d / flocking | 5000 | 0.31620 | 0.31595 | 1.001 | 0.33635 | 0.33695 | 0.998 |
| crowd-3d / flock | 4000 | 0.40020 | 0.40095 | 0.998 | 0.40190 | 0.39760 | 1.011 |
| crowd-3d / terrain | 4000 | 1.48775 | 1.49770 | 0.993 | 1.48730 | 1.49925 | 0.992 |
| fft / default | 2048 | 0.01620 | 0.01620 | 1.000 | 0.01620 | 0.01620 | 1.000 |
| fluid-2d / default | 4000 | 1.00070 | 0.97490 | 1.026 | 0.99870 | 0.97485 | 1.024 |
| fractal / default | 14400 | 0.12250 | 0.12240 | 1.001 | 0.12250 | 0.12250 | 1.000 |
| image / scalar | 921600 | 5.95575 | 5.60615 | 1.062 | 5.96010 | 5.60265 | 1.064 |
| image / simd | 921600 | 1.80110 | 1.23705 | 1.456 | 1.80045 | 1.24030 | 1.452 |
| neural / default | 128 | 0.00825 | 0.00830 | 0.994 | 0.00820 | 0.00820 | 1.000 |
| pathfinding-2d / grid | 16 | 5.47800 | 5.48620 | 0.999 | 5.44505 | 5.46195 | 0.997 |
| pathfinding-2d / jump | 64 | 9.06180 | 8.99215 | 1.008 | 9.21315 | 9.22005 | 0.999 |
| pathfinding-2d / mesh | 256 | 5.39315 | 4.74815 | 1.136 | 5.29015 | 4.76555 | 1.110 |
| pathfinding-3d / default | 256 | 1.90840 | 1.67560 | 1.139 | 1.86565 | 1.66815 | 1.118 |
| pathtracing / default | 9216 | 0.86560 | 0.86350 | 1.002 | 0.86975 | 0.86920 | 1.001 |
| physics-2d / default | 2500 | 0.33540 | 0.31860 | 1.053 | 0.33095 | 0.32185 | 1.028 |
| physics-3d / default | 2000 | 0.24840 | 0.23195 | 1.071 | 0.24660 | 0.22795 | 1.082 |
| rasterizer / default | 16384 | 0.99760 | 0.85470 | 1.167 | 0.99715 | 0.86670 | 1.151 |
| raycasting-2d / brute-force | 8192 | 13.82805 | 13.77530 | 1.004 | 13.82500 | 13.77435 | 1.004 |
| raycasting-2d / grid | 32768 | 0.88165 | 0.87710 | 1.005 | 0.87700 | 0.86275 | 1.017 |
| raycasting-2d / hierarchy | 32768 | 2.09520 | 1.76885 | 1.184 | 2.09325 | 1.76725 | 1.184 |
| raycasting-2d / tile-map | 32768 | 0.90155 | 0.91165 | 0.989 | 0.90050 | 0.91160 | 0.988 |
| raycasting-3d / moving | 32400 | 3.43940 | 3.23485 | 1.063 | 3.44970 | 3.26140 | 1.058 |
| raycasting-3d / still | 32400 | 3.30540 | 3.09985 | 1.066 | 3.32300 | 3.11240 | 1.068 |
| raycasting-3d / moving-4k | 32400 | 2.66020 | 2.48430 | 1.071 | 2.67060 | 2.50290 | 1.067 |
| raycasting-3d / moving-64k | 32400 | 4.44930 | 4.07935 | 1.091 | 4.46060 | 4.11635 | 1.084 |
| raycasting-3d / moving-256k | 32400 | 7.10380 | 5.98940 | 1.186 | 7.04500 | 6.00745 | 1.173 |
| raycasting-3d / still-256k | 32400 | 4.88240 | 4.49685 | 1.086 | 4.91550 | 4.52810 | 1.086 |
| raytracing / default | 9216 | 0.33195 | 0.33085 | 1.003 | 0.33540 | 0.33650 | 0.997 |
| reaction / default | 16384 | 0.06980 | 0.06990 | 0.999 | 0.06985 | 0.06990 | 0.999 |
| smoke / default | 4096 | 0.12810 | 0.12800 | 1.001 | 0.12890 | 0.12800 | 1.007 |
| sorting / radix | 4096 | 0.02110 | 0.02110 | 1.000 | 0.02120 | 0.02120 | 1.000 |
| sorting / merge | 4096 | 0.16230 | 0.14600 | 1.112 | 0.15685 | 0.14295 | 1.097 |
| template / default | 1000 | 0.39890 | 0.39890 | 1.000 | 0.39905 | 0.39925 | 0.999 |
| template-3d / default | 4000 | 0.02390 | 0.02390 | 1.000 | 0.02395 | 0.02390 | 1.002 |
| terrain-3d / default | 131072 | 2.59390 | 2.59745 | 0.999 | 2.59595 | 2.61295 | 0.993 |
| voxels / default | 8192 | 0.01810 | 0.01815 | 0.997 | 0.01820 | 0.01820 | 1.000 |

### Level 2 with and without checked access

| Scene / variant | Count | Loops old ms | Loops new ms | Ratio | Safe old ms | Safe new ms | Ratio |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d / default | 4096 | 0.25000 | 0.23440 | 1.067 | 0.26870 | 0.25130 | 1.069 |
| compression / rle | 16384 | 0.01110 | 0.01080 | 1.028 | 0.01290 | 0.01260 | 1.024 |
| compression / lz | 16384 | 0.03270 | 0.03230 | 1.012 | 0.03820 | 0.03770 | 1.013 |
| crowd-2d / crossing-4 | 5000 | 1.19000 | 1.19105 | 0.999 | 1.32335 | 1.34435 | 0.984 |
| crowd-2d / crossing-2 | 5000 | 1.30100 | 1.30550 | 0.997 | 1.43795 | 1.46145 | 0.984 |
| crowd-2d / circle-swap | 5000 | 1.23190 | 1.23795 | 0.995 | 1.36465 | 1.38850 | 0.983 |
| crowd-2d / evacuation | 5000 | 0.95945 | 0.95845 | 1.001 | 1.07255 | 1.08835 | 0.985 |
| crowd-2d / flocking | 5000 | 0.31610 | 0.31675 | 0.998 | 0.33645 | 0.33680 | 0.999 |
| crowd-3d / flock | 4000 | 0.39925 | 0.40000 | 0.998 | 0.41455 | 0.41400 | 1.001 |
| crowd-3d / terrain | 4000 | 1.48430 | 1.49300 | 0.994 | 1.63200 | 1.68175 | 0.970 |
| fft / default | 2048 | 0.01620 | 0.01620 | 1.000 | 0.01880 | 0.01890 | 0.995 |
| fluid-2d / default | 4000 | 0.99920 | 0.97600 | 1.024 | 1.03505 | 1.00095 | 1.034 |
| fractal / default | 14400 | 0.12250 | 0.12240 | 1.001 | 0.12310 | 0.12310 | 1.000 |
| image / scalar | 921600 | 5.95215 | 5.59940 | 1.063 | 7.37550 | 6.32590 | 1.166 |
| image / simd | 921600 | 1.79510 | 1.21355 | 1.479 | 2.01150 | 1.22625 | 1.640 |
| neural / default | 128 | 0.00820 | 0.00820 | 1.000 | 0.00920 | 0.00910 | 1.011 |
| pathfinding-2d / grid | 16 | 5.50100 | 5.49365 | 1.001 | 5.75075 | 5.71735 | 1.006 |
| pathfinding-2d / jump | 64 | 8.98625 | 8.96715 | 1.002 | 9.87160 | 10.03800 | 0.983 |
| pathfinding-2d / mesh | 256 | 5.36520 | 4.76215 | 1.127 | 5.45805 | 5.08095 | 1.074 |
| pathfinding-3d / default | 256 | 1.90655 | 1.67455 | 1.139 | 1.93905 | 1.79710 | 1.079 |
| pathtracing / default | 9216 | 0.86585 | 0.86260 | 1.004 | 0.86165 | 0.85905 | 1.003 |
| physics-2d / default | 2500 | 0.33295 | 0.32290 | 1.031 | 0.35135 | 0.34270 | 1.025 |
| physics-3d / default | 2000 | 0.24680 | 0.23095 | 1.069 | 0.28030 | 0.27065 | 1.036 |
| rasterizer / default | 16384 | 0.98875 | 0.84155 | 1.175 | 1.01660 | 0.88435 | 1.150 |
| raycasting-2d / brute-force | 8192 | 13.83470 | 13.77630 | 1.004 | 13.84120 | 13.78900 | 1.004 |
| raycasting-2d / grid | 32768 | 0.87740 | 0.87595 | 1.002 | 0.95100 | 0.94910 | 1.002 |
| raycasting-2d / hierarchy | 32768 | 2.09495 | 1.76630 | 1.186 | 2.18410 | 1.82285 | 1.198 |
| raycasting-2d / tile-map | 32768 | 0.90040 | 0.91330 | 0.986 | 0.95670 | 0.95945 | 0.997 |
| raycasting-3d / moving | 32400 | 3.48295 | 3.24385 | 1.074 | 3.49890 | 3.29575 | 1.062 |
| raycasting-3d / still | 32400 | 3.30735 | 3.10120 | 1.066 | 3.31130 | 3.12125 | 1.061 |
| raycasting-3d / moving-4k | 32400 | 2.65810 | 2.49180 | 1.067 | 2.67875 | 2.51895 | 1.063 |
| raycasting-3d / moving-64k | 32400 | 4.44115 | 4.12045 | 1.078 | 4.60310 | 4.27600 | 1.076 |
| raycasting-3d / moving-256k | 32400 | 7.15410 | 6.01950 | 1.188 | 7.60495 | 6.61340 | 1.150 |
| raycasting-3d / still-256k | 32400 | 4.88815 | 4.53155 | 1.079 | 4.90365 | 4.74660 | 1.033 |
| raytracing / default | 9216 | 0.33225 | 0.33110 | 1.003 | 0.33890 | 0.33855 | 1.001 |
| reaction / default | 16384 | 0.07010 | 0.07010 | 1.000 | 0.07060 | 0.07070 | 0.999 |
| smoke / default | 4096 | 0.12460 | 0.12460 | 1.000 | 0.13470 | 0.13475 | 1.000 |
| sorting / radix | 4096 | 0.02110 | 0.02110 | 1.000 | 0.02730 | 0.02720 | 1.004 |
| sorting / merge | 4096 | 0.15530 | 0.14515 | 1.070 | 0.16790 | 0.14945 | 1.123 |
| template / default | 1000 | 0.39890 | 0.39890 | 1.000 | 0.39880 | 0.39920 | 0.999 |
| template-3d / default | 4000 | 0.02310 | 0.02310 | 1.000 | 0.02420 | 0.02420 | 1.000 |
| terrain-3d / default | 131072 | 2.59470 | 2.59880 | 0.998 | 2.68390 | 2.69115 | 0.997 |
| voxels / default | 8192 | 0.01810 | 0.01810 | 1.000 | 0.02120 | 0.02120 | 1.000 |

## Reproduction

Run from the repository root at `2284061`. Use a separate directory for the reference compiler. On Windows use the corresponding .exe paths. Add `--smoke` to the final command to check both input sizes with one warm-up and three measured steps.

```sh
export CGO_ENABLED=0
git worktree add --detach ../cupbokki-reference 0a51952
(cd ../cupbokki-reference && go build -trimpath -buildvcs=false ./command/cupbokki)
go build -trimpath -buildvcs=false ./command/cupbokki
node tests/quality/examples.mjs ../cupbokki-reference/cupbokki ./cupbokki ../cupbokki-reference > comparison.json
```

## Deployment considerations

For a controlled deployment, pin the compiler revision and flags. Keep a tested level 1 artifact for rollback and compare output and timings in each target runtime before enabling level 2. The Node measurements do not establish browser, mobile or server performance.

The language [documents unchecked array indices, null pointers and stack recovery](language.md#14-memory). Validate lengths and pointers at the host boundary. A memory limit alone cannot protect adjacent objects. Discard a trapped instance or follow the documented stack recovery procedure. Bound compilation and execution separately when accepting external input.

This is a pre-release. Linux x64, Linux ARM64 and Windows x64 executables are included. macOS executables are added after separate native verification. An application depending on stable compiler behavior across upgrades should maintain its own compatibility tests and review changes before upgrading.
 -bench '^BenchmarkCompileExamples' -benchmem -benchtime=15x -count=10
```

One operation compiles and validates all 23 modules with a single compiler worker, a warm file cache and the example-specific inline limits. The benchmark excludes profile collection and disk reads. For cold starts, time a separate CLI process using the files you deploy.

## Scalar and memory analysis

Level 2 also builds typed static single assignment (SSA) values from the lowered stack instructions before final Wasm emission. A straight-line block tracks operand definitions and uses, stopping at calls, control transfers and unknown effects. A separate function-wide pass merges local definitions at branches and loop headers. It can remove a dead write while preserving any evaluation that may trap. Analysis is bounded. The function-wide pass skips bodies larger than 32 KiB or with more than 128 parameters and local slots combined.

Memory forwarding requires proof that a load names the same bytes and that intervening stores cannot overlap them. Distinct pointer parameters alone are insufficient. Address arithmetic wraps at 32 bits, whereas a Wasm memory instruction adds its immediate offset without wrapping. When one indirect index addresses several arrays, SSA can reuse the byte offset across interleaved accesses. The cost check includes the local declaration and the instructions to save and retrieve the offset. The loads remain in order. For repeated scaled indices the compiler can maintain a byte index alongside the element counter.

Superword-level parallelism (SLP) groups independent adjacent scalar stores into 128-bit operations. This can work without a loop. For example:

```bokki
export void scale(f32* x, f32 k) {
    x[0] = x[0] * k + 1.0;
    x[1] = x[1] * k + 2.0;
    x[2] = x[2] * k + 3.0;
    x[3] = x[3] * k + 4.0;
}
```

Inspect the emitted instructions with `cupbokki scale.bokki --optimize 2 --wat --validate`. A loop report describes loop lowering only. It does not count SLP packs or explicit SIMD as automatic loop vectorization. Dynamic SLP retains a scalar fallback for unsafe overlap and out-of-range accesses. The compiler skips SLP and scaled induction in checked or size-first builds. See [profile-guided optimization](profile.md) for training on an application's call and loop counts.

## Historical example measurements

We built the compiler and kernels from [0a51952](https://github.com/multteog/cupbokki/tree/0a51952) and [2284061](https://github.com/multteog/cupbokki/tree/2284061) separately. Each pair uses matching settings and the same JavaScript harness. **Default** uses level 1, **Shrink** adds `--shrink` to level 1, **Loops** uses `--optimize 2` and **Safe** uses `--safe --optimize 2`. Each example retains its own build flags. The comparison includes both compiler and kernel changes.

Windows x64, AMD Ryzen AI Max+ 395, Node.js v26.12.1, Go 1.27.5 with CGO disabled. Each of 43 variants used its first configured size and seed 1. We rotated execution order between trials and between batches of ten steps. Each trial warmed up for 30 steps and measured 80 steps. Times exclude initialization and drawing. Each time is the median of three trial medians. The **ratio** divides previous time by current time. Above 1 means faster. The summary uses the median of the 43 ratios. Gzip totals use level 9 on each of 25 unique modules. [Raw measurements](loop-benchmarks.json)

All eight builds agreed on exported state, element counts and exposed buffers after each trial. The buffers include rendered colors, hit IDs and geometry that the saved state can omit. We also checked the first and last input sizes separately for 86 cases. These checks cover the specified workloads and runtime.

| Profile | Previous B | Current B | Previous gzip B | Current gzip B | Time ratio | Identical binaries |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Default | 172188 | 168730 | 78798 | 78105 | 1.004 | 8 |
| Shrink | 164041 | 156753 | 77807 | 77316 | 1.007 | 2 |
| Loops | 172988 | 169535 | 79492 | 78795 | 1.003 | 8 |
| Safe | 312517 | 305999 | 91833 | 91051 | 1.004 | 8 |

### What changed

The default build reduced total size by 3,458 bytes and the size-oriented build by 7,288 bytes. Gzip savings were 693 and 491 bytes respectively. The largest measured slowdown was 3D crowd terrain in the checked loop build (0.970×). Even identical binaries can differ in timing. These results include example changes and cannot isolate the contribution of the compiler alone.

* **Compiler.** Integer branches can use a nonzero value directly. Size-oriented builds can reuse scaled indices, shorten exact floating-point constants and construct repeated SIMD literals outside loops with a splat.

* **Spatial queries.** The 3D ray caster reuses triangle bins, bounds of static subtrees and packed triangle edges. See the [separate BVH measurements](raycast-refit.md) for initialization and per-frame costs. The 2D hierarchy now handles rays parallel to box faces. Navigation mesh search shares portal margins with path smoothing.

* **Other examples.** The fluid solver shares cell ranges across passes. Image filters reuse overlapping pixels. Cloth constraints share endpoint calculations and keep pinned particles fixed. Planar crowds reuse one distance list across agents. See the [previous comparison](https://github.com/multteog/cupbokki/blob/2284061/docs/loop-benchmarks.md) for earlier changes.

### Wasm sizes in bytes

| Scene | Default old | Default new | Shrink old | Shrink new | Loops old | Loops new | Safe old | Safe new |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d | 9124 | 8766 | 9114 | 8459 | 9166 | 8820 | 14027 | 13175 |
| compression | 1091 | 1081 | 1089 | 1079 | 1095 | 1085 | 2003 | 1993 |
| crowd-2d | 17389 | 17317 | 14399 | 14032 | 17517 | 17445 | 29105 | 29004 |
| crowd-3d | 25261 | 25186 | 22647 | 21932 | 25385 | 25310 | 39285 | 39195 |
| fft | 766 | 766 | 764 | 758 | 766 | 766 | 1145 | 1145 |
| fluid-2d | 6679 | 6568 | 6633 | 6317 | 6679 | 6633 | 10528 | 10571 |
| fractal | 1161 | 1161 | 1159 | 1132 | 1161 | 1161 | 1562 | 1562 |
| image | 1506 | 1369 | 1504 | 1357 | 1506 | 1369 | 2014 | 2009 |
| neural | 1385 | 1382 | 1383 | 1356 | 1393 | 1390 | 2550 | 2547 |
| pathfinding-2d | 17958 | 18035 | 17568 | 17479 | 17998 | 18075 | 36461 | 36906 |
| pathfinding-3d | 9114 | 9248 | 8820 | 8794 | 9142 | 9276 | 18883 | 19386 |
| pathtracing | 3290 | 3290 | 3100 | 2948 | 3294 | 3294 | 5232 | 5232 |
| physics-2d | 15271 | 14705 | 15073 | 14364 | 15295 | 14729 | 31351 | 30413 |
| physics-3d | 21004 | 19664 | 20868 | 19076 | 21108 | 19712 | 51480 | 48763 |
| rasterizer | 2770 | 2522 | 2768 | 2249 | 2782 | 2526 | 5983 | 4548 |
| raycasting-2d | 9515 | 9463 | 9186 | 8947 | 9555 | 9503 | 16531 | 16334 |
| raycasting-3d | 11249 | 10564 | 11198 | 10186 | 11325 | 10632 | 18727 | 17578 |
| raytracing | 3290 | 3290 | 3100 | 2948 | 3294 | 3294 | 5232 | 5232 |
| reaction | 753 | 750 | 751 | 730 | 765 | 762 | 1041 | 1038 |
| smoke | 1948 | 1945 | 1946 | 1837 | 2024 | 2021 | 3924 | 3921 |
| sorting | 949 | 949 | 947 | 947 | 949 | 949 | 1558 | 1558 |
| template | 1414 | 1414 | 1408 | 1365 | 1414 | 1414 | 1804 | 1804 |
| template-3d | 2179 | 2179 | 1952 | 1952 | 2187 | 2187 | 2975 | 2975 |
| terrain-3d | 5933 | 5927 | 5477 | 5406 | 5999 | 5993 | 7346 | 7340 |
| voxels | 1189 | 1189 | 1187 | 1103 | 1189 | 1189 | 1770 | 1770 |

### Default and size-oriented builds

| Scene / variant | Count | Default old ms | Default new ms | Ratio | Shrink old ms | Shrink new ms | Ratio |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d / default | 4096 | 0.25045 | 0.23400 | 1.070 | 0.25090 | 0.23390 | 1.073 |
| compression / rle | 16384 | 0.01110 | 0.01090 | 1.018 | 0.01120 | 0.01090 | 1.028 |
| compression / lz | 16384 | 0.03270 | 0.03230 | 1.012 | 0.03270 | 0.03230 | 1.012 |
| crowd-2d / crossing-4 | 5000 | 1.16535 | 1.17055 | 0.996 | 1.16260 | 1.16915 | 0.994 |
| crowd-2d / crossing-2 | 5000 | 1.26650 | 1.27590 | 0.993 | 1.26880 | 1.27305 | 0.997 |
| crowd-2d / circle-swap | 5000 | 1.19885 | 1.20995 | 0.991 | 1.21230 | 1.22215 | 0.992 |
| crowd-2d / evacuation | 5000 | 0.93805 | 0.94205 | 0.996 | 0.94145 | 0.94585 | 0.995 |
| crowd-2d / flocking | 5000 | 0.31620 | 0.31595 | 1.001 | 0.33635 | 0.33695 | 0.998 |
| crowd-3d / flock | 4000 | 0.40020 | 0.40095 | 0.998 | 0.40190 | 0.39760 | 1.011 |
| crowd-3d / terrain | 4000 | 1.48775 | 1.49770 | 0.993 | 1.48730 | 1.49925 | 0.992 |
| fft / default | 2048 | 0.01620 | 0.01620 | 1.000 | 0.01620 | 0.01620 | 1.000 |
| fluid-2d / default | 4000 | 1.00070 | 0.97490 | 1.026 | 0.99870 | 0.97485 | 1.024 |
| fractal / default | 14400 | 0.12250 | 0.12240 | 1.001 | 0.12250 | 0.12250 | 1.000 |
| image / scalar | 921600 | 5.95575 | 5.60615 | 1.062 | 5.96010 | 5.60265 | 1.064 |
| image / simd | 921600 | 1.80110 | 1.23705 | 1.456 | 1.80045 | 1.24030 | 1.452 |
| neural / default | 128 | 0.00825 | 0.00830 | 0.994 | 0.00820 | 0.00820 | 1.000 |
| pathfinding-2d / grid | 16 | 5.47800 | 5.48620 | 0.999 | 5.44505 | 5.46195 | 0.997 |
| pathfinding-2d / jump | 64 | 9.06180 | 8.99215 | 1.008 | 9.21315 | 9.22005 | 0.999 |
| pathfinding-2d / mesh | 256 | 5.39315 | 4.74815 | 1.136 | 5.29015 | 4.76555 | 1.110 |
| pathfinding-3d / default | 256 | 1.90840 | 1.67560 | 1.139 | 1.86565 | 1.66815 | 1.118 |
| pathtracing / default | 9216 | 0.86560 | 0.86350 | 1.002 | 0.86975 | 0.86920 | 1.001 |
| physics-2d / default | 2500 | 0.33540 | 0.31860 | 1.053 | 0.33095 | 0.32185 | 1.028 |
| physics-3d / default | 2000 | 0.24840 | 0.23195 | 1.071 | 0.24660 | 0.22795 | 1.082 |
| rasterizer / default | 16384 | 0.99760 | 0.85470 | 1.167 | 0.99715 | 0.86670 | 1.151 |
| raycasting-2d / brute-force | 8192 | 13.82805 | 13.77530 | 1.004 | 13.82500 | 13.77435 | 1.004 |
| raycasting-2d / grid | 32768 | 0.88165 | 0.87710 | 1.005 | 0.87700 | 0.86275 | 1.017 |
| raycasting-2d / hierarchy | 32768 | 2.09520 | 1.76885 | 1.184 | 2.09325 | 1.76725 | 1.184 |
| raycasting-2d / tile-map | 32768 | 0.90155 | 0.91165 | 0.989 | 0.90050 | 0.91160 | 0.988 |
| raycasting-3d / moving | 32400 | 3.43940 | 3.23485 | 1.063 | 3.44970 | 3.26140 | 1.058 |
| raycasting-3d / still | 32400 | 3.30540 | 3.09985 | 1.066 | 3.32300 | 3.11240 | 1.068 |
| raycasting-3d / moving-4k | 32400 | 2.66020 | 2.48430 | 1.071 | 2.67060 | 2.50290 | 1.067 |
| raycasting-3d / moving-64k | 32400 | 4.44930 | 4.07935 | 1.091 | 4.46060 | 4.11635 | 1.084 |
| raycasting-3d / moving-256k | 32400 | 7.10380 | 5.98940 | 1.186 | 7.04500 | 6.00745 | 1.173 |
| raycasting-3d / still-256k | 32400 | 4.88240 | 4.49685 | 1.086 | 4.91550 | 4.52810 | 1.086 |
| raytracing / default | 9216 | 0.33195 | 0.33085 | 1.003 | 0.33540 | 0.33650 | 0.997 |
| reaction / default | 16384 | 0.06980 | 0.06990 | 0.999 | 0.06985 | 0.06990 | 0.999 |
| smoke / default | 4096 | 0.12810 | 0.12800 | 1.001 | 0.12890 | 0.12800 | 1.007 |
| sorting / radix | 4096 | 0.02110 | 0.02110 | 1.000 | 0.02120 | 0.02120 | 1.000 |
| sorting / merge | 4096 | 0.16230 | 0.14600 | 1.112 | 0.15685 | 0.14295 | 1.097 |
| template / default | 1000 | 0.39890 | 0.39890 | 1.000 | 0.39905 | 0.39925 | 0.999 |
| template-3d / default | 4000 | 0.02390 | 0.02390 | 1.000 | 0.02395 | 0.02390 | 1.002 |
| terrain-3d / default | 131072 | 2.59390 | 2.59745 | 0.999 | 2.59595 | 2.61295 | 0.993 |
| voxels / default | 8192 | 0.01810 | 0.01815 | 0.997 | 0.01820 | 0.01820 | 1.000 |

### Level 2 with and without checked access

| Scene / variant | Count | Loops old ms | Loops new ms | Ratio | Safe old ms | Safe new ms | Ratio |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d / default | 4096 | 0.25000 | 0.23440 | 1.067 | 0.26870 | 0.25130 | 1.069 |
| compression / rle | 16384 | 0.01110 | 0.01080 | 1.028 | 0.01290 | 0.01260 | 1.024 |
| compression / lz | 16384 | 0.03270 | 0.03230 | 1.012 | 0.03820 | 0.03770 | 1.013 |
| crowd-2d / crossing-4 | 5000 | 1.19000 | 1.19105 | 0.999 | 1.32335 | 1.34435 | 0.984 |
| crowd-2d / crossing-2 | 5000 | 1.30100 | 1.30550 | 0.997 | 1.43795 | 1.46145 | 0.984 |
| crowd-2d / circle-swap | 5000 | 1.23190 | 1.23795 | 0.995 | 1.36465 | 1.38850 | 0.983 |
| crowd-2d / evacuation | 5000 | 0.95945 | 0.95845 | 1.001 | 1.07255 | 1.08835 | 0.985 |
| crowd-2d / flocking | 5000 | 0.31610 | 0.31675 | 0.998 | 0.33645 | 0.33680 | 0.999 |
| crowd-3d / flock | 4000 | 0.39925 | 0.40000 | 0.998 | 0.41455 | 0.41400 | 1.001 |
| crowd-3d / terrain | 4000 | 1.48430 | 1.49300 | 0.994 | 1.63200 | 1.68175 | 0.970 |
| fft / default | 2048 | 0.01620 | 0.01620 | 1.000 | 0.01880 | 0.01890 | 0.995 |
| fluid-2d / default | 4000 | 0.99920 | 0.97600 | 1.024 | 1.03505 | 1.00095 | 1.034 |
| fractal / default | 14400 | 0.12250 | 0.12240 | 1.001 | 0.12310 | 0.12310 | 1.000 |
| image / scalar | 921600 | 5.95215 | 5.59940 | 1.063 | 7.37550 | 6.32590 | 1.166 |
| image / simd | 921600 | 1.79510 | 1.21355 | 1.479 | 2.01150 | 1.22625 | 1.640 |
| neural / default | 128 | 0.00820 | 0.00820 | 1.000 | 0.00920 | 0.00910 | 1.011 |
| pathfinding-2d / grid | 16 | 5.50100 | 5.49365 | 1.001 | 5.75075 | 5.71735 | 1.006 |
| pathfinding-2d / jump | 64 | 8.98625 | 8.96715 | 1.002 | 9.87160 | 10.03800 | 0.983 |
| pathfinding-2d / mesh | 256 | 5.36520 | 4.76215 | 1.127 | 5.45805 | 5.08095 | 1.074 |
| pathfinding-3d / default | 256 | 1.90655 | 1.67455 | 1.139 | 1.93905 | 1.79710 | 1.079 |
| pathtracing / default | 9216 | 0.86585 | 0.86260 | 1.004 | 0.86165 | 0.85905 | 1.003 |
| physics-2d / default | 2500 | 0.33295 | 0.32290 | 1.031 | 0.35135 | 0.34270 | 1.025 |
| physics-3d / default | 2000 | 0.24680 | 0.23095 | 1.069 | 0.28030 | 0.27065 | 1.036 |
| rasterizer / default | 16384 | 0.98875 | 0.84155 | 1.175 | 1.01660 | 0.88435 | 1.150 |
| raycasting-2d / brute-force | 8192 | 13.83470 | 13.77630 | 1.004 | 13.84120 | 13.78900 | 1.004 |
| raycasting-2d / grid | 32768 | 0.87740 | 0.87595 | 1.002 | 0.95100 | 0.94910 | 1.002 |
| raycasting-2d / hierarchy | 32768 | 2.09495 | 1.76630 | 1.186 | 2.18410 | 1.82285 | 1.198 |
| raycasting-2d / tile-map | 32768 | 0.90040 | 0.91330 | 0.986 | 0.95670 | 0.95945 | 0.997 |
| raycasting-3d / moving | 32400 | 3.48295 | 3.24385 | 1.074 | 3.49890 | 3.29575 | 1.062 |
| raycasting-3d / still | 32400 | 3.30735 | 3.10120 | 1.066 | 3.31130 | 3.12125 | 1.061 |
| raycasting-3d / moving-4k | 32400 | 2.65810 | 2.49180 | 1.067 | 2.67875 | 2.51895 | 1.063 |
| raycasting-3d / moving-64k | 32400 | 4.44115 | 4.12045 | 1.078 | 4.60310 | 4.27600 | 1.076 |
| raycasting-3d / moving-256k | 32400 | 7.15410 | 6.01950 | 1.188 | 7.60495 | 6.61340 | 1.150 |
| raycasting-3d / still-256k | 32400 | 4.88815 | 4.53155 | 1.079 | 4.90365 | 4.74660 | 1.033 |
| raytracing / default | 9216 | 0.33225 | 0.33110 | 1.003 | 0.33890 | 0.33855 | 1.001 |
| reaction / default | 16384 | 0.07010 | 0.07010 | 1.000 | 0.07060 | 0.07070 | 0.999 |
| smoke / default | 4096 | 0.12460 | 0.12460 | 1.000 | 0.13470 | 0.13475 | 1.000 |
| sorting / radix | 4096 | 0.02110 | 0.02110 | 1.000 | 0.02730 | 0.02720 | 1.004 |
| sorting / merge | 4096 | 0.15530 | 0.14515 | 1.070 | 0.16790 | 0.14945 | 1.123 |
| template / default | 1000 | 0.39890 | 0.39890 | 1.000 | 0.39880 | 0.39920 | 0.999 |
| template-3d / default | 4000 | 0.02310 | 0.02310 | 1.000 | 0.02420 | 0.02420 | 1.000 |
| terrain-3d / default | 131072 | 2.59470 | 2.59880 | 0.998 | 2.68390 | 2.69115 | 0.997 |
| voxels / default | 8192 | 0.01810 | 0.01810 | 1.000 | 0.02120 | 0.02120 | 1.000 |

## Reproduction

Run from the repository root at `2284061`. Use a separate directory for the reference compiler. On Windows use the corresponding .exe paths. Add `--smoke` to the final command to check both input sizes with one warm-up and three measured steps.

```sh
export CGO_ENABLED=0
git worktree add --detach ../cupbokki-reference 0a51952
(cd ../cupbokki-reference && go build -trimpath -buildvcs=false ./command/cupbokki)
go build -trimpath -buildvcs=false ./command/cupbokki
node tests/quality/examples.mjs ../cupbokki-reference/cupbokki ./cupbokki ../cupbokki-reference > comparison.json
```

## Deployment considerations

For a controlled deployment, pin the compiler revision and flags. Keep a tested level 1 artifact for rollback and compare output and timings in each target runtime before enabling level 2. The Node measurements do not establish browser, mobile or server performance.

The language [documents unchecked array indices, null pointers and stack recovery](language.md#14-memory). Validate lengths and pointers at the host boundary. A memory limit alone cannot protect adjacent objects. Discard a trapped instance or follow the documented stack recovery procedure. Bound compilation and execution separately when accepting external input.

This is a pre-release. Linux x64, Linux ARM64 and Windows x64 executables are included. macOS executables are added after separate native verification. An application depending on stable compiler behavior across upgrades should maintain its own compatibility tests and review changes before upgrading.
