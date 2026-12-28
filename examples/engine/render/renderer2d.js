// renderer2d.js: the 2D renderer — WebGL2, flat colors, hardware instancing. Every
// kind of shape is ONE draw call however many instances there are; the instance data
// is uploaded with one bufferSubData straight from the Float32Array the backend owns.
//
// ── Instance layouts (floats, in this order) ────────────────────────────────────
//
//   rectangle  RECTANGLE_INSTANCE_FLOATS = 6
//     0 centerX   1 centerY   2 halfWidth   3 halfHeight   4 rotation (radians,
//     counterclockwise)   5 color
//   circle     CIRCLE_INSTANCE_FLOATS = 4
//     0 centerX   1 centerY   2 radius   3 color
//   line       LINE_INSTANCE_FLOATS = 5
//     0 startX   1 startY   2 endX   3 endY   4 color
//   triangles  TRIANGLE_VERTEX_FLOATS = 2: x y per vertex, plain or indexed; one
//     color for the call, or `colors`: one packed color per vertex, interpolated
//     across each triangle
//   image      RGBA8, 4 bytes per pixel, rows from the top (see image_blit.js)
//
// color is 0xRRGGBB stored as a float (engine/core/color.js; in bokki script
// cast(f32, 0xRRGGBB)).
//
// A backend that keeps more per element than the renderer needs passes
// { stride, offset } in floats: the fields above then start `offset` floats into
// each element of `stride` floats, e.g. a 8-float body whose first 6 floats are a
// rectangle is drawn with { stride: 8 }.
//
// Draw order is call order (no depth buffer); later calls cover earlier ones.
// Every draw takes `blend`: BLEND_NORMAL (default) covers by its opacity, BLEND_ADD
// adds its color times its opacity to what is there — light that sums up.
// World y points up.

import { unpackColor } from '../core/color.js';
import { createImageBlit } from './image_blit.js';
import {
  CIRCLE_FRAGMENT_SHADER, CIRCLE_VERTEX_SHADER, FLAT_FRAGMENT_SHADER, LINE_VERTEX_SHADER,
  RECTANGLE_VERTEX_SHADER, TRIANGLE_FRAGMENT_SHADER, TRIANGLE_VERTEX_SHADER,
} from './shaders2d.js';
import { DynamicBuffer, createContext, createProgram, resizeCanvasToDisplaySize, setClearColor } from './webgl.js';

export const RECTANGLE_INSTANCE_FLOATS = 6;
export const CIRCLE_INSTANCE_FLOATS = 4;
export const LINE_INSTANCE_FLOATS = 5;
/** Floats per vertex of the triangle path: x, y. */
export const TRIANGLE_VERTEX_FLOATS = 2;
/** Blending: the draw covers what is there by its opacity. */
export const BLEND_NORMAL = 'normal';
/** Blending: the draw's color times its opacity is added to what is there. */
export const BLEND_ADD = 'add';

const FLOAT_BYTES = 4;
const DEFAULT_CLEAR_COLOR = [0.07, 0.075, 0.085];

/**
 * @typedef {Object} InstanceOptions
 * @property {number} [stride] floats per element in the data; default: the layout's own size
 * @property {number} [offset] floats before the layout's first field inside an element; default 0
 * @property {number} [first] index of the first element to draw; default 0
 * @property {number} [opacity] 0…1; default 1
 * @property {'normal' | 'add'} [blend] default BLEND_NORMAL
 */

/**
 * @typedef {Object} TriangleOptions
 * @property {number} [opacity] 0…1; default 1
 * @property {'normal' | 'add'} [blend] default BLEND_NORMAL
 * @property {Float32Array | null} [colors] one packed color per vertex; replaces the call's color
 */

/**
 * One instanced shape: a unit quad, a program, an instance buffer.
 */
