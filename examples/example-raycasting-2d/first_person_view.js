// first_person_view.js: the strip view of the classic first-person ray casters, built from the rays one light has
// cast anyway — a quarter of its circle becomes one wall column per ray, as rectangle instances for the 2D renderer.

import { packColor } from '../engine/core/color.js';
import { RECTANGLE_INSTANCE_FLOATS } from '../engine/render/renderer2d.js';

const FIELD_OF_VIEW_SHARE = 0.25;
const WALL_HEIGHT = 0.8;
const CEILING_COLOR = packColor(0.07, 0.08, 0.11);
const FLOOR_COLOR = packColor(0.17, 0.16, 0.15);
const FRAME_COLOR = packColor(0.75, 0.78, 0.84);
const TILE_TINT = [0.95, 0.82, 0.62];
const SHAPE_TINT = [0.55, 0.78, 1.0];

/**
 * @returns {{ fill: (frame: { hitDistance: Float32Array, hitIdentifier: Int32Array, hitNormalX: Float32Array,
 *   raysPerLight: number, heading: number, tileSegmentCount: number, tilesOnly: boolean,
 *   left: number, bottom: number, width: number, height: number }) => number, instances: Float32Array }}
 */
export function createFirstPersonView() {
  let instances = new Float32Array(0);

  return {
    get instances() { return instances; },

    /**
     * Fills the rectangle instances for the rays of the first light: frame, ceiling, floor, then one column per ray.
     *
     * @returns {number} rectangles written
     */
    fill(frame) {
      const { hitDistance, hitIdentifier, hitNormalX, raysPerLight } = frame;
      const columns = Math.max(4, Math.round(raysPerLight * FIELD_OF_VIEW_SHARE));
      if (instances.length < (columns + 3) * RECTANGLE_INSTANCE_FLOATS) {
        instances = new Float32Array((columns + 3) * RECTANGLE_INSTANCE_FLOATS);
      }
      const centerX = frame.left + frame.width / 2;
      const centerY = frame.bottom + frame.height / 2;
      const border = frame.height * 0.012;
      instances.set([centerX, centerY, frame.width / 2 + border, frame.height / 2 + border, 0, FRAME_COLOR], 0);
      instances.set([centerX, centerY + frame.height / 4, frame.width / 2, frame.height / 4, 0, CEILING_COLOR], RECTANGLE_INSTANCE_FLOATS);
      instances.set([centerX, centerY - frame.height / 4, frame.width / 2, frame.height / 4, 0, FLOOR_COLOR], 2 * RECTANGLE_INSTANCE_FLOATS);

      const anglePerRay = (2 * Math.PI) / raysPerLight;
      const middleRay = Math.round(frame.heading / anglePerRay - 0.5);
      const columnWidth = frame.width / columns;
      for (let column = 0; column < columns; column += 1) {
        // The left edge of the view is the counterclockwise edge of the field of view.
        const fromMiddle = columns / 2 - column - 0.5;
        const ray = (((middleRay + Math.round(fromMiddle)) % raysPerLight) + raysPerLight) % raysPerLight;
        const depth = Math.max(0.05, hitDistance[ray] * Math.cos(fromMiddle * anglePerRay));
        // A ray that met no wall within reach leaves its column empty: darkness.
        const halfHeight = hitIdentifier[ray] < 0 ? 0 : Math.min(1, WALL_HEIGHT / depth) * (frame.height / 2);
        const tint = frame.tilesOnly || hitIdentifier[ray] < frame.tileSegmentCount ? TILE_TINT : SHAPE_TINT;
        const shade = (0.5 + 0.5 * Math.abs(hitNormalX[ray])) / (1 + 0.045 * depth);
        instances.set([
          frame.left + (column + 0.5) * columnWidth, centerY, columnWidth * 0.52, halfHeight, 0,
          packColor(tint[0] * shade, tint[1] * shade, tint[2] * shade),
        ], (column + 3) * RECTANGLE_INSTANCE_FLOATS);
      }
      return columns + 3;
    },
  };
}
