// image_blit.js: the "blit framebuffer" primitive — draws an RGBA8 image that a
// backend keeps in a typed array (for WASM: a view onto linear memory) as one
// textured quad over the canvas. A software renderer (a ray tracer, a rasterizer)
// puts its picture on the screen with it: one texSubImage2D and one draw call.
//
// Pixel layout: 4 bytes per pixel, red green blue alpha, rows from the top of the
// image down — what ImageData uses, and what a Uint32Array of 0xAABBGGRR is on a
// little-endian machine. Alpha is ignored.
//
// createImageBlit(gl) is the primitive for a context that already exists (the 2D
// renderer offers it as drawImage); createImageRenderer(canvas) is a whole renderer
// for a page that shows nothing but the image.

import { createContext, createProgram, resizeCanvasToDisplaySize, setClearColor } from './webgl.js';

export const FILTER_NEAREST = 'nearest';
export const FILTER_LINEAR = 'linear';
export const FIT_CONTAIN = 'contain';
export const FIT_COVER = 'cover';
export const FIT_STRETCH = 'stretch';

const DEFAULT_CLEAR_COLOR = [0.043, 0.047, 0.055];

const VERTEX_SHADER = `#version 300 es
precision highp float;
layout(location = 0) in vec2 a_corner;        // -1…1
uniform vec2 u_scale;                         // share of the viewport the image covers
out vec2 v_coordinate;
void main() {
  // Row 0 of the image is its top row.
  v_coordinate = vec2(a_corner.x * 0.5 + 0.5, 0.5 - a_corner.y * 0.5);
  gl_Position = vec4(a_corner * u_scale, 0.0, 1.0);
}
`;

const FRAGMENT_SHADER = `#version 300 es
precision highp float;
in vec2 v_coordinate;
uniform sampler2D u_image;
uniform float u_opacity;
out vec4 outColor;
void main() {
  outColor = vec4(mix(texture(u_image, v_coordinate).rgb, vec3(1.0, 0.965, 0.94), 0.16), u_opacity);
}
`;

/**
 * @typedef {Object} ImageOptions
 * @property {'nearest' | 'linear'} [filter] how the image is scaled to the canvas; default linear
 * @property {'contain' | 'cover' | 'stretch'} [fit] contain (default) shows the whole image with bars at
 *   two sides, cover fills the canvas and cuts the image, stretch ignores the aspect ratio
 * @property {number} [opacity] 0…1, default 1 (blended over what was drawn before)
 */

/**
 * Creates the blit primitive of a WebGL2 context.
 *
 * @param {WebGL2RenderingContext} gl
 * @returns {{
 *   draw: (pixels: Uint8Array | Uint8ClampedArray | Uint32Array, width: number, height: number,
 *     viewportWidth: number, viewportHeight: number, options?: ImageOptions) => void,
 *   dispose: () => void,
 * }} draw uploads width × height pixels and draws them into the current viewport
 */
export function createImageBlit(gl) {
  const shader = createProgram(gl, VERTEX_SHADER, FRAGMENT_SHADER, {});
  const vertexArray = gl.createVertexArray();
  const quadBuffer = gl.createBuffer();
  gl.bindVertexArray(vertexArray);
  gl.bindBuffer(gl.ARRAY_BUFFER, quadBuffer);
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]), gl.STATIC_DRAW);
  gl.enableVertexAttribArray(0);
  gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);
  gl.bindVertexArray(null);

  const texture = gl.createTexture();
  gl.bindTexture(gl.TEXTURE_2D, texture);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
  let textureWidth = 0;
  let textureHeight = 0;
  let textureFilter = '';

  return {
    draw(pixels, width, height, viewportWidth, viewportHeight, options = {}) {
      if (width <= 0 || height <= 0) { return; }
      const byteCount = width * height * 4;
      // The same bytes, whatever the element type of the backend's array is.
      const bytes = pixels.BYTES_PER_ELEMENT === 1 && pixels.length === byteCount
        ? pixels : new Uint8Array(pixels.buffer, pixels.byteOffset, byteCount);
      gl.activeTexture(gl.TEXTURE0);
      gl.bindTexture(gl.TEXTURE_2D, texture);
      gl.pixelStorei(gl.UNPACK_ALIGNMENT, 4);
      if (width !== textureWidth || height !== textureHeight) {
        gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, width, height, 0, gl.RGBA, gl.UNSIGNED_BYTE, bytes);
        textureWidth = width;
        textureHeight = height;
      } else {
        gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, 0, width, height, gl.RGBA, gl.UNSIGNED_BYTE, bytes);
      }
      const filter = options.filter ?? FILTER_LINEAR;
      if (filter !== textureFilter) {
        const mode = filter === FILTER_NEAREST ? gl.NEAREST : gl.LINEAR;
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, mode);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, mode);
        textureFilter = filter;
      }

      const fit = options.fit ?? FIT_CONTAIN;
      let scaleX = 1;
      let scaleY = 1;
      if (fit !== FIT_STRETCH) {
        const imageAspect = width / height;
        const viewportAspect = viewportWidth / Math.max(1, viewportHeight);
        const imageIsWider = imageAspect > viewportAspect;
        if (imageIsWider === (fit === FIT_CONTAIN)) {
          scaleY = viewportAspect / imageAspect;
        } else {
          scaleX = imageAspect / viewportAspect;
        }
      }
      const opacity = options.opacity ?? 1;
      gl.disable(gl.DEPTH_TEST);
      gl.disable(gl.CULL_FACE);
      if (opacity < 1) {
        gl.enable(gl.BLEND);
        gl.blendFuncSeparate(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA, gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
      } else {
        gl.disable(gl.BLEND);
      }
      gl.useProgram(shader.program);
      gl.uniform2f(shader.uniforms.u_scale, scaleX, scaleY);
      gl.uniform1f(shader.uniforms.u_opacity, opacity);
      gl.uniform1i(shader.uniforms.u_image, 0);
      gl.bindVertexArray(vertexArray);
      gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
      gl.bindVertexArray(null);
    },

    dispose() {
      gl.deleteTexture(texture);
      gl.deleteBuffer(quadBuffer);
      gl.deleteVertexArray(vertexArray);
    },
  };
}

/**
 * Creates a renderer that shows one image over the whole canvas.
 *
 * @param {HTMLCanvasElement} canvas
 * @returns {{
 *   canvas: HTMLCanvasElement,
 *   draw: (pixels: Uint8Array | Uint8ClampedArray | Uint32Array, width: number, height: number,
 *     options?: ImageOptions & { clearColor?: ArrayLike<number> }) => void,
 *   aspectRatio: () => number,
 *   drawCallCount: () => number,
 *   dispose: () => void,
 * }}
 */
export function createImageRenderer(canvas) {
  const { gl, state } = createContext(canvas, { depth: false, antialias: false });
  const blit = createImageBlit(gl);
  let drawCalls = 0;

  return {
    canvas,

    draw(pixels, width, height, options = {}) {
      if (state.lost) { return; }
      resizeCanvasToDisplaySize(canvas);
      gl.viewport(0, 0, canvas.width, canvas.height);
      setClearColor(gl, options.clearColor ?? DEFAULT_CLEAR_COLOR);
      gl.clear(gl.COLOR_BUFFER_BIT);
      blit.draw(pixels, width, height, canvas.width, canvas.height, options);
      drawCalls = 1;
    },

    aspectRatio: () => canvas.clientWidth / Math.max(1, canvas.clientHeight),
    drawCallCount: () => drawCalls,

    dispose() {
      state.lost = true;
      blit.dispose();
    },
  };
}
