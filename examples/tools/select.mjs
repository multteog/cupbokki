// Accept only paired samples from output-checked runs. A fast variant
// cannot offset a regression in another variant of the same binary.
function median(values) {
  const a = values.toSorted((x, y) => x - y);
  return (a[(a.length - 1) >> 1] + a[a.length >> 1]) / 2;
}

export function selectBuild(sizes, modes, keys = ['after', 'loops', 'guided']) {
  if (!modes.length || !keys.length) throw Error('Missing measurements');
  const baseline = keys[0];
  const results = keys.map(key => {
    const count = modes[0].samples[baseline].length;
    const ratios = modes.map(({samples}) => {
      const base = samples[baseline], times = samples[key];
      if (base.length !== count || base.length < 6 || base.length !== times.length ||
          [...base, ...times].some(t => !Number.isFinite(t) || t <= 0)) {
        throw Error('Expected six or more paired positive timings');
      }
      return base.map((t, i) => t / times[i]);
    });
    const trials = ratios[0].map((_, i) =>
      Math.exp(ratios.reduce((sum, row) => sum + Math.log(row[i]), 0) / ratios.length));
    const speed = median(trials);
    const noise = median(trials.map(x => Math.abs(x - speed)));
    const wins = trials.filter(x => x > 1).length;
    const worst = Math.min(...ratios.map(median));
    // For large gains allow up to 10% growth, at most half the speed gain.
    const limit = 1 + Math.min(0.10, Math.max(0.05, (speed - 1) / 2));
    const fits = ['bytes', 'gzip'].every(k => sizes[key][k] <= limit * sizes[baseline][k]);
    const eligible = key === baseline || (speed > 1 + Math.max(0.02, 2 * noise) &&
      wins >= Math.ceil(trials.length * 0.8) && worst >= 1 / 1.02 && fits);
    return {key, speed, noise, wins, worst, fits, eligible};
  });
  const eligible = results.filter(x => x.eligible);
  const peak = Math.max(...eligible.map(x => x.speed));
  const best = eligible.filter(x => x.speed >= peak / 1.01)
    .sort((a, b) => sizes[a.key].gzip - sizes[b.key].gzip || sizes[a.key].bytes - sizes[b.key].bytes)[0];
  return {selected: best.key, results};
}
