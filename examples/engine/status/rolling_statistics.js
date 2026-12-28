// rolling_statistics.js: mean, minimum and maximum over the last N samples, in a ring
// buffer without allocation. No DOM use.

/**
 * Statistics over a sliding window of samples.
 */
export class RollingStatistics {
  /**
   * @param {number} [capacity] window length in samples
   */
  constructor(capacity = 120) {
    this.samples = new Float64Array(capacity);
    this.capacity = capacity;
    this.count = 0;
    this.nextIndex = 0;
    this.last = 0;
  }

  /**
   * Forgets every sample.
   */
  reset() {
    this.count = 0;
    this.nextIndex = 0;
    this.last = 0;
  }

  /**
   * @param {number} value
   */
  add(value) {
    this.samples[this.nextIndex] = value;
    this.nextIndex = (this.nextIndex + 1) % this.capacity;
    if (this.count < this.capacity) {
      this.count += 1;
    }
    this.last = value;
  }

  /**
   * @returns {{ count: number, mean: number, minimum: number, maximum: number, last: number }}
   */
  summary() {
    if (this.count === 0) {
      return { count: 0, mean: 0, minimum: 0, maximum: 0, last: 0 };
    }
    let total = 0;
    let minimum = Infinity;
    let maximum = -Infinity;
    for (let index = 0; index < this.count; index += 1) {
      const value = this.samples[index];
      total += value;
      if (value < minimum) { minimum = value; }
      if (value > maximum) { maximum = value; }
    }
    return { count: this.count, mean: total / this.count, minimum, maximum, last: this.last };
  }

  /**
   * Calls a function with every sample from oldest to newest.
   *
   * @param {(value: number, position: number) => void} visit
   */
  forEach(visit) {
    const start = this.count < this.capacity ? 0 : this.nextIndex;
    for (let position = 0; position < this.count; position += 1) {
      visit(this.samples[(start + position) % this.capacity], position);
    }
  }
}
