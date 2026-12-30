<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

**English** &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

CUPBOKKI was built to move the computational parts of a web app into WebAssembly.<br>One executable compiles **bokki script** or **WAT** into a `.wasm` file.

[Download](#download) · [23 examples](https://multteog.github.io/cupbokki/?lang=en) · [Benchmarks](#measurements-from-the-examples) · [Language](docs/language.md) · [CLI & Go API](docs/command-line.md)

</div>

## Download

The executable includes the standard modules. Compiling to Wasm requires no Go installation, C compiler or Node.js.

| Platform | Executable |
| --- | --- |
| Windows x64 | [cupbokki.exe](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.4/cupbokki.exe) |
| Linux x64 | [cupbokki](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.4/cupbokki) |
| Linux ARM64 | [cupbokki-linux-arm64](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.4/cupbokki-linux-arm64) |

macOS downloads and checksums appear here after each architecture passes native verification.

[v0.1.0-rc.4](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.4) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.4/SHA256SUMS)

## First Wasm module

Save this function as `speed.bokki` next to the executable. It computes speed from the horizontal and vertical components of velocity.

```bokki
export f32 speed(f32 vx, f32 vy) {
    return f32.sqrt(vx * vx + vy * vy);
}
```

Run the command for your platform in that folder. It creates `speed.wasm`. This example produces a **64-byte** module with no imports.

**Windows · PowerShell**

```powershell
.\cupbokki.exe speed.bokki
```

**Linux**

```sh
chmod +x cupbokki
./cupbokki speed.bokki
```

**Linux ARM64**

```sh
chmod +x cupbokki-linux-arm64
./cupbokki-linux-arm64 speed.bokki
```

<details>
<summary>Check the result with Node.js</summary>

Save this as `speed.mjs` in the same folder. Running `node speed.mjs` prints `5`.

```js
import { readFileSync } from 'node:fs';
const bytes = readFileSync('speed.wasm');
const instance = new WebAssembly.Instance(new WebAssembly.Module(bytes));
console.log(instance.exports.speed(3, 4));
```

</details>

## 23 examples

