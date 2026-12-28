// appearance.js: the mirror of appearance.bokki — a color from a palette by group, speed or state, and the circle instances of the 2D renderer.

export const COLOR_BY_GROUP = 0;
export const COLOR_BY_SPEED = 1;
export const COLOR_BY_STATE = 2;
export const GROUP_COLORS = 16;
export const STATE_COLORS = 8;
export const SPEED_COLORS = 16;
export const PALETTE_SIZE = 40;
export const CIRCLE_FLOATS = 4;

export function colorOf(palette, colorMode, group, state, speed, inverseTopSpeed) {
  if (colorMode === COLOR_BY_SPEED) {
    return palette[GROUP_COLORS + STATE_COLORS + (Math.min(speed * inverseTopSpeed, 1) * (SPEED_COLORS - 1) | 0)];
  }
  if (colorMode === COLOR_BY_STATE) {
    return palette[GROUP_COLORS + (state & (STATE_COLORS - 1))];
  }
  return palette[group & (GROUP_COLORS - 1)];
}

export function writeCircles(circles, positionX, positionY, velocityX, velocityY, radius, group, state, palette,
  colorMode, inverseTopSpeed, count) {
  for (let agent = 0; agent < count; agent += 1) {
    const circle = agent * CIRCLE_FLOATS;
    let speed = 0;
    if (colorMode === COLOR_BY_SPEED) {
      speed = Math.sqrt(velocityX[agent] * velocityX[agent] + velocityY[agent] * velocityY[agent]);
    }
    circles[circle] = positionX[agent];
    circles[circle + 1] = positionY[agent];
    circles[circle + 2] = radius[agent];
    circles[circle + 3] = colorOf(palette, colorMode, group[agent], state[agent], speed, inverseTopSpeed);
  }
}