class InstancedShape {
  /**
   * @param {WebGL2RenderingContext} gl
   * @param {WebGLBuffer} quadBuffer
   * @param {{ program: WebGLProgram, uniforms: Record<string, WebGLUniformLocation> }} shader
   * @param {number} layoutFloats
   * @param {{ location: number, size: number, offset: number }[]} attributes instance attributes
   */
  constructor(gl, quadBuffer, shader, layoutFloats, attributes) {
    this.gl = gl;
    this.shader = shader;
    this.layoutFloats = layoutFloats;
    this.attributes = attributes;
    this.instances = new DynamicBuffer(gl);
    this.vertexArray = gl.createVertexArray();
    this.pointedStride = -1;
    this.pointedOffset = -1;
    gl.bindVertexArray(this.vertexArray);
    gl.bindBuffer(gl.ARRAY_BUFFER, quadBuffer);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);
    for (const attribute of attributes) {
      gl.enableVertexAttribArray(attribute.location);
      gl.vertexAttribDivisor(attribute.location, 1);
    }
    gl.bindVertexArray(null);
  }

  /**
   * Uploads the instances and draws them with one call.
   *
   * @param {Float32Array} data
   * @param {number} count
   * @param {InstanceOptions} options
   */
  draw(data, count, options) {
    const { gl } = this;
    const stride = options.stride ?? this.layoutFloats;
    const offset = options.offset ?? 0;
    const first = options.first ?? 0;
    gl.bindVertexArray(this.vertexArray);
    this.instances.upload(data, count * stride, first * stride);
    if (stride !== this.pointedStride || offset !== this.pointedOffset) {
      for (const attribute of this.attributes) {
        gl.vertexAttribPointer(
          attribute.location, attribute.size, gl.FLOAT, false,
          stride * FLOAT_BYTES, (offset + attribute.offset) * FLOAT_BYTES,
        );
      }
      this.pointedStride = stride;
      this.pointedOffset = offset;
    }
    gl.drawArraysInstanced(gl.TRIANGLE_STRIP, 0, 4, count);
  }
}

/**
 * Creates the 2D renderer of a canvas.
 *
 * Use per frame: begin(camera) → draw…() in back-to-front order → end().
 *
 * @param {HTMLCanvasElement} canvas
 * @returns {{
 *   canvas: HTMLCanvasElement,
 *   begin: (camera: import('../core/camera2d.js').Camera2d, clearColor?: ArrayLike<number>) => void,
 *   drawRectangles: (data: Float32Array, count: number, options?: InstanceOptions) => void,
 *   drawCircles: (data: Float32Array, count: number, options?: InstanceOptions) => void,
 *   drawLines: (data: Float32Array, count: number, options?: InstanceOptions & { widthPixels?: number, widthWorld?: number }) => void,
 *   drawTriangles: (positions: Float32Array, vertexCount: number, color: number, options?: number | TriangleOptions) => void,
 *   drawIndexedTriangles: (positions: Float32Array, vertexCount: number, indices: Uint32Array | Uint16Array, indexCount: number, color: number, options?: number | TriangleOptions) => void,
 *   drawImage: (pixels: Uint8Array | Uint8ClampedArray | Uint32Array, width: number, height: number, options?: import('./image_blit.js').ImageOptions) => void,
 *   end: () => void,
 *   aspectRatio: () => number,
 *   drawCallCount: () => number,
 *   dispose: () => void,
 * }}
 */
