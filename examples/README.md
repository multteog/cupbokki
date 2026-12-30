# CUPBOKKI examples

[English](https://multteog.github.io/cupbokki/?lang=en) · [한국어](https://multteog.github.io/cupbokki/?lang=ko) · [日本語](https://multteog.github.io/cupbokki/?lang=ja) · [简体中文](https://multteog.github.io/cupbokki/?lang=zh-CN)

The gallery, scene controls and benchmark pages share a language selector.
A `lang` query parameter takes priority over the browser language. Changing
language reloads the page, keeping URL options such as `variant` and `seed`.
Live simulation state resets on reload.

Every example runs one algorithm twice — bokki script compiled to WebAssembly, and
JavaScript — and switches between the two while it runs. The status panel shows the
time one simulation step takes, so the difference is visible on the same screen.

The examples use native ES modules with Canvas 2D or WebGL2. JavaScript runs directly in the browser.

## Dynamic mesh voxelization

[Move a trefoil](example-mesh-voxels/) with the mouse. Change the triangle count, tilt
and slice depth. The left view shades the nearest occupied voxel. The diagram shows
the selected plane in orange over the full silhouette. The grid stores surface cells.

The three engines use the same non-indexed mesh and fixed-point coordinates.
SIMD transforms four triangles and finds their cell ranges together. Vertex cells
are marked directly. The remaining candidates pass a scalar plane test and SIMD
edge tests on YZ, ZX and XY. Scalar bit updates preserve hits in shared words.
**Compare three engines** runs all three in a worker at the selected count using
a fixed rotation. It checks every occupancy word after each step. Input GB/s is
36 bytes per triangle divided by elapsed time. It excludes scratch traffic and
does not measure physical memory bandwidth. Run `node examples/tools/mesh-voxels.js`
after building for all five sizes.

## Visibility and indirect light

[City culling](example-culling/) uses equal-height buildings and a camera at mid-height.
Horizontal depth bins are updated only by fully covered spans. A building is hidden
only when all bins it touches are closer than its nearest point. Drag to turn or travel.
The minimap shows which buildings reach drawing, including extra submissions when tests are off.

The four rooms share a finite-emitter approximation and a diffuse surface atlas. Drag the
light or any box, drag the background to orbit, scroll to zoom, double-click to reset the camera and adjust the slice height to inspect the data at the lower left. The ring
marks the lamp in plan view. All volumes live in CPU memory. The panel reports volume
and ray cache sizes separately, excluding the atlas and initialization scratch space.

| Scene | Horizontal slice | Update after warm-up |
| --- | --- | --- |
| [VXGI](example-vxgi/) | Radiance in two nested 16³ grids with cell widths 1 and 2 | Inject light, downsample five RGBA levels and composite five cones per sample by diameter |
| [SVOGI](example-svogi/) | Occupied leaves and depths of empty octants | Gather radiance using five cached octree hits per texel |
| [SDFGI](example-sdfgi/) | Signed distance on a 32³ grid, orange inside solids | Gather radiance using five cached distance-field hits per texel |
| [Voxel probes](example-probe-gi/) | Mean light on an 8³ grid | Update four directional coefficients per channel from six axial links and interpolate eight neighbors |

The box transforms are continuous on the floor. In SVOGI, SDFGI and the probe example,
occupancy snaps to the nearest cell. The direct pass uses continuous bounds and
a distance-dependent penumbra. Direct textures use 4 samples per unit on walls, 5 on
the floor and 6 on boxes. The separately filtered GI atlas is a one-bounce approximation.

Run `node examples/tools/lighting-motion.js` after building to measure a moving box.
Each timed step includes validation, translation, voxel updates and lighting.
SVOGI rebuilds nodes and retraces rays crossing the swept bounds. SDFGI recomputes
distances and retraces all links. VXGI rebuilds both radiance volumes inside the selected backend.
Probes refresh their axial links. The gallery measures fixed geometry after warm-up.
Neither Node measurement includes Canvas drawing. Camera changes reuse face textures.
Run `node tests/browser/lighting.mjs` with the browser test dependencies installed to
include rendering and pixel readback in Chromium and verify pointer interactions.

### VXGI motion

Run `node examples/tools/vxgi-motion.js` after building. At each resolution, the runner rotates
execution order every frame and reverses it on alternate trials. It reports the
median of six medians (50 warm-up and 200 timed moves each). Scene initialization
and drawing are excluded. The separate continuity test scans every indirect RGB
channel over 400 steps from x = 10 to 14 at z = 20, before filtering for display.

Both backends share JS transforms and initialization. The static cone paths on
walls and floor store 16-bit indices into the two mip pyramids. During movement,
each backend deposits translated surface samples with fractional x/z weights.
Movable receivers filter four neighboring cells and fade between clip levels.
Indirect light on each box face is reconstructed from alternate rows and columns
plus the boundaries. This can soften small details. No temporal averaging is used.

## Compute examples

Press B to switch engines without changing the data. Use the gallery's benchmark link to run a fixed workload in a worker. Interaction and drawing are excluded from the timing. Images stay on the device.

| Example | Interaction | Timed step |
| --- | --- | --- |
| [Image filters](example-image/) | Open or drop a picture, choose a filter and drag the divider | One RGBA pass on a deterministic test pattern, scalar or four SIMD lanes. The default filter is a 3×3 Gaussian blur. |
| [Fractals](example-fractal/) | Drag, zoom with the wheel, adjust the Julia constant | Iterate a complex orbit for each pixel |
| [Reaction diffusion](example-reaction/) | Paint reagent on the grid | Two Euler steps with zero-flux edges |
| [CPU rasterizer](example-rasterizer/) | Orbit by dragging and move the light with the slider | Rasterize 1,282 triangles into a shadow map and a shaded color buffer |
| [Classifier](example-neural/) | Choose a class and paint training points | Train one epoch on a fixed XOR data set. Decision map drawing is separate. |
| [Spectrum](example-fft/) | Drag to change a synthetic 48 kHz signal | One radix-2 forward FFT with precomputed twiddles |
| [Compression](example-compression/) | Adjust run length or noise | Encode and decode byte values using RLE or a simple LZ token stream. Each byte occupies a 32-bit workspace slot. |
| [Sorting](example-sorting/) | Change the order slider or paint the input | Copy and sort unsigned 32-bit keys by radix or merge sort |
| [Voxels](example-voxels/) | Raise and lower the landscape | Fill one chunk and emit exposed faces |
| [Smoke](example-smoke/) | Drag the orange source and rotate the view | Advect a 3D density and velocity field, then apply five pressure iterations |

For a short comparison run `node examples/tools/bench.js image --all-variants --counts 921600 --steps 10 --warmup 3`. The full image workload includes 4K and can take several minutes. The scalar and SIMD paths share a module, so the module size includes both.

```
node examples/tools/build.js [word…]     compile every example-*/*.bokki to .wasm, write examples.json
node examples/tools/serve.js             http://127.0.0.1:8377/   (PORT=… to change)
node examples/tools/bench.js [word…] [--counts 1000,4000] [--steps 300] [--warmup 60] [--seed 1] [--json file]
```

`CUPBOKKI=<path>` selects the compiler (default `../cupbokki.exe` on Windows, `cupbokki` elsewhere).

Throughput is the displayed count divided by the median step time in seconds. Wasm KiB measures the allocated linear memory after the run. It includes scratch space and pages retained from earlier counts. The module file size is reported separately. Older records may lack these additional fields.

## Folders

```
common/              data structures and math, bokki + JS pairs
engine/core/         application loop, backend contract and switcher, wasm loader, input, cameras, picking, matrix
engine/render/       renderer2d, renderer3d (WebGL2 instancing, light and shadow), image_blit, shaders
engine/status/       status panel, benchmark core and page, page.css
engine/<topic>/      algorithms shared by examples (physics, navigation, crowd, raycast), bokki + JS pairs
example-<name>/      index.html · main.js · scene.js · scene.bokki → scene.wasm
tools/               build, serve, bench, collect
```

`example-template/` (2D) and `example-template-3d/` are the patterns to copy.

## The files of an example

| file | holds | may use |
| --- | --- | --- |
| `scene.bokki` | the WASM backend: owns every buffer in linear memory, exports `step` and getters | `common/`, `engine/<topic>/`, standard modules |
| `scene.js` | `export const sceneDefinition` — the JS backend, the wrapper around `scene.wasm`, counts, agreement | no DOM (Node imports it) |
| `main.js` | `runExample({ definition, baseUrl: import.meta.url, setup })` — renderer, camera, extra controls | everything |
| `index.html` | `<div id="stage"><canvas class="scene">`, `page.css`, `<title>` and `<meta name="description">` (shown in the list) | |

### Importing bokki modules

The build passes `--library examples/common --library examples/engine`. An import is
looked for in the importing file's folder, then `common/`, then `engine/`, then among
the compiler's standard modules:

```
import vector2 "math/vector2.bokki";      // examples/common/math/vector2.bokki
import world   "physics/world2d.bokki";   // examples/engine/physics/world2d.bokki
import heap    "heap.bokki";              // standard bump allocator
```

Every `*.bokki` directly inside an example folder is an entry file. Put modules that
are only imported into a subfolder, or into `common/` / `engine/<topic>/`. Do not name
a file in `common/` or `engine/` (top level) like a standard module.

## The backend contract (`engine/core/backend.js`)

```js
backend = {
  name: 'wasm' | 'js',
  initialize(configuration),     // build the scene; deterministic in { count, seed, …example fields }
  step(deltaSeconds),            // one fixed step — the only call that is timed
  buffers: { name: TypedArray }, // backend-owned; read again every frame (WASM views are replaced when memory grows)
  counts:  { name: number },     // live element counts
  values:  { label: number },    // optional numbers shown in the status panel
  stateBufferNames: [ … ],       // the buffers that together are the simulation state
  exportState(),                 // → { buffers, scalars } — may be live views
  importState(state),            // copy in, then rebuild what is derived
  dispose(),
}
```

Both backends keep their state in typed arrays of the same names, types and layouts.
Switching is `target.initialize(configuration); target.importState(source.exportState())`.
`createWasmBackend({ module, initialize, step, buffers, counts, values, stateBufferNames,
exportScalars, importScalars, afterImport })` builds the WASM side from a description;
its buffers are views onto `memory.buffer` and never copied.

`sceneDefinition` = `{ name, title, entityLabel, counts, defaultCount, benchmarkCounts,
fixedDeltaSeconds, configuration, wasmFile, createJsBackend(), createWasmBackend(module), agreement }`.

`agreement` = `{ count, steps, buffers: { name: { absoluteTolerance, relativeTolerance, length?(backend) } }, compare?(first, second) }`.
Both backends are initialized with the same configuration, the state of the first is
copied into the second, both step `steps` times, then the buffers are compared.
Simulations with events or chaos use few steps, or invariants in `compare`.

## Instance layouts

Colors are `0xRRGGBB` stored as one float (`packColor` in `engine/core/color.js`;
`cast(f32, 0xRRGGBB)` in bokki script). `{ stride, offset, first }` (in floats / elements)
let the fields sit inside a larger element or start later in the array.

| renderer | primitive | constant | floats |
| --- | --- | --- | --- |
| 2D | rectangle | `RECTANGLE_INSTANCE_FLOATS = 6` | centerX, centerY, halfWidth, halfHeight, rotation (radians, counterclockwise), color |
| 2D | circle | `CIRCLE_INSTANCE_FLOATS = 4` | centerX, centerY, radius, color |
| 2D | line | `LINE_INSTANCE_FLOATS = 5` | startX, startY, endX, endY, color |
| 2D | triangles | `TRIANGLE_VERTEX_FLOATS = 2` | x, y per vertex; one color and opacity per call; plain or indexed |
| 3D | box, sphere | `SOLID_INSTANCE_FLOATS = 12` | position xyz, color · scale xyz (half extents / radii), unused · quaternion xyzw |
| 3D | line | `LINE3D_INSTANCE_FLOATS = 8` | start xyz, color · end xyz, unused |
| 3D | mesh | `MESH_VERTEX_FLOATS = 3` | x, y, z per vertex + index triples; shared normals and optional vertex colors are interpolated; use consistent winding |

2D: `begin(camera, clearColor)`, `drawRectangles / drawCircles / drawLines / drawTriangles / drawIndexedTriangles / drawImage`, `end()`; draw order is call order.

- Blending: every 2D draw call takes `blend: BLEND_NORMAL | BLEND_ADD` (`renderer2d.js`). Additive draws sum their light, which is what overlapping light polygons need.
- Triangles: `drawTriangles(positions, vertexCount, color, { opacity, blend, colors })` and `drawIndexedTriangles(positions, vertexCount, indices, indexCount, color, { … })`; `colors` is one packed color float per vertex (`packColor`), interpolated across the triangle. A plain number in place of the options is the opacity.
- Pixels: `drawImage(pixels, width, height, { filter, fit, opacity })` draws an RGBA8 buffer (rows top-down) over the whole canvas.
  Without a 2D scene use `engine/render/image_blit.js`: `createImageRenderer(canvas)` → `draw(pixels, width, height, { filter: FILTER_NEAREST | FILTER_LINEAR, fit: FIT_CONTAIN | FIT_COVER | FIT_STRETCH, clearColor })`; `createImageBlit(gl)` is the same quad for an existing WebGL2 context. example-raycasting-3d shows its ray-traced image this way.

3D: `setLight({ direction, ambient })`, `setSceneBounds(minimum, maximum)` (the shadow map is fitted to these),
`setGround({ height, color })`, `createMesh()` → `mesh.update(positions, vertexCount, indices, indexCount, colors?)`,
then per frame `begin(camera, clearColor)`, `drawBoxes / drawSpheres / drawMesh / drawLines`, `end()`.

## Cameras and picking

The canvas is whatever the status panel leaves, and it changes size when the panel is
collapsed or the window is resized. Frame the scene from the canvas, never from fixed pixel
offsets, and do it again in the `onResize(width, height)` hook of the example:

- 2D: `camera.fit(left, bottom, right, top, aspectRatio, margin)`.
- 3D: `camera.fitSphere(center, radius, aspectRatio, margin)` sets the distance so that the sphere is inside the view, whatever the aspect ratio.

`engine/core/picking.js` turns the pointer into the world:
`pointerRay(camera, pointer, canvas)` → `{ origin, direction }`;
`intersectRayWithGround(ray, height)` → point or null;
`intersectRayWithSurface(ray, surfaceHeightAt, { step, maximumDistance, floor })` marches the ray against a height function `(x, z, rayHeight)` → `{ point, distance }` or null;
`onClick(input, handler, { button, tolerancePixels })` calls the handler for a press and release without a drag in between (so a click is not confused with orbiting).
`camera3d.pickGround(x, y, width, height, groundHeight)` is the short form of the first two.

## Variants

A scene that is really several scenes (search algorithms, scenarios, a scene size)
declares them in `sceneDefinition`:

```js
variantLabel: 'scenario',            // caption of the select in the panel
defaultVariant: 'grid',              // optional; otherwise the first one
variants: {
  grid: {
    label: 'uniform grid',
    configuration: { mode: 1 },     // merged over sceneDefinition.configuration
    defaultCount: 32768,            // optional, as are the next two
    benchmarkCounts: [16384, 65536],
    agreement: { count: 16384 },    // merged over sceneDefinition.agreement; null = no check
  },
},
```

`resolveVariant(definition, name)` (backend.js) gives the definition of one variant; the
application, the benchmark page and the Node tools all go through it, so a variant is
measured exactly as it is shown. The panel gets a select for the variants by itself; it
shows “custom” when the configuration matches none. `listVariantNames`, `matchVariant`
are exported too. A scene without `variants` has the single variant `default`.

`snapCount(count, configuration)` in the definition rounds a requested count to one the
scene can build (a square cloth, whole lights × rays, a 16:9 image); the count field, the
`[` `]` keys, `?count=` and the benchmark all show the snapped count.

Panel controls bound to a configuration field — `panel.addConfigurationSelect(field, label, choices)`,
`addConfigurationSlider(field, label, { minimum, maximum, step })`,
`addConfigurationCheckbox(field, label, [offValue, onValue])` — call `reconfigure` when
used and follow the configuration when it changes from elsewhere (variant select, `?set.…`,
`window.example.reconfigure`).

| example | variants (first is the default unless marked) |
| --- | --- |
| pathfinding-2d | `grid`, `jump`, `mesh` |
| crowd-2d | `crossing-4`, `crossing-2`, `circle-swap`, `evacuation`, `flocking` |
| crowd-3d | `flock`, `terrain` |
| raycasting-2d | `brute-force`, `grid` (default), `hierarchy`, `tile-map` |
| raycasting-3d | `moving`, `still`, `moving-4k`, `moving-64k`, `moving-256k`, `still-256k` |

## Page address parameters

| parameter | meaning |
| --- | --- |
| `backend=js\|wasm` | backend active at start (default wasm) |
| `count=N` · `seed=S` | entity count and seed at start |
| `variant=name` | a declared variant of the scene; an unknown name shows the list |
| `set.key=value` | overrides one configuration field (number, `true`/`false` or text), e.g. `set.raysPerLight=1024`; also in bench mode |
| `paused=1` · `advance=N` | start paused · run N steps before the first frame (deterministic screenshots) |
| `panel=0` | no status panel at all (`H` brings it back) |
| `bench=1` | benchmark instead of the scene: result on `window.benchmarkResult` (`window.benchmarkStatus === 'done'`), as a table, and in the console as `BENCHMARK_RESULT {json}` |
| `counts=1000,5000` · `steps=300` · `warmup=60` · `agreement=0` | benchmark options |

Keys: `B` backend, `Space` pause, `N` one step while paused, `R` restart, `[` `]` entity count, `H` status panel.
A running page exposes `window.example` (`setBackend`, `toggleBackend`, `setCount`, `setVariant`, `reconfigure`, `setPaused`, `advance`, `restart`, `status`);
`status()` includes `variant`, `configuration` and the `values` of the backend.

The status panel is a 300 px column at the left (`STATUS_PANEL_WIDTH_PIXELS`); the canvas takes the rest. `«`, the `» status`
tab or `H` collapse and open it. Its rows are always in this order: backend, fps, step mean, step min · max, render, both
backends and their ratio, entity count, then the values of the example, then its controls.
`backend.values` and the `onStatus` hook are read when the panel refreshes (a few times per second), never per step, so
a `values` getter may read from WASM memory without costing step time.

## Measuring

Step time is `performance.now()` around `backend.step()` only. Browsers coarsen that
clock (Chrome 100 µs, Firefox 1 ms) unless the page is cross-origin isolated;
`tools/serve.js` sends the isolation headers, which gives 5 µs in Chrome. The benchmark
alternates which backend runs first in batches of 10 steps (one step for runs below 20).
It times each backend separately and sums batch times for the mean. Median, p95 and
p99 use individual steps. When either median is zero, the ratio is unavailable.
The `batchSteps` field in results.json identifies measurements using this schedule.

To reproduce the two grid measurements, build both modules and run
`node examples/tools/bench.js fractal voxels --warmup 50 --steps 200`.
The initial Mandelbrot view uses 96 iterations. Julia views skip the interior and symmetry
shortcuts. The voxel benchmark fills the entire grid and emits all six face directions
in cell order, including the exposed edges of a partial final layer.

## Tools

| command | what it does |
| --- | --- |
| `node examples/tools/build.js [name…]` | compiles every `scene.bokki` to `scene.wasm`, writes `examples.json` (what `index.html` lists) |
| `node examples/tools/bench.js [name…]` | benchmark and agreement check in Node, default variant; exit code 1 on disagreement |
| `… bench.js crowd-2d --variant evacuation` · `--all-variants` · `--list-variants` | one variant, every variant, or just their names |
| `… bench.js raycasting-2d --set raysPerLight=1024` | overrides a configuration field; also `--counts 1000,5000`, `--steps`, `--warmup`, `--seed`, `--no-agreement`, `--json file` |
| `node examples/tools/collect.js [name…]` | every example in every variant, one after the other, into `examples/results.json`; `--steps`, `--warmup`, `--output file`, `--merge` |
| `node examples/tools/serve.js` | static server with the isolation headers (`PORT=8410` to choose the port) |

`collect.js` warns when the machine is busy before it starts and writes the measured load into the file; per example,
variant and count it records median, mean, p95 and p99 of both backends, their ratio, the agreement result and the size of
`scene.wasm`, with the time, the Node version and the processor. `index.html` shows the ratio of the default variant
when `results.json` exists. `tools/benchmark_runner.js` is the shared core of `bench.js` and `collect.js`.

Compiler options of one example go into an optional `build.json` beside its `scene.bokki`:

```json
{ "flags": ["--inline-limit", "256"] }
```

They are appended after the common options and before those of the `CUPBOKKI_FLAGS` environment variable; `build.js`
prints them beside the module size.

The one-line description and the “what is computed” line of the list come from `<meta name="description">` and
`<meta name="computation">` in the `index.html` of the example.

## Rendering

The example server listens on 127.0.0.1 by default. Set CUPBOKKI_HOST to an explicit
interface only when sharing the examples. PORT selects the port.

The WebGL2 renderer accumulates area-weighted normals into reusable buffers. Keep
vertices shared for soft surfaces and split them at sharp creases. It uses a 2048²
filtered shadow map and a lower-detail sphere for shadows and batches of 512 or more.
The renderer applies pastel tones without changing simulation buffers.

For a synchronized timing run, open a scene with
`?backend=wasm&paused=1&panel=0&seed=1` and call
`window.example.benchmarkRender(5, 30)` in the console. Each iteration advances
the scene by one step outside the timed region, then renders and reads one pixel
to wait for GPU completion. Values are milliseconds, including synchronization.
Reload before repeating. The live panel measures submission time separately.
