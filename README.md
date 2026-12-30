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
| Windows x64 | [cupbokki.exe](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/cupbokki.exe) |
| Linux x64 | [cupbokki](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/cupbokki) |

macOS downloads and checksums appear here after each architecture passes native verification.

[v0.1.0-rc.2](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.2) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/SHA256SUMS)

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

The fluid simulation fits in **6,568 bytes** of Wasm. The cloth simulation takes **8,766 bytes**. Both write their state to linear memory, which the WebGL2 renderer reads through typed arrays. The sizes cover the simulation modules only.

**[Open the gallery](https://multteog.github.io/cupbokki/?lang=en)** · Select a preview or title to run the example in a WebGL2 browser. No installation required.

Press **B** to switch engines and compare their step times. Click the ratio to measure again without switching, even while paused. A worker starts both engines from the same settings and seed. It excludes drawing and live edits. **JS ÷ Wasm** above 1 means Wasm took less time.

The [gallery ratios](examples/results.json) divide median JS time by Wasm time after 50 warm-up and 200 measured steps. Ranges cover the tested sizes and exclude drawing.

| Preview | Run | What to watch | JS ÷ Wasm | Source |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=en"><img src="docs/screenshots/crowd-2d.png" width="144" alt="2D crowd navigation"></a> | [▶ 2D crowd navigation](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=en) | Set a goal and watch agents avoid collisions along the orange routes. | 1.86–2.09× | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en"><img src="docs/screenshots/fluid-2d.png" width="144" alt="2D fluid"></a> | [▶ 2D fluid](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en) | 16,000 particles form a breaking wave | 7.25–7.53× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=en"><img src="docs/screenshots/physics-2d.png" width="144" alt="2D physics"></a> | [▶ 2D physics](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=en) | 10,000 colliding rigid bodies | 2.75–2.88× | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=en"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="2D light"></a> | [▶ 2D light](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=en) | 65,536 rays trace the edges of shadows | 2.60–2.65× | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=en"><img src="docs/screenshots/hills-3d.png" width="144" alt="3D hill navigation"></a> | [▶ 3D hill navigation](https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=en) | Walkers follow paths across slopes as a flock takes flight above the routes. | 1.69–1.87× | [bokki](examples/example-hills-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en"><img src="docs/screenshots/cloth-3d.png" width="144" alt="3D cloth"></a> | [▶ 3D cloth](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en) | Wind, tension and collisions with spheres | 5.09–5.38× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en"><img src="docs/screenshots/physics-3d.png" width="144" alt="3D physics"></a> | [▶ 3D physics](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en) | 4,000 spheres and boxes tumble and stack | 2.92–3.36× | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=en"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="3D ray tracing"></a> | [▶ 3D ray tracing](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=en) | Moving geometry and shadows traced on the CPU | 2.11–3.20× | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=en"><img src="docs/screenshots/culling.png" width="144" alt="City culling"></a> | [▶ City culling](https://multteog.github.io/cupbokki/example-culling/index.html?lang=en) | Turn the camera and compare the view with the visibility map. | 1.10–4.23× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=en"><img src="docs/screenshots/pathtracing.png" width="144" alt="Ray and path tracing"></a> | [▶ Ray and path tracing](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=en) | Drag a sphere or the lamp to see reflections, then watch indirect light converge. | 2.35–2.60× | [bokki](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=en"><img src="docs/screenshots/sdfgi.png" width="144" alt="SDFGI · Distance field"></a> | [▶ SDFGI · Distance field](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=en) | Trace indirect light using distances to the nearest surface. | 1.84–2.42× | [bokki](examples/example-sdfgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=en"><img src="docs/screenshots/mesh-voxels.png" width="144" alt="Dynamic mesh voxelization"></a> | [▶ Dynamic mesh voxelization](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=en) | Drag a mesh through a 128³ grid and inspect a slice. | 1.59–1.90× | [bokki](examples/example-mesh-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=en"><img src="docs/screenshots/rasterizer.png" width="144" alt="Software rasterizer"></a> | [▶ Software rasterizer](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=en) | Drag to orbit a textured mesh with a CPU shadow map. | 1.01–1.16× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=en"><img src="docs/screenshots/terrain-3d.png" width="144" alt="3D terrain"></a> | [▶ 3D terrain](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=en) | Fractal noise becomes a smooth surface | 2.49–2.58× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=en"><img src="docs/screenshots/voxels.png" width="144" alt="Voxel landscape"></a> | [▶ Voxel landscape](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=en) | Raise terrain and extract exposed cube faces. | 1.20–1.24× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=en"><img src="docs/screenshots/smoke.png" width="144" alt="3D fluid · smoke"></a> | [▶ 3D fluid · smoke](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=en) | Drag the smoke source through a projected 3D velocity field. | 1.29–1.36× | [bokki](examples/example-smoke/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=en"><img src="docs/screenshots/image.png" width="144" alt="Image filters"></a> | [▶ Image filters](https://multteog.github.io/cupbokki/example-image/index.html?lang=en) | Drop a photo and drag to compare a 3×3 filter. | 2.11–2.48× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=en"><img src="docs/screenshots/fractal.png" width="144" alt="Mandelbrot & Julia"></a> | [▶ Mandelbrot & Julia](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=en) | Drag to pan and zoom into escape-time fractals. | 1.03–1.13× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=en"><img src="docs/screenshots/reaction.png" width="144" alt="Reaction diffusion"></a> | [▶ Reaction diffusion](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=en) | Paint Gray–Scott patterns and adjust feed and decay. | 1.27–1.32× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=en"><img src="docs/screenshots/neural.png" width="144" alt="Neural classifier"></a> | [▶ Neural classifier](https://multteog.github.io/cupbokki/example-neural/index.html?lang=en) | Add labeled points and watch a network learn a decision boundary. | 1.19–1.82× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=en"><img src="docs/screenshots/fft.png" width="144" alt="Audio spectrum · FFT"></a> | [▶ Audio spectrum · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=en) | Move the signal frequency and inspect radix-2 FFT peaks. | 1.30–1.61× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=en"><img src="docs/screenshots/compression.png" width="144" alt="Byte compression"></a> | [▶ Byte compression](https://multteog.github.io/cupbokki/example-compression/index.html?lang=en) | Compare run lengths and LZ references on editable byte patterns. | 1.04–1.07× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=en"><img src="docs/screenshots/sorting.png" width="144" alt="Integer sorting"></a> | [▶ Integer sorting](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=en) | Compare radix and merge sort on adjustable input distributions. | 1.51–1.71× | [bokki](examples/example-sorting/scene.bokki) |

## Measurements from the examples

### [▶ Dynamic mesh voxelization](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=en)

Drag the mesh, move the slice and select **Compare three engines**. JS, Wasm and Wasm SIMD use the same 128³ grid, mark vertex cells first, skip fully covered bounds and count set bits after all writes. The SIMD path transforms four triangles at a time and tests the same edge projections on YZ, ZX and XY in parallel.

| Triangles | JS | Wasm | Wasm SIMD |
| ---: | ---: | ---: | ---: |
| 32,768 | 7.550 / 0.16 | 4.045 / 0.29 | 3.687 / 0.32 |
| 65,536 | 8.129 / 0.29 | 4.234 / 0.56 | 3.646 / 0.65 |
| 131,072 | 10.382 / 0.45 | 5.603 / 0.84 | 4.500 / 1.05 |
| 262,144 | 13.134 / 0.72 | 7.783 / 1.21 | 5.339 / 1.77 |
| 524,288 | 18.942 / 1.00 | 12.024 / 1.57 | 7.342 / 2.57 |

Scalar Wasm time divided by SIMD time ranges from **1.10–1.64×**. The gallery compares JS with scalar Wasm. Both paths share one 5,025-byte module. The SIMD path extracts triangle coordinates only for lanes that need a grid scan.

Each cell shows **ms / GB/s**. Effective input throughput is 36 bytes per triangle divided by elapsed time. It excludes working data and does not measure physical RAM bandwidth. The [runner](examples/tools/mesh-voxels.js) rotates execution order, checks the occupancy grid after every step and reports the median of 50 steps after 12 warm-ups. Mesh generation and drawing are excluded. Windows x64 · Ryzen AI Max+ 395 · Node.js 26.12.1 · [Data](docs/mesh-voxels.json) The Node process ran on logical CPU 2.

Drag a sphere or the lamp to see reflections, then watch indirect light converge. Drag the background to orbit, Shift-drag to pan and scroll to zoom.
In **City culling**, drag sideways to turn and vertically to travel. The minimap shows the viewing cone, submitted buildings, occluded buildings and those outside the view. Toggle frustum, occlusion and backface tests independently.

In **SDFGI**, drag the light or a box. Moving a box rebuilds the distance field and updates shadows and one bounce of indirect light.

**Moving a box at GI resolution 32**

The gallery ratios above measure steady-state steps with fixed geometry. This separate [motion benchmark](examples/tools/lighting-motion.js) includes moving a box, rebuilding voxel data and refreshing visibility and lighting. The Wasm path includes shared JS scene preparation. Node.js medians use 200 steps after 50 warm-ups. The last column is a separate [Chromium](tests/browser/lighting.mjs) measurement of 60 frames after 15 warm-ups, including drawing at 960×540 and a pixel readback.

| GI | Wasm step | JS step | Chromium frame |
| --- | ---: | ---: | ---: |
| SDFGI | 2.207 ms | 2.252 ms | 7.5 ms |

### Gaussian blur on an RGBA test pattern

Time per frame in milliseconds.

| Resolution | JS | Wasm scalar | Wasm SIMD | Scalar ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 14.171 | 5.548 | 1.151 | 4.82× |
| 1920 × 1080 | 46.164 | 12.544 | 3.279 | 3.83× |
| 3840 × 2160 | 185.033 | 50.385 | 13.342 | 3.78× |

Windows x64, Node.js 26.12.1, default build, no display work. Each value is the median of five trial medians with 12 warm-up and 25 measured frames per trial. The separate Sobel filter now skips the blur calculation. At 720p its SIMD time went from 3.179 to 1.333 ms.

Measure on this device · [Wasm scalar](https://multteog.github.io/cupbokki/example-image/?lang=en&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=en&bench=1&variant=simd)

### Default build timings

| 3D physics · 4,000 bodies | 2D crowd navigation · 20,000 agents |
| :---: | :---: |
| [![3D physics · 4,000 bodies](docs/screenshots/physics-3d.png)](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en) | [![2D crowd navigation](docs/screenshots/crowd-2d.png)](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=en) |

| Scene | Work per step | Wasm bytes | Median | 95th percentile |
| --- | ---: | ---: | ---: | ---: |
| [2D fluid](examples/example-fluid-2d/scene.bokki) | 16,000 particles | 6,568 | 4.275 ms | 4.620 ms |
| [3D cloth](examples/example-cloth-3d/scene.bokki) | 16,384 particles | 8,766 | 0.983 ms | 1.342 ms |
| [3D physics](examples/example-physics-3d/scene.bokki) | 4,000 bodies | 19,664 | 2.466 ms | 2.977 ms |
| [2D crowd navigation](examples/example-crowd-2d/scene.bokki) | 20,000 agents | 17,317 | 5.287 ms | 6.245 ms |

One local run on an AMD Ryzen AI Max+ 395, Windows x64, Node.js 26.12.1. Seed 1, 50 warm-up steps, 200 measured steps. Times cover one simulation step and exclude initialization and rendering. Results vary by machine. [Raw data](docs/benchmarks.json)

<details>
<summary>Reproduce the measurements</summary>

Build the examples from the root, then run the benchmark or open the gallery at [127.0.0.1:8377](http://127.0.0.1:8377/?lang=en). On macOS and Linux, run `export CUPBOKKI="$PWD/cupbokki"` first.

```sh
node examples/tools/build.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

</details>

### Deployment checks

The v0.1.0-rc.2 downloads include `--safe`, `--opt-report` and experimental `--optimize 2`. Run `cupbokki --version` to check which executable is on your PATH.

`--safe` checks array and slice bounds, null memory operands and indexed address overflow at runtime. A failed check traps. Raw pointers carry no length. Use slices for externally supplied buffers and verify their lengths in the host.

`--opt-report` prints loop decisions as JSON lines. CI tracks compiler and Wasm timings, runs scene checks in Chromium, Firefox and WebKit, and checks the version and SHA-256 of tested Linux and Windows executables before packaging. Native macOS checks run separately. [Compatibility, limits and release checks](docs/deployment.md)

```sh
cupbokki kernel.bokki --safe --validate
cupbokki kernel.bokki --safe --optimize 2 --opt-report --validate > loops.jsonl
```

### Experimental loop optimizations

Run `cupbokki kernel.bokki --optimize 2 --validate` to move invariant calculations out of loops and vectorize eligible array operations. Generated SIMD requires a compatible runtime. The default remains level 1.

## Soft shading in WebGL2

The renderer blends normals and colors across adjacent triangles. The terrain below uses the same lighting as the cloth.

[![3D terrain](docs/screenshots/terrain-3d.png)](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=en)

Median draw times were **15.65 ms** for cloth and **90.29 ms** for physics at 880 × 504 in headless Chrome with SwiftShader. The run used 5 warm-up and 30 measured frames, including GPU synchronization and excluding simulation. [Render data](docs/render-benchmarks.json)

## Inside CUPBOKKI

- **Ten keywords.** Statically typed functions, structs, pointers and array views. Numeric conversions are explicit.
- **SIMD and memory.** Work with 128-bit vectors, use a bump heap or free individual allocations with `allocator`. Standard modules ship inside the executable.
- **Two input formats.** Assemble `.wat` directly or inspect what bokki generates. Changing `--jobs` leaves the output bytes unchanged.
- **Developer tools.** Start with the [compact reference](docs/reference.txt). `./cupbokki speed.bokki --check --diagnostics json` writes diagnostics to stderr and creates no files.

<details>
<summary>Build from source</summary>

Build from the repository root with **Go 1.27+**.

[CI](.github/workflows/verify.yml) tests Linux and Windows with `CGO_ENABLED=0`. [macOS](.github/workflows/macos.yml) runs separately. Only builds tested on their target architecture are added to the [release](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.2).

```sh
go build ./command/cupbokki
```

To install the CLI on your PATH, run the following command.

```sh
go install github.com/multteog/cupbokki/command/cupbokki@v0.1.0-rc.2
```

</details>

## Checks and references

The [2,000-function WAT benchmark](internal/wat/benchmark_test.go) took **4.91 ms** to assemble and **3.29 ms** to print (median of nine runs of 100 iterations each, Go 1.27.5, GOMAXPROCS=32).

The [size corpus](tests/size_corpus/) produced **30,688 bytes** across 13 programs. The [pinned WebAssembly test suite](tests/specification/README.md) passed all **54,099 commands** in 155 scripts. Install Node.js and fetch the pinned suite to include those checks.

The [scene checks](tests/quality/examples.mjs) compare exported state, draw counts and output buffers for 39 workloads at two input sizes each. They include terrain meshes and ray hit IDs that are absent from the saved state.

```sh
go test -count=1 ./...
```

[Standard library](docs/standard-library.md) · [JavaScript host](docs/javascript-host.md) · [Porting from C](docs/porting-from-c.md) · [Diagnostics](docs/diagnostics.md)

**0.1.0-rc.2 · Pre-release** · [MIT](LICENSE) © 2026 multteog · [Third-party notices](THIRD_PARTY_NOTICES.md)
