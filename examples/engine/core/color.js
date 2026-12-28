// color.js: colors travel through instance buffers as ONE float holding 0xRRGGBB.
// Every integer up to 2^24 is exact in a float, and the shaders unpack it. In bokki
// script the same value is `cast(f32, 0xRRGGBB)`.

/**
 * Packs a color into the float the renderers expect.
 *
 * @param {number} red 0…1
 * @param {number} green 0…1
 * @param {number} blue 0…1
 * @returns {number} 0xRRGGBB as a number
 */
export function packColor(red, green, blue) {
  const clamp = (value) => Math.max(0, Math.min(255, Math.round(value * 255)));
  return clamp(red) * 65536 + clamp(green) * 256 + clamp(blue);
}

/**
 * Unpacks 0xRRGGBB into components.
 *
 * @param {number} packed
 * @returns {[number, number, number]} red, green, blue in 0…1
 */
export function unpackColor(packed) {
  return [((packed >> 16) & 255) / 255, ((packed >> 8) & 255) / 255, (packed & 255) / 255];
}

/**
 * Packs a gray level.
 *
 * @param {number} level 0…1
 * @returns {number}
 */
export function packGray(level) {
  return packColor(level, level, level);
}
