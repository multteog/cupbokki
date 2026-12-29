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

We compiled identical source files with [cf61139](https://github.com/multteog/cupbokki/tree/cf61139a2d4317e5fa3663272b9cfd1a78c2ce9f) and the current source. **Default** uses level 1. **Shrink** compares the previous default with the current `--shrink` build. **Loops** uses `--optimize 2` on both compilers. **Safe** adds `--safe` to level 2 on both. The size preference applies an estimated byte budget to automatic inlining, including calls inside loops. It does not guarantee a smaller file for every input.

Windows x64, AMD Ryzen AI Max+ 395, Node.js v26.12.1. Each of the 43 variants used its first configured benchmark size and seed 1. We rotated execution order, warmed up for 30 steps and timed 80 steps in each of three trials. Times are medians of three per-trial median step times. Initialization and rendering are excluded. We compared exported state after every trial. A separate smoke test compared the first and last sizes for each variant (86 cases). Both checks passed. They do not prove equivalence for arbitrary inputs.

**Ratio** is previous time divided by current time. Values above 1 indicate shorter execution. The summary gives the median across variants. Small differences can reflect timing noise. Sizes sum 25 unique modules. Gzip compresses each module separately at level 9. [Raw measurements](loop-benchmarks.json)

| Build | Previous B | Current B | Previous gzip B | Current gzip B | Ratio |
| --- | ---: | ---: | ---: | ---: | ---: |
| Default | 180929 | 172142 | 79980 | 78491 | 0.998 |
| Shrink | 180929 | 164059 | 79980 | 77531 | 0.998 |
| Loops | 181813 | 172954 | 80688 | 79199 | 0.992 |
| Safe | 329859 | 315570 | 92822 | 91602 | 1.000 |

The default build shrank 16 modules, grew 8 and left one unchanged. The checked level 2 build shrank all 25. These size changes did not yield a consistent runtime gain. In particular, the size preference slowed crowd-2d flocking. In a follow-up with 50 warm-up steps, 150 timed steps and five trials, its ratio was 0.885×. The level 2 image scalar ratio changed from 0.918× to 0.993× on repetition, and still-256k ray casting changed from 0.839× to 0.958×. The follow-up covered seven selected cases during other checks and is excluded from the tables. Benchmark the intended workload before choosing a profile.

### Module sizes in bytes

| Scene | Default old | Default new | Shrink | Loops old | Loops new | Safe old | Safe new |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d | 9268 | 9124 | 9114 | 9312 | 9166 | 14399 | 14027 |
| compression | 1088 | 1091 | 1089 | 1092 | 1095 | 2008 | 2003 |
| crowd-2d | 18865 | 17405 | 14426 | 19007 | 17533 | 31041 | 29121 |
| crowd-3d | 27349 | 25211 | 22650 | 27485 | 25335 | 42193 | 39235 |
| fft | 815 | 811 | 809 | 815 | 811 | 1310 | 1306 |
| fluid-2d | 6981 | 6679 | 6633 | 6981 | 6679 | 10995 | 10528 |
| fractal | 1161 | 1161 | 1159 | 1161 | 1161 | 1588 | 1562 |
| image | 1517 | 1539 | 1537 | 1529 | 1547 | 2357 | 2347 |
| neural | 1381 | 1385 | 1383 | 1391 | 1393 | 2599 | 2550 |
| pathfinding-2d | 19300 | 17958 | 17568 | 19342 | 17998 | 37696 | 36461 |
| pathfinding-3d | 10414 | 9114 | 8820 | 10444 | 9142 | 19899 | 18883 |
| pathtracing | 3298 | 3290 | 3100 | 3302 | 3294 | 5238 | 5232 |
| physics-2d | 16122 | 15271 | 15073 | 16148 | 15295 | 32892 | 31351 |
| physics-3d | 21755 | 21004 | 20868 | 21865 | 21108 | 53620 | 51480 |
| rasterizer | 2644 | 2770 | 2768 | 2656 | 2782 | 6064 | 5983 |
| raycasting-2d | 9902 | 9515 | 9186 | 9944 | 9555 | 17464 | 16531 |
| raycasting-3d | 10826 | 10854 | 10803 | 10904 | 10930 | 19052 | 18698 |
| raytracing | 3298 | 3290 | 3100 | 3302 | 3294 | 5238 | 5232 |
| reaction | 797 | 804 | 802 | 819 | 824 | 1325 | 1321 |
| smoke | 1941 | 1948 | 1946 | 2037 | 2024 | 4019 | 3924 |
| sorting | 948 | 949 | 947 | 948 | 949 | 1562 | 1558 |
| template | 1600 | 1414 | 1408 | 1600 | 1414 | 2064 | 1804 |
| template-3d | 2448 | 2433 | 2206 | 2452 | 2437 | 5995 | 5317 |
| terrain-3d | 6020 | 5933 | 5477 | 6086 | 5999 | 7461 | 7346 |
| voxels | 1191 | 1189 | 1187 | 1191 | 1189 | 1780 | 1770 |

### Step times in milliseconds

| Scene / variant | Count | Default old | Default new | Shrink | Loops old | Loops new | Safe old | Safe new | Default × | Shrink × | Loops × | Safe × |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| cloth-3d / default | 4096 | 0.26825 | 0.27110 | 0.27130 | 0.26810 | 0.27040 | 0.29030 | 0.29085 | 0.989 | 0.989 | 0.991 | 0.998 |
| compression / rle | 16384 | 0.01180 | 0.01180 | 0.01180 | 0.01170 | 0.01170 | 0.01360 | 0.01360 | 1.000 | 1.000 | 1.000 | 1.000 |
| compression / lz | 16384 | 0.03430 | 0.03430 | 0.03430 | 0.03410 | 0.03420 | 0.04000 | 0.04000 | 1.000 | 1.000 | 0.997 | 1.000 |
| crowd-2d / crossing-4 | 5000 | 1.49875 | 1.39910 | 1.36120 | 1.35485 | 1.49750 | 1.57795 | 1.58125 | 1.071 | 1.101 | 0.905 | 0.998 |
| crowd-2d / crossing-2 | 5000 | 1.37810 | 1.41020 | 1.46690 | 1.37140 | 1.40695 | 1.58920 | 1.59405 | 0.977 | 0.939 | 0.975 | 0.997 |
| crowd-2d / circle-swap | 5000 | 1.30285 | 1.30860 | 1.36140 | 1.31020 | 1.33725 | 1.52540 | 1.48720 | 0.996 | 0.957 | 0.980 | 1.026 |
| crowd-2d / evacuation | 5000 | 1.02925 | 1.02125 | 1.03410 | 1.03085 | 1.06790 | 1.20515 | 1.17365 | 1.008 | 0.995 | 0.965 | 1.027 |
| crowd-2d / flocking | 5000 | 0.33765 | 0.33845 | 0.38330 | 0.33910 | 0.33805 | 0.35895 | 0.35905 | 0.998 | 0.881 | 1.003 | 1.000 |
| crowd-3d / flock | 4000 | 0.43355 | 0.43655 | 0.43450 | 0.43255 | 0.43540 | 0.44765 | 0.45435 | 0.993 | 0.998 | 0.993 | 0.985 |
| crowd-3d / terrain | 4000 | 1.61265 | 1.61560 | 1.61555 | 1.62190 | 1.61860 | 1.83670 | 1.79470 | 0.998 | 0.998 | 1.002 | 1.023 |
| fft / default | 2048 | 0.02730 | 0.02640 | 0.02780 | 0.02710 | 0.02770 | 0.02890 | 0.03065 | 1.034 | 0.982 | 0.978 | 0.943 |
| fluid-2d / default | 4000 | 1.08065 | 1.07870 | 1.07370 | 1.06880 | 1.07035 | 1.11140 | 1.12250 | 1.002 | 1.006 | 0.999 | 0.990 |
| fractal / default | 14400 | 0.13290 | 0.13300 | 0.13315 | 0.13330 | 0.13350 | 0.13480 | 0.13440 | 0.999 | 0.998 | 0.999 | 1.003 |
| image / scalar | 921600 | 8.93610 | 8.95315 | 9.04365 | 8.83055 | 9.62260 | 10.76550 | 10.90145 | 0.998 | 0.988 | 0.918 | 0.988 |
| image / simd | 921600 | 2.40495 | 2.39685 | 2.39730 | 2.40335 | 2.40335 | 2.96025 | 2.93325 | 1.003 | 1.003 | 1.000 | 1.009 |
| neural / default | 128 | 0.00930 | 0.00930 | 0.00930 | 0.00930 | 0.00940 | 0.01020 | 0.01030 | 1.000 | 1.000 | 0.989 | 0.990 |
| pathfinding-2d / grid | 16 | 5.57520 | 5.71755 | 5.68395 | 5.54975 | 5.70090 | 5.92290 | 5.93970 | 0.975 | 0.981 | 0.973 | 0.997 |
| pathfinding-2d / jump | 64 | 9.66250 | 9.54965 | 9.92135 | 9.52905 | 9.97680 | 10.99545 | 10.55555 | 1.012 | 0.974 | 0.955 | 1.042 |
| pathfinding-2d / mesh | 256 | 5.33855 | 5.47615 | 5.38375 | 5.33465 | 5.49835 | 5.70520 | 5.62565 | 0.975 | 0.992 | 0.970 | 1.014 |
| pathfinding-3d / default | 256 | 1.93105 | 1.94760 | 1.90220 | 1.92100 | 1.94115 | 2.01825 | 1.97795 | 0.992 | 1.015 | 0.990 | 1.020 |
| pathtracing / default | 9216 | 0.87815 | 0.87795 | 0.87800 | 0.87690 | 0.87615 | 0.87215 | 0.87300 | 1.000 | 1.000 | 1.001 | 0.999 |
| physics-2d / default | 2500 | 0.33220 | 0.34360 | 0.34590 | 0.33525 | 0.34490 | 0.36440 | 0.35725 | 0.967 | 0.960 | 0.972 | 1.020 |
| physics-3d / default | 2000 | 0.24855 | 0.24995 | 0.25055 | 0.25225 | 0.25875 | 0.28255 | 0.28230 | 0.994 | 0.992 | 0.975 | 1.001 |
| rasterizer / default | 16384 | 0.99590 | 1.00130 | 1.00225 | 0.99455 | 0.99970 | 1.02400 | 1.02090 | 0.995 | 0.994 | 0.995 | 1.003 |
| raycasting-2d / brute-force | 8192 | 13.94955 | 13.94890 | 13.95060 | 13.95000 | 13.94955 | 13.96035 | 13.96565 | 1.000 | 1.000 | 1.000 | 1.000 |
| raycasting-2d / grid | 32768 | 0.88420 | 0.88715 | 0.88530 | 0.88860 | 0.89160 | 0.95445 | 0.95550 | 0.997 | 0.999 | 0.997 | 0.999 |
| raycasting-2d / hierarchy | 32768 | 2.11065 | 2.12075 | 2.11590 | 2.10225 | 2.11965 | 2.20100 | 2.20610 | 0.995 | 0.998 | 0.992 | 0.998 |
| raycasting-2d / tile-map | 32768 | 0.90640 | 0.92205 | 0.91640 | 0.90705 | 0.92015 | 0.96575 | 0.97330 | 0.983 | 0.989 | 0.986 | 0.992 |
| raycasting-3d / moving | 32400 | 5.35050 | 5.36345 | 5.35465 | 5.39420 | 5.38045 | 5.57250 | 5.56915 | 0.998 | 0.999 | 1.003 | 1.001 |
| raycasting-3d / still | 32400 | 3.53175 | 3.53135 | 3.54735 | 3.57340 | 3.58470 | 3.63900 | 3.63360 | 1.000 | 0.996 | 0.997 | 1.001 |
| raycasting-3d / moving-4k | 32400 | 4.28030 | 4.25145 | 4.35185 | 4.33240 | 4.37450 | 4.54550 | 4.49770 | 1.007 | 0.984 | 0.990 | 1.011 |
| raycasting-3d / moving-64k | 32400 | 13.01535 | 13.16050 | 12.91235 | 12.99125 | 13.10050 | 13.58060 | 13.63780 | 0.989 | 1.008 | 0.992 | 0.996 |
| raycasting-3d / moving-256k | 32400 | 44.58260 | 45.38755 | 45.48555 | 44.74725 | 45.92700 | 48.47200 | 48.26390 | 0.982 | 0.980 | 0.974 | 1.004 |
| raycasting-3d / still-256k | 32400 | 6.33870 | 6.71085 | 6.85950 | 7.63575 | 9.10460 | 8.74445 | 8.52270 | 0.945 | 0.924 | 0.839 | 1.026 |
| raytracing / default | 9216 | 0.33520 | 0.33535 | 0.33845 | 0.33530 | 0.33540 | 0.34275 | 0.34280 | 1.000 | 0.990 | 1.000 | 1.000 |
| reaction / default | 16384 | 0.09130 | 0.09620 | 0.09600 | 0.08370 | 0.08880 | 0.11610 | 0.11600 | 0.949 | 0.951 | 0.943 | 1.001 |
| smoke / default | 4096 | 0.12980 | 0.12850 | 0.12950 | 0.12540 | 0.12510 | 0.13540 | 0.13530 | 1.010 | 1.002 | 1.002 | 1.001 |
| sorting / radix | 4096 | 0.02130 | 0.02130 | 0.02130 | 0.02130 | 0.02130 | 0.02750 | 0.02750 | 1.000 | 1.000 | 1.000 | 1.000 |
| sorting / merge | 4096 | 0.16545 | 0.17090 | 0.15995 | 0.16215 | 0.16815 | 0.16970 | 0.17040 | 0.968 | 1.034 | 0.964 | 0.996 |
| template / default | 1000 | 0.40375 | 0.40350 | 0.40390 | 0.40345 | 0.40360 | 0.40360 | 0.40320 | 1.001 | 1.000 | 1.000 | 1.001 |
| template-3d / default | 4000 | 0.02520 | 0.02690 | 0.02690 | 0.02500 | 0.02680 | 0.03230 | 0.03300 | 0.937 | 0.937 | 0.933 | 0.979 |
| terrain-3d / default | 131072 | 2.61420 | 2.61535 | 2.61485 | 2.61235 | 2.61535 | 2.70940 | 2.71615 | 1.000 | 1.000 | 0.999 | 0.998 |
| voxels / default | 8192 | 0.01840 | 0.01860 | 0.01840 | 0.01860 | 0.01860 | 0.02110 | 0.02100 | 0.989 | 1.000 | 1.000 | 1.005 |

## Reproduction

Run from the repository root. Use a separate directory for the reference compiler. On Windows use the corresponding .exe paths. Add `--smoke` to the final command to check both input sizes with one warm-up and three measured steps.

```sh
export CGO_ENABLED=0
git worktree add --detach ../cupbokki-reference cf61139a2d4317e5fa3663272b9cfd1a78c2ce9f
(cd ../cupbokki-reference && go build -trimpath -buildvcs=false ./command/cupbokki)
go build -trimpath -buildvcs=false ./command/cupbokki
node tests/quality/examples.mjs ../cupbokki-reference/cupbokki ./cupbokki > comparison.json
```

## Deployment considerations

For a controlled deployment, pin the compiler revision and flags. Keep a tested level 1 artifact for rollback and compare output and timings in each target runtime before enabling level 2. The Node measurements do not establish browser, mobile or server performance.

The language [documents unchecked array indices, null pointers and stack recovery](language.md#14-memory). Validate lengths and pointers at the host boundary. A memory limit alone cannot protect adjacent objects. Discard a trapped instance or follow the documented stack recovery procedure. Bound compilation and execution separately when accepting external input.

This is a pre-release. Linux and Windows x64 executables are included. macOS executables are added after separate native verification. An application depending on stable compiler behavior across upgrades should maintain its own compatibility tests and review changes before upgrading.
