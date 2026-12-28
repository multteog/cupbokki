import { t } from '../core/i18n.js';
// webgl.js: what both renderers share — context creation with a message on failure
// or context loss, shader compilation, canvas sizing, growing dynamic buffers.

export const MAXIMUM_DEVICE_PIXEL_RATIO = 2;

/**
 * Shows a message over a canvas (no WebGL2, context lost).
 *
 * @param {HTMLCanvasElement} canvas
 * @param {string} text
 * @returns {HTMLElement}
 */
export function showCanvasMessage(canvas, text) {
  const message = document.createElement('div');
  message.textContent = t(text);
  message.style.cssText = 'position:absolute;left:50%;top:50%;transform:translate(-50%,-50%);'
    + 'font:14px/1.5 system-ui,sans-serif;color:#eee;background:#000c;padding:12px 16px;'
    + 'border:1px solid #666;max-width:70%;text-align:center;z-index:5';
  (canvas.parentElement ?? document.body).appendChild(message);
  return message;
}

/**
 * Creates the WebGL2 context of a canvas. When the context is lost, a message is
 * shown and `state.lost` becomes true so the renderer skips its work; when the
 * browser restores it, the page is reloaded (every GPU object is gone anyway).
 *
 * @param {HTMLCanvasElement} canvas
 * @param {WebGLContextAttributes} [attributes]
 * @returns {{ gl: WebGL2RenderingContext, state: { lost: boolean } }}
 */
export function createContext(canvas, attributes = {}) {
  const gl = canvas.getContext('webgl2', {
    alpha: false,
    antialias: true,
    depth: true,
    stencil: false,
    powerPreference: 'high-performance',
    preserveDrawingBuffer: false,
    ...attributes,
  });
  if (!gl) {
    showCanvasMessage(canvas, 'This example needs WebGL2, which this browser or device does not provide.');
    throw new Error('WebGL2 is not available');
  }
  const state = { lost: false };
  canvas.addEventListener('webglcontextlost', (event) => {
    event.preventDefault();
    state.lost = true;
    showCanvasMessage(canvas, 'The WebGL context was lost. The page reloads when the browser restores it.');
  });
  canvas.addEventListener('webglcontextrestored', () => {
    window.location.reload();
  });
  return { gl, state };
}

/**
 * Compiles and links a program and looks up every active uniform.
 *
 * @param {WebGL2RenderingContext} gl
 * @param {string} vertexSource
 * @param {string} fragmentSource
 * @param {Record<string, number>} attributeLocations fixed locations, bound before linking
 * @returns {{ program: WebGLProgram, uniforms: Record<string, WebGLUniformLocation> }}
 */
export function createProgram(gl, vertexSource, fragmentSource, attributeLocations) {
  const compile = (type, source) => {
    const shader = gl.createShader(type);
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS) && !gl.isContextLost()) {
      const log = gl.getShaderInfoLog(shader);
      gl.deleteShader(shader);
      throw new Error(`shader does not compile: ${log}\n${source}`);
    }
    return shader;
  };
  const program = gl.createProgram();
  const vertexShader = compile(gl.VERTEX_SHADER, vertexSource);
  const fragmentShader = compile(gl.FRAGMENT_SHADER, fragmentSource);
  gl.attachShader(program, vertexShader);
  gl.attachShader(program, fragmentShader);
  for (const [name, location] of Object.entries(attributeLocations)) {
    gl.bindAttribLocation(program, location, name);
  }
  gl.linkProgram(program);
  gl.deleteShader(vertexShader);
  gl.deleteShader(fragmentShader);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS) && !gl.isContextLost()) {
    throw new Error(`program does not link: ${gl.getProgramInfoLog(program)}`);
  }
  const uniforms = {};
  const uniformCount = gl.getProgramParameter(program, gl.ACTIVE_UNIFORMS) ?? 0;
  for (let index = 0; index < uniformCount; index += 1) {
    const information = gl.getActiveUniform(program, index);
    uniforms[information.name.replace(/\[0\]$/, '')] = gl.getUniformLocation(program, information.name);
  }
  return { program, uniforms };
}

/**
 * Makes the drawing buffer match the displayed size times the device pixel ratio
 * (capped at 2, so a phone does not shade nine times the pixels).
 *
 * @param {HTMLCanvasElement} canvas
 * @returns {boolean} whether the size changed
 */
export function resizeCanvasToDisplaySize(canvas) {
  const ratio = Math.min(window.devicePixelRatio || 1, MAXIMUM_DEVICE_PIXEL_RATIO);
  const width = Math.max(1, Math.round(canvas.clientWidth * ratio));
  const height = Math.max(1, Math.round(canvas.clientHeight * ratio));
  if (canvas.width === width && canvas.height === height) {
    return false;
  }
  canvas.width = width;
  canvas.height = height;
  return true;
}

/**
 * A GPU buffer that is refilled every frame from a typed array. The storage only
 * grows; a frame that fits is one bufferSubData, straight from the array it is
 * given — which may be a view onto WebAssembly memory.
 */
export class DynamicBuffer {
  /**
   * @param {WebGL2RenderingContext} gl
   * @param {number} [target] gl.ARRAY_BUFFER (default) or gl.ELEMENT_ARRAY_BUFFER
   */
  constructor(gl, target = gl.ARRAY_BUFFER) {
    this.gl = gl;
    this.target = target;
    this.buffer = gl.createBuffer();
    this.capacityBytes = 0;
  }

  /**
   * Binds the buffer and uploads `elementCount` elements of `data` from `elementOffset`.
   *
   * @param {ArrayBufferView & { BYTES_PER_ELEMENT: number }} data
   * @param {number} elementCount
   * @param {number} [elementOffset]
   */
  upload(data, elementCount, elementOffset = 0) {
    const { gl, target } = this;
    gl.bindBuffer(target, this.buffer);
    const byteCount = elementCount * data.BYTES_PER_ELEMENT;
    if (byteCount > this.capacityBytes) {
      this.capacityBytes = Math.max(byteCount, Math.ceil(this.capacityBytes * 1.5));
      gl.bufferData(target, this.capacityBytes, gl.DYNAMIC_DRAW);
    }
    if (elementCount > 0) {
      gl.bufferSubData(target, 0, data, elementOffset, elementCount);
    }
  }

  dispose() {
    this.gl.deleteBuffer(this.buffer);
  }
}

/**
 * Parses a clear color given as [red, green, blue] in 0…1.
 *
 * @param {WebGL2RenderingContext} gl
 * @param {ArrayLike<number>} color
 */
export function setClearColor(gl, color) {
  gl.clearColor(color[0], color[1], color[2], 1);
}
