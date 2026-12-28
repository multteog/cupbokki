// picking.js: from a point of the screen to a point of the 3D scene. A ray comes
// from Camera3d.screenRay (or pointerRay below); these helpers intersect it with a
// horizontal plane or walk it down onto a surface given as a height function, and
// tell a click from the drag that turns the camera. World y points up.

const DEFAULT_MARCH_STEP = 0.25;
const DEFAULT_MARCH_DISTANCE = 1000;
const REFINEMENT_STEPS = 8;

/**
 * @typedef {{ origin: ArrayLike<number>, direction: ArrayLike<number> }} Ray direction has length 1
 */

/**
 * The ray through the pointer of an input, for a canvas and its camera (after camera.update).
 *
 * @param {import('./camera3d.js').Camera3d} camera
 * @param {{ x: number, y: number }} pointer CSS pixels relative to the canvas
 * @param {HTMLElement} canvas
 * @returns {Ray}
 */
export function pointerRay(camera, pointer, canvas) {
  return camera.screenRay(pointer.x, pointer.y, canvas.clientWidth, canvas.clientHeight);
}

/**
 * Where a ray meets the horizontal plane y = height.
 *
 * @param {Ray} ray
 * @param {number} [height] default 0, the ground
 * @returns {[number, number, number] | null} null when the ray runs parallel to the plane or away from it
 */
export function intersectRayWithGround(ray, height = 0) {
  const descent = ray.direction[1];
  if (Math.abs(descent) < 1e-9) {
    return null;
  }
  const distance = (height - ray.origin[1]) / descent;
  if (distance < 0) {
    return null;
  }
  return [ray.origin[0] + ray.direction[0] * distance, height, ray.origin[2] + ray.direction[2] * distance];
}

/**
 * Where a ray first goes below a surface given as a height function: the ray is
 * walked in steps, then the crossing is narrowed down by bisection.
 *
 * @param {Ray} ray
 * @param {(x: number, z: number, rayHeight: number) => number | null} surfaceHeightAt the height of the
 *   surface above (x, z), or null / NaN where there is none; rayHeight lets a surface with several
 *   levels answer for the level the ray is passing
 * @param {{ step?: number, maximumDistance?: number, floor?: number }} [options] step: sampling distance
 *   (default 0.25); maximumDistance (default 1000); floor: give up below this height (default −1)
 * @returns {{ point: [number, number, number], distance: number } | null}
 */
export function intersectRayWithSurface(ray, surfaceHeightAt, options = {}) {
  const step = options.step ?? DEFAULT_MARCH_STEP;
  const maximumDistance = options.maximumDistance ?? DEFAULT_MARCH_DISTANCE;
  const floor = options.floor ?? -1;
  const isBelow = (distance) => {
    const height = ray.origin[1] + ray.direction[1] * distance;
    const surface = surfaceHeightAt(ray.origin[0] + ray.direction[0] * distance, ray.origin[2] + ray.direction[2] * distance, height);
    return surface !== null && surface === surface && height <= surface;
  };
  for (let distance = 0; distance < maximumDistance; distance += step) {
    const height = ray.origin[1] + ray.direction[1] * distance;
    if (height < floor && ray.direction[1] <= 0) {
      return null;
    }
    if (isBelow(distance)) {
      let above = Math.max(0, distance - step);
      let below = distance;
      for (let refinement = 0; refinement < REFINEMENT_STEPS; refinement += 1) {
        const middle = (above + below) / 2;
        if (isBelow(middle)) { below = middle; } else { above = middle; }
      }
      const x = ray.origin[0] + ray.direction[0] * below;
      const z = ray.origin[2] + ray.direction[2] * below;
      const surface = surfaceHeightAt(x, z, ray.origin[1] + ray.direction[1] * below);
      return { point: [x, surface ?? ray.origin[1] + ray.direction[1] * below, z], distance: below };
    }
  }
  return null;
}

/**
 * Calls a handler for a click: a button pressed and released within a few pixels,
 * so that the drag which turns the camera is not taken for one.
 *
 * @param {ReturnType<typeof import('./input.js').createInput>} input
 * @param {(pointer: import('./input.js').PointerState, event: PointerEvent) => void} handler
 * @param {{ button?: number, tolerancePixels?: number }} [options] button: PointerEvent.button, default 0 (left)
 */
export function onClick(input, handler, options = {}) {
  const button = options.button ?? 0;
  const tolerancePixels = options.tolerancePixels ?? 4;
  let pressX = 0;
  let pressY = 0;
  let pressed = false;
  input.onPointerDown((pointer, event) => {
    if (event.button === button) {
      pressX = pointer.x;
      pressY = pointer.y;
      pressed = true;
    }
  });
  input.onPointerUp((pointer, event) => {
    if (event.button !== button || !pressed) {
      return;
    }
    pressed = false;
    if (Math.hypot(pointer.x - pressX, pointer.y - pressY) <= tolerancePixels) {
      handler(pointer, event);
    }
  });
}
