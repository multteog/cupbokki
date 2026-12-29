# Loop optimizations in bokki script

`--optimize 2` adds two experimental passes to the default size optimizations. The v0.1.0-rc.2 downloads include the original loop passes. The measurements below cover subsequent source changes. The Go equivalent is `options.OptimizeLoops = true`. The WAT assembler does not run either pass.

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
* **Fallback** uses the scalar loop for remaining elements, negative starts, possible address wrap, out-of-memory-range accesses and unsafe overlap. The guard checks the full memory extent in 64 bits. It cannot check the length of an individual allocation. Branches, reductions, non-unit strides and nontrivial index expressions can prevent vectorization. Analysis covers innermost loops of up to 512 instructions, with a per-function transformation budget.

A module containing SIMD needs a SIMD-capable host even when its runtime guards take the scalar path. Use the default level 1 when targeting hosts without SIMD and avoid explicit SIMD in the source.

## Example measurements

The current optimizer accepts compound updates such as `dst[i] *= a` when the temporary address is private and the index has no side effects. It can recognize reversed comparisons and full-width integer shifts. Short constant bounds are subject to a cost check. With `--safe`, the compiler can remove repeated checks with unchanged inputs and guard the vector path with range checks. The original checked loop handles failed guards and the remaining elements, preserving writes before the first trap.

