<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

**English** &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

CUPBOKKI was built to move the computational parts of a web app into WebAssembly.<br>One executable compiles **bokki script** or **WAT** into a `.wasm` file.

[Download](#download) · [30 examples](https://multteog.github.io/cupbokki/?lang=en) · [Benchmarks](#measurements-from-the-examples) · [Language](docs/language.md) · [CLI & Go API](docs/command-line.md)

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

## 30 examples

| 2D fluid · 16,000 particles | 3D cloth · 16,384 particles |
| :---: | :---: |
| [![2D fluid · 16,000 particles](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en) | [![3D cloth · 16,384 particles](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en) |

The fluid simulation fits in **6,568 bytes** of Wasm. The cloth simulation takes **8,766 bytes**. Both write their state to linear memory, which the WebGL2 renderer reads through typed arrays. The sizes cover the simulation modules only.

**[Open the gallery](https://multteog.github.io/cupbokki/?lang=en)** · Select a preview or title to run the example in a WebGL2 browser. No installation required.

In ray tracing and path tracing, drag a sphere or the glowing light to see reflections and shadows update in real time. Drag the background to orbit, Shift-drag to pan, and scroll or pinch to zoom. Double-click or press `Home` to reset the view. **Reset scene** also restores the spheres and light.
In **City culling**, drag sideways to turn and vertically to travel. The minimap shows the viewing cone, submitted buildings, occluded buildings and those outside the view. Toggle frustum, occlusion and backface tests independently.

In the four **GI rooms**, drag the light or any box. Drag the background or Shift-drag to orbit, scroll to zoom and double-click to reset the camera. Shadows and one diffuse bounce update during a drag. The floor resolves direct light at 160×160. Its separate GI map defaults to 32×32. Soft shadows are approximate. SVOGI, SDFGI and probes still use discrete occupancy.

**Moving a box at GI resolution 32**

The gallery ratios below measure steady-state steps with fixed geometry. This separate [motion benchmark](examples/tools/lighting-motion.js) includes moving a box, rebuilding voxel data and refreshing visibility and lighting. The Wasm path includes shared JS scene preparation. Node.js medians use 200 steps after 50 warm-ups. The last column is a separate [Chromium](tests/browser/lighting.mjs) measurement of 60 frames after 15 warm-ups, including drawing at 960×540 and a pixel readback.

| GI | Wasm step | JS step | Chromium frame |
| --- | ---: | ---: | ---: |
| VXGI | 0.3540 ms | 0.4515 ms | 8.75 ms |
| SVOGI | 0.988 ms | 1.262 ms | 9.1 ms |
| SDFGI | 3.082 ms | 3.137 ms | 11.5 ms |
| Voxel probes | 0.341 ms | 0.482 ms | 8.0 ms |

In [six paired VXGI runs](examples/tools/vxgi-motion.js) against `056826d`, the median of the step medians fell from 0.5932 to 0.3540 ms for Wasm and from 0.7453 to 0.4515 ms for JS. Execution order rotated every frame. Each backend now deposits moving surfaces into neighboring voxels and filters the lookup. Fixed room paths are cached. Box faces interpolate indirect light between samples. Moving a box in 400 increments of 0.01 reduced the largest single-channel indirect change from 0.2561 to 0.0075. The working buffer grew from 758,592 to 967,856 bytes and the module from 2,750 to 5,004 bytes.

The five new rendering rows use `8d05dda`. The other rows use `v0.1.0-rc.2`. Each size used 50 warm-up steps and 200 measured steps. **JS ÷ Wasm** is the ratio of median step times for the same workload. Each row shows the range across sizes. At 2×, Wasm took half the JS time. Display work is excluded. [Measurements](examples/results.json)

| Preview | Run | What to watch | JS ÷ Wasm | Source |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=en"><img src="docs/screenshots/raytracing.png" width="144" alt="Ray tracing"></a> | [▶ Ray tracing](https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=en) | Mirror reflections and soft shadows | 4.12–4.15× | [bokki](examples/example-raytracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=en"><img src="docs/screenshots/pathtracing.png" width="144" alt="Path tracing"></a> | [▶ Path tracing](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=en) | Indirect light, color bleeding and convergence | 2.24–2.27× | [bokki](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en"><img src="docs/screenshots/fluid-2d.png" width="144" alt="2D fluid"></a> | [▶ 2D fluid](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en) | 16,000 particles form a breaking wave | 7.25–7.53× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en"><img src="docs/screenshots/cloth-3d.png" width="144" alt="3D cloth"></a> | [▶ 3D cloth](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en) | Wind, tension and collisions with spheres | 5.09–5.38× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=en"><img src="docs/screenshots/physics-2d.png" width="144" alt="2D physics"></a> | [▶ 2D physics](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=en) | 10,000 colliding rigid bodies | 2.75–2.88× | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en"><img src="docs/screenshots/physics-3d.png" width="144" alt="3D physics"></a> | [▶ 3D physics](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en) | 4,000 spheres and boxes tumble and stack | 2.92–3.36× | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=en"><img src="docs/screenshots/crowd-2d.png" width="144" alt="2D crowds"></a> | [▶ 2D crowds](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=en) | 20,000 agents avoid each other at a crossing | 2.00–2.41× | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=en"><img src="docs/screenshots/crowd-3d.png" width="144" alt="3D flocks"></a> | [▶ 3D flocks](https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=en) | Flocks steer around obstacles and predators | 4.17–4.93× | [bokki](examples/example-crowd-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=en&amp;variant=mesh"><img src="docs/screenshots/pathfinding-2d.png" width="144" alt="2D paths"></a> | [▶ 2D paths](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=en&variant=mesh) | Draw walls and reroute agents on a navigation mesh | 1.15–1.17× | [bokki](examples/example-pathfinding-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=en"><img src="docs/screenshots/pathfinding-3d.png" width="144" alt="3D paths"></a> | [▶ 3D paths](https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=en) | Routes across uneven terrain | 1.15–1.20× | [bokki](examples/example-pathfinding-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=en"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="2D light"></a> | [▶ 2D light](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=en) | 65,536 rays trace the edges of shadows | 2.60–2.65× | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=en"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="3D ray tracing"></a> | [▶ 3D ray tracing](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=en) | Moving geometry and shadows traced on the CPU | 2.11–3.20× | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=en"><img src="docs/screenshots/terrain-3d.png" width="144" alt="3D terrain"></a> | [▶ 3D terrain](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=en) | Fractal noise becomes a smooth surface | 2.49–2.58× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template/index.html?lang=en"><img src="docs/screenshots/template.png" width="144" alt="2D gravity"></a> | [▶ 2D gravity](https://multteog.github.io/cupbokki/example-template/index.html?lang=en) | Starter scene with 2,000 interacting particles | 6.04–6.12× | [bokki](examples/example-template/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=en"><img src="docs/screenshots/template-3d.png" width="144" alt="3D solids"></a> | [▶ 3D solids](https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=en) | Starter scene with bouncing solids | 2.01–3.51× | [bokki](examples/example-template-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=en"><img src="docs/screenshots/image.png" width="144" alt="Image filters"></a> | [▶ Image filters](https://multteog.github.io/cupbokki/example-image/index.html?lang=en) | Drop a photo and drag to compare a 3×3 filter. | 2.11–2.48× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=en"><img src="docs/screenshots/fractal.png" width="144" alt="Mandelbrot & Julia"></a> | [▶ Mandelbrot & Julia](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=en) | Drag to pan and zoom into escape-time fractals. | 1.03–1.13× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=en"><img src="docs/screenshots/reaction.png" width="144" alt="Reaction diffusion"></a> | [▶ Reaction diffusion](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=en) | Paint Gray–Scott patterns and adjust feed and decay. | 1.27–1.32× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=en"><img src="docs/screenshots/rasterizer.png" width="144" alt="Software rasterizer"></a> | [▶ Software rasterizer](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=en) | Drag to orbit a textured mesh with a CPU shadow map. | 1.01–1.16× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=en"><img src="docs/screenshots/neural.png" width="144" alt="Neural classifier"></a> | [▶ Neural classifier](https://multteog.github.io/cupbokki/example-neural/index.html?lang=en) | Add labeled points and watch a network learn a decision boundary. | 1.19–1.82× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=en"><img src="docs/screenshots/fft.png" width="144" alt="Audio spectrum · FFT"></a> | [▶ Audio spectrum · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=en) | Move the signal frequency and inspect radix-2 FFT peaks. | 1.30–1.61× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=en"><img src="docs/screenshots/compression.png" width="144" alt="Byte compression"></a> | [▶ Byte compression](https://multteog.github.io/cupbokki/example-compression/index.html?lang=en) | Compare run lengths and LZ references on editable byte patterns. | 1.04–1.07× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=en"><img src="docs/screenshots/sorting.png" width="144" alt="Integer sorting"></a> | [▶ Integer sorting](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=en) | Compare radix and merge sort on adjustable input distributions. | 1.51–1.71× | [bokki](examples/example-sorting/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=en"><img src="docs/screenshots/voxels.png" width="144" alt="Voxel landscape"></a> | [▶ Voxel landscape](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=en) | Raise terrain and extract exposed cube faces. | 1.20–1.24× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=en"><img src="docs/screenshots/culling.png" width="144" alt="City culling"></a> | [▶ City culling](https://multteog.github.io/cupbokki/example-culling/index.html?lang=en) | Turn the camera and compare the view with the visibility map. | 1.10–4.23× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-vxgi/index.html?lang=en"><img src="docs/screenshots/vxgi.png" width="144" alt="VXGI · Voxel cones"></a> | [▶ VXGI · Voxel cones](https://multteog.github.io/cupbokki/example-vxgi/index.html?lang=en) | Trace cones through two nested volumes of reflected light. | 1.21–1.40× | [bokki](examples/example-vxgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-svogi/index.html?lang=en"><img src="docs/screenshots/svogi.png" width="144" alt="SVOGI · Sparse octree"></a> | [▶ SVOGI · Sparse octree](https://multteog.github.io/cupbokki/example-svogi/index.html?lang=en) | Follow light through a sparse tree of occupied voxels. | 1.91–1.95× | [bokki](examples/example-svogi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=en"><img src="docs/screenshots/sdfgi.png" width="144" alt="SDFGI · Distance field"></a> | [▶ SDFGI · Distance field](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=en) | Trace indirect light using distances to the nearest surface. | 1.84–2.42× | [bokki](examples/example-sdfgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-probe-gi/index.html?lang=en"><img src="docs/screenshots/probe-gi.png" width="144" alt="Voxel probes · Directional light"></a> | [▶ Voxel probes · Directional light](https://multteog.github.io/cupbokki/example-probe-gi/index.html?lang=en) | Interpolate directional light from a grid of probes. | 1.48–1.82× | [bokki](examples/example-probe-gi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=en"><img src="docs/screenshots/smoke.png" width="144" alt="3D fluid · smoke"></a> | [▶ 3D fluid · smoke](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=en) | Drag the smoke source through a projected 3D velocity field. | 1.29–1.36× | [bokki](examples/example-smoke/scene.bokki) |

For Mandelbrot and voxel terrain, we alternated which engine ran first every 10 steps. Other rows retain earlier measurements. The fractal figures cover the initial Mandelbrot view. Both engines skip iterations inside the main cardioid and period-two bulb and reuse exactly mirrored rows. They fill the voxel grid one layer at a time. Wasm processes two adjacent pixels or cells with SIMD.

### Gaussian blur on an RGBA test pattern

The SIMD filter keeps two columns of the 3×3 window and loads one new column per pixel. Both Wasm paths fit in 1,369 bytes, down from 1,506. At gzip level 9 the size rose from 795 to 826 bytes. The table compares `0c4365f` with the updated code in milliseconds per frame. The last column uses the updated times.

| Resolution | JS | Wasm scalar | Wasm SIMD | Scalar ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 21.130 → 14.171 | 5.891 → 5.548 | 1.731 → 1.151 | 4.82× |
| 1920 × 1080 | 48.322 → 46.164 | 13.271 → 12.544 | 4.266 → 3.279 | 3.83× |
| 3840 × 2160 | 193.791 → 185.033 | 52.881 → 50.385 | 17.180 → 13.342 | 3.78× |

Windows x64, Node.js 26.12.1, default build, no display work. Each value is the median of five trial medians with 12 warm-up and 25 measured frames per trial. The separate Sobel filter now skips the blur calculation. At 720p its SIMD time went from 3.179 to 1.333 ms.

Measure on this device · [Wasm scalar](https://multteog.github.io/cupbokki/example-image/?lang=en&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=en&bench=1&variant=simd)

These ten examples use synthetic inputs. The FFT analyzes two tones at a 48 kHz sample rate. The classifier trains on XOR points. Filtering a local photo keeps it on the device.

## Measurements from the examples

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

### Compilation time and Wasm size

The compiler reserves space for expression depths and Wasm instructions and tracks unused names by declaration. Compared with `1cee047`, the [Go API benchmark](tests/examples_benchmark_test.go) took 46.794 → 44.614 ms to compile and validate all 25 examples. Allocations per set fell from 145,027 to 106,312. Default output was byte-identical at 168,730 bytes. These are medians of 21 runs on Windows x64, with one worker and cached source files. Each run averaged 20 builds of the full set.

```sh
go test ./tests -run '^$' -bench BenchmarkCompileExamples -benchtime 20x -count 21
```

Source builds support `--shrink`. The `v0.1.0-rc.2` download does not include it. This mode limits inlining, reuses scaled array indices and can encode repeated SIMD constants outside loops with a scalar and a splat.

### 2D light · BVH traversal

The [2D ray caster](examples/engine/raycast/hierarchy2.bokki) chooses the near and far sides of each box from the ray direction. It now detects hits when a ray runs along a box edge, including directions with negative zero. Compared with `fd76c0b`, the default module shrank from 9,503 to 9,463 bytes. At 524,288 rays per step, Wasm time went from 34.416 to 29.257 ms and JS from 68.304 to 59.095 ms (Node.js 26.12.1, seed 1, five trial medians, 24 warm-up and 80 measured steps each).

### 3D ray casting · BVH construction and updates

The builder reuses triangle bins during partitioning. Moving frames skip refitting static subtrees. Shading reuses triangle edges stored for traversal.

| Metric · `0a51952` → `815b798` | Default | `--shrink` |
| --- | ---: | ---: |
| First BVH build · moving-256k | 35.877 → 31.143 ms | 36.265 → 32.359 ms |
| BVH update · moving-256k | 2.250 → 1.385 ms | 2.250 → 1.415 ms |
| Trace · moving-4k | 2.660 → 2.480 ms | 2.650 → 2.510 ms |
| Trace · moving (16k) | 3.400 → 3.150 ms | 3.390 → 3.210 ms |
| Trace · moving-64k | 4.070 → 3.790 ms | 4.080 → 3.850 ms |
| Full step · moving-256k | 8.218 → 6.797 ms | 8.407 → 6.931 ms |
| Wasm bytes | 11,249 → 10,564 | 11,198 → 10,186 |

Each compiler built the scene from its own revision. We used Windows x64, Node.js 26.12.1 and 32,400 pixels. The first build uses 11 fresh instances at 256k. At 4k, first-build times varied widely across 101 instances. Frame times are medians of five trials. Hit IDs and colors matched across 20,217,600 frame pixels per build mode. [Six presets, spread and reproduction steps](docs/raycast-refit.md)

### Wasm optimization results · `0a51952` → `2284061`

Sizes sum 25 modules. Time ratios divide the previous time by the current time for each of 43 workloads, then take the median. These measurements include both compiler and example changes.

| Build | Previous bytes | Current bytes | Time ratio |
| --- | ---: | ---: | ---: |
| Default | 172,188 | 168,730 | 1.004× |
| `--shrink` | 164,041 | 156,753 | 1.007× |
| `--optimize 2` | 172,988 | 169,535 | 1.003× |
| `--safe --optimize 2` | 312,517 | 305,999 | 1.004× |

In the default build, ratios ranged from 0.989× for 2D ray casting (`tile-map`) to 1.456× for SIMD image filtering. Across all four settings, 3D crowd terrain had the lowest ratio at 0.970× with `--safe --optimize 2`. Small differences can reflect timing variation. [Full measurements and reproduction steps](docs/loop-benchmarks.md)

In a separate default-build comparison with `0d426ad`, the 2D crowd reused one distance list for all agents. With 80,000 agents and eight neighbors per agent in `crossing-2`, distance storage fell from 2,560,128 to 32 bytes. The module went from 17,358 to 17,317 bytes. Step time changed little (22.036 → 21.946 ms, five trials with 24 warm-up and 80 timed steps each).

### Default build timings

| 3D physics · 4,000 bodies | 2D pathfinding · navigation mesh |
| :---: | :---: |
| [![3D physics · 4,000 bodies](docs/screenshots/physics-3d.png)](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en) | [![2D pathfinding · navigation mesh](docs/screenshots/pathfinding-2d.png)](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=en&variant=mesh) |

| Scene | Work per step | Wasm bytes | Median | 95th percentile |
| --- | ---: | ---: | ---: | ---: |
| [2D fluid](examples/example-fluid-2d/scene.bokki) | 16,000 particles | 6,568 | 4.060 ms | 4.278 ms |
| [3D cloth](examples/example-cloth-3d/scene.bokki) | 16,384 particles | 8,766 | 0.941 ms | 0.955 ms |
| [3D physics](examples/example-physics-3d/scene.bokki) | 4,000 bodies | 19,664 | 2.077 ms | 2.885 ms |
| [2D pathfinding](examples/example-pathfinding-2d/scene.bokki) | 512 queries | 18,035 | 9.068 ms | 10.322 ms |

One local run on an AMD Ryzen AI Max+ 395, Windows x64, Node.js 26.12.1. Seed 1, 50 warm-up steps, 200 measured steps. Times cover one simulation step and exclude initialization and rendering. Results vary by machine. [Raw data](docs/benchmarks.json)

The fluid solver now records neighboring particle ranges once per substep. With 16,000 particles, a separate comparison against `3b24ea7` measured 4.140 → 4.034 ms per Wasm step (median of five run averages). The module shrank by 90 bytes and the grid used 213 KiB more scratch space at this size.

The cloth solver shares the calculations for two types of horizontal links and computes stretch for four quads at a time. Ground contact now leaves pinned particles in place. In a separate comparison with `0213767`, the default module shrank from 9,123 to 8,766 bytes. With 16,384 particles, the median step time went from 0.961 to 0.920 ms across five trials.

The [software rasterizer](examples/example-rasterizer/scene.bokki) clips bounds once per triangle and skips normal interpolation and specular lighting in shadow. At 512 × 512, Wasm time per frame fell from 10.586 to 8.765 ms compared with `d0885bd` (median of five run averages, excluding display). The default module went from 2,770 to 2,522 bytes, or 1,315 to 1,395 bytes with gzip level 9.

The 2D and 3D navigation meshes now calculate clearance at each passage once when first queried. A* and path smoothing share the result. In a separate comparison against `06a2dd4` with 512 queries per step, Wasm time fell from 10.09 to 9.08 ms in 2D and from 3.52 to 3.08 ms in 3D (median of five run averages). Each default module grew by 152 bytes. The cache uses eight bytes per directed link.

The physics examples now place bodies directly into grid cells. The 3D solver shares SIMD code for loading and storing velocities. In a separate comparison with `6fc5aed`, median step time for 10,000 bodies in 2D fell from 1.912 to 1.858 ms and Wasm size from 15,271 to 14,709 bytes. For 4,000 bodies in 3D the corresponding figures were 2.151 → 2.096 ms and 21,004 → 19,667 bytes. These are medians of five trials with the same settings as above.

<details>
<summary>Reproduce the measurements</summary>

Build the examples from the root, then run the benchmark or open the gallery at [127.0.0.1:8377](http://127.0.0.1:8377/?lang=en). On macOS and Linux, run `export CUPBOKKI="$PWD/cupbokki"` first.

```sh
node examples/tools/build.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

</details>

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

The [scene checks](tests/quality/examples.mjs) compare exported state, draw counts and output buffers for 43 workloads at two input sizes each. They include terrain meshes and ray hit IDs that are absent from the saved state.

```sh
go test -count=1 ./...
```

[Standard library](docs/standard-library.md) · [JavaScript host](docs/javascript-host.md) · [Porting from C](docs/porting-from-c.md) · [Diagnostics](docs/diagnostics.md)

**0.1.0-rc.2 · Pre-release** · [MIT](LICENSE) © 2026 multteog · [Third-party notices](THIRD_PARTY_NOTICES.md)
