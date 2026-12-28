// camera3d.js: a perspective camera that orbits a target point. World y points up.

import { intersectRayWithGround } from './picking.js';
import { createMatrix, invertMatrix, multiplyMatrices, setLookAt, setPerspective, transformPoint } from './matrix.js';

const PITCH_LIMIT = Math.PI / 2 - 0.02;

/**
 * An orbit camera: yaw and pitch around a target at a distance.
 */
export class Camera3d {
  /**
   * @param {{ target?: number[], distance?: number, yaw?: number, pitch?: number,
   *   verticalFieldOfView?: number, near?: number, far?: number,
   *   minimumDistance?: number, maximumDistance?: number }} [options] angles in radians;
   *   pitch is positive when the camera looks down from above
   */
  constructor(options = {}) {
    this.target = Float32Array.from(options.target ?? [0, 0, 0]);
    this.distance = options.distance ?? 20;
    this.yaw = options.yaw ?? 0.6;
    this.pitch = options.pitch ?? 0.5;
    this.verticalFieldOfView = options.verticalFieldOfView ?? Math.PI / 4;
    this.near = options.near ?? 0.1;
    this.far = options.far ?? 1000;
    this.minimumDistance = options.minimumDistance ?? 0.5;
    this.maximumDistance = options.maximumDistance ?? 5000;
    this.eye = new Float32Array(3);
    this.view = createMatrix();
    this.projection = createMatrix();
    this.viewProjection = createMatrix();
    this.inverseViewProjection = createMatrix();
  }

  /**
   * Recomputes eye and matrices. Call once per frame before rendering.
   *
   * @param {number} aspectRatio canvas width / height
   */
  update(aspectRatio) {
    const horizontal = Math.cos(this.pitch) * this.distance;
    this.eye[0] = this.target[0] + Math.sin(this.yaw) * horizontal;
    this.eye[1] = this.target[1] + Math.sin(this.pitch) * this.distance;
    this.eye[2] = this.target[2] + Math.cos(this.yaw) * horizontal;
    setLookAt(this.view, this.eye, this.target, [0, 1, 0]);
    setPerspective(this.projection, this.verticalFieldOfView, aspectRatio, this.near, this.far);
    multiplyMatrices(this.viewProjection, this.projection, this.view);
    invertMatrix(this.inverseViewProjection, this.viewProjection);
  }

  /**
   * Sets target and distance so that a sphere is wholly in view, whatever the
   * shape of the canvas: a narrow canvas moves the camera back.
   *
   * @param {ArrayLike<number>} center
   * @param {number} radius
   * @param {number} aspectRatio canvas width / height
   * @param {number} [margin] 1.05 leaves 5 % around
   */
  fitSphere(center, radius, aspectRatio, margin = 1.05) {
    this.target[0] = center[0];
    this.target[1] = center[1];
    this.target[2] = center[2];
    const halfVertical = this.verticalFieldOfView / 2;
    const halfHorizontal = Math.atan(Math.tan(halfVertical) * aspectRatio);
    const distance = (radius * margin) / Math.sin(Math.min(halfVertical, halfHorizontal));
    this.distance = Math.max(this.minimumDistance, Math.min(this.maximumDistance, distance));
  }

  /**
   * @param {number} deltaYaw radians
   * @param {number} deltaPitch radians
   */
  orbit(deltaYaw, deltaPitch) {
    this.yaw += deltaYaw;
    this.pitch = Math.max(-PITCH_LIMIT, Math.min(PITCH_LIMIT, this.pitch + deltaPitch));
  }

  /**
   * @param {number} factor below 1 moves closer
   */
  zoom(factor) {
    this.distance = Math.max(this.minimumDistance, Math.min(this.maximumDistance, this.distance * factor));
  }

  /**
   * Moves the target in the view plane.
   *
   * @param {number} deltaX CSS pixels
   * @param {number} deltaY CSS pixels
   * @param {number} height element height in CSS pixels
   */
  panByPixels(deltaX, deltaY, height) {
    const unitsPerPixel = (2 * this.distance * Math.tan(this.verticalFieldOfView / 2)) / height;
    // Rows of the view matrix are the camera's side and up directions in world space.
    const view = this.view;
    this.target[0] += (-deltaX * view[0] + deltaY * view[1]) * unitsPerPixel;
    this.target[1] += (-deltaX * view[4] + deltaY * view[5]) * unitsPerPixel;
    this.target[2] += (-deltaX * view[8] + deltaY * view[9]) * unitsPerPixel;
  }

  /**
   * The ray through a point of the screen (after update).
   *
   * @param {number} x CSS pixels from the left edge
   * @param {number} y CSS pixels from the top edge
   * @param {number} width element width in CSS pixels
   * @param {number} height element height in CSS pixels
   * @returns {{ origin: number[], direction: number[] }} direction has length 1
   */
  screenRay(x, y, width, height) {
    const clipX = (x / width) * 2 - 1;
    const clipY = 1 - (y / height) * 2;
    const nearPoint = transformPoint([0, 0, 0], this.inverseViewProjection, clipX, clipY, -1);
    const farPoint = transformPoint([0, 0, 0], this.inverseViewProjection, clipX, clipY, 1);
    const direction = [farPoint[0] - nearPoint[0], farPoint[1] - nearPoint[1], farPoint[2] - nearPoint[2]];
    const length = Math.hypot(direction[0], direction[1], direction[2]) || 1;
    return { origin: nearPoint, direction: direction.map((component) => component / length) };
  }

  /**
   * The point of the horizontal plane y = height under a point of the screen (after update).
   *
   * @param {number} x CSS pixels from the left edge
   * @param {number} y CSS pixels from the top edge
   * @param {number} width element width in CSS pixels
   * @param {number} height element height in CSS pixels
   * @param {number} [groundHeight] default 0
   * @returns {[number, number, number] | null} null when the screen point shows the sky
   */
  pickGround(x, y, width, height, groundHeight = 0) {
    return intersectRayWithGround(this.screenRay(x, y, width, height), groundHeight);
  }

  /**
   * Wires an input to this camera: left drag orbits, right or middle drag pans,
   * the wheel zooms.
   *
   * @param {ReturnType<typeof import('./input.js').createInput>} input
   * @param {HTMLElement} element the element the input listens on
   */
  attach(input, element) {
    input.onDrag((deltaX, deltaY, pointer) => {
      if ((pointer.buttons & 1) !== 0) {
        this.orbit(-deltaX * 0.006, deltaY * 0.006);
      } else if ((pointer.buttons & 6) !== 0) {
        this.panByPixels(deltaX, deltaY, element.clientHeight);
      }
    });
    input.onWheel((deltaY) => {
      this.zoom(Math.exp(deltaY * 0.0012));
    });
  }
}
