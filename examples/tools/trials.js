import { cpus } from 'node:os';

// Keep matched trials together. A ratio of independently aggregated
// medians can compare different CPU conditions.
export const defaults = { trials: 5, warmup: 18, steps: 30 };

export function median(values) {
  if (!values.length || !values.every(Number.isFinite)) throw Error('Invalid trial data');
  const sorted = [...values].sort((a, b) => a - b);
  return (sorted[(sorted.length - 1) >> 1] + sorted[sorted.length >> 1]) / 2;
}

export function paired(numerators, denominators) {
  if (numerators.length !== denominators.length ||
      [...numerators, ...denominators].some(t => !(t > 0))) throw Error('Invalid trial times');
  const ratios = numerators.map((v, i) => v / denominators[i]);
  return { ratio: median(ratios), range: [Math.min(...ratios), Math.max(...ratios)] };
}

export function combine(trials) {
  const first = trials[0];
  const counts = first.counts.map(({ count }, index) => {
    const rows = trials.map(t => t.counts[index]);
    if (rows.some(r => r.count !== count)) throw Error('Mismatched inputs');
    const times = key => rows.map(r => r[key].median);
    const stats = key => Object.fromEntries(Object.keys(rows[0][key]).map(field => {
      const values = rows.map(r => r[key][field]);
      return [field, values.every(Number.isFinite) ? median(values) : null];
    }));
    const js = times('js'), wasm = times('wasm');
    return {
      count, wasm: stats('wasm'), js: stats('js'),
      trials: { js, wasm }, ...paired(js, wasm),
      ratioOfMeans: median(rows.map(r => r.ratioOfMeans)),
    };
  });
  return { ...first, counts };
}

// Whole-host activity includes the benchmark itself. Never rescale timings by it.
export function activityTimer() {
  const read = () => cpus().reduce((sum, { times: t }) => ({
    idle: sum.idle + t.idle, total: sum.total + t.user + t.nice + t.sys + t.idle + t.irq,
  }), { idle: 0, total: 0 });
  const before = read();
  const start = performance.now();
  return () => {
    const elapsedMs = performance.now() - start;
    const after = read();
    const total = after.total - before.total;
    return {
      elapsedMs: Math.round(elapsedMs),
      busyShare: total > 0 ? Number((1 - (after.idle - before.idle) / total).toFixed(3)) : null,
    };
  };
}
