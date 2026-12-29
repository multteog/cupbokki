# 3D ray casting with moving geometry

## Combined compiler and scene changes

Both [0a51952](https://github.com/multteog/cupbokki/tree/0a51952) and [815b798](https://github.com/multteog/cupbokki/tree/815b798) refit the BVH after initial construction. Each compiler built its own revision of the scene. The comparison includes changes to partitioning, static subtree reuse, traversal, shading and Wasm generation. The sections below isolate individual changes.

### Default build

| Preset | First build ms | Update ms | Trace ms | Full step ms |
| --- | ---: | ---: | ---: | ---: |
| moving-256k | 35.877 → 31.143 | 2.250 → 1.385 | 5.950 → 5.355 | 8.218 → 6.797 |
| moving-64k | 8.124 → 6.907 | 0.350 → 0.280 | 4.070 → 3.790 | 4.419 → 4.072 |
| moving (16k) | 1.920 → 1.908 | 0.080 → 0.070 | 3.400 → 3.150 | 3.487 → 3.217 |
| moving-4k | 0.376 → 0.324 | 0.020 → 0.020 | 2.660 → 2.480 | 2.685 → 2.493 |
| still-256k | 36.586 → 31.993 | — | 5.290 → 4.770 | 5.291 → 4.767 |
| still (16k) | 2.110 → 1.546 | — | 3.320 → 3.090 | 3.323 → 3.087 |

### Size-oriented build (`--shrink`)

| Preset | First build ms | Update ms | Trace ms | Full step ms |
| --- | ---: | ---: | ---: | ---: |
| moving-256k | 36.265 → 32.359 | 2.250 → 1.415 | 5.965 → 5.420 | 8.407 → 6.931 |
| moving-64k | 8.221 → 6.934 | 0.340 → 0.280 | 4.080 → 3.850 | 4.425 → 4.132 |
| moving (16k) | 1.859 → 1.538 | 0.080 → 0.070 | 3.390 → 3.210 | 3.467 → 3.281 |
| moving-4k | 0.519 → 0.437 | 0.020 → 0.020 | 2.650 → 2.510 | 2.673 → 2.525 |
| still-256k | 36.135 → 31.499 | — | 5.335 → 4.865 | 5.336 → 4.865 |
| still (16k) | 1.826 → 1.546 | — | 3.320 → 3.130 | 3.324 → 3.133 |

| Module | Wasm bytes | gzip level 9 bytes |
| --- | ---: | ---: |
| Default | 11,249 → 10,564 | 5,639 → 5,421 |
| `--shrink` | 11,198 → 10,186 | 5,666 → 5,424 |

Windows x64, Ryzen AI Max+ 395, Node.js 26.12.1, seed 1, 32,400 pixels. The first build measures only `buildHierarchy` on fresh instances after two warm-ups per version. The table shows medians of 101 instances for moving-4k and 11 for other presets. The middle 50% of moving-4k times overlapped substantially (default 0.373–0.514 → 0.319–0.532 ms, `--shrink` 0.371–0.623 → 0.314–0.538 ms). The first-build improvement is clearer at 256k.

Frame times are medians of five trial medians, each with 24 warm-up and 80 timed steps, alternating run order. Each column is measured separately. In each build mode, triangle IDs and colors matched for 20,217,600 pixels across the first trial's 104 frames per preset and another 972,000 pixels at initialization across all trials. Vertices and exported state matched too.

## Reusing triangle edges for shading

Compared with [f0c5b0e](https://github.com/multteog/cupbokki/tree/f0c5b0e), the renderer reads the two edge vectors that traversal already used for the hit. Their packed values use the same single-precision subtractions as the original shader. The JavaScript reference keeps its double-precision subtractions.

Primary rays share the camera origin. The output row temporarily holds leaf slots, then shading replaces each hit with the original triangle ID. Keeping primary and shadow traversal in separate passes was faster on small scenes than interleaving them pixel by pixel. Four temporary arrays remain per row, down from eight. Each array uses four bytes per column with the width rounded up to a multiple of four.

| Preset | First build ms | Update ms | Trace ms | Full step ms |
| --- | ---: | ---: | ---: | ---: |
| moving-256k | 31.273 → 31.134 | 1.440 → 1.400 | 5.795 → 5.420 | 7.222 → 6.870 |
| moving-64k | 6.909 → 6.894 | 0.270 → 0.270 | 3.840 → 3.830 | 4.120 → 4.114 |
| moving (16k) | 1.563 → 1.575 | 0.070 → 0.070 | 3.190 → 3.180 | 3.255 → 3.245 |
| moving-4k | 0.387 → 0.424 | 0.020 → 0.020 | 2.510 → 2.490 | 2.530 → 2.506 |
| still-256k | 31.386 → 30.994 | — | 5.255 → 4.985 | 5.258 → 4.985 |
| still (16k) | 1.542 → 1.529 | — | 3.145 → 3.100 | 3.145 → 3.097 |

Windows x64, Ryzen AI Max+ 395, Node.js 26.12.1, `--shrink`, seed 1, 32,400 pixels. Each frame column shows the median of five trial medians with 24 warm-up and 80 timed steps per trial. All 20,217,600 checked colors and hit IDs matched.

The BVH builder and refit code are unchanged. First builds use fresh instances after two warm-ups, 101 per version for moving-4k and 11 for each other preset. The middle half of moving-4k samples spanned 0.315–0.537 ms before and 0.310–0.532 ms after. Given this overlap and the small changes in trace time at 4k, the clearest benefit was on the 256k scenes.

| Build | Wasm bytes | gzip level 9 bytes |
| --- | ---: | ---: |
| Default | 10,858 → 10,564 | 5,530 → 5,421 |
| `--shrink` | 10,635 → 10,351 | 5,541 → 5,429 |
| `--optimize 2` | 10,934 → 10,632 | 5,601 → 5,488 |
| `--safe --optimize 2` | 18,122 → 17,578 | 6,388 → 6,223 |

## Reusing bin assignments and static bounds

Compared with [9dd5bac](https://github.com/multteog/cupbokki/tree/9dd5bac), the builder avoids a second lookup and rescaling of each triangle center during partitioning. It saves all three bin IDs by slot while filling the bins. When a swap brings a triangle in from the end, the next test reads that slot's saved bin. The centers and bin IDs fit in eight of the nine floats per triangle reserved for ray traversal. Packing overwrites them once splitting is complete. This removes a separate allocation of 16 bytes per triangle of capacity plus 16 bytes of padding.

The fourth SIMD lane of the center reduction tracks the largest original triangle ID below each internal node. A spare node word stores the result. During a refit the builder can keep the previous bounds when every ID in the subtree falls within the unchanged prefix. The initial build still computes all bounds.

| Preset | First build ms | Update ms | Trace ms | Full step ms |
| --- | ---: | ---: | ---: | ---: |
| moving-256k | 32.264 → 31.358 | 2.185 → 1.400 | 5.735 → 5.770 | 8.068 → 7.220 |
| moving-64k | 7.174 → 6.926 | 0.340 → 0.280 | 3.865 → 3.875 | 4.207 → 4.154 |
| moving (16k) | 1.596 → 1.520 | 0.080 → 0.070 | 3.220 → 3.230 | 3.305 → 3.294 |
| moving-4k | 0.452 → 0.315 | 0.020 → 0.020 | 2.510 → 2.510 | 2.531 → 2.527 |
| still-256k | 32.527 → 31.404 | — | 5.260 → 5.170 | 5.262 → 5.175 |
| still (16k) | 1.910 → 1.539 | — | 3.140 → 3.130 | 3.141 → 3.130 |

Windows x64, Ryzen AI Max+ 395, Node.js 26.12.1, `--shrink`, seed 1, 32,400 pixels. First builds use 11 fresh instances after two warm-ups. Frame medians use five trials with 24 warm-up and 80 timed steps each. Each column is measured independently. All 20,217,600 pixel colors and hit IDs matched. The traversal code is unchanged. The small trace differences go in both directions. Initial times vary even for identical geometry, as the two 16k results illustrate.

| Flags | Bytes before → after | gzip -9 bytes before → after |
| --- | ---: | ---: |
| Default | 10,839 → 10,875 | 5,515 → 5,544 |
| `--shrink` | 10,691 → 10,652 | 5,543 → 5,554 |
| `--optimize 2` | 10,915 → 10,951 | 5,589 → 5,617 |
| `--safe --optimize 2` | 18,338 → 18,139 | 6,391 → 6,400 |

## Initial build and traversal at `da05bc4`

This comparison starts at [0a51952](https://github.com/multteog/cupbokki/tree/0a51952), which already refits moving geometry. The Wasm builder now groups the two corners of each bin, skips collapsed axes, stores the weighted suffix cost once and compares the scaled center directly with the split threshold. A single bottom-up pass computes the child boxes for both initial construction and later updates. This removes separate box-merging paths for regular and fallback splits.

A fixed partition can make a ray cross more boxes as objects move. Using the same previous module and camera path, median node visits per frame for a full rebuild versus refitting rose from 305,728 to 308,101 (4k), 377,883 to 382,794 (16k) and 438,663 to 443,702 (64k). These increases of 0.8–1.3% explain some of the extra traversal work. They do not isolate all sources of timing variation.

The new traversal keeps the same tree. For each ray, the reciprocal direction signs determine which endpoints to swap. The first two SIMD lanes then hold entry distances and the other two hold exit distances. Parallel rays starting on a face retain the current interval on that axis. The common positive light direction skips all three swaps.

| Preset | First BVH build ms | Trace ms | Full step ms |
| --- | ---: | ---: | ---: |
| moving-256k | 36.736 → 33.701 | 5.990 → 5.800 | 8.540 → 8.185 |
| moving-64k | 8.146 → 7.239 | 4.120 → 3.890 | 4.473 → 4.245 |
| moving (16k) | 2.045 → 1.691 | 3.400 → 3.250 | 3.488 → 3.337 |
| moving-4k | 0.371 → 0.325 | 2.660 → 2.500 | 2.678 → 2.524 |
| still-256k | 36.504 → 32.885 | 6.380 → 6.130 | 6.381 → 6.130 |
| still (16k) | 1.799 → 1.828 | 3.355 → 3.200 | 3.355 → 3.202 |

Windows x64, Ryzen AI Max+ 395, Node.js 26.12.1, `--shrink`, seed 1, 32,400 pixels. First build measures only the initial `buildHierarchy()` call on each fresh instance, after placement and before rendering. The median uses 11 instances per version after two warm-ups. Static and moving presets with the same budget use the same initial geometry. The small increase for still-16k reversed in a separate 61-instance check (1.853 → 1.672 ms).

The trace and full step columns use five trial medians after 24 warm-up and 80 measured frames per trial, alternating execution order. The full step excludes loading, initialization and display. The first trial compared all 104 frames per preset. State, vertices, hit IDs and RGBA pixels matched exactly across 20,217,600 pixels. The other 24 default example binaries were unchanged.

| Flags | Bytes before → after | gzip -9 bytes before → after |
| --- | ---: | ---: |
| Default | 11,249 → 10,839 | 5,639 → 5,515 |
| `--shrink` | 11,198 → 10,788 | 5,666 → 5,536 |
| `--optimize 2` | 11,325 → 10,915 | 5,713 → 5,589 |
| `--safe --optimize 2` | 18,727 → 18,338 | 6,465 → 6,391 |

## Earlier comparison with a full rebuild

The `moving-256k` preset uses a triangle budget. Seed 1 generates 243,056 triangles, including 102,152 fixed terrain triangles and 228 moving objects. The initial hierarchy has 72,550 internal nodes.

The old **build ms** counter included object placement and the entire hierarchy build. An earlier run measured 38.79 ms. In a separate diagnostic build we split the original code at the boundaries of the build phases. Medians over 80 frames after 24 warm-up frames were 0.34 ms for placement, 0.52 ms for bounds and initial order, **33.99 ms for recursive partitioning** and 2.52 ms for packing. Ray traversal took 7.90 ms outside that counter. These independent medians need not add up to the paired measurements below.

Each split scans a range of triangle centers, fills eight bins on each of three axes, evaluates surface area costs and partitions the range. This repeats down the tree, including the terrain. The boxes rotate and the spheres move up and down without changing triangle IDs. Both backends now build once at initialization, keep leaf order and update the bounds from children to parents. They skip repacking terrain. Wasm reuses build scratch for aggregate boxes and reads the original vertices to avoid rounding when reconstructing endpoints. Restoring time and camera state uses the same topology. Geometry with a different triangle set requires a new build.

### Paired measurements

Windows x64, Ryzen AI Max+ 395, Node.js 26.12.1, `--shrink`, 32,400 pixels, seed 1, 1/60 s steps. Each entry is the median of five trial medians, with 24 warm-up and 80 measured steps per trial. Execution order alternates. Total includes advancing time, updating geometry and tracing into the pixel buffer. Initialization and display are excluded. Stage counters round to 0.01 ms before aggregation.

| Preset | Update ms before → after | Trace ms before → after | Total ms before → after | Before ÷ after |
| --- | ---: | ---: | ---: | ---: |
| moving-256k | 37.050 → 2.325 | 7.790 → 6.325 | 44.825 → 8.806 | 5.09× |
| moving-64k | 8.330 → 0.400 | 4.170 → 4.315 | 12.493 → 4.724 | 2.64× |
| moving (16k) | 1.840 → 0.080 | 3.380 → 3.430 | 5.220 → 3.516 | 1.48× |
| moving-4k | 0.380 → 0.020 | 2.650 → 2.680 | 3.027 → 2.701 | 1.12× |
| still-256k | 0 → 0 | 6.005 → 5.905 | 6.006 → 5.907 | 1.02× |
| still (16k) | 0 → 0 | 3.360 → 3.360 | 3.359 → 3.356 | 1.00× |

Reusing the partition can increase box overlap. For moving-256k the median nodes per ray rose from 11.2 to 11.4. Smaller moving cases spent slightly longer tracing. Static presets skip both update paths. Timing differences depend on the runtime and workload.

The first trial compared all 104 frames per preset including warm-up. State and vertices matched. Across 20,217,600 pixel comparisons, five hit IDs changed, all between triangles sharing an edge. Three colors changed. No hit became a miss. At shared edges the order of equally close candidates can depend on the partition. The separate smoke test checks the final frame exactly at two resolutions for all four profiles.

| Module flags | Raw bytes before → after | gzip -9 bytes before → after |
| --- | ---: | ---: |
| Default | 10,789 → 11,249 | 5,441 → 5,639 |
| `--shrink` | 10,738 → 11,198 | 5,457 → 5,666 |
| `--optimize 2` | 10,865 → 11,325 | 5,513 → 5,713 |
| `--safe --optimize 2` | 18,052 → 18,727 | 6,223 → 6,465 |

## Reproduce

Run the current benchmark harness with the two revisions below. Omit `--shrink` from both compile commands for the default comparison. On Windows use the corresponding executable paths. For individual comparisons substitute the corresponding revision pair, for example `f0c5b0e` and `1270151` for shading, or `9dd5bac` and `06a2dd4` for bin and bounds reuse.

```sh
export CGO_ENABLED=0
git worktree add --detach ../cupbokki-reference 0a51952
git worktree add --detach ../cupbokki-current 815b798
(cd ../cupbokki-reference && go build -trimpath -buildvcs=false ./command/cupbokki)
(cd ../cupbokki-current && go build -trimpath -buildvcs=false ./command/cupbokki)
old=../cupbokki-reference/examples
new=../cupbokki-current/examples
../cupbokki-reference/cupbokki "$old/example-raycasting-3d/scene.bokki" --library "$old/common" --library "$old/engine" --validate --shrink --output before.wasm
../cupbokki-current/cupbokki "$new/example-raycasting-3d/scene.bokki" --library "$new/common" --library "$new/engine" --validate --shrink --output after.wasm
node examples/tools/benchmark_refit.mjs before.wasm after.wasm
```
