<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

**English** &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

**Make a WebAssembly file with a single executable.**<br>CUPBOKKI compiles **bokki script** or assembles **WAT** into a `.wasm` file.

[Download](#download) · [Browse examples](https://multteog.github.io/cupbokki/?lang=en) · [Measurements](#example-execution-times) · [Language](docs/language.md) · [CLI & Go API](docs/command-line.md)

<a href="https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=en"><img src="docs/screenshots/voxel-ao.png" width="31%" alt="Voxel ambient occlusion"></a>&nbsp; <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=en"><img src="docs/screenshots/rasterizer.png" width="31%" alt="CPU lighting and reflections"></a>&nbsp; <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en"><img src="docs/screenshots/fluid-2d.png" width="31%" alt="2D fluid"></a>

</div>

The goal is to make building Wasm simple, without setting up a toolchain. Improving Wasm execution speed is not the primary goal. The example ratios compare the running times of JavaScript and WebAssembly implementations.

## Download

The standard modules are built in. You can generate Wasm without installing Go, a C compiler or Node.js. Node.js is optional for running the JavaScript examples below.

| Platform | Executable |
| --- | --- |
| Windows x64 | [cupbokki.exe](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.13/cupbokki.exe) |
| Linux x64 | [cupbokki](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.13/cupbokki) |
| Linux ARM64 | [cupbokki-linux-arm64](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.13/cupbokki-linux-arm64) |

[v0.1.0-rc.13](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.13) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.13/SHA256SUMS)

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

Save this as `check.mjs` in the same folder. Running `node check.mjs` prints `5`.

```js
import { readFileSync } from 'node:fs';
const bytes = readFileSync('speed.wasm');
const instance = new WebAssembly.Instance(new WebAssembly.Module(bytes));
console.log(instance.exports.speed(3, 4));
```

</details>

### Use it from JavaScript

For a JavaScript wrapper, add `--js` to the compile command. Keep `speed.mjs` beside `speed.wasm`. Save the following as `run.mjs` and run `node run.mjs` to print `5`.

```js
import createSpeed from './speed.mjs';
const math = await createSpeed();
console.log(math.speed(3, 4));
```

