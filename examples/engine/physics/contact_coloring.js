// contact_coloring.js: the mirror of contact_coloring.bokki — the same slots for the same contacts.

export const COLOR_COUNT = 32;
export const LANE_COUNT = 4;
export const PADDING_LIMIT = 96;

const colorCursor = new Uint32Array(COLOR_COUNT + 1);

/**
 * @param {number} contactCapacity
 * @returns {number} slots a solver must have room for
 */
export function slotCapacity(contactCapacity) {
  return (contactCapacity + PADDING_LIMIT + 2 * LANE_COUNT) & ~3;
}

/**
 * @param {number} bodySlots
 * @param {number} contactCapacity
 * @returns {any} a Coloring
 */
export function create(bodySlots, contactCapacity) {
  return {
    bodyColors: new Uint32Array(bodySlots),
    contactSlot: new Uint32Array(contactCapacity),
    paddingSlots: new Uint32Array(PADDING_LIMIT),
    bodySlots,
    paddingCount: 0,
    groupCount: 0,
    slotCount: 0,
  };
}

export function assign(coloring, contactBodies, contactCount, inverseMass) {
  const { bodyColors, contactSlot, paddingSlots } = coloring;
  bodyColors.fill(0);
  colorCursor.fill(0);

  for (let contactIndex = 0; contactIndex < contactCount; contactIndex += 1) {
    const bodyA = contactBodies[contactIndex * 2];
    const bodyB = contactBodies[contactIndex * 2 + 1];
    const free = ~(bodyColors[bodyA] | bodyColors[bodyB]);
    let color = COLOR_COUNT;
    if (free !== 0) {
      color = 31 - Math.clz32(free & -free);
      const bit = 1 << color;
      if (inverseMass[bodyA] > 0) {
        bodyColors[bodyA] |= bit;
      }
      if (inverseMass[bodyB] > 0) {
        bodyColors[bodyB] |= bit;
      }
    }
    contactSlot[contactIndex] = color;
    colorCursor[color] += 1;
  }

  let paddingCount = 0;
  let running = 0;
  for (let color = 0; color < COLOR_COUNT; color += 1) {
    let end = running + colorCursor[color];
    colorCursor[color] = running;
    running = (end + 3) & ~3;
    for (; end < running; end += 1) {
      paddingSlots[paddingCount] = end;
      paddingCount += 1;
    }
  }
  coloring.paddingCount = paddingCount;
  coloring.groupCount = running / LANE_COUNT;
  coloring.slotCount = running + colorCursor[COLOR_COUNT];
  colorCursor[COLOR_COUNT] = running;

  for (let contactIndex = 0; contactIndex < contactCount; contactIndex += 1) {
    const color = contactSlot[contactIndex];
    contactSlot[contactIndex] = colorCursor[color];
    colorCursor[color] += 1;
  }
}
