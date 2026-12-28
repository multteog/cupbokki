<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

**English** &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

CUPBOKKI was built to move the computational parts of a web app into WebAssembly.<br>One executable compiles **bokki script** or **WAT** into a `.wasm` file.

[Download](#download) · [15 examples](https://multteog.github.io/cupbokki/?lang=en) · [Benchmarks](#measurements-from-the-examples) · [Language](docs/language.md) · [CLI & Go API](docs/command-line.md)

</div>

## Download

The executable includes the standard modules. Compiling to Wasm requires no Go installation, C compiler or Node.js.

| Platform | Executable |
| --- | --- |
| Windows x64 | [cupbokki.exe](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.1/cupbokki.exe) |
| Linux x64 | [cupbokki](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.1/cupbokki) |

[v0.1.0-rc.1](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.1) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.1/SHA256SUMS)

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

## 15 examples

| 2D fluid · 16,000 particles | 3D cloth · 16,384 particles |
| :---: | :---: |
| [![2D fluid · 16,000 particles](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=en) | [![3D cloth · 16,384 particles](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=en) |

The fluid simulation fits in **6,981 bytes** of Wasm. The cloth simulation takes **9,268 bytes**. Both write their state to linear memory, which the WebGL2 renderer reads through typed arrays. The sizes cover the simulation modules only.

**[Open the gallery](https://multteog.github.io/cupbokki/?lang=en)** · Select a preview or title to run the example in a WebGL2 browser. No installation required.

In ray tracing and path tracing, drag a sphere or the glowing light to see reflections and shadows update in real time. Drag the background to orbit, Shift-drag to pan, and scroll or pinch to zoom. Double-click or press `Home` to reset the view. **Reset scene** also restores the spheres and light.
Each size used 50 warm-up steps and 200 measured steps. **JS ÷ Wasm** is the ratio of median step times for the same workload. Each row shows the range across sizes. At 2×, Wasm took half the JS time. Display work is excluded. [Measurements](examples/results.json)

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

## Measurements from the examples

| 3D physics · 4,000 bodies | 2D pathfinding · navigation mesh |
| :---: | :---: |
| [![3D physics · 4,000 bodies](docs/screenshots/physics-3d.png)](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=en) | [![2D pathfinding · navigation mesh](docs/screenshots/pathfinding-2d.png)](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=en&variant=mesh) |

| Scene | Work per step | Wasm bytes | Median | 95th percentile |
| --- | ---: | ---: | ---: | ---: |
| [2D fluid](examples/example-fluid-2d/scene.bokki) | 16,000 particles | 6,981 | 4.227 ms | 4.520 ms |
| [3D cloth](examples/example-cloth-3d/scene.bokki) | 16,384 particles | 9,268 | 0.980 ms | 1.040 ms |
| [3D physics](examples/example-physics-3d/scene.bokki) | 4,000 bodies | 21,755 | 2.117 ms | 2.940 ms |
| [2D pathfinding](examples/example-pathfinding-2d/scene.bokki) | 512 queries | 19,300 | 10.049 ms | 11.439 ms |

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

[CI](.github/workflows/verify.yml) tests Linux and Windows with `CGO_ENABLED=0`. [macOS](.github/workflows/macos.yml) runs separately. Only builds tested on their target architecture are added to the [release](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.1).

```sh
go build ./command/cupbokki
```

To install the CLI on your PATH, run the following command.

```sh
go install github.com/multteog/cupbokki/command/cupbokki@latest
```

</details>

## Checks and references

The [2,000-function WAT benchmark](internal/wat/benchmark_test.go) took **5.04 ms** to assemble and **3.30 ms** to print (median of four runs, Go 1.27.5, GOMAXPROCS=32).

The [size corpus](tests/size_corpus/) produced **31,465 bytes** across 13 programs. The [pinned WebAssembly test suite](tests/specification/README.md) passed all **54,099 commands** in 155 scripts. Install Node.js and fetch the pinned suite to include those checks.

```sh
go test -count=1 ./...
```

[Standard library](docs/standard-library.md) · [JavaScript host](docs/javascript-host.md) · [Porting from C](docs/porting-from-c.md) · [Diagnostics](docs/diagnostics.md)

**0.1.0 · Pre-release** · [MIT](LICENSE) © 2026 multteog · [Third-party notices](THIRD_PARTY_NOTICES.md)
