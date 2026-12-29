# 3D ray casting with moving geometry

The `moving-256k` preset uses a triangle budget. Seed 1 generates 243,056 triangles, including 102,152 fixed terrain triangles and 228 moving objects. The initial hierarchy has 72,550 internal nodes.

The old **build ms** counter included object placement and the entire hierarchy build. An earlier run measured 38.79 ms. In a separate diagnostic build we split the original code at the boundaries of the build phases. Medians over 80 frames after 24 warm-up frames were 0.34 ms for placement, 0.52 ms for bounds and initial order, **33.99 ms for recursive partitioning** and 2.52 ms for packing. Ray traversal took 7.90 ms outside that counter. These independent medians need not add up to the paired measurements below.

Each split scans a range of triangle centers, fills eight bins on each of three axes, evaluates surface area costs and partitions the range. This repeats down the tree, including the terrain. The boxes rotate and the spheres move up and down without changing triangle IDs. Both backends now build once at initialization, keep leaf order and update the bounds from children to parents. They skip repacking terrain. Wasm reuses build scratch for aggregate boxes and reads the original vertices to avoid rounding when reconstructing endpoints. Restoring time and camera state uses the same topology. Geometry with a different triangle set requires a new build.

## Paired measurements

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

Use the same source-built compiler for both example revisions. On Windows use the corresponding executable path.

```sh
export CGO_ENABLED=0
git worktree add --detach ../cupbokki-before-refit 906f18e
go build -trimpath -buildvcs=false ./command/cupbokki
old=../cupbokki-before-refit/examples
./cupbokki "$old/example-raycasting-3d/scene.bokki" --library "$old/common" --library "$old/engine" --validate --shrink --output before.wasm
./cupbokki examples/example-raycasting-3d/scene.bokki --library examples/common --library examples/engine --validate --shrink --output after.wasm
node examples/tools/benchmark_refit.mjs before.wasm after.wasm
node tests/quality/examples.mjs ./cupbokki ./cupbokki ../cupbokki-before-refit --smoke
```
