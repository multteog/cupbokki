// resynchronized_step.js: a check for two physics backends in a state that is too chaotic to compare over many steps —
// copy the state of one into the other, step both once, and count the bodies whose state then differs.
//
// A dense pile exercises every part of a step, and one step from identical bits may only differ by rounding, except for
// the few bodies where rounding flips a decision (which face separates least, whether a contact exists).

/**
 * @param {any} first the backend whose state both continue from
 * @param {any} second
 * @param {number} deltaSeconds
 * @param {Record<string, number>} tolerances largest allowed absolute difference per state buffer
 * @returns {{ bodies: number, mismatched: number, worst: Record<string, number> }}
 */
export function compareResynchronizedStep(first, second, deltaSeconds, tolerances) {
  second.importState(first.exportState());
  first.step(deltaSeconds);
  second.step(deltaSeconds);
  const bodies = first.counts.bodies;
  const differs = new Uint8Array(bodies);
  const worst = {};
  for (const [name, tolerance] of Object.entries(tolerances)) {
    const firstValues = first.buffers[name];
    const secondValues = second.buffers[name];
    let largest = 0;
    for (let index = 0; index < bodies; index += 1) {
      const difference = Math.abs(firstValues[index] - secondValues[index]);
      if (!(difference <= tolerance)) {
        differs[index] = 1;
      }
      if (!(difference <= largest)) {
        largest = difference;
      }
    }
    worst[name] = largest;
  }
  let mismatched = 0;
  for (let index = 0; index < bodies; index += 1) {
    mismatched += differs[index];
  }
  return { bodies, mismatched, worst };
}
