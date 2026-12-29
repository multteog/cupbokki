<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

**English** &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

CUPBOKKI was built to move the computational parts of a web app into WebAssembly.<br>One executable compiles **bokki script** or **WAT** into a `.wasm` file.

[Download](#download) · [25 examples](https://multteog.github.io/cupbokki/?lang=en) · [Benchmarks](#measurements-from-the-examples) · [Language](docs/language.md) · [CLI & Go API](docs/command-line.md)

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

## 25 examples

| 2D fluid · 16,000 particles | 3D cloth · 16,384 particles |
| :---: | :---: |
| [![2D fluid · 16,000 particles](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en) | [![3D cloth · 16,384 particles](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en) |

The fluid simulation fits in **6,568 bytes** of Wasm. The cloth simulation takes **8,766 bytes**. Both write their state to linear memory, which the WebGL2 renderer reads through typed arrays. The sizes cover the simulation modules only.

**[Open the gallery](https://multteog.github.io/cupbokki/?lang=en)** · Select a preview or title to run the example in a WebGL2 browser. No installation required.

In ray tracing and path tracing, drag a sphere or the glowing light to see reflections and shadows update in real time. Drag the background to orbit, Shift-drag to pan, and scroll or pinch to zoom. Double-click or press `Home` to reset the view. **Reset scene** also restores the spheres and light.
The JS comparisons in the gallery use `v0.1.0-rc.2`. Each size used 50 warm-up steps and 200 measured steps. **JS ÷ Wasm** is the ratio of median step times for the same workload. Each row shows the range across sizes. At 2×, Wasm took half the JS time. Display work is excluded. [Measurements](examples/results.json)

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

At `0c4365f`, the compiler began estimating inlining cost while combining local variable instructions. In the [Go API benchmark](tests/examples_benchmark_test.go), compiling and validating all 25 examples took 47.605 → 44.932 ms compared with `1270151`. The default output was byte-identical at 169,346 bytes. These are medians of 11 runs on Windows x64 with one worker and cached source files. Each run averaged ten builds of the full set.

```sh
go test ./tests -run '^$' -bench BenchmarkCompileExamples -benchtime 10x -count 11
```

In source builds, `--shrink` can shorten exact `f64` constants and encode repeated SIMD bits outside loops with a scalar and a splat. The SIMD change reduced 11 of 25 modules compared with `37d8413`. The other 14 were byte-identical. Total size went from 157,965 to 156,835 bytes (77,385 to 77,370 with gzip level 9), including 10,351 to 10,186 bytes for 3D ray casting. Across 25 affected workloads, the median time ratio was 1.000× (before ÷ after, range 0.990–1.015×, 50 warm-up steps, 200 timed steps, five trials). Default builds were byte-identical.

#### Integer comparisons at `3b24ea7`

The compiler can branch directly on an unsigned 32-bit value for `x > 0`. When a comparison produces a value, the result remains 0 or 1. Compared with `51401bb`, the default build reduced 15 of 25 modules and left 10 byte-identical. Total size went from 170,219 to 169,978 bytes (78,361 to 78,280 with gzip level 9). With `--shrink`, the total went from 160,386 to 160,173 bytes. The median time ratio was 1.000× across 31 affected workloads in each mode.

#### Array index reuse at `6fc5aed`

When several arrays use the same index, the compiler can calculate its byte offset once. With `--shrink` on both builds, 13 of 25 modules became smaller than at `da05bc4`. The other 12 were byte-identical.

| Total across 25 examples | Before | After |
| --- | ---: | ---: |
| Wasm bytes | 163,631 | 162,040 |
| gzip level 9, bytes | 77,677 | 78,023 |

The median time ratio across the 28 affected workloads was 1.000×. Windows x64, Node.js 26.12.1, seed 1, 16 warm-up and 45 measured steps per trial, three trials.

### 2D light · BVH traversal

The [2D ray caster](examples/engine/raycast/hierarchy2.bokki) chooses the near and far sides of each box from the ray direction. It now detects hits when a ray runs along a box edge, including directions with negative zero. Compared with `fd76c0b`, the default module shrank from 9,503 to 9,463 bytes. At 524,288 rays per step, Wasm time went from 34.416 to 29.257 ms and JS from 68.304 to 59.095 ms (Node.js 26.12.1, seed 1, five trial medians, 24 warm-up and 80 measured steps each).

### 3D ray casting · BVH construction and updates

The builder saves each triangle’s bin during the first pass and reuses it when splitting a node. It borrows space from the packed triangle buffer until traversal starts. On moving frames, subtrees containing only fixed triangles keep their bounds.

Trace time changed little. The default module grew by 36 bytes, while `--shrink` saved 39 bytes.

| `--shrink` | Before | After |
| --- | ---: | ---: |
| First BVH build · moving-256k | 32.264 ms | 31.358 ms |
| BVH update · moving-256k | 2.185 ms | 1.400 ms |
| Trace · moving-4k | 2.510 ms | 2.510 ms |
| Trace · moving (16k) | 3.220 ms | 3.230 ms |
| Trace · moving-64k | 3.865 ms | 3.875 ms |
| Full step · moving-256k | 8.068 ms | 7.220 ms |
| Wasm bytes | 10,691 | 10,652 |

Compared with `9dd5bac` on Windows x64, Node.js 26.12.1, `--shrink`, 32,400 pixels. First build is the median of 11 fresh instances. Frame times use five trials. Hit IDs and colors matched for all 20,217,600 pixels checked. [All six presets and reproduction steps](docs/raycast-refit.md)

The renderer now reuses triangle edges from the BVH and needs half the scratch space per row. In a separate `--shrink` comparison with `f0c5b0e`, trace time went from 5.795 to 5.420 ms on `moving-256k` and from 2.510 to 2.490 ms on `moving-4k`. The module shrank from 10,635 to 10,351 bytes. The initial 4k build varied considerably (median 0.387 → 0.424 ms across 101 instances).

### Wasm optimization results · `f47c3e7` → `a4c9528`

`--shrink` limits estimated growth from inlining. Level 2 can also vectorize compound assignments such as `d[i] *= a`. With `--safe`, it checks the range first and falls back to checking each element in the original order when needed.

We built the compiler and examples from `f47c3e7` and from `a4c9528`, using matching flags for each pair. Source builds support `--shrink`. The `v0.1.0-rc.2` downloads do not include it.

| Build | Previous bytes | Current bytes | Time ratio |
| --- | ---: | ---: | ---: |
| Default | 172,142 | 171,728 | 1.000× |
| `--shrink` | 164,059 | 163,581 | 1.022× |
| `--optimize 2` | 172,954 | 172,528 | 1.013× |
| `--safe --optimize 2` | 315,570 | 311,842 | 1.005× |

Sizes sum 25 modules. The time ratio is the median of **previous time ÷ current time** across 43 workloads. Values above 1 favor the current build. The default binaries for 18 examples stayed byte-identical.

The 2D crowd shares calculations between the two jitter axes. The 3D ray caster reuses the reciprocal light direction across each row of shadow rays. The following timings cover one step per example.

| Example and settings | Previous ms | Current ms | Time ratio |
| --- | ---: | ---: | ---: |
| 2D crowd · flocking · Default | 0.54620 | 0.54770 | 0.997× |
| 2D crowd · flocking · `--shrink` | 0.61930 | 0.57350 | 1.080× |
| 3D ray casting · still-256k · Default | 9.27720 | 9.15070 | 1.014× |
| 3D ray casting · still-256k · `--optimize 2` | 10.64050 | 10.53925 | 1.010× |
| Reaction diffusion · Default | 0.24735 | 0.16515 | 1.498× |
| 3D template · Default | 0.02890 | 0.02605 | 1.109× |
| FFT · `--safe --optimize 2` | 0.04100 | 0.03220 | 1.273× |
| Image filters · scalar · `--optimize 2` | 17.80000 | 14.68950 | 1.212× |
| Image filters · simd · Default | 3.51005 | 2.88755 | 1.216× |

The default 2D crowd `crossing-2` ratio was 0.919×. With `--shrink`, 3D ray casting `moving-256k` measured 0.924×. Even identical binaries showed timing differences. Results can vary with the environment and run order.

[Full results and reproduction steps](docs/loop-benchmarks.md)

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

The [2,000-function WAT benchmark](internal/wat/benchmark_test.go) took **5.04 ms** to assemble and **3.30 ms** to print (median of four runs, Go 1.27.5, GOMAXPROCS=32).

The [size corpus](tests/size_corpus/) produced **30,781 bytes** across 13 programs. The [pinned WebAssembly test suite](tests/specification/README.md) passed all **54,099 commands** in 155 scripts. Install Node.js and fetch the pinned suite to include those checks.

```sh
go test -count=1 ./...
```

[Standard library](docs/standard-library.md) · [JavaScript host](docs/javascript-host.md) · [Porting from C](docs/porting-from-c.md) · [Diagnostics](docs/diagnostics.md)

**0.1.0-rc.2 · Pre-release** · [MIT](LICENSE) © 2026 multteog · [Third-party notices](THIRD_PARTY_NOTICES.md)
