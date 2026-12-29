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

We built the compiler and kernels from [f47c3e7](https://github.com/multteog/cupbokki/tree/f47c3e7abdbb073fd1d79b1642545b4f3394541d) and [a4c9528](https://github.com/multteog/cupbokki/tree/a4c9528) separately. Each pair uses matching settings and the same JavaScript harness. **Default** uses level 1, **Shrink** adds `--shrink` to level 1, **Loops** uses `--optimize 2` and **Safe** uses `--safe --optimize 2`. Each example retains its own build flags. The comparison includes both compiler and kernel changes.

Windows x64, AMD Ryzen AI Max+ 395, Node.js v26.12.1, Go 1.27.5 with CGO disabled. Each of 43 variants used its first configured size and seed 1. We rotated execution order between trials and between batches of ten steps. Each trial warmed up for 30 steps and measured 80 steps. Times exclude initialization and drawing. Each time is the median of three trial medians. The **ratio** divides previous time by current time. Above 1 means faster. The summary uses the median of the 43 ratios. Gzip totals use level 9 on each of 25 unique modules. [Raw measurements](loop-benchmarks.json)

All eight builds produced matching exported state after each trial. We also checked the first and last input sizes separately for 86 cases. Since the ray caster exports only the view and clock, we explicitly compared rendered pixels, triangle IDs and vertices. The checks cover these specific workloads and runtimes.

| Profile | Previous B | Current B | Previous gzip B | Current gzip B | Time ratio | Identical binaries |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Default | 172142 | 171728 | 78491 | 78600 | 1.000 | 18 |
| Shrink | 164059 | 163581 | 77531 | 77598 | 1.022 | 18 |
| Loops | 172954 | 172528 | 79199 | 79292 | 1.013 | 18 |
| Safe | 315570 | 311842 | 91602 | 91591 | 1.005 | 18 |

### What changed

The default output totaled 180,929 bytes before the previous [optimization round](https://github.com/multteog/cupbokki/blob/f47c3e7/docs/loop-benchmarks.md), then 172,142 bytes and now 171,728 bytes. The current default and size-oriented builds both reduced raw size, while gzip grew by 109 and 67 bytes respectively. The shared crowd code added 50 bytes to the default 3D crowd module. Byte-identical modules provide a check on timing variance. Small differences on those rows reflect runtime and measurement effects.

* **2D crowd.** In size mode, a single call to a private helper returning multiple values was charged for argument bindings without any credit for the type signature that could disappear. The estimate now includes this potential saving. The wandering step computes sequence seeds once per frame and shares an agent seed between the two axes. Flocking timings depend on which variants ran first, so the table uses the regular variant order.

* **3D ray casting.** Preserving wrapping pointer arithmetic added explicit additions to several loads. Typed records now describe the existing node and triangle layouts, letting the compiler use fixed field offsets. The pending stack stores distance and reference together. Shadow rays reuse reciprocal direction components within a row. The compiler still preserves wrapping additions for arbitrary pointers.

* **Reaction diffusion and 3D template.** A rolling column counter removes repeated integer remainders. Cell pointers and per-step coefficients reduce repeated loads. The template reads named fields and reuses normalized quaternion components to compute box support.

* **FFT and image filters.** Each FFT stage advances a twiddle index by a fixed stride and reuses both complex operands. Image kernels read the filter settings and output base once per step. Blur skips the branches for other filters. These are opportunities found while investigating variable timings. The earlier slowdowns in these two kernels were inconsistent across runs.

### Wasm sizes in bytes

| Scene | Default old | Default new | Shrink old | Shrink new | Loops old | Loops new | Safe old | Safe new |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d | 9124 | 9124 | 9114 | 9114 | 9166 | 9166 | 14027 | 14027 |
| compression | 1091 | 1091 | 1089 | 1089 | 1095 | 1095 | 2003 | 2003 |
| crowd-2d | 17405 | 17389 | 14426 | 14399 | 17533 | 17517 | 29121 | 29105 |
| crowd-3d | 25211 | 25261 | 22650 | 22647 | 25335 | 25385 | 39235 | 39285 |
| fft | 811 | 766 | 809 | 764 | 811 | 766 | 1306 | 1145 |
| fluid-2d | 6679 | 6679 | 6633 | 6633 | 6679 | 6679 | 10528 | 10528 |
| fractal | 1161 | 1161 | 1159 | 1159 | 1161 | 1161 | 1562 | 1562 |
| image | 1539 | 1506 | 1537 | 1504 | 1547 | 1506 | 2347 | 2014 |
| neural | 1385 | 1385 | 1383 | 1383 | 1393 | 1393 | 2550 | 2550 |
| pathfinding-2d | 17958 | 17958 | 17568 | 17568 | 17998 | 17998 | 36461 | 36461 |
| pathfinding-3d | 9114 | 9114 | 8820 | 8820 | 9142 | 9142 | 18883 | 18883 |
| pathtracing | 3290 | 3290 | 3100 | 3100 | 3294 | 3294 | 5232 | 5232 |
| physics-2d | 15271 | 15271 | 15073 | 15073 | 15295 | 15295 | 31351 | 31351 |
| physics-3d | 21004 | 21004 | 20868 | 20868 | 21108 | 21108 | 51480 | 51480 |
| rasterizer | 2770 | 2770 | 2768 | 2768 | 2782 | 2782 | 5983 | 5983 |
| raycasting-2d | 9515 | 9515 | 9186 | 9186 | 9555 | 9555 | 16531 | 16531 |
| raycasting-3d | 10854 | 10789 | 10803 | 10738 | 10930 | 10865 | 18698 | 18052 |
| raytracing | 3290 | 3290 | 3100 | 3100 | 3294 | 3294 | 5232 | 5232 |
| reaction | 804 | 753 | 802 | 751 | 824 | 765 | 1321 | 1041 |
| smoke | 1948 | 1948 | 1946 | 1946 | 2024 | 2024 | 3924 | 3924 |
| sorting | 949 | 949 | 947 | 947 | 949 | 949 | 1558 | 1558 |
| template | 1414 | 1414 | 1408 | 1408 | 1414 | 1414 | 1804 | 1804 |
| template-3d | 2433 | 2179 | 2206 | 1952 | 2437 | 2187 | 5317 | 2975 |
| terrain-3d | 5933 | 5933 | 5477 | 5477 | 5999 | 5999 | 7346 | 7346 |
| voxels | 1189 | 1189 | 1187 | 1187 | 1189 | 1189 | 1770 | 1770 |

### Default and size-oriented builds

| Scene / variant | Count | Default old ms | Default new ms | Ratio | Shrink old ms | Shrink new ms | Ratio |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d / default | 4096 | 0.49660 | 0.53090 | 0.935 | 0.60225 | 0.61000 | 0.987 |
| compression / rle | 16384 | 0.01980 | 0.02515 | 0.787 | 0.02595 | 0.02450 | 1.059 |
| compression / lz | 16384 | 0.07005 | 0.07550 | 0.928 | 0.07095 | 0.06540 | 1.085 |
| crowd-2d / crossing-4 | 5000 | 2.43195 | 2.43885 | 0.997 | 2.49710 | 2.44405 | 1.022 |
| crowd-2d / crossing-2 | 5000 | 2.64920 | 2.88345 | 0.919 | 2.90970 | 2.79540 | 1.041 |
| crowd-2d / circle-swap | 5000 | 2.56780 | 2.51105 | 1.023 | 2.61775 | 2.53145 | 1.034 |
| crowd-2d / evacuation | 5000 | 1.80210 | 1.90080 | 0.948 | 1.90635 | 1.80915 | 1.054 |
| crowd-2d / flocking | 5000 | 0.54620 | 0.54770 | 0.997 | 0.61930 | 0.57350 | 1.080 |
| crowd-3d / flock | 4000 | 0.69560 | 0.69275 | 1.004 | 0.68960 | 0.69175 | 0.997 |
| crowd-3d / terrain | 4000 | 3.04645 | 3.00995 | 1.012 | 3.01685 | 2.94270 | 1.025 |
| fft / default | 2048 | 0.03880 | 0.02870 | 1.352 | 0.03935 | 0.02770 | 1.421 |
| fluid-2d / default | 4000 | 2.23345 | 2.29430 | 0.973 | 2.29715 | 2.28355 | 1.006 |
| fractal / default | 14400 | 0.22825 | 0.22745 | 1.004 | 0.22965 | 0.22870 | 1.004 |
| image / scalar | 921600 | 19.88400 | 15.68250 | 1.268 | 20.27760 | 15.25575 | 1.329 |
| image / simd | 921600 | 3.51005 | 2.88755 | 1.216 | 3.51655 | 2.88440 | 1.219 |
| neural / default | 128 | 0.01400 | 0.01410 | 0.993 | 0.01400 | 0.01400 | 1.000 |
| pathfinding-2d / grid | 16 | 9.75430 | 9.79965 | 0.995 | 9.64710 | 9.80810 | 0.984 |
| pathfinding-2d / jump | 64 | 16.16625 | 16.26470 | 0.994 | 16.60880 | 16.48640 | 1.007 |
| pathfinding-2d / mesh | 256 | 9.11250 | 9.03895 | 1.008 | 8.98525 | 9.01235 | 0.997 |
| pathfinding-3d / default | 256 | 3.51435 | 3.54515 | 0.991 | 3.40390 | 3.44950 | 0.987 |
| pathtracing / default | 9216 | 1.59935 | 1.57820 | 1.013 | 1.59740 | 1.58510 | 1.008 |
| physics-2d / default | 2500 | 0.62580 | 0.66945 | 0.935 | 0.67835 | 0.63300 | 1.072 |
| physics-3d / default | 2000 | 0.52550 | 0.52005 | 1.010 | 0.48600 | 0.48635 | 0.999 |
| rasterizer / default | 16384 | 1.98520 | 2.01215 | 0.987 | 2.00520 | 1.96570 | 1.020 |
| raycasting-2d / brute-force | 8192 | 23.51290 | 23.51085 | 1.000 | 23.48945 | 23.49860 | 1.000 |
| raycasting-2d / grid | 32768 | 1.79570 | 1.68600 | 1.065 | 1.65745 | 1.76560 | 0.939 |
| raycasting-2d / hierarchy | 32768 | 4.46335 | 4.59590 | 0.971 | 4.53225 | 4.56085 | 0.994 |
| raycasting-2d / tile-map | 32768 | 1.97920 | 1.99485 | 0.992 | 2.00470 | 1.96665 | 1.019 |
| raycasting-3d / moving | 32400 | 11.06115 | 10.60340 | 1.043 | 11.01460 | 10.64550 | 1.035 |
| raycasting-3d / still | 32400 | 6.00575 | 5.61290 | 1.070 | 6.03170 | 5.66525 | 1.065 |
| raycasting-3d / moving-4k | 32400 | 5.36820 | 5.06985 | 1.059 | 5.37420 | 5.09045 | 1.056 |
| raycasting-3d / moving-64k | 32400 | 27.25440 | 26.33725 | 1.035 | 26.47230 | 27.37540 | 0.967 |
| raycasting-3d / moving-256k | 32400 | 70.19120 | 72.25615 | 0.971 | 71.14645 | 76.98790 | 0.924 |
| raycasting-3d / still-256k | 32400 | 9.27720 | 9.15070 | 1.014 | 10.18115 | 9.17065 | 1.110 |
| raytracing / default | 9216 | 0.35140 | 0.35175 | 0.999 | 0.35415 | 0.35600 | 0.995 |
| reaction / default | 16384 | 0.24735 | 0.16515 | 1.498 | 0.22685 | 0.15350 | 1.478 |
| smoke / default | 4096 | 0.19590 | 0.20330 | 0.964 | 0.20245 | 0.19770 | 1.024 |
| sorting / radix | 4096 | 0.03750 | 0.02695 | 1.391 | 0.03630 | 0.03530 | 1.028 |
| sorting / merge | 4096 | 0.17700 | 0.15910 | 1.113 | 0.17210 | 0.15445 | 1.114 |
| template / default | 1000 | 0.44145 | 0.44905 | 0.983 | 0.45105 | 0.43535 | 1.036 |
| template-3d / default | 4000 | 0.02890 | 0.02605 | 1.109 | 0.02890 | 0.02605 | 1.109 |
| terrain-3d / default | 131072 | 3.44070 | 3.38685 | 1.016 | 3.37210 | 3.65205 | 0.923 |
| voxels / default | 8192 | 0.02130 | 0.02140 | 0.995 | 0.02145 | 0.02150 | 0.998 |

### Level 2 with and without checked access

| Scene / variant | Count | Loops old ms | Loops new ms | Ratio | Safe old ms | Safe new ms | Ratio |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d / default | 4096 | 0.60055 | 0.43630 | 1.376 | 0.47950 | 0.46160 | 1.039 |
| compression / rle | 16384 | 0.02605 | 0.02260 | 1.153 | 0.02980 | 0.02770 | 1.076 |
| compression / lz | 16384 | 0.06475 | 0.06570 | 0.986 | 0.08410 | 0.08215 | 1.024 |
| crowd-2d / crossing-4 | 5000 | 2.51260 | 2.53475 | 0.991 | 2.96425 | 2.91185 | 1.018 |
| crowd-2d / crossing-2 | 5000 | 2.92480 | 2.79520 | 1.046 | 3.35995 | 3.47780 | 0.966 |
| crowd-2d / circle-swap | 5000 | 2.73630 | 2.64605 | 1.034 | 3.17345 | 3.02775 | 1.048 |
| crowd-2d / evacuation | 5000 | 1.87230 | 1.81075 | 1.034 | 2.19495 | 2.17185 | 1.011 |
| crowd-2d / flocking | 5000 | 0.54305 | 0.54155 | 1.003 | 0.57875 | 0.57550 | 1.006 |
| crowd-3d / flock | 4000 | 0.68835 | 0.69290 | 0.993 | 0.69420 | 0.69155 | 1.004 |
| crowd-3d / terrain | 4000 | 2.99550 | 3.05190 | 0.982 | 3.57480 | 3.52755 | 1.013 |
| fft / default | 2048 | 0.03870 | 0.02895 | 1.337 | 0.04100 | 0.03220 | 1.273 |
| fluid-2d / default | 4000 | 2.17100 | 1.80615 | 1.202 | 2.45880 | 2.46255 | 0.998 |
| fractal / default | 14400 | 0.22870 | 0.22790 | 1.004 | 0.23035 | 0.22940 | 1.004 |
| image / scalar | 921600 | 17.80000 | 14.68950 | 1.212 | 24.75715 | 18.35165 | 1.349 |
| image / simd | 921600 | 3.51725 | 2.90880 | 1.209 | 4.45150 | 3.33945 | 1.333 |
| neural / default | 128 | 0.01400 | 0.01400 | 1.000 | 0.01550 | 0.01550 | 1.000 |
| pathfinding-2d / grid | 16 | 9.77440 | 9.86200 | 0.991 | 10.06145 | 10.05550 | 1.001 |
| pathfinding-2d / jump | 64 | 15.85505 | 15.88005 | 0.998 | 17.67185 | 18.20150 | 0.971 |
| pathfinding-2d / mesh | 256 | 9.19695 | 9.08295 | 1.013 | 9.48575 | 9.43825 | 1.005 |
| pathfinding-3d / default | 256 | 3.55535 | 3.50500 | 1.014 | 3.63390 | 3.67720 | 0.988 |
| pathtracing / default | 9216 | 1.61045 | 1.58830 | 1.014 | 1.63730 | 1.63740 | 1.000 |
| physics-2d / default | 2500 | 0.64405 | 0.68150 | 0.945 | 0.70525 | 0.70895 | 0.995 |
| physics-3d / default | 2000 | 0.48430 | 0.45705 | 1.060 | 0.59480 | 0.55880 | 1.064 |
| rasterizer / default | 16384 | 1.98955 | 2.01350 | 0.988 | 2.04775 | 2.05205 | 0.998 |
| raycasting-2d / brute-force | 8192 | 23.50240 | 23.50970 | 1.000 | 23.49060 | 23.52550 | 0.999 |
| raycasting-2d / grid | 32768 | 1.53255 | 2.07950 | 0.737 | 2.41710 | 1.74650 | 1.384 |
| raycasting-2d / hierarchy | 32768 | 4.27195 | 4.53450 | 0.942 | 4.69830 | 5.00320 | 0.939 |
| raycasting-2d / tile-map | 32768 | 2.00385 | 1.99585 | 1.004 | 2.26350 | 2.27310 | 0.996 |
| raycasting-3d / moving | 32400 | 10.74405 | 9.74880 | 1.102 | 12.03760 | 11.68485 | 1.030 |
| raycasting-3d / still | 32400 | 6.00010 | 5.60160 | 1.071 | 6.10905 | 5.63555 | 1.084 |
| raycasting-3d / moving-4k | 32400 | 5.35725 | 5.05820 | 1.059 | 5.49445 | 5.12620 | 1.072 |
| raycasting-3d / moving-64k | 32400 | 27.55655 | 26.48190 | 1.041 | 28.15345 | 30.49555 | 0.923 |
| raycasting-3d / moving-256k | 32400 | 85.40570 | 76.39500 | 1.118 | 77.85045 | 78.21685 | 0.995 |
| raycasting-3d / still-256k | 32400 | 10.64050 | 10.53925 | 1.010 | 9.99685 | 9.80730 | 1.019 |
| raytracing / default | 9216 | 0.35225 | 0.35220 | 1.000 | 0.35840 | 0.35815 | 1.001 |
| reaction / default | 16384 | 0.24120 | 0.16125 | 1.496 | 0.31030 | 0.19665 | 1.578 |
| smoke / default | 4096 | 0.19170 | 0.20150 | 0.951 | 0.21895 | 0.22045 | 0.993 |
| sorting / radix | 4096 | 0.03885 | 0.02980 | 1.304 | 0.05170 | 0.05005 | 1.033 |
| sorting / merge | 4096 | 0.17145 | 0.15990 | 1.072 | 0.18470 | 0.16190 | 1.141 |
| template / default | 1000 | 0.43550 | 0.43105 | 1.010 | 0.44055 | 0.44240 | 0.996 |
| template-3d / default | 4000 | 0.02880 | 0.02510 | 1.147 | 0.03580 | 0.02630 | 1.361 |
| terrain-3d / default | 131072 | 3.08165 | 3.20985 | 0.960 | 3.38745 | 3.64355 | 0.930 |
| voxels / default | 8192 | 0.02140 | 0.02140 | 1.000 | 0.02440 | 0.02430 | 1.004 |

## Reproduction

Run from the repository root at `a4c9528` to reproduce the historical comparison. Later versions [refit the ray casting hierarchy](raycast-refit.md) and may select a different triangle on a shared edge. Use a separate directory for the reference compiler. On Windows use the corresponding .exe paths. Add `--smoke` to the final command to check both input sizes with one warm-up and three measured steps.

```sh
export CGO_ENABLED=0
git worktree add --detach ../cupbokki-reference f47c3e7abdbb073fd1d79b1642545b4f3394541d
(cd ../cupbokki-reference && go build -trimpath -buildvcs=false ./command/cupbokki)
go build -trimpath -buildvcs=false ./command/cupbokki
node tests/quality/examples.mjs ../cupbokki-reference/cupbokki ./cupbokki ../cupbokki-reference > comparison.json
```

## Deployment considerations

For a controlled deployment, pin the compiler revision and flags. Keep a tested level 1 artifact for rollback and compare output and timings in each target runtime before enabling level 2. The Node measurements do not establish browser, mobile or server performance.

The language [documents unchecked array indices, null pointers and stack recovery](language.md#14-memory). Validate lengths and pointers at the host boundary. A memory limit alone cannot protect adjacent objects. Discard a trapped instance or follow the documented stack recovery procedure. Bound compilation and execution separately when accepting external input.

This is a pre-release. Linux and Windows x64 executables are included. macOS executables are added after separate native verification. An application depending on stable compiler behavior across upgrades should maintain its own compatibility tests and review changes before upgrading.
