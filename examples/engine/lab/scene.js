// One contiguous arena per instance. Inputs, scratch and outputs travel together on B.
export function lab({
  name,
  title,
  entityLabel,
  counts,
  defaultCount = counts[1],
  benchmarkCounts = counts.slice(0, 3),
  length,
  init,
  beforeStep,
  step,
  Type = Float64Array,
  tolerance = 0,
  variants,
  configuration = {},
}) {
  function backend(module) {
    const buffers = {};
    let n, mode;
    return {
      name: module ? 'wasm' : 'js',
      buffers,
      module,
      counts: {},
      values: {},
      stateBufferNames: ['data'],
      initialize(config) {
        n = config.count;
        mode = config.vector === true ? 1 : 0;
        const size = length(n);
        if (module) {
          const address = module.exports.allocate(size);
          buffers.data = new Type(module.memory.buffer, address, size);
          buffers.data.fill(0);
        } else buffers.data = new Type(size);
        init(buffers.data, n, config);
      },
      step() {
        beforeStep?.(buffers.data, n);
        if (module) module.exports.step(n, mode);
        else step(buffers.data, n, mode);
      },
      exportState() {
        return { buffers, scalars: {} };
      },
      importState(state) {
        buffers.data.set(state.buffers.data);
      },
    };
  }
  return {
    name,
    title,
    entityLabel,
    counts,
    benchmarkCounts,
    defaultCount,
    configuration,
    variants,
    defaultVariant: variants ? Object.keys(variants)[0] : undefined,
    snapCount: (value) => counts.reduce((a, b) => (Math.abs(a - value) <= Math.abs(b - value) ? a : b)),
    fixedDeltaSeconds: 1 / 60,
    createJsBackend: () => backend(),
    createWasmBackend: backend,
    agreement: {
      count: counts[0],
      steps: 4,
      buffers: { data: { absoluteTolerance: tolerance, relativeTolerance: tolerance } },
    },
  };
}
export function randomSource(seed) {
  let state = seed >>> 0;
  return () => {
    state = (Math.imul(state, 1664525) + 1013904223) >>> 0;
    return state / 4294967296;
  };
}
