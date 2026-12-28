// camera2d.js: an orthographic 2D camera that pans and zooms. World y points up.

const MINIMUM_HALF_HEIGHT = 1e-3;

/**
 * A view onto the 2D world: a center and half the visible height in world units.
 */
export class Camera2d {
  /**
   * @param {{ centerX?: number, centerY?: number, halfHeight?: number }} [options]
   */
  constructor(options = {}) {
    this.centerX = options.centerX ?? 0;
    this.centerY = options.centerY ?? 0;
    this.halfHeight = options.halfHeight ?? 10;
  }

  /**
   * Shows the whole rectangle, with a margin.
   *
   * @param {number} minimumX
   * @param {number} minimumY
   * @param {number} maximumX
   * @param {number} maximumY
   * @param {number} aspectRatio canvas width / height
   * @param {number} [margin] 1.05 leaves 5 % around
   */
  fit(minimumX, minimumY, maximumX, maximumY, aspectRatio, margin = 1.05) {
    this.centerX = (minimumX + maximumX) / 2;
    this.centerY = (minimumY + maximumY) / 2;
    const halfHeight = (maximumY - minimumY) / 2;
    const halfWidth = (maximumX - minimumX) / 2;
    this.halfHeight = Math.max(halfHeight, halfWidth / aspectRatio, MINIMUM_HALF_HEIGHT) * margin;
  }

  /**
   * @param {number} aspectRatio canvas width / height
   * @returns {[number, number]} factors that take world offsets from the center to clip space
   */
  scale(aspectRatio) {
    return [1 / (this.halfHeight * aspectRatio), 1 / this.halfHeight];
  }

  /**
   * @param {number} heightPixels canvas height in the same pixels as the caller's line widths
   * @returns {number} world units per pixel
   */
  worldUnitsPerPixel(heightPixels) {
    return (2 * this.halfHeight) / heightPixels;
  }

  /**
   * @param {number} x CSS pixels from the left edge
   * @param {number} y CSS pixels from the top edge
   * @param {number} width element width in CSS pixels
   * @param {number} height element height in CSS pixels
   * @returns {[number, number]} world position
   */
  screenToWorld(x, y, width, height) {
    const unitsPerPixel = this.worldUnitsPerPixel(height);
    return [
      this.centerX + (x - width / 2) * unitsPerPixel,
      this.centerY - (y - height / 2) * unitsPerPixel,
    ];
  }

  /**
   * Moves the view by a pointer movement.
   *
   * @param {number} deltaX CSS pixels
   * @param {number} deltaY CSS pixels
   * @param {number} height element height in CSS pixels
   */
  panByPixels(deltaX, deltaY, height) {
    const unitsPerPixel = this.worldUnitsPerPixel(height);
    this.centerX -= deltaX * unitsPerPixel;
    this.centerY += deltaY * unitsPerPixel;
  }

  /**
   * Zooms so that the world point under the pointer stays under it.
   *
   * @param {number} factor below 1 zooms in
   * @param {number} x CSS pixels
   * @param {number} y CSS pixels
   * @param {number} width
   * @param {number} height
   */
  zoomAt(factor, x, y, width, height) {
    const [worldX, worldY] = this.screenToWorld(x, y, width, height);
    this.halfHeight = Math.max(MINIMUM_HALF_HEIGHT, this.halfHeight * factor);
    const [movedX, movedY] = this.screenToWorld(x, y, width, height);
    this.centerX += worldX - movedX;
    this.centerY += worldY - movedY;
  }

  /**
   * Wires dragging (pan) and the wheel (zoom) of an input to this camera.
   *
   * @param {ReturnType<typeof import('./input.js').createInput>} input
   * @param {HTMLElement} element the element the input listens on
   * @param {{ panButtons?: number }} [options] bit mask of buttons that pan; default all
   */
  attach(input, element, options = {}) {
    const panButtons = options.panButtons ?? 7;
    input.onDrag((deltaX, deltaY, pointer) => {
      if ((pointer.buttons & panButtons) !== 0) {
        this.panByPixels(deltaX, deltaY, element.clientHeight);
      }
    });
    input.onWheel((deltaY, pointer) => {
      this.zoomAt(Math.exp(deltaY * 0.0012), pointer.x, pointer.y, element.clientWidth, element.clientHeight);
    });
  }
}
