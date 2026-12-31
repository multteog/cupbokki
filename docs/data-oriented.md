# Data-driven updates in bokki script

A host can change a simulation by passing different tables and settings to the same compiled module. It can also change how frequently each system runs. Keep parsing, schema validation, asset loading and version migration in the host. A change to a formula or the structure of the update usually requires a new build.

## One call for a batch

Save this as `motion.bokki`. The host owns the input data. The module reserves four equally sized columns and returns their base byte offset. A call to `reserve` invalidates the previous batch.

```bokki
import heap "heap.bokki";

export f32* reserve(u32 n) {
    if (n > 1048576) { return null; }
    heap.reset();
    return cast(f32*, heap.allocate(n * 16, 16));
}

export void update(f32* x, f32* y, f32* vx, f32* vy, u32 n, f32 dt) {
    u32 i = 0;
    while (i < n) {
        f32 dx = vx[i] * dt;
        f32 dy = vy[i] * dt;
        f32 px = x[i] + dx;
        f32 py = y[i] + dy;
        x[i] = px;
        y[i] = py;
        i += 1;
    }
}
```

Build with `cupbokki motion.bokki --optimize 2 --validate --opt-report`. Save the following as `motion.mjs` and run `node motion.mjs`.

```js
import { readFile } from 'node:fs/promises';

const { instance } = await WebAssembly.instantiate(await readFile('motion.wasm'));
const { memory, reserve, update } = instance.exports;
const settings = { count: 1024, dt: 1 / 60, speed: 120 };
const { count: n, dt, speed } = settings;
if (!Number.isInteger(n) || n < 1 || n > 1048576 ||
    !Number.isFinite(Math.fround(dt)) || !Number.isFinite(Math.fround(speed))) {
  throw new RangeError('invalid motion settings');
}
const base = reserve(n) >>> 0;
if (!base || base + 16 * n > memory.buffer.byteLength) throw new RangeError('allocation');
const offsets = [0, 1, 2, 3].map(i => base + 4 * n * i);
const [x, y, vx, vy] = offsets.map(p => new Float32Array(memory.buffer, p, n));
x.fill(0);
y.fill(0);
vx.fill(speed);
vy.fill(-speed);
update(...offsets, n, dt);
console.log(x[0], y[0]); // 2 -2
```

Refresh typed array views after an operation that can grow memory. A pointer is a byte offset. The loop count is in elements. Check capacity, overlap and the lifetime of each column before passing pointers to the module. Linear memory bounds alone cannot detect a write into an adjacent allocation.

## Choosing the layout

| Workload | Layout and update rule |
| --- | --- |
| Many objects with shared settings | Use an ID per object and a table of settings. Validate IDs before lookup. Group similar objects only when update order permits. |
| A system that visits only a few fields | Store one contiguous column per field. The [2D fluid simulation](../examples/engine/fluid/integration2d.bokki) separates position and velocity. |
| Fields consumed together | A small record can keep related values close. [Smoke](../examples/example-smoke/scene.bokki) stores density and velocity together. The pressure sweep consumes the newly written left neighbor. |
| Repeated strided reads | [FFT](../examples/example-fft/scene.bokki) packs coefficients once per stage and reuses them across butterflies. Scratch space costs up to half the signal length in extra doubles. |
| Dynamic entity sets | Keep a dense active range and stable IDs in a separate table. Swapping in the last item on removal requires updating its ID mapping and can change iteration order. |

For deterministic updates, preserve the step size, input order, random seed and rounding order. Compare the complete state after several steps. Include packing time, memory growth, host calls and the cost of moving data when measuring end-to-end performance. See [loop decisions](loop-benchmarks.md#inner-loops-branches-and-indexed-reads) and [host integration](javascript-host.md).
