# Data-driven updates in bokki script

A host can change a simulation by passing different tables and settings to the same compiled module. It can also change how frequently each system runs. Keep parsing, schema validation, asset loading and version migration in the host. A change to a formula or the structure of the update usually requires a new build.

## One structure for settings and state

A particle is four consecutive numbers. A simulation holds the array pointer, its length and the settings that control motion. Changing gravity or damping between steps changes the behavior without recompiling. No entity registry or special language syntax is required.

Save this as `motion.bokki`. The module owns one simulation. Each successful call to `reserve` replaces its particle buffer.

```bokki
import heap "heap.bokki";

struct Particle {
    f32 x;
    f32 y;
    f32 vx;
    f32 vy;
}

struct Simulation {
    Particle* particles;
    u32 count;
    f32 gravity;
    f32 damping;
}

Simulation world;

export Simulation* reserve(u32 n) {
    if (n == 0 || n > 1048576) { return null; }
    heap.reset();
    world.count = 0;
    world.particles = cast(Particle*, heap.allocate(n * size(Particle), 16));
    if (world.particles == null) { return null; }
    world.count = n;
    return &world;
}

export Particle* data() { return world.particles; }

export void configure(f32 gravity, f32 damping) {
    world.gravity = gravity;
    world.damping = damping;
}

export void update(Simulation* sim, f32 dt) {
    for (u32 i = 0; i < sim.count; i += 1) {
        Particle* p = sim.particles + i;
        p.vy += sim.gravity * dt;
        p.vx *= sim.damping;
        p.vy *= sim.damping;
        p.x += p.vx * dt;
        p.y += p.vy * dt;
    }
}
```

Build with `cupbokki motion.bokki --optimize 2 --validate --opt-report`. Save the following as `motion.mjs` and run `node motion.mjs`.

```js
import { readFile } from 'node:fs/promises';

const { instance } = await WebAssembly.instantiate(await readFile('motion.wasm'));
const { memory, reserve, data, configure, update } = instance.exports;
const settings = { count: 1024, gravity: -8, damping: 0.5 };
const { count, gravity, damping } = settings;
if (!Number.isInteger(count) || count < 1 || count > 1048576 ||
    !Number.isFinite(Math.fround(gravity)) || !(damping >= 0 && damping <= 1)) {
  throw new RangeError('invalid simulation settings');
}
const sim = reserve(count) >>> 0;
if (!sim) throw new RangeError('allocation failed');
const particles = new Float32Array(memory.buffer, data() >>> 0, 4 * count);
for (let i = 0; i < count; i++) particles.set([i, 0, 8, 0], 4 * i);
configure(gravity, damping);
update(sim, 0.25);
console.log(...particles.slice(0, 4)); // 1 -0.25 4 -1
configure(0, 1);
update(sim, 0.25);
console.log(...particles.slice(0, 4)); // 2 -0.5 4 -1
```

Keep the simulation pointer returned by `reserve` and pass it back unchanged. JavaScript only needs the order of the four particle fields. `configure` updates the shared settings once per change. A step reads them for all particles.

## Choosing a structure

When each pass needs just a few properties, a structure can instead hold one pointer per property.

```bokki
struct Columns {
    f32* x;
    f32* y;
    f32* vx;
    f32* vy;
    u32 count;
}

export void move(Columns* p, f32 dt) {
    for (u32 i = 0; i < p.count; i += 1) {
        p.x[i] += p.vx[i] * dt;
        p.y[i] += p.vy[i] * dt;
    }
}
```

The [benchmark](../tests/quality/game-kernels.mjs) runs the same position update on both layouts. Level 2 can cache the count, settings and array pointers after checking that writes cannot change them. For compatible pairs of fields in 16-byte records, two records are rearranged in SIMD registers and written back in the original order. Both layouts work with the default compiler settings.

Refresh typed array views after an operation that can grow memory. A pointer is a byte offset. The loop count is in elements. Check capacity, overlap and the lifetime of each column before passing pointers to the module. Linear memory bounds alone cannot detect a write into an adjacent allocation.

## Gallery layouts

The [classifier](../examples/example-neural/scene.bokki) and its [JS host](../examples/example-neural/scene.js) share one buffer of doubles. The first 32 slots reserve space for settings and results. Each training sample occupies three slots. Each unit has 32 weights, a bias, an activation and a delta. Casting a pointer changes how the program addresses these slots without copying them. Keep the JS lengths and field order in sync.

[Crowd navigation](../examples/engine/crowd/planar_crowd.bokki) binds the four position and velocity arrays to a [Motion](../examples/engine/crowd/movement2.bokki) record whenever it allocates them. The count includes lanes rounded up to four and excludes the neighbor search padding. Both the 2D and hillside scenes use level 2. Only the position loop is automatically vectorized in this movement module. Steering uses explicit SIMD.

A struct names fields. Its effect on execution time depends on which fields the loop reads, whether it can reuse values, and how much of the step the loop accounts for.

## Choosing the layout

| Workload | Layout and update rule |
| --- | --- |
| Many objects with shared settings | Use an ID per object and a table of settings. Validate IDs before lookup. Group similar objects only when update order permits. |
| A system that visits only a few fields | Store one contiguous column per field. The [2D fluid simulation](../examples/engine/fluid/integration2d.bokki) separates position and velocity. |
| Fields consumed together | A small record can keep related values close. [Smoke](../examples/example-smoke/scene.bokki) stores density and velocity together. The pressure sweep consumes the newly written left neighbor. |
| Repeated strided reads | [FFT](../examples/example-fft/scene.bokki) packs coefficients once per stage and reuses them across butterflies. Scratch space costs up to half the signal length in extra doubles. |
| Dynamic entity sets | Keep a dense active range and stable IDs in a separate table. Swapping in the last item on removal requires updating its ID mapping and can change iteration order. |

For deterministic updates, preserve the step size, input order, random seed and rounding order. Compare the complete state after several steps. Include packing time, memory growth, host calls and the cost of moving data when measuring end-to-end performance. See [loop decisions](loop-benchmarks.md#inner-loops-branches-and-indexed-reads) and [host integration](javascript-host.md).