Use `--typescript` to also generate type declarations. During development, `--watch --debug --js` rebuilds affected modules and maps supported Wasm traps to source lines. [Bindings](docs/javascript-host.md#generated-bindings) · [Compatibility](docs/compatibility.md)

## 24 examples

**[Browse examples ↗](https://multteog.github.io/cupbokki/?lang=en)** · Browse the previews by category or search by name. Select an image to run a scene.

**[CPU lighting and reflections](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=en)** · Drag the coral sphere or drag the background to orbit. Set any effect to zero to disable it. **Live JS / Wasm** times the current view in a worker. Each engine runs four times, going first twice. The panel shows the two medians and their ratio. ≈ marks a sample from before the latest edit. Turn off live comparison to remove its CPU load.

With all four effects enabled at 256 × 256, the median CPU step was 10.28 ms in JS and 9.30 ms in Wasm. The module is 7,974 bytes. Floor reflections reuse depth bounds across each scanline. The small gap between engines can change with the browser and system load.

**[Voxel ambient occlusion](https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=en)** · Drag the coral sphere and switch between AO, direct light and the combined view. Each CPU step updates a 128³ grid and samples 32, 64 or 128 ambient directions plus 16 light directions. The timing excludes initial setup and WebGL2 drawing.

### Reading the JS and Wasm timings

**JS ÷ Wasm** divides the time for one JavaScript step by the time for the same step in WebAssembly. A ratio of **2×** means the Wasm implementation took half the time. Below **1×**, JavaScript took less time.

The ratio measures the two implementations on the tested inputs and runtime. It cannot tell you how much CUPBOKKI improved the generated code or how fast the compiler ran. The result can change with the algorithm, memory layout and engine.

Press **B** to switch implementations or click the ratio to compare without switching. This quick check uses the default scene settings for the selected input size. It excludes drawing and live edits. The table uses Node.js measurements.

<details>
<summary>Gallery measurements and variation</summary>

The [gallery data](examples/results.json) covers 24 examples, 40 configurations and 120 input cases on Windows x64 · Ryzen AI Max+ 395 · Node.js 26.12.1. Each case runs five times with seed 1, 18 warm-up steps and 30 timed steps. JS and Wasm take turns going first. Drawing is excluded.

For each input, we divide the median JS step time by the median Wasm step time in each trial and take the median of the five ratios. Each row spans the three input sizes in the default mode. Open **Details** and then **Trial ranges** in the gallery to see the spread for a single input. Across 120 cases the median relative spread (maximum minus minimum, divided by the median ratio) was 2.29%. In 12 cases it exceeded 10%. The B key runs a separate quick check in your browser. CPU usage was at most 12% before each trial. Including the benchmark itself, it exceeded 12% during at least one trial in 15 configurations. Small differences may reflect this load.

</details>

| Preview | Run | What to watch | JS ÷ Wasm (time) | Source |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=en"><img src="docs/screenshots/crowd-2d.png" width="144" alt="2D crowd navigation"></a> | [▶ 2D crowd navigation](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=en) | Set a goal and watch agents avoid collisions along the orange routes. | 1.96–2.11× | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en"><img src="docs/screenshots/fluid-2d.png" width="144" alt="2D fluid"></a> | [▶ 2D fluid](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en) | 16,000 particles form a breaking wave | 6.01–6.63× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=en"><img src="docs/screenshots/physics-2d.png" width="144" alt="2D physics"></a> | [▶ 2D physics](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=en) | 10,000 colliding rigid bodies | 2.54–2.71× | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=en"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="2D light"></a> | [▶ 2D light](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=en) | 65,536 rays trace the edges of shadows | 2.48–2.55× | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=en"><img src="docs/screenshots/hills-3d.png" width="144" alt="3D hill navigation"></a> | [▶ 3D hill navigation](https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=en) | Walkers follow paths across slopes as a flock takes flight above the routes. | 1.71–1.79× | [bokki](examples/example-hills-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en"><img src="docs/screenshots/cloth-3d.png" width="144" alt="3D cloth"></a> | [▶ 3D cloth](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en) | Wind, tension and collisions with spheres | 5.48–5.60× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en"><img src="docs/screenshots/physics-3d.png" width="144" alt="3D physics"></a> | [▶ 3D physics](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en) | 4,000 spheres and boxes tumble and stack | 1.98–2.22× | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=en"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="3D ray tracing"></a> | [▶ 3D ray tracing](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=en) | Moving geometry and shadows traced on the CPU | 3.73–4.36× | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=en"><img src="docs/screenshots/culling.png" width="144" alt="City culling"></a> | [▶ City culling](https://multteog.github.io/cupbokki/example-culling/index.html?lang=en) | Turn the camera and compare the view with the visibility map. | 1.38–1.46× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=en"><img src="docs/screenshots/pathtracing.png" width="144" alt="Ray and path tracing"></a> | [▶ Ray and path tracing](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=en) | Drag a sphere or the lamp to see reflections, then watch indirect light converge. | 3.25–3.29× | [bokki](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=en"><img src="docs/screenshots/sdfgi.png" width="144" alt="SDFGI · Distance field"></a> | [▶ SDFGI · Distance field](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=en) | Trace indirect light using distances to the nearest surface. | 2.59–2.65× | [bokki](examples/example-sdfgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=en"><img src="docs/screenshots/voxel-ao.png" width="144" alt="Voxel ambient occlusion"></a> | [▶ Voxel ambient occlusion](https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=en) | Watch contact shading and soft shadows move with the sphere. | 1.43–1.47× | [bokki](examples/example-voxel-ao/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=en"><img src="docs/screenshots/mesh-voxels.png" width="144" alt="Dynamic mesh voxelization"></a> | [▶ Dynamic mesh voxelization](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=en) | Drag a mesh through a 128³ grid and inspect a slice. | 1.58–1.87× | [bokki](examples/example-mesh-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=en"><img src="docs/screenshots/rasterizer.png" width="144" alt="CPU lighting and reflections"></a> | [▶ CPU lighting and reflections](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=en) | Volumetric fog, multi-bounce mirrors, screen-space floor reflections (SSR) and subsurface scattering in wax. | 1.08–1.10× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=en"><img src="docs/screenshots/terrain-3d.png" width="144" alt="3D terrain"></a> | [▶ 3D terrain](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=en) | Fractal noise becomes a smooth surface | 2.60–2.78× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=en"><img src="docs/screenshots/voxels.png" width="144" alt="Voxel landscape"></a> | [▶ Voxel landscape](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=en) | Raise terrain and extract exposed cube faces. | 1.37–1.43× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=en"><img src="docs/screenshots/smoke.png" width="144" alt="3D fluid · smoke"></a> | [▶ 3D fluid · smoke](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=en) | Drag the smoke source through a projected 3D velocity field. | 1.65–1.85× | [bokki](examples/example-smoke/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=en"><img src="docs/screenshots/image.png" width="144" alt="Image filters"></a> | [▶ Image filters](https://multteog.github.io/cupbokki/example-image/index.html?lang=en) | Drop a photo and drag to compare a 3×3 filter. | 2.56–2.58× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=en"><img src="docs/screenshots/fractal.png" width="144" alt="Mandelbrot & Julia"></a> | [▶ Mandelbrot & Julia](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=en) | Drag to pan and zoom into escape-time fractals. | 1.02–1.04× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=en"><img src="docs/screenshots/reaction.png" width="144" alt="Reaction diffusion"></a> | [▶ Reaction diffusion](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=en) | Paint Gray–Scott patterns and adjust feed and decay. | 1.63–1.76× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=en"><img src="docs/screenshots/neural.png" width="144" alt="Neural classifier"></a> | [▶ Neural classifier](https://multteog.github.io/cupbokki/example-neural/index.html?lang=en) | Add labeled points and watch a network learn a decision boundary. | 1.38–1.41× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=en"><img src="docs/screenshots/fft.png" width="144" alt="Audio spectrum · FFT"></a> | [▶ Audio spectrum · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=en) | Move the signal frequency and inspect radix-2 FFT peaks. | 2.10–2.74× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=en"><img src="docs/screenshots/compression.png" width="144" alt="Byte compression"></a> | [▶ Byte compression](https://multteog.github.io/cupbokki/example-compression/index.html?lang=en) | Compare run lengths and LZ references on editable byte patterns. | 1.37–1.38× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=en"><img src="docs/screenshots/sorting.png" width="144" alt="Integer sorting"></a> | [▶ Integer sorting](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=en) | Compare radix and merge sort on adjustable input distributions. | 1.07–1.92× | [bokki](examples/example-sorting/scene.bokki) |

### Scene controls

- **Ray and path tracing** · Drag a sphere or the lamp to see reflections, then watch indirect light converge. Drag the background to orbit, Shift-drag to pan and scroll to zoom.
- In **City culling**, drag sideways to turn and vertically to travel. The minimap shows the viewing cone, submitted buildings, occluded buildings and those outside the view. Toggle frustum, occlusion and backface tests independently.
- In **SDFGI**, drag the light or a box. Moving a box rebuilds the distance field and updates shadows and one bounce of indirect light.

## Example execution times

[Compiler time and output size](#compiler-time-and-output-size) · [Safety checks and optimization options](#safety-checks-and-optimization-options)

The mesh and image examples use handwritten SIMD. **Scalar ÷ SIMD** compares two Wasm implementations built with the same settings. It does not measure automatic vectorization.

### [▶ Dynamic mesh voxelization](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=en)

Drag the mesh, move the slice and select **Compare three engines**. JS, Wasm and Wasm SIMD use the same 128³ grid, mark vertex cells first, skip fully covered bounds and count set bits after all writes. The SIMD path transforms four triangles at a time and tests the same edge projections on YZ, ZX and XY in parallel.

| Triangles | JS | Wasm | Wasm SIMD |
| ---: | ---: | ---: | ---: |
| 32,768 | 4.720 / 0.25 | 2.555 / 0.46 | 2.335 / 0.51 |
| 65,536 | 5.115 / 0.46 | 2.701 / 0.87 | 2.346 / 1.01 |
| 131,072 | 6.599 / 0.72 | 3.596 / 1.31 | 2.913 / 1.62 |
| 262,144 | 8.251 / 1.14 | 4.954 / 1.90 | 3.444 / 2.74 |
| 524,288 | 12.352 / 1.53 | 7.812 / 2.42 | 4.809 / 3.92 |

Scalar Wasm time divided by SIMD time ranges from **1.09–1.63×**. The gallery compares JS with scalar Wasm. Both paths share one 5,015-byte module. The SIMD path extracts triangle coordinates only for lanes that need a grid scan.

Each cell shows **ms / GB/s**. Effective throughput counts 36 input bytes per triangle and excludes scratch traffic. Physical RAM bandwidth is not measured. The [runner](examples/tools/mesh-voxels.js) cycles through all six engine orders and checks the grid after every step. Five trials each use 30 warm-ups and 60 timed steps without mesh generation or drawing. Times are medians of trial medians. [Data](docs/mesh-voxels.json)

At 524,288 triangles the five SIMD medians spanned 4.771–4.950 ms. Scalar ÷ SIMD ranged from 1.61–1.63× within those trials.

### Gaussian blur on an RGBA test pattern

Time per frame in milliseconds.

| Resolution | JS | Wasm scalar | Wasm SIMD | Scalar ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 22.827 | 6.221 | 1.585 | 3.93× |
| 1920 × 1080 | 36.842 | 14.187 | 3.626 | 4.00× |
| 3840 × 2160 | 170.718 | 65.273 | 16.169 | 4.08× |

The [three-engine run](docs/image-benchmark.json) uses the default build, five trials, 18 warm-ups and 30 measured frames per trial without drawing. Times and paired ratios are summarized separately by their medians.

Measure on this device · [Wasm scalar](https://multteog.github.io/cupbokki/example-image/?lang=en&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=en&bench=1&variant=simd)

### Moving geometry in SDFGI

The gallery ratios above measure steady-state steps with fixed geometry. This separate [motion benchmark](examples/tools/lighting-motion.js) includes moving a box, rebuilding voxel data and refreshing visibility and lighting. The Wasm path includes shared JS scene preparation. The [Node.js results](docs/lighting-motion.json) summarize five trial medians with 50 warm-ups and 200 timed steps each. The last column is a separate [Chromium](tests/browser/lighting.mjs) measurement of 60 frames after 15 warm-ups, including drawing at 960×540 and a pixel readback.

| GI | Wasm step | JS step | Chromium frame |
| --- | ---: | ---: | ---: |
| SDFGI | 1.978 ms | 2.047 ms | 7.40 ms |

### Wasm step times with default settings

| Scene | Work per step | Wasm bytes | Median | 95th percentile |
| --- | ---: | ---: | ---: | ---: |
| [2D fluid](examples/example-fluid-2d/scene.bokki) | 16,000 particles | 6,528 | 4.333 ms | 6.863 ms |
| [3D cloth](examples/example-cloth-3d/scene.bokki) | 16,384 particles | 8,762 | 1.041 ms | 1.478 ms |
| [3D physics](examples/example-physics-3d/scene.bokki) | 4,000 bodies | 19,432 | 2.318 ms | 3.711 ms |
| [2D crowd navigation](examples/example-crowd-2d/scene.bokki) | 20,000 agents | 17,142 | 5.326 ms | 8.275 ms |

Seed 1, five trials of 50 warm-ups and 200 timed steps. Each column shows the median of the five corresponding statistics. Timings exclude initialization and drawing. [Data](docs/benchmarks.json)

<details>
<summary>Continuous execution and memory use</summary>

In a [600-step check](tests/quality/game-stability.mjs) of 20 modes across FFT, smoke, navigation, physics and ray casting, levels 1 and 2 agreed at all 220 checkpoints. All 6 crowd and hill navigation modes also resumed correctly after a switch from level 1 to level 2. Wasm linear memory stayed at its initial size. In 2 modes the level 2 CPU step exceeded 16.67 ms at p95. We used the middle input size and seed 37 and excluded drawing.

</details>

<details>
<summary>Reproduce the example execution timings</summary>

Build the examples from the root, then run the benchmark or open the gallery at [127.0.0.1:8377](http://127.0.0.1:8377/?lang=en). On macOS and Linux, run `export CUPBOKKI="$PWD/cupbokki"` first.

```sh
node examples/tools/build.js
node examples/tools/collect.js --wait-for-idle
node examples/tools/mesh-voxels.js
node examples/tools/image-benchmark.js
node examples/tools/lighting-motion.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

</details>

## Compiler time and output size

The compiler builds and validates all 24 modules once per build. The times here exclude running the examples.

| Build | Compile and validate | Wasm bytes | gzip bytes |
| --- | ---: | ---: | ---: |
| Gallery defaults | 19.65 ms | 149,330 | 70,511 |
| Level 2 | 24.39 ms | 147,750 | 71,056 |
| Level 2 + PGO | 25.92 ms | 147,624 | 71,269 |

Across 40 modes at middle input sizes, the geometric mean of default time divided by each build’s time per step was 1.0041× at level 2 and 1.0235× with PGO. Comparing PGO directly with level 2 gives 1.0194× overall, 1.30× for RLE, 1.50× for LZ and 1.0026× across the other 38 modes. Node.js 26.12.1, seed 1, six trials of 32 steps. These ratios compare Wasm builds.

PGO relative to level 2 measured 0.996× for five crowd modes, 1.048× for 2D and 3D physics and 1.008× for the two 256K ray queries. The ratios depend on the runtime and input. For physics, the 32 measured steps cover the start of the simulation. [Measured selection](docs/profile.md#optional-measured-selection)

Windows x64 · Ryzen AI Max+ 395 · one compiler worker · cached sources. Each time is the median of 10 runs, each averaging 12 complete builds. Sizes sum the 24 distinct modules, compressed individually at gzip level 9 for the last column. PGO trained on 12 steps per variant at the smallest input with seed 2. Training and reading the profile file are excluded. Measure execution with your own workload, since smaller files may take longer to run. The lighting scene uses `--shrink` except in the PGO build.

The table measures repeated builds within a process. For a single CLI invocation, process startup and file I/O also contribute to elapsed time. [Compiler benchmark](docs/loop-benchmarks.md)

## Safety checks and optimization options

Check the compiler version with `cupbokki --version`. These commands use **v0.1.0-rc.13**.

`--safe` checks array and slice bounds, null memory operands and indexed address overflow at runtime. A failed check traps. Raw pointers carry no length. Use slices for externally supplied buffers and verify their lengths in the host.

```sh
cupbokki speed.bokki --safe --validate
cupbokki examples/example-compression/scene.bokki --optimize 2 --opt-report --validate > loops.jsonl
```

<details>
<summary>Level 2 and profile-guided optimization</summary>

Level 1 is the default. Level 2 tracks value definitions across branches (SSA), checks whether memory accesses overlap and reuses scaled loop indices. It can vectorize both array loops and groups of independent scalar operations (SLP). A module with SIMD instructions needs a compatible runtime.

[Level 2 loop optimizations](docs/loop-benchmarks.md#inner-loops-branches-and-indexed-reads) include conditional stores, indexed reads and up to four output streams. For an ordered sum, the compiler can evaluate independent terms in parallel and add them in their original order. Short loops, overlapping buffers or dependencies can keep a loop scalar.

**Data-driven examples.** The [classifier](examples/example-neural/scene.bokki) reads training settings, samples and weights directly from the JavaScript buffer as `Training`, `Sample` and `Unit` records. [Crowd movement](examples/engine/crowd/movement2.bokki) groups position and velocity columns in a `Motion` struct. Level 2 vectorizes the position update. [Try changing parameters without recompiling](docs/data-oriented.md).

Level 2 can transpose packed fields into separate SIMD registers (SoA), distribute two independent updates into separate loops and change the traversal order of a matrix. The host memory layout stays the same. `--opt-report` marks these with `soa`, `distributed` and `interchanged`. [Conditions and test kernels](docs/loop-benchmarks.md#layout-and-iteration-order)

In `loops.jsonl`, `scalar-tail` means the previous loop left fewer elements than one SIMD batch. For example, after processing groups of four, the compiler keeps only scalar code for the last zero to three elements. Buffer checks and scalar fallbacks can add bytes, so compare both raw and compressed size alongside execution time.

For [profile-guided optimization](docs/profile.md), train with `--optimize 2 --profile-generate` and rebuild with `--optimize 2 --profile-use counts.json`. Loop counts guide SIMD scans, indirect addressing and branch layout. Sparse loops can skip vector setup when there are no candidates. The deployed module has no counters. [Optimization details](docs/loop-benchmarks.md)

</details>

## Inside CUPBOKKI

- **bokki script.** Use enums, `switch`, `for` and positional struct initializers. Numeric conversions are explicit.
- **SIMD and memory.** Work with 128-bit vectors, use a bump heap or free individual allocations with `allocator`. Standard modules ship inside the executable.
- **Two input formats.** Assemble `.wat` directly or inspect what bokki generates. Changing `--jobs` leaves the output bytes unchanged.
- **Developer tools.** Start with the [compact reference](docs/reference.txt). `./cupbokki speed.bokki --check --diagnostics json` writes diagnostics to stderr and creates no files.

<details>
<summary>Build from source</summary>

Build from `v0.1.0-rc.13` with Go 1.27 or later to reproduce the gallery.

[CI](.github/workflows/verify.yml) tests Linux and Windows with `CGO_ENABLED=0`. [macOS](.github/workflows/macos.yml) runs separately. Only builds tested on their target architecture are added to the [release](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.13).

```sh
go build ./command/cupbokki
```

To install the tagged pre-release with Go instead, run

```sh
go install github.com/multteog/cupbokki/command/cupbokki@v0.1.0-rc.13
```

</details>

## Checks and references

The [size corpus](tests/size_corpus/) produced **30,673 bytes** across 13 programs. The [pinned WebAssembly test suite](tests/specification/README.md) passed all **54,099 commands** in 155 scripts. Install Node.js and fetch the pinned suite to include those checks.

The [scene checks](tests/quality/examples.mjs) compare exported state, draw counts and output buffers for 40 workloads at two input sizes each. They include terrain meshes and ray hit IDs that are absent from the saved state.

```sh
go test -count=1 ./...
```

[Standard library](docs/standard-library.md) · [JavaScript host](docs/javascript-host.md) · [Porting from C](docs/porting-from-c.md) · [Diagnostics](docs/diagnostics.md)

**0.1.0-rc.13 · Pre-release** · [MIT](LICENSE) © 2026 multteog · [Third-party notices](THIRD_PARTY_NOTICES.md) · [All projects](https://multteog.github.io/?lang=en) · [Site source](https://github.com/multteog/multteog.github.io)
