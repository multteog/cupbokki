// random.js: a small seeded generator for scene setup on the JavaScript side.
// (examples/common/ has the generator pair that bokki and JS share inside a
// simulation; this one only serves hosts that build the initial state once in
// JavaScript and copy it into both backends.)

/**
 * Creates a deterministic generator (mulberry32).
 *
 * @param {number} seed any integer
 * @returns {{ next: () => number, range: (minimum: number, maximum: number) => number, integer: (limit: number) => number }}
 *   next: uniform in [0, 1); range: uniform in [minimum, maximum); integer: uniform in 0 … limit − 1
 */
export function createRandom(seed) {
  let state = (seed >>> 0) || 0x9e3779b9;
  const next = () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let mixed = state;
    mixed = Math.imul(mixed ^ (mixed >>> 15), mixed | 1);
    mixed ^= mixed + Math.imul(mixed ^ (mixed >>> 7), mixed | 61);
    return ((mixed ^ (mixed >>> 14)) >>> 0) / 4294967296;
  };
  return {
    next,
    range: (minimum, maximum) => minimum + (maximum - minimum) * next(),
    integer: (limit) => Math.floor(next() * limit),
  };
}
