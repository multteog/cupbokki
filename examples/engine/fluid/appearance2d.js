// appearance2d.js: the mirror of appearance2d.bokki — circle instances (x, y, radius, color) with the color chosen by speed.
export const CIRCLE_FLOATS = 4;
export const PALETTE_SIZE = 32;

function createPalette() {
    const stops = [[0x10, 0x3c, 0x8c], [0x1c, 0x7f, 0xd6], [0x3f, 0xc8, 0xe8], [0xb8, 0xf0, 0xf4], [0xff, 0xff, 0xff]];
    const colors = new Float32Array(PALETTE_SIZE);
    for (let index = 0; index < PALETTE_SIZE; index += 1) {
        const place = (index / (PALETTE_SIZE - 1)) * (stops.length - 1);
        const lower = Math.min(Math.floor(place), stops.length - 2);
        const fraction = place - lower;
        const channel = (number) => Math.round(stops[lower][number] + (stops[lower + 1][number] - stops[lower][number]) * fraction);
        colors[index] = channel(0) * 65536 + channel(1) * 256 + channel(2);
    }
    return colors;
}

export const palette = createPalette();

// speedScale: palette steps per unit of speed.
export function writeCircles(fluid, circles, circleRadius, speedScale) {
    const { positionX, positionY, velocityX, velocityY, count } = fluid;
    const lastColor = PALETTE_SIZE - 1;
    for (let index = 0; index < count; index += 1) {
        const speed = Math.sqrt(velocityX[index] * velocityX[index] + velocityY[index] * velocityY[index]);
        const circle = index * CIRCLE_FLOATS;
        circles[circle] = positionX[index];
        circles[circle + 1] = positionY[index];
        circles[circle + 2] = circleRadius;
        circles[circle + 3] = palette[Math.min(speed * speedScale, lastColor) | 0];
    }
}