| 2D fluid · 16,000 particles | 3D cloth · 16,384 particles |
| :---: | :---: |
| [![2D fluid · 16,000 particles](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en) | [![3D cloth · 16,384 particles](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en) |

**[Open the gallery](https://multteog.github.io/cupbokki/?lang=en)** · Select a preview or title to run the example in a WebGL2 browser. No installation required.

Press **B** to switch engines and compare their step times. Click the ratio to measure again without switching, even while paused. A worker starts both engines from the same settings and seed. It excludes drawing and live edits. **JS ÷ Wasm** above 1 means Wasm took less time.

<details>
<summary>Gallery measurements and variation</summary>

The [gallery data](examples/results.json) covers 23 examples, 39 configurations and 117 input cases on Windows x64 · Ryzen AI Max+ 395 · Node.js 26.12.1. Each case runs five times with seed 1, 18 warm-up steps and 30 timed steps. JS and Wasm take turns going first. Drawing is excluded.

Each ratio is the median of five within-trial ratios of median step times. The table spans input sizes. Open **Trial ranges** in the gallery for the spread at each size. Across the 117 cases the median relative spread (maximum minus minimum, divided by the median ratio) was 5.47%. In 35 cases it exceeded 10%. The browser’s B shortcut is a separate quick check. The machine reported high background load during the crowd, fluid and neural network runs. Small differences in these ratios may reflect system load.

</details>

| Preview | Run | What to watch | JS ÷ Wasm | Source |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=en"><img src="docs/screenshots/crowd-2d.png" width="144" alt="2D crowd navigation"></a> | [▶ 2D crowd navigation](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=en) | Set a goal and watch agents avoid collisions along the orange routes. | 2.22–2.27× | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en"><img src="docs/screenshots/fluid-2d.png" width="144" alt="2D fluid"></a> | [▶ 2D fluid](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en) | 16,000 particles form a breaking wave | 5.41–5.91× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=en"><img src="docs/screenshots/physics-2d.png" width="144" alt="2D physics"></a> | [▶ 2D physics](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=en) | 10,000 colliding rigid bodies | 2.52–2.66× | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=en"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="2D light"></a> | [▶ 2D light](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=en) | 65,536 rays trace the edges of shadows | 2.50–2.59× | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=en"><img src="docs/screenshots/hills-3d.png" width="144" alt="3D hill navigation"></a> | [▶ 3D hill navigation](https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=en) | Walkers follow paths across slopes as a flock takes flight above the routes. | 1.76–1.82× | [bokki](examples/example-hills-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en"><img src="docs/screenshots/cloth-3d.png" width="144" alt="3D cloth"></a> | [▶ 3D cloth](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en) | Wind, tension and collisions with spheres | 5.48–5.60× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en"><img src="docs/screenshots/physics-3d.png" width="144" alt="3D physics"></a> | [▶ 3D physics](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en) | 4,000 spheres and boxes tumble and stack | 2.02–2.20× | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=en"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="3D ray tracing"></a> | [▶ 3D ray tracing](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=en) | Moving geometry and shadows traced on the CPU | 2.53–3.38× | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=en"><img src="docs/screenshots/culling.png" width="144" alt="City culling"></a> | [▶ City culling](https://multteog.github.io/cupbokki/example-culling/index.html?lang=en) | Turn the camera and compare the view with the visibility map. | 1.09–1.10× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=en"><img src="docs/screenshots/pathtracing.png" width="144" alt="Ray and path tracing"></a> | [▶ Ray and path tracing](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=en) | Drag a sphere or the lamp to see reflections, then watch indirect light converge. | 3.24–3.46× | [bokki](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=en"><img src="docs/screenshots/sdfgi.png" width="144" alt="SDFGI · Distance field"></a> | [▶ SDFGI · Distance field](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=en) | Trace indirect light using distances to the nearest surface. | 1.87–2.16× | [bokki](examples/example-sdfgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=en"><img src="docs/screenshots/mesh-voxels.png" width="144" alt="Dynamic mesh voxelization"></a> | [▶ Dynamic mesh voxelization](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=en) | Drag a mesh through a 128³ grid and inspect a slice. | 1.59–1.86× | [bokki](examples/example-mesh-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=en"><img src="docs/screenshots/rasterizer.png" width="144" alt="Software rasterizer"></a> | [▶ Software rasterizer](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=en) | Drag to orbit a textured mesh with a CPU shadow map. | 1.07–1.08× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=en"><img src="docs/screenshots/terrain-3d.png" width="144" alt="3D terrain"></a> | [▶ 3D terrain](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=en) | Fractal noise becomes a smooth surface | 2.53–2.60× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=en"><img src="docs/screenshots/voxels.png" width="144" alt="Voxel landscape"></a> | [▶ Voxel landscape](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=en) | Raise terrain and extract exposed cube faces. | 1.34–1.42× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=en"><img src="docs/screenshots/smoke.png" width="144" alt="3D fluid · smoke"></a> | [▶ 3D fluid · smoke](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=en) | Drag the smoke source through a projected 3D velocity field. | 1.18–1.27× | [bokki](examples/example-smoke/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=en"><img src="docs/screenshots/image.png" width="144" alt="Image filters"></a> | [▶ Image filters](https://multteog.github.io/cupbokki/example-image/index.html?lang=en) | Drop a photo and drag to compare a 3×3 filter. | 2.56–2.57× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=en"><img src="docs/screenshots/fractal.png" width="144" alt="Mandelbrot & Julia"></a> | [▶ Mandelbrot & Julia](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=en) | Drag to pan and zoom into escape-time fractals. | 1.01–1.04× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=en"><img src="docs/screenshots/reaction.png" width="144" alt="Reaction diffusion"></a> | [▶ Reaction diffusion](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=en) | Paint Gray–Scott patterns and adjust feed and decay. | 1.64–1.76× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=en"><img src="docs/screenshots/neural.png" width="144" alt="Neural classifier"></a> | [▶ Neural classifier](https://multteog.github.io/cupbokki/example-neural/index.html?lang=en) | Add labeled points and watch a network learn a decision boundary. | 1.45–1.48× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=en"><img src="docs/screenshots/fft.png" width="144" alt="Audio spectrum · FFT"></a> | [▶ Audio spectrum · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=en) | Move the signal frequency and inspect radix-2 FFT peaks. | 1.45–2.04× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=en"><img src="docs/screenshots/compression.png" width="144" alt="Byte compression"></a> | [▶ Byte compression](https://multteog.github.io/cupbokki/example-compression/index.html?lang=en) | Compare run lengths and LZ references on editable byte patterns. | 2.45–2.46× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=en"><img src="docs/screenshots/sorting.png" width="144" alt="Integer sorting"></a> | [▶ Integer sorting](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=en) | Compare radix and merge sort on adjustable input distributions. | 1.41–2.00× | [bokki](examples/example-sorting/scene.bokki) |

### Scene controls

- **Ray and path tracing** · Drag a sphere or the lamp to see reflections, then watch indirect light converge. Drag the background to orbit, Shift-drag to pan and scroll to zoom.
- In **City culling**, drag sideways to turn and vertically to travel. The minimap shows the viewing cone, submitted buildings, occluded buildings and those outside the view. Toggle frustum, occlusion and backface tests independently.
- In **SDFGI**, drag the light or a box. Moving a box rebuilds the distance field and updates shadows and one bounce of indirect light.

### Soft shading in WebGL2

The renderer blends normals and colors across adjacent triangles. The terrain below uses the same lighting as the cloth.

[![3D terrain](docs/screenshots/terrain-3d.png)](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=en)

## Measurements from the examples

The mesh and image examples use handwritten SIMD. The scalar and SIMD paths use the same compiler settings.

### [▶ Dynamic mesh voxelization](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=en)

Drag the mesh, move the slice and select **Compare three engines**. JS, Wasm and Wasm SIMD use the same 128³ grid, mark vertex cells first, skip fully covered bounds and count set bits after all writes. The SIMD path transforms four triangles at a time and tests the same edge projections on YZ, ZX and XY in parallel.

| Triangles | JS | Wasm | Wasm SIMD |
| ---: | ---: | ---: | ---: |
| 32,768 | 4.504 / 0.26 | 2.405 / 0.49 | 2.188 / 0.54 |
| 65,536 | 4.834 / 0.49 | 2.532 / 0.93 | 2.183 / 1.08 |
| 131,072 | 6.184 / 0.76 | 3.349 / 1.41 | 2.685 / 1.76 |
| 262,144 | 7.786 / 1.21 | 4.633 / 2.04 | 3.183 / 2.96 |
| 524,288 | 11.295 / 1.67 | 7.217 / 2.62 | 4.497 / 4.20 |

Scalar Wasm time divided by SIMD time ranges from **1.10–1.61×**. The gallery compares JS with scalar Wasm. Both paths share one 5,025-byte module. The SIMD path extracts triangle coordinates only for lanes that need a grid scan.

Each cell shows **ms / GB/s**. Effective throughput counts 36 input bytes per triangle and excludes scratch traffic. Physical RAM bandwidth is not measured. The [runner](examples/tools/mesh-voxels.js) cycles through all six engine orders and checks the grid after every step. Five trials each use 30 warm-ups and 60 timed steps without mesh generation or drawing. Times are medians of trial medians. [Data](docs/mesh-voxels.json)

At 524,288 triangles the five SIMD medians spanned 4.397–4.520 ms. Scalar ÷ SIMD ranged from 1.60–1.63× within those trials.

### Gaussian blur on an RGBA test pattern

Time per frame in milliseconds.

| Resolution | JS | Wasm scalar | Wasm SIMD | Scalar ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 21.890 | 5.865 | 1.527 | 3.87× |
| 1920 × 1080 | 32.445 | 12.649 | 3.286 | 3.85× |
| 3840 × 2160 | 130.129 | 51.065 | 13.297 | 3.84× |

The [three-engine run](docs/image-benchmark.json) uses the default build, five trials, 18 warm-ups and 30 measured frames per trial without drawing. Times and paired ratios are summarized separately by their medians.

Measure on this device · [Wasm scalar](https://multteog.github.io/cupbokki/example-image/?lang=en&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=en&bench=1&variant=simd)

### Moving geometry in SDFGI

The gallery ratios above measure steady-state steps with fixed geometry. This separate [motion benchmark](examples/tools/lighting-motion.js) includes moving a box, rebuilding voxel data and refreshing visibility and lighting. The Wasm path includes shared JS scene preparation. The [Node.js results](docs/lighting-motion.json) summarize five trial medians with 50 warm-ups and 200 timed steps each. The last column is a separate [Chromium](tests/browser/lighting.mjs) measurement of 60 frames after 15 warm-ups, including drawing at 960×540 and a pixel readback.

| GI | Wasm step | JS step | Chromium frame |
| --- | ---: | ---: | ---: |
| SDFGI | 1.826 ms | 1.862 ms | 6.75 ms |

### Default build timings

| 3D physics · 4,000 bodies | 2D crowd navigation · 20,000 agents |
| :---: | :---: |
| [![3D physics · 4,000 bodies](docs/screenshots/physics-3d.png)](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en) | [![2D crowd navigation](docs/screenshots/crowd-2d.png)](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=en) |

| Scene | Work per step | Wasm bytes | Median | 95th percentile |
| --- | ---: | ---: | ---: | ---: |
| [2D fluid](examples/example-fluid-2d/scene.bokki) | 16,000 particles | 6,550 | 8.244 ms | 9.347 ms |
| [3D cloth](examples/example-cloth-3d/scene.bokki) | 16,384 particles | 8,766 | 2.220 ms | 2.561 ms |
| [3D physics](examples/example-physics-3d/scene.bokki) | 4,000 bodies | 19,442 | 4.570 ms | 6.739 ms |
| [2D crowd navigation](examples/example-crowd-2d/scene.bokki) | 20,000 agents | 17,293 | 11.293 ms | 14.803 ms |

Seed 1, five trials of 50 warm-ups and 200 timed steps. Each column shows the median of the five corresponding statistics. Timings exclude initialization and drawing. [Data](docs/benchmarks.json)

<details>
<summary>Reproduce the measurements</summary>

Build the examples from the root, then run the benchmark or open the gallery at [127.0.0.1:8377](http://127.0.0.1:8377/?lang=en). On macOS and Linux, run `export CUPBOKKI="$PWD/cupbokki"` first.

```sh
node examples/tools/build.js
node examples/tools/collect.js
node examples/tools/mesh-voxels.js
node examples/tools/image-benchmark.js
node examples/tools/lighting-motion.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

</details>

## Checks and optimization

Check the compiler version with `cupbokki --version`. These commands use **v0.1.0-rc.4**.

`--safe` checks array and slice bounds, null memory operands and indexed address overflow at runtime. A failed check traps. Raw pointers carry no length. Use slices for externally supplied buffers and verify their lengths in the host.

```sh
cupbokki speed.bokki --safe --validate
cupbokki examples/example-compression/scene.bokki --optimize 2 --opt-report --validate > loops.jsonl
```

Level 1 is the default. Level 2 tracks value definitions across branches (SSA), checks whether memory accesses overlap and reuses scaled loop indices. It can vectorize both array loops and groups of independent scalar operations (SLP). A module with SIMD instructions needs a compatible runtime.

Level 2 can transpose packed fields into separate SIMD registers (SoA), distribute two independent updates into separate loops and change the traversal order of a matrix. The host memory layout stays the same. `--opt-report` marks these with `soa`, `distributed` and `interchanged`. [Conditions and test kernels](docs/loop-benchmarks.md#layout-and-iteration-order)

`loops.jsonl` explains loop decisions. It does not count SLP or handwritten SIMD as automatic loop vectorization. For [profile-guided optimization](docs/profile.md), train a module built with `--profile-generate` and rebuild with `--profile-use counts.json`. Function calls and loop header visits guide inlining and loop layout. The deployed module has no counters. [Optimization details](docs/loop-benchmarks.md)

### Building all 23 examples from source

| Build | Compile and validate | Wasm bytes | gzip bytes |
| --- | ---: | ---: | ---: |
| Gallery defaults | 31.40 ms | 142,715 | 66,264 |
| Level 2 | 42.94 ms | 140,333 | 67,194 |
| Level 2 + PGO | 39.65 ms | 139,614 | 67,328 |

Windows x64 · Ryzen AI Max+ 395 · one compiler worker · cached sources. Each time is the median of 10 runs of 15 complete builds. Sizes sum the 23 distinct modules, compressed individually at gzip level 9 for the last column. PGO trained on 12 steps per variant at the smallest input with seed 2. Training and reading the profile file are excluded. Measure execution with your own workload, since smaller files may take longer to run.

The table measures repeated builds within a process. For a single CLI invocation, process startup and file I/O also contribute to elapsed time.

Across 39 modes the median level 2 time divided by the time with PGO was 1.000×. Node.js 26.12.1 ran six paired trials at each middle input. For identical default binaries, the median absolute deviation from 1× was 0.43%. The gallery did not trigger the three layout passes. Its crowd and ray traversal kernels already use explicit SIMD and data-dependent indexing.

In a [600-step check](tests/quality/game-stability.mjs) of 17 crowd, physics and ray casting modes, levels 1 and 2 agreed at every checkpoint. Wasm memory stayed at its initialized size. In five modes the level 2 CPU step alone exceeded 16.67 ms at p95. This test used middle inputs and seed 37, with drawing excluded.

## Inside CUPBOKKI

- **Ten keywords.** Statically typed functions, structs, pointers and array views. Numeric conversions are explicit.
- **SIMD and memory.** Work with 128-bit vectors, use a bump heap or free individual allocations with `allocator`. Standard modules ship inside the executable.
- **Two input formats.** Assemble `.wat` directly or inspect what bokki generates. Changing `--jobs` leaves the output bytes unchanged.
- **Developer tools.** Start with the [compact reference](docs/reference.txt). `./cupbokki speed.bokki --check --diagnostics json` writes diagnostics to stderr and creates no files.

<details>
<summary>Build from source</summary>

Build from `v0.1.0-rc.4` with Go 1.27 or later to reproduce the gallery.

[CI](.github/workflows/verify.yml) tests Linux and Windows with `CGO_ENABLED=0`. [macOS](.github/workflows/macos.yml) runs separately. Only builds tested on their target architecture are added to the [release](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.4).

```sh
go build ./command/cupbokki
```

To install the tagged pre-release with Go instead, run

```sh
go install github.com/multteog/cupbokki/command/cupbokki@v0.1.0-rc.4
```

</details>

## Checks and references

The [size corpus](tests/size_corpus/) produced **30,679 bytes** across 13 programs. The [pinned WebAssembly test suite](tests/specification/README.md) passed all **54,099 commands** in 155 scripts. Install Node.js and fetch the pinned suite to include those checks.

The [scene checks](tests/quality/examples.mjs) compare exported state, draw counts and output buffers for 39 workloads at two input sizes each. They include terrain meshes and ray hit IDs that are absent from the saved state.

```sh
go test -count=1 ./...
```

[Standard library](docs/standard-library.md) · [JavaScript host](docs/javascript-host.md) · [Porting from C](docs/porting-from-c.md) · [Diagnostics](docs/diagnostics.md)

**0.1.0-rc.4 · Pre-release** · [MIT](LICENSE) © 2026 multteog · [Third-party notices](THIRD_PARTY_NOTICES.md)