We built the compiler and kernels from [0a51952](https://github.com/multteog/cupbokki/tree/0a51952) and [815b798](https://github.com/multteog/cupbokki/tree/815b798) separately. Each pair uses matching settings and the same JavaScript harness. **Default** uses level 1, **Shrink** adds `--shrink` to level 1, **Loops** uses `--optimize 2` and **Safe** uses `--safe --optimize 2`. Each example retains its own build flags. The comparison includes both compiler and kernel changes.

Windows x64, AMD Ryzen AI Max+ 395, Node.js v26.12.1, Go 1.27.5 with CGO disabled. Each of 43 variants used its first configured size and seed 1. We rotated execution order between trials and between batches of ten steps. Each trial warmed up for 30 steps and measured 80 steps. Times exclude initialization and drawing. Each time is the median of three trial medians. The **ratio** divides previous time by current time. Above 1 means faster. The summary uses the median of the 43 ratios. Gzip totals use level 9 on each of 25 unique modules. [Raw measurements](loop-benchmarks.json)

All eight builds produced matching exported state after each trial. We also checked the first and last input sizes separately for 86 cases. Since the ray caster exports only the view and clock, we explicitly compared rendered pixels, triangle IDs and vertices. The checks cover these specific workloads and runtimes.

| Profile | Previous B | Current B | Previous gzip B | Current gzip B | Time ratio | Identical binaries |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Default | 172188 | 168812 | 78798 | 78164 | 1.004 | 8 |
| Shrink | 164041 | 156835 | 77807 | 77370 | 1.007 | 2 |
| Loops | 172988 | 169617 | 79492 | 78839 | 1.007 | 8 |
| Safe | 312517 | 306139 | 91833 | 91086 | 1.004 | 8 |

### What changed

The default build reduced total size by 3,376 bytes and the size-oriented build by 7,206 bytes. Gzip savings were smaller, 634 and 437 bytes respectively. Some individual timings went up. Identical modules show the effect of measurement variance and execution order. These results include changes to the example code and cannot isolate the contribution of the compiler alone.

* **Compiler.** Integer branches can use a nonzero value directly. Size-oriented builds can reuse scaled indices, shorten exact floating-point constants and construct repeated SIMD literals outside loops with a splat.

* **Spatial queries.** The 3D ray caster reuses triangle bins, bounds of static subtrees and packed triangle edges. See the [separate BVH measurements](raycast-refit.md) for initialization and per-frame costs. The 2D hierarchy now handles rays parallel to box faces. Navigation mesh search shares portal margins with path smoothing.

* **Other examples.** The fluid solver shares cell ranges across passes. Image filters reuse overlapping pixels. Cloth constraints share endpoint calculations and keep pinned particles fixed. See the [previous comparison](https://github.com/multteog/cupbokki/blob/815b798/docs/loop-benchmarks.md) for earlier changes.

### Wasm sizes in bytes

| Scene | Default old | Default new | Shrink old | Shrink new | Loops old | Loops new | Safe old | Safe new |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d | 9124 | 8766 | 9114 | 8459 | 9166 | 8820 | 14027 | 13175 |
| compression | 1091 | 1081 | 1089 | 1079 | 1095 | 1085 | 2003 | 1993 |
| crowd-2d | 17389 | 17358 | 14399 | 14073 | 17517 | 17486 | 29105 | 29074 |
| crowd-3d | 25261 | 25227 | 22647 | 21973 | 25385 | 25351 | 39285 | 39265 |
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
| cloth-3d / default | 4096 | 0.25525 | 0.23830 | 1.071 | 0.25580 | 0.23920 | 1.069 |
| compression / rle | 16384 | 0.01130 | 0.01100 | 1.027 | 0.01130 | 0.01100 | 1.027 |
| compression / lz | 16384 | 0.03300 | 0.03260 | 1.012 | 0.03300 | 0.03270 | 1.009 |
| crowd-2d / crossing-4 | 5000 | 1.17620 | 1.18160 | 0.995 | 1.17630 | 1.18250 | 0.995 |
| crowd-2d / crossing-2 | 5000 | 1.28195 | 1.29165 | 0.992 | 1.28240 | 1.29020 | 0.994 |
| crowd-2d / circle-swap | 5000 | 1.21035 | 1.21860 | 0.993 | 1.22360 | 1.23075 | 0.994 |
| crowd-2d / evacuation | 5000 | 0.95330 | 0.95485 | 0.998 | 0.95110 | 0.95775 | 0.993 |
| crowd-2d / flocking | 5000 | 0.31890 | 0.31805 | 1.003 | 0.33975 | 0.33930 | 1.001 |
| crowd-3d / flock | 4000 | 0.40685 | 0.40760 | 0.998 | 0.40685 | 0.40855 | 0.996 |
| crowd-3d / terrain | 4000 | 1.49540 | 1.50420 | 0.994 | 1.49685 | 1.51195 | 0.990 |
| fft / default | 2048 | 0.01630 | 0.01630 | 1.000 | 0.01630 | 0.01640 | 0.994 |
| fluid-2d / default | 4000 | 1.00420 | 0.97995 | 1.025 | 1.00355 | 0.97770 | 1.026 |
| fractal / default | 14400 | 0.12450 | 0.12460 | 0.999 | 0.12490 | 0.12500 | 0.999 |
| image / scalar | 921600 | 5.90925 | 5.57085 | 1.061 | 5.91810 | 5.56795 | 1.063 |
| image / simd | 921600 | 1.80360 | 1.24695 | 1.446 | 1.79415 | 1.21705 | 1.474 |
| neural / default | 128 | 0.00830 | 0.00830 | 1.000 | 0.00830 | 0.00830 | 1.000 |
| pathfinding-2d / grid | 16 | 5.50770 | 5.50270 | 1.001 | 5.47590 | 5.49630 | 0.996 |
| pathfinding-2d / jump | 64 | 9.10350 | 9.07715 | 1.003 | 9.37210 | 9.34475 | 1.003 |
| pathfinding-2d / mesh | 256 | 5.39510 | 4.78650 | 1.127 | 5.31140 | 4.79050 | 1.109 |
| pathfinding-3d / default | 256 | 1.92260 | 1.67700 | 1.146 | 1.87650 | 1.67945 | 1.117 |
| pathtracing / default | 9216 | 0.86900 | 0.86425 | 1.005 | 0.86805 | 0.86830 | 1.000 |
| physics-2d / default | 2500 | 0.33275 | 0.32160 | 1.035 | 0.33085 | 0.32105 | 1.031 |
| physics-3d / default | 2000 | 0.24835 | 0.22940 | 1.083 | 0.25375 | 0.23290 | 1.090 |
| rasterizer / default | 16384 | 0.99510 | 0.85315 | 1.166 | 1.00605 | 0.86955 | 1.157 |
| raycasting-2d / brute-force | 8192 | 13.83480 | 13.77695 | 1.004 | 13.83020 | 13.78460 | 1.003 |
| raycasting-2d / grid | 32768 | 0.87715 | 0.88375 | 0.993 | 0.87510 | 0.86675 | 1.010 |
| raycasting-2d / hierarchy | 32768 | 2.09475 | 1.76870 | 1.184 | 2.09270 | 1.76670 | 1.185 |
| raycasting-2d / tile-map | 32768 | 0.91335 | 0.90235 | 1.012 | 0.91435 | 0.90250 | 1.013 |
| raycasting-3d / moving | 32400 | 3.44470 | 3.23550 | 1.065 | 3.45735 | 3.27765 | 1.055 |
| raycasting-3d / still | 32400 | 3.30235 | 3.09315 | 1.068 | 3.31805 | 3.12965 | 1.060 |
| raycasting-3d / moving-4k | 32400 | 2.66150 | 2.50385 | 1.063 | 2.66750 | 2.50975 | 1.063 |
| raycasting-3d / moving-64k | 32400 | 4.41905 | 4.10205 | 1.077 | 4.42855 | 4.11430 | 1.076 |
| raycasting-3d / moving-256k | 32400 | 7.01460 | 6.00570 | 1.168 | 7.05525 | 5.91935 | 1.192 |
| raycasting-3d / still-256k | 32400 | 4.87195 | 4.47760 | 1.088 | 4.90375 | 4.50780 | 1.088 |
| raytracing / default | 9216 | 0.33140 | 0.33060 | 1.002 | 0.33465 | 0.33470 | 1.000 |
| reaction / default | 16384 | 0.06950 | 0.06920 | 1.004 | 0.06920 | 0.06930 | 0.999 |
| smoke / default | 4096 | 0.12755 | 0.12755 | 1.000 | 0.12850 | 0.12760 | 1.007 |
| sorting / radix | 4096 | 0.02100 | 0.02100 | 1.000 | 0.02110 | 0.02100 | 1.005 |
| sorting / merge | 4096 | 0.16155 | 0.14515 | 1.113 | 0.15795 | 0.14140 | 1.117 |
| template / default | 1000 | 0.39910 | 0.39930 | 0.999 | 0.39990 | 0.39990 | 1.000 |
| template-3d / default | 4000 | 0.02380 | 0.02390 | 0.996 | 0.02380 | 0.02380 | 1.000 |
| terrain-3d / default | 131072 | 2.59695 | 2.59880 | 0.999 | 2.59970 | 2.60150 | 0.999 |
| voxels / default | 8192 | 0.01820 | 0.01820 | 1.000 | 0.01830 | 0.01830 | 1.000 |

### Level 2 with and without checked access

| Scene / variant | Count | Loops old ms | Loops new ms | Ratio | Safe old ms | Safe new ms | Ratio |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d / default | 4096 | 0.25495 | 0.23895 | 1.067 | 0.27445 | 0.25620 | 1.071 |
| compression / rle | 16384 | 0.01120 | 0.01090 | 1.028 | 0.01300 | 0.01280 | 1.016 |
| compression / lz | 16384 | 0.03300 | 0.03270 | 1.009 | 0.03850 | 0.03810 | 1.010 |
| crowd-2d / crossing-4 | 5000 | 1.20295 | 1.20450 | 0.999 | 1.35020 | 1.35200 | 0.999 |
| crowd-2d / crossing-2 | 5000 | 1.31380 | 1.32120 | 0.994 | 1.46655 | 1.46785 | 0.999 |
| crowd-2d / circle-swap | 5000 | 1.24440 | 1.25235 | 0.994 | 1.39170 | 1.38755 | 1.003 |
| crowd-2d / evacuation | 5000 | 1.00080 | 0.97345 | 1.028 | 1.10140 | 1.10405 | 0.998 |
| crowd-2d / flocking | 5000 | 0.31920 | 0.31915 | 1.000 | 0.33925 | 0.33890 | 1.001 |
| crowd-3d / flock | 4000 | 0.40805 | 0.40770 | 1.001 | 0.41100 | 0.41165 | 0.998 |
| crowd-3d / terrain | 4000 | 1.49370 | 1.50225 | 0.994 | 1.64985 | 1.64860 | 1.001 |
| fft / default | 2048 | 0.01620 | 0.01630 | 0.994 | 0.01900 | 0.01900 | 1.000 |
| fluid-2d / default | 4000 | 1.00380 | 0.97915 | 1.025 | 1.04105 | 1.00560 | 1.035 |
| fractal / default | 14400 | 0.12470 | 0.12460 | 1.001 | 0.12510 | 0.12520 | 0.999 |
| image / scalar | 921600 | 5.88375 | 5.58775 | 1.053 | 7.41840 | 6.33815 | 1.170 |
| image / simd | 921600 | 1.80145 | 1.24860 | 1.443 | 2.00490 | 1.24395 | 1.612 |
| neural / default | 128 | 0.00830 | 0.00830 | 1.000 | 0.00920 | 0.00920 | 1.000 |
| pathfinding-2d / grid | 16 | 5.50805 | 5.48470 | 1.004 | 5.76725 | 5.75925 | 1.001 |
| pathfinding-2d / jump | 64 | 9.09945 | 9.04020 | 1.007 | 10.02315 | 9.97960 | 1.004 |
| pathfinding-2d / mesh | 256 | 5.38710 | 4.79205 | 1.124 | 5.48920 | 5.12455 | 1.071 |
| pathfinding-3d / default | 256 | 1.91795 | 1.68400 | 1.139 | 1.95415 | 1.80545 | 1.082 |
| pathtracing / default | 9216 | 0.86940 | 0.86425 | 1.006 | 0.86375 | 0.85905 | 1.005 |
| physics-2d / default | 2500 | 0.33645 | 0.33015 | 1.019 | 0.34855 | 0.34350 | 1.015 |
| physics-3d / default | 2000 | 0.25005 | 0.22745 | 1.099 | 0.27950 | 0.26285 | 1.063 |
| rasterizer / default | 16384 | 0.99390 | 0.84310 | 1.179 | 1.02615 | 0.88705 | 1.157 |
| raycasting-2d / brute-force | 8192 | 13.83630 | 13.78595 | 1.004 | 13.84835 | 13.79540 | 1.004 |
| raycasting-2d / grid | 32768 | 0.87385 | 0.88405 | 0.988 | 0.95090 | 0.95335 | 0.997 |
| raycasting-2d / hierarchy | 32768 | 2.10325 | 1.77810 | 1.183 | 2.18260 | 1.82710 | 1.195 |
| raycasting-2d / tile-map | 32768 | 0.91050 | 0.90305 | 1.008 | 0.95375 | 0.95960 | 0.994 |
| raycasting-3d / moving | 32400 | 3.47575 | 3.26485 | 1.065 | 3.50770 | 3.30095 | 1.063 |
| raycasting-3d / still | 32400 | 3.30680 | 3.11925 | 1.060 | 3.31715 | 3.12640 | 1.061 |
| raycasting-3d / moving-4k | 32400 | 2.65810 | 2.49905 | 1.064 | 2.68220 | 2.52350 | 1.063 |
| raycasting-3d / moving-64k | 32400 | 4.41980 | 4.12125 | 1.072 | 4.57645 | 4.27230 | 1.071 |
| raycasting-3d / moving-256k | 32400 | 6.99305 | 5.95305 | 1.175 | 7.60840 | 6.50470 | 1.170 |
| raycasting-3d / still-256k | 32400 | 4.88260 | 4.50690 | 1.083 | 4.88495 | 4.53260 | 1.078 |
| raytracing / default | 9216 | 0.33165 | 0.33050 | 1.003 | 0.33940 | 0.33855 | 1.003 |
| reaction / default | 16384 | 0.06980 | 0.06980 | 1.000 | 0.07030 | 0.07030 | 1.000 |
| smoke / default | 4096 | 0.12430 | 0.12430 | 1.000 | 0.13435 | 0.13430 | 1.000 |
| sorting / radix | 4096 | 0.02100 | 0.02110 | 0.995 | 0.02710 | 0.02710 | 1.000 |
| sorting / merge | 4096 | 0.15565 | 0.14420 | 1.079 | 0.16675 | 0.14900 | 1.119 |
| template / default | 1000 | 0.39915 | 0.39910 | 1.000 | 0.39950 | 0.39950 | 1.000 |
| template-3d / default | 4000 | 0.02300 | 0.02300 | 1.000 | 0.02410 | 0.02410 | 1.000 |
| terrain-3d / default | 131072 | 2.59790 | 2.60385 | 0.998 | 2.69405 | 2.69570 | 0.999 |
| voxels / default | 8192 | 0.01820 | 0.01820 | 1.000 | 0.02080 | 0.02070 | 1.005 |

## Reproduction

Run from the repository root at `815b798`. Use a separate directory for the reference compiler. On Windows use the corresponding .exe paths. Add `--smoke` to the final command to check both input sizes with one warm-up and three measured steps.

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

This is a pre-release. Linux and Windows x64 executables are included. macOS executables are added after separate native verification. An application depending on stable compiler behavior across upgrades should maintain its own compatibility tests and review changes before upgrading.
