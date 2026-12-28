// url_parameters.js: the query parameters every example understands.
//
//   ?backend=js|wasm     backend that is active at start (default wasm)
//   ?variant=name        a variant the scene declares (also for the benchmark)
//   ?set.key=value       any configuration field, e.g. ?set.density=0.3 (also for the benchmark)
//   ?count=N             entity count at start
//   ?seed=S              seed of the scene (default 1)
//   ?paused=1            start paused (deterministic screenshots)
//   ?advance=N           run N steps before the first frame (use with paused=1)
//   ?panel=0             hide the status panel
//   ?bench=1             headless benchmark instead of the scene
//   &counts=1000,5000    entity counts to measure (default: the scene's benchmarkCounts)
//   &steps=300           timed steps per measurement
//   &warmup=60           untimed steps before them
//   &agreement=0         skip the agreement check

/**
 * @param {string | null} text
 * @returns {number | undefined}
 */
function parseNumber(text) {
  if (text === null || text.trim() === '') {
    return undefined;
  }
  const value = Number(text);
  return Number.isFinite(value) ? value : undefined;
}

/**
 * Reads a configuration value from text: a number, true / false, or the text itself.
 *
 * @param {string} text
 * @returns {number | boolean | string}
 */
export function parseConfigurationValue(text) {
  if (text === 'true') { return true; }
  if (text === 'false') { return false; }
  const value = text.trim() === '' ? NaN : Number(text);
  return Number.isFinite(value) ? value : text;
}

const SET_PREFIX = 'set.';

/**
 * Parses the query string of a page address.
 *
 * @param {string} search e.g. window.location.search
 * @returns {{ backend?: string, variant?: string, set: Record<string, number | boolean | string>, count?: number,
 *   seed?: number, paused: boolean, advance: number, panel: boolean, bench: boolean, counts?: number[],
 *   steps?: number, warmup?: number, agreement: boolean }}
 */
export function parseUrlParameters(search) {
  const parameters = new URLSearchParams(search);
  const backend = parameters.get('backend');
  const countsText = parameters.get('counts');
  const counts = countsText
    ? countsText.split(',').map((part) => Number(part)).filter((value) => Number.isFinite(value) && value > 0)
    : undefined;
  /** @type {Record<string, number | boolean | string>} */
  const set = {};
  for (const [name, value] of parameters) {
    if (name.startsWith(SET_PREFIX) && name.length > SET_PREFIX.length) {
      set[name.slice(SET_PREFIX.length)] = parseConfigurationValue(value);
    }
  }
  return {
    backend: backend === 'js' || backend === 'wasm' ? backend : undefined,
    variant: parameters.get('variant') || undefined,
    set,
    count: parseNumber(parameters.get('count')),
    seed: parseNumber(parameters.get('seed')),
    paused: parameters.get('paused') === '1',
    advance: parseNumber(parameters.get('advance')) ?? 0,
    panel: parameters.get('panel') !== '0',
    bench: parameters.get('bench') === '1',
    counts: counts && counts.length > 0 ? counts : undefined,
    steps: parseNumber(parameters.get('steps')),
    warmup: parseNumber(parameters.get('warmup')),
    agreement: parameters.get('agreement') !== '0',
  };
}