export function createRenderer2d(canvas) {
  const { gl, state } = createContext(canvas, { depth: false });

  const quadBuffer = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, quadBuffer);
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]), gl.STATIC_DRAW);

  const rectangles = new InstancedShape(
    gl, quadBuffer,
    createProgram(gl, RECTANGLE_VERTEX_SHADER, FLAT_FRAGMENT_SHADER, {}),
    RECTANGLE_INSTANCE_FLOATS,
    [{ location: 1, size: 2, offset: 0 }, { location: 2, size: 2, offset: 2 },
      { location: 3, size: 1, offset: 4 }, { location: 4, size: 1, offset: 5 }],
  );
  const circles = new InstancedShape(
    gl, quadBuffer,
    createProgram(gl, CIRCLE_VERTEX_SHADER, CIRCLE_FRAGMENT_SHADER, {}),
    CIRCLE_INSTANCE_FLOATS,
    [{ location: 1, size: 2, offset: 0 }, { location: 2, size: 1, offset: 2 }, { location: 3, size: 1, offset: 3 }],
  );
  const lines = new InstancedShape(
    gl, quadBuffer,
    createProgram(gl, LINE_VERTEX_SHADER, FLAT_FRAGMENT_SHADER, {}),
    LINE_INSTANCE_FLOATS,
    [{ location: 1, size: 2, offset: 0 }, { location: 2, size: 2, offset: 2 }, { location: 3, size: 1, offset: 4 }],
  );

  const triangleShader = createProgram(gl, TRIANGLE_VERTEX_SHADER, TRIANGLE_FRAGMENT_SHADER, {});
  const triangleVertices = new DynamicBuffer(gl);
  const triangleColors = new DynamicBuffer(gl);
  const triangleIndices = new DynamicBuffer(gl, gl.ELEMENT_ARRAY_BUFFER);
  const triangleVertexArray = gl.createVertexArray();
  gl.bindVertexArray(triangleVertexArray);
  gl.bindBuffer(gl.ARRAY_BUFFER, triangleVertices.buffer);
  gl.enableVertexAttribArray(0);
  gl.vertexAttribPointer(0, TRIANGLE_VERTEX_FLOATS, gl.FLOAT, false, 0, 0);
  gl.bindBuffer(gl.ARRAY_BUFFER, triangleColors.buffer);
  gl.vertexAttribPointer(1, 1, gl.FLOAT, false, 0, 0);
  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, triangleIndices.buffer);
  gl.bindVertexArray(null);
  /** @type {ReturnType<typeof createImageBlit> | null} */
  let imageBlit = null;

  const view = { centerX: 0, centerY: 0, scaleX: 1, scaleY: 1, worldUnitsPerPixel: 1 };
  let drawCalls = 0;

  let blendMode = '';
  /** @param {'normal' | 'add' | undefined} mode */
  const setBlend = (mode) => {
    const wanted = mode ?? BLEND_NORMAL;
    if (wanted === blendMode) { return; }
    blendMode = wanted;
    gl.enable(gl.BLEND);
    if (wanted === BLEND_ADD) {
      gl.blendFuncSeparate(gl.SRC_ALPHA, gl.ONE, gl.ZERO, gl.ONE);
    } else {
      gl.blendFuncSeparate(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA, gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
    }
  };

  /**
   * Binds the triangle program and vertex array and uploads positions and colors.
   *
   * @param {Float32Array} positions
   * @param {number} vertexCount
   * @param {number} color
   * @param {number | TriangleOptions} options an opacity, or options
   */
  const prepareTriangles = (positions, vertexCount, color, options) => {
    const triangleOptions = typeof options === 'number' ? { opacity: options } : options;
    setBlend(triangleOptions.blend);
    useShader(triangleShader, triangleOptions.opacity ?? 1);
    gl.uniform3fv(triangleShader.uniforms.u_color, unpackColor(color));
    gl.uniform1f(triangleShader.uniforms.u_useVertexColor, triangleOptions.colors ? 1 : 0);
    gl.bindVertexArray(triangleVertexArray);
    if (triangleOptions.colors) {
      triangleColors.upload(triangleOptions.colors, vertexCount);
      gl.enableVertexAttribArray(1);
    } else {
      gl.disableVertexAttribArray(1);
    }
    triangleVertices.upload(positions, vertexCount * TRIANGLE_VERTEX_FLOATS);
  };

  /**
   * @param {{ program: WebGLProgram, uniforms: Record<string, WebGLUniformLocation> }} shader
   * @param {number} opacity
   */
  const useShader = (shader, opacity) => {
    gl.useProgram(shader.program);
    gl.uniform2f(shader.uniforms.u_viewCenter, view.centerX, view.centerY);
    gl.uniform2f(shader.uniforms.u_viewScale, view.scaleX, view.scaleY);
    gl.uniform1f(shader.uniforms.u_opacity, opacity);
  };

  return {
    canvas,

    begin(camera, clearColor = DEFAULT_CLEAR_COLOR) {
      if (state.lost) { return; }
      resizeCanvasToDisplaySize(canvas);
      gl.viewport(0, 0, canvas.width, canvas.height);
      setClearColor(gl, clearColor);
      gl.clear(gl.COLOR_BUFFER_BIT);
      gl.disable(gl.DEPTH_TEST);
      gl.disable(gl.CULL_FACE);
      blendMode = '';
      setBlend(BLEND_NORMAL);
      const [scaleX, scaleY] = camera.scale(canvas.width / canvas.height);
      view.centerX = camera.centerX;
      view.centerY = camera.centerY;
      view.scaleX = scaleX;
      view.scaleY = scaleY;
      view.worldUnitsPerPixel = camera.worldUnitsPerPixel(canvas.height);
      drawCalls = 0;
    },

    drawRectangles(data, count, options = {}) {
      if (state.lost || count <= 0) { return; }
      setBlend(options.blend);
      useShader(rectangles.shader, options.opacity ?? 1);
      rectangles.draw(data, count, options);
      drawCalls += 1;
    },

    drawCircles(data, count, options = {}) {
      if (state.lost || count <= 0) { return; }
      setBlend(options.blend);
      useShader(circles.shader, options.opacity ?? 1);
      gl.uniform1f(circles.shader.uniforms.u_worldUnitsPerPixel, view.worldUnitsPerPixel);
      circles.draw(data, count, options);
      drawCalls += 1;
    },

    drawLines(data, count, options = {}) {
      if (state.lost || count <= 0) { return; }
      setBlend(options.blend);
      useShader(lines.shader, options.opacity ?? 1);
      const ratio = canvas.height / Math.max(1, canvas.clientHeight);
      const widthWorld = options.widthWorld ?? (options.widthPixels ?? 1.5) * ratio * view.worldUnitsPerPixel;
      gl.uniform1f(lines.shader.uniforms.u_halfWidth, widthWorld / 2);
      lines.draw(data, count, options);
      drawCalls += 1;
    },

    drawTriangles(positions, vertexCount, color, options = {}) {
      if (state.lost || vertexCount <= 0) { return; }
      prepareTriangles(positions, vertexCount, color, options);
      gl.drawArrays(gl.TRIANGLES, 0, vertexCount);
      drawCalls += 1;
    },

    drawIndexedTriangles(positions, vertexCount, indices, indexCount, color, options = {}) {
      if (state.lost || indexCount <= 0) { return; }
      prepareTriangles(positions, vertexCount, color, options);
      triangleIndices.upload(indices, indexCount);
      const indexType = indices.BYTES_PER_ELEMENT === 4 ? gl.UNSIGNED_INT : gl.UNSIGNED_SHORT;
      gl.drawElements(gl.TRIANGLES, indexCount, indexType, 0);
      drawCalls += 1;
    },

    drawImage(pixels, width, height, options = {}) {
      if (state.lost) { return; }
      if (!imageBlit) {
        imageBlit = createImageBlit(gl);
      }
      imageBlit.draw(pixels, width, height, canvas.width, canvas.height, options);
      // The blit sets its own blending; the next draw sets it again.
      blendMode = '';
      drawCalls += 1;
    },

    end() {
      if (state.lost) { return; }
      gl.bindVertexArray(null);
    },

    aspectRatio: () => canvas.clientWidth / Math.max(1, canvas.clientHeight),
    drawCallCount: () => drawCalls,

    dispose() {
      state.lost = true;
    },
  };
}
