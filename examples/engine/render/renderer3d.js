// renderer3d.js: the 3D renderer — WebGL2, smooth meshes, hardware instancing, one
// directional light with filtered shadows. Boxes are one draw call, spheres are
// one draw call, however many there are; instance data is uploaded with one
// bufferSubData straight from the Float32Array the backend owns.
//
// ── Instance layouts (floats, in this order) ────────────────────────────────────
//
//   box and sphere   SOLID_INSTANCE_FLOATS = 12   (three f32x4 in bokki script)
//     0 positionX  1 positionY  2 positionZ  3 color
//     4 scaleX     5 scaleY     6 scaleZ     7 unused
//     8 rotationX  9 rotationY 10 rotationZ 11 rotationW   (unit quaternion)
//     box: scale is the half extent on each axis. sphere: scale is the radius on
//     each axis — give the same value three times. A quaternion of four zeros
//     means "not rotated", so zero-filled memory is a valid instance.
//   line             LINE3D_INSTANCE_FLOATS = 8
//     0 startX  1 startY  2 startZ  3 color   4 endX  5 endY  6 endZ  7 unused
//   mesh vertex      MESH_VERTEX_FLOATS = 3: x y z in world space; indices are
//     Uint32Array (or Uint16Array) triples, consistent winding (both sides are lit).
//     Optional per-vertex colors: one float per vertex, interpolated across the triangle.
//
// color is 0xRRGGBB stored as a float (engine/core/color.js; in bokki script
// cast(f32, 0xRRGGBB)). { stride, offset } in floats lets the instance fields sit
// inside a larger element, as in renderer2d.js.
//
// A frame: begin(camera) → draw…() in any order → end(). Draws are collected and
// end() renders them twice: depth from the light, then color from the camera.
// World y points up.

import { unpackColor } from '../core/color.js';
import { createMatrix, multiplyMatrices, normalizeVector, setLookAt, setOrthographic, transformPoint } from '../core/matrix.js';
import { accumulateNormals, createBoxGeometry, createSphereGeometry } from './geometry3d.js';
import {
  DEPTH_FRAGMENT_SHADER, LINE_VERTEX_SHADER, LIT_FRAGMENT_SHADER, MESH_VERTEX_SHADER,
  SOLID_VERTEX_SHADER, UNLIT_FRAGMENT_SHADER,
} from './shaders3d.js';
import { DynamicBuffer, createContext, createProgram, resizeCanvasToDisplaySize, setClearColor } from './webgl.js';

export const SOLID_INSTANCE_FLOATS = 12;
export const LINE3D_INSTANCE_FLOATS = 8;
export const MESH_VERTEX_FLOATS = 3;

const FLOAT_BYTES = 4;
const DEFAULT_CLEAR_COLOR = [0.60, 0.66, 0.74];
const DEFAULT_SHADOW_MAP_SIZE = 2048;
const KIND_BOXES = 0;
const KIND_SPHERES = 1;
const KIND_MESH = 2;
const KIND_LINES = 3;

/**
 * @typedef {Object} SolidOptions
 * @property {number} [stride] floats per element; default SOLID_INSTANCE_FLOATS
 * @property {number} [offset] floats before the layout's first field inside an element; default 0
 * @property {number} [first] index of the first element to draw; default 0
 * @property {boolean} [castShadow] default true
 * @property {boolean} [pattern] spheres only: darken alternate octants so rotation shows; default true
 */

/**
 * @typedef {Object} MeshOptions
 * @property {boolean} [castShadow] default true
 * @property {boolean} [receiveShadow] default true
 * @property {number} [opacity] default 1
 */

/**
 * @typedef {Object} Mesh
 * @property {(positions: Float32Array, vertexCount: number, indices: Uint32Array | Uint16Array,
 *   indexCount: number, colors?: Float32Array | null) => void} update uploads new geometry;
 *   call whenever the backend changed it (every frame for cloth, once for a navmesh)
 * @property {() => void} dispose
 */

/**
 * Creates the 3D renderer of a canvas.
 *
 * @param {HTMLCanvasElement} canvas
 * @param {{ shadowMapSize?: number }} [options]
 * @returns {{
 *   canvas: HTMLCanvasElement,
 *   setLight: (light: { direction?: ArrayLike<number>, ambient?: number }) => void,
 *   setSceneBounds: (minimum: ArrayLike<number>, maximum: ArrayLike<number>) => void,
 *   setGround: (ground: { height?: number, color?: number, halfSize?: number } | null) => void,
 *   createMesh: () => Mesh,
 *   begin: (camera: import('../core/camera3d.js').Camera3d, clearColor?: ArrayLike<number>) => void,
 *   drawBoxes: (data: Float32Array, count: number, options?: SolidOptions) => void,
 *   drawSpheres: (data: Float32Array, count: number, options?: SolidOptions) => void,
 *   drawMesh: (mesh: Mesh, color: number, options?: MeshOptions) => void,
 *   drawLines: (data: Float32Array, count: number, options?: { stride?: number, offset?: number, first?: number, widthPixels?: number, depthTest?: boolean }) => void,
 *   end: () => void,
 *   aspectRatio: () => number,
 *   drawCallCount: () => number,
 *   dispose: () => void,
 * }}
 */
export function createRenderer3d(canvas, options = {}) {
  const { gl, state } = createContext(canvas, { depth: true });
  const shadowMapSize = Math.min(options.shadowMapSize ?? DEFAULT_SHADOW_MAP_SIZE, gl.getParameter(gl.MAX_TEXTURE_SIZE));

  // ── Programs ────────────────────────────────────────────────────────────────
  const solidProgram = createProgram(gl, SOLID_VERTEX_SHADER, LIT_FRAGMENT_SHADER, {});
  const solidDepthProgram = createProgram(gl, SOLID_VERTEX_SHADER, DEPTH_FRAGMENT_SHADER, {});
  const meshProgram = createProgram(gl, MESH_VERTEX_SHADER, LIT_FRAGMENT_SHADER, {});
  const meshDepthProgram = createProgram(gl, MESH_VERTEX_SHADER, DEPTH_FRAGMENT_SHADER, {});
  const lineProgram = createProgram(gl, LINE_VERTEX_SHADER, UNLIT_FRAGMENT_SHADER, {});

  // ── Unit shapes ─────────────────────────────────────────────────────────────
  /**
   * @param {{ positions: Float32Array, normals: Float32Array, indices: Uint16Array }} geometry
   * @returns {{ vertexArray: WebGLVertexArrayObject, indexCount: number }}
   */
  const createSolidShape = (geometry) => {
    const vertexArray = gl.createVertexArray();
    gl.bindVertexArray(vertexArray);
    const positionBuffer = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, positionBuffer);
    gl.bufferData(gl.ARRAY_BUFFER, geometry.positions, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 0, 0);
    const normalBuffer = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, normalBuffer);
    gl.bufferData(gl.ARRAY_BUFFER, geometry.normals, gl.STATIC_DRAW);
    gl.enableVertexAttribArray(1);
    gl.vertexAttribPointer(1, 3, gl.FLOAT, false, 0, 0);
    const indexBuffer = gl.createBuffer();
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, indexBuffer);
    gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, geometry.indices, gl.STATIC_DRAW);
    for (const location of [2, 3, 4]) {
      gl.enableVertexAttribArray(location);
      gl.vertexAttribDivisor(location, 1);
    }
    gl.bindVertexArray(null);
    return { vertexArray, indexCount: geometry.indices.length };
  };
  const shapes = [createSolidShape(createBoxGeometry()), createSolidShape(createSphereGeometry(2))];

  const smallSphere = createSolidShape(createSphereGeometry(1));

  const lineVertexArray = gl.createVertexArray();
  gl.bindVertexArray(lineVertexArray);
  const lineQuadBuffer = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, lineQuadBuffer);
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]), gl.STATIC_DRAW);
  gl.enableVertexAttribArray(0);
  gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);
  for (const location of [1, 2]) {
    gl.enableVertexAttribArray(location);
    gl.vertexAttribDivisor(location, 1);
  }
  gl.bindVertexArray(null);

  // ── Shadow map ──────────────────────────────────────────────────────────────
  const shadowTexture = gl.createTexture();
  gl.bindTexture(gl.TEXTURE_2D, shadowTexture);
  gl.texStorage2D(gl.TEXTURE_2D, 1, gl.DEPTH_COMPONENT24, shadowMapSize, shadowMapSize);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_COMPARE_MODE, gl.COMPARE_REF_TO_TEXTURE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_COMPARE_FUNC, gl.LEQUAL);
  const shadowFramebuffer = gl.createFramebuffer();
  gl.bindFramebuffer(gl.FRAMEBUFFER, shadowFramebuffer);
  gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.DEPTH_ATTACHMENT, gl.TEXTURE_2D, shadowTexture, 0);
  gl.drawBuffers([gl.NONE]);
  gl.readBuffer(gl.NONE);
  gl.bindFramebuffer(gl.FRAMEBUFFER, null);

  // ── Light, bounds, ground ───────────────────────────────────────────────────
  const light = { toLight: normalizeVector([0.45, 1.0, 0.35]), ambient: 0.36 };
  const bounds = { minimum: [-20, 0, -20], maximum: [20, 20, 20] };
  const lightMatrix = createMatrix();
  let shadowTexelWorld = 0.01;
  let lightMatrixIsCurrent = false;

  // The light looks at the scene bounds through an orthographic box that just
  // holds them. Bounds are fixed per scene, so the shadow does not shimmer.
  const updateLightMatrix = () => {
    const center = [
      (bounds.minimum[0] + bounds.maximum[0]) / 2,
      (bounds.minimum[1] + bounds.maximum[1]) / 2,
      (bounds.minimum[2] + bounds.maximum[2]) / 2,
    ];
    const radius = Math.hypot(
      bounds.maximum[0] - bounds.minimum[0],
      bounds.maximum[1] - bounds.minimum[1],
      bounds.maximum[2] - bounds.minimum[2],
    ) / 2 || 1;
    const eye = [
      center[0] + light.toLight[0] * radius * 2,
      center[1] + light.toLight[1] * radius * 2,
      center[2] + light.toLight[2] * radius * 2,
    ];
    const up = Math.abs(light.toLight[1]) > 0.99 ? [0, 0, 1] : [0, 1, 0];
    const lightView = setLookAt(createMatrix(), eye, center, up);
    let minimumX = Infinity; let maximumX = -Infinity;
    let minimumY = Infinity; let maximumY = -Infinity;
    let minimumZ = Infinity; let maximumZ = -Infinity;
    const corner = [0, 0, 0];
    for (let index = 0; index < 8; index += 1) {
      transformPoint(
        corner, lightView,
        (index & 1) ? bounds.maximum[0] : bounds.minimum[0],
        (index & 2) ? bounds.maximum[1] : bounds.minimum[1],
        (index & 4) ? bounds.maximum[2] : bounds.minimum[2],
      );
      minimumX = Math.min(minimumX, corner[0]); maximumX = Math.max(maximumX, corner[0]);
      minimumY = Math.min(minimumY, corner[1]); maximumY = Math.max(maximumY, corner[1]);
      minimumZ = Math.min(minimumZ, corner[2]); maximumZ = Math.max(maximumZ, corner[2]);
    }
    const marginZ = (maximumZ - minimumZ) * 0.02 + 0.01;
    const projection = setOrthographic(
      createMatrix(), minimumX, maximumX, minimumY, maximumY, -maximumZ - marginZ, -minimumZ + marginZ,
    );
    multiplyMatrices(lightMatrix, projection, lightView);
    shadowTexelWorld = Math.max(maximumX - minimumX, maximumY - minimumY) / shadowMapSize;
    lightMatrixIsCurrent = true;
  };

  // ── Meshes ──────────────────────────────────────────────────────────────────
  /** @returns {any} */
  const createMesh = () => {
    const positionBuffer = new DynamicBuffer(gl);
    const normalBuffer = new DynamicBuffer(gl);
    let normals = new Float32Array(0);
    const colorBuffer = new DynamicBuffer(gl);
    const indexBuffer = new DynamicBuffer(gl, gl.ELEMENT_ARRAY_BUFFER);
    const vertexArray = gl.createVertexArray();
    gl.bindVertexArray(vertexArray);
    gl.bindBuffer(gl.ARRAY_BUFFER, positionBuffer.buffer);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, MESH_VERTEX_FLOATS, gl.FLOAT, false, 0, 0);
    gl.bindBuffer(gl.ARRAY_BUFFER, colorBuffer.buffer);
    gl.vertexAttribPointer(1, 1, gl.FLOAT, false, 0, 0);
    gl.bindBuffer(gl.ARRAY_BUFFER, normalBuffer.buffer);
    gl.vertexAttribPointer(2, 3, gl.FLOAT, false, 0, 0);
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, indexBuffer.buffer);
    gl.bindVertexArray(null);
    const mesh = {
      vertexArray,
      indexCount: 0,
      indexType: gl.UNSIGNED_INT,
      hasColors: false,

      update(positions, vertexCount, indices, indexCount, colors = null) {
        if (state.lost) { return; }
        gl.bindVertexArray(vertexArray);
        positionBuffer.upload(positions, vertexCount * MESH_VERTEX_FLOATS);
        if (normals.length < vertexCount * 3) {
          normals = new Float32Array(Math.max(vertexCount * 3, normals.length * 2));
        }
        accumulateNormals(positions, vertexCount, indices, indexCount, normals);
        normalBuffer.upload(normals, vertexCount * 3);
        gl.enableVertexAttribArray(2);
        if (colors) {
          colorBuffer.upload(colors, vertexCount);
          gl.enableVertexAttribArray(1);
        } else {
          gl.disableVertexAttribArray(1);
        }
        indexBuffer.upload(indices, indexCount);
        gl.bindVertexArray(null);
        mesh.hasColors = Boolean(colors);
        mesh.indexCount = indexCount;
        mesh.indexType = indices.BYTES_PER_ELEMENT === 4 ? gl.UNSIGNED_INT : gl.UNSIGNED_SHORT;
      },
      dispose() {
        positionBuffer.dispose();
        normalBuffer.dispose();
        colorBuffer.dispose();
        indexBuffer.dispose();
        gl.deleteVertexArray(vertexArray);
      },
    };
    return mesh;
  };

  const groundMesh = createMesh();
  let ground = null;

  // ── The frame's draw list ───────────────────────────────────────────────────
  /** @type {any[]} */
  const commands = [];
  /** @type {DynamicBuffer[]} */
  const instanceBuffers = [];
  let usedInstanceBuffers = 0;
  let activeCamera = null;
  let clearColor = DEFAULT_CLEAR_COLOR;
  let drawCalls = 0;

  /**
   * Uploads instance data into a buffer of this frame and returns it.
   *
   * @param {Float32Array} data
   * @param {number} floatCount
   * @param {number} floatOffset
   * @returns {DynamicBuffer}
   */
  const uploadInstances = (data, floatCount, floatOffset) => {
    if (usedInstanceBuffers === instanceBuffers.length) {
      instanceBuffers.push(new DynamicBuffer(gl));
    }
    const buffer = instanceBuffers[usedInstanceBuffers];
    usedInstanceBuffers += 1;
    buffer.upload(data, floatCount, floatOffset);
    return buffer;
  };

  /**
   * @param {number} kind
   * @param {Float32Array} data
   * @param {number} count
   * @param {SolidOptions} solidOptions
   */
  const queueSolids = (kind, data, count, solidOptions) => {
    if (state.lost || count <= 0) { return; }
    const stride = solidOptions.stride ?? SOLID_INSTANCE_FLOATS;
    commands.push({
      kind,
      buffer: uploadInstances(data, count * stride, (solidOptions.first ?? 0) * stride),
      count,
      stride,
      offset: solidOptions.offset ?? 0,
      castShadow: solidOptions.castShadow ?? true,
      pattern: kind === KIND_SPHERES && (solidOptions.pattern ?? true),
    });
  };

  /**
   * @param {any} command
   * @param {{ program: WebGLProgram, uniforms: Record<string, WebGLUniformLocation> }} shader
   */
  const drawSolids = (command, shader) => {
    // Use 80 triangles for shadows and dense batches, 320 for close-up spheres.
    const small = command.kind === KIND_SPHERES && (shader === solidDepthProgram || command.count >= 512);
    const shape = small ? smallSphere : shapes[command.kind];
    gl.bindVertexArray(shape.vertexArray);
    gl.bindBuffer(gl.ARRAY_BUFFER, command.buffer.buffer);
    const strideBytes = command.stride * FLOAT_BYTES;
    const offsetBytes = command.offset * FLOAT_BYTES;
    gl.vertexAttribPointer(2, 4, gl.FLOAT, false, strideBytes, offsetBytes);
    gl.vertexAttribPointer(3, 4, gl.FLOAT, false, strideBytes, offsetBytes + 16);
    gl.vertexAttribPointer(4, 4, gl.FLOAT, false, strideBytes, offsetBytes + 32);
    if (shader.uniforms.u_pattern) {
      gl.uniform1f(shader.uniforms.u_pattern, command.pattern ? 1 : 0);
    }
    gl.drawElementsInstanced(gl.TRIANGLES, shape.indexCount, gl.UNSIGNED_SHORT, 0, command.count);
    drawCalls += 1;
  };

  /**
   * @param {any} command
   * @param {{ program: WebGLProgram, uniforms: Record<string, WebGLUniformLocation> }} shader
   * @param {boolean} depthOnly
   */
  const drawMeshCommand = (command, shader, depthOnly) => {
    const { mesh } = command;
    if (mesh.indexCount === 0) { return; }
    gl.bindVertexArray(mesh.vertexArray);
    if (!depthOnly) {
      gl.uniform3fv(shader.uniforms.u_color, unpackColor(command.color));
      gl.uniform1f(shader.uniforms.u_useVertexColor, mesh.hasColors ? 1 : 0);
      gl.uniform1f(shader.uniforms.u_shadows, command.receiveShadow ? 1 : 0);
      gl.uniform1f(shader.uniforms.u_opacity, command.opacity);
    }
    gl.drawElements(gl.TRIANGLES, mesh.indexCount, mesh.indexType, 0);
    drawCalls += 1;
  };

  /**
   * @param {{ program: WebGLProgram, uniforms: Record<string, WebGLUniformLocation> }} shader
   */
  const setLightUniforms = (shader) => {
    gl.uniform3fv(shader.uniforms.u_toLight, light.toLight);
    gl.uniformMatrix4fv(shader.uniforms.u_lightMatrix, false, lightMatrix);
    gl.uniform1i(shader.uniforms.u_shadowMap, 0);
    gl.uniform1f(shader.uniforms.u_shadowTexel, 1 / shadowMapSize);
    gl.uniform1f(shader.uniforms.u_normalBias, shadowTexelWorld);
    gl.uniform1f(shader.uniforms.u_ambient, light.ambient);
    gl.uniform1f(shader.uniforms.u_shadows, 1);
    gl.uniform1f(shader.uniforms.u_opacity, 1);
    gl.uniform1f(shader.uniforms.u_pattern, 0);
  };

  const renderShadowPass = () => {
    gl.bindFramebuffer(gl.FRAMEBUFFER, shadowFramebuffer);
    gl.viewport(0, 0, shadowMapSize, shadowMapSize);
    gl.clearDepth(1);
    gl.clear(gl.DEPTH_BUFFER_BIT);
    gl.enable(gl.DEPTH_TEST);
    gl.depthFunc(gl.LESS);
    gl.depthMask(true);
    gl.disable(gl.BLEND);
    // Slope-scaled depth bias: steep surfaces, whose depth changes most across a
    // texel, are pushed away from the light the most.
    gl.enable(gl.POLYGON_OFFSET_FILL);
    gl.polygonOffset(1.1, 2.0);

    gl.enable(gl.CULL_FACE);
    gl.cullFace(gl.BACK);
    gl.useProgram(solidDepthProgram.program);
    gl.uniformMatrix4fv(solidDepthProgram.uniforms.u_viewProjection, false, lightMatrix);
    for (const command of commands) {
      if (command.kind <= KIND_SPHERES && command.castShadow) {
        drawSolids(command, solidDepthProgram);
      }
    }
    gl.disable(gl.CULL_FACE);
    gl.useProgram(meshDepthProgram.program);
    gl.uniformMatrix4fv(meshDepthProgram.uniforms.u_viewProjection, false, lightMatrix);
    for (const command of commands) {
      if (command.kind === KIND_MESH && command.castShadow) {
        drawMeshCommand(command, meshDepthProgram, true);
      }
    }
    gl.disable(gl.POLYGON_OFFSET_FILL);
    gl.bindFramebuffer(gl.FRAMEBUFFER, null);
  };

  const renderColorPass = () => {
    gl.viewport(0, 0, canvas.width, canvas.height);
    setClearColor(gl, clearColor);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
    gl.enable(gl.DEPTH_TEST);
    gl.depthFunc(gl.LEQUAL);
    gl.disable(gl.BLEND);
    gl.activeTexture(gl.TEXTURE0);
    gl.bindTexture(gl.TEXTURE_2D, shadowTexture);

    gl.enable(gl.CULL_FACE);
    gl.cullFace(gl.BACK);
    gl.useProgram(solidProgram.program);
    gl.uniformMatrix4fv(solidProgram.uniforms.u_viewProjection, false, activeCamera.viewProjection);
    setLightUniforms(solidProgram);
    for (const command of commands) {
      if (command.kind <= KIND_SPHERES) {
        drawSolids(command, solidProgram);
      }
    }

    gl.disable(gl.CULL_FACE);
    gl.useProgram(meshProgram.program);
    gl.uniformMatrix4fv(meshProgram.uniforms.u_viewProjection, false, activeCamera.viewProjection);
    setLightUniforms(meshProgram);
    if (ground) {
      drawMeshCommand({ mesh: groundMesh, color: ground.color, receiveShadow: true, opacity: 1 }, meshProgram, false);
    }
    for (const command of commands) {
      if (command.kind === KIND_MESH && command.opacity >= 1) {
        drawMeshCommand(command, meshProgram, false);
      }
    }
    // Transparent meshes last, blended, without writing depth.
    let blending = false;
    for (const command of commands) {
      if (command.kind === KIND_MESH && command.opacity < 1) {
        if (!blending) {
          gl.enable(gl.BLEND);
          gl.blendFuncSeparate(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA, gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
          gl.depthMask(false);
          blending = true;
        }
        drawMeshCommand(command, meshProgram, false);
      }
    }
    if (blending) {
      gl.disable(gl.BLEND);
      gl.depthMask(true);
    }

    gl.useProgram(lineProgram.program);
    gl.uniformMatrix4fv(lineProgram.uniforms.u_viewProjection, false, activeCamera.viewProjection);
    gl.uniform2f(lineProgram.uniforms.u_viewport, canvas.width, canvas.height);
    gl.uniform1f(lineProgram.uniforms.u_opacity, 1);
    gl.bindVertexArray(lineVertexArray);
    const pixelRatio = canvas.height / Math.max(1, canvas.clientHeight);
    for (const command of commands) {
      if (command.kind !== KIND_LINES) { continue; }
      if (command.depthTest) { gl.enable(gl.DEPTH_TEST); } else { gl.disable(gl.DEPTH_TEST); }
      gl.uniform1f(lineProgram.uniforms.u_widthPixels, command.widthPixels * pixelRatio);
      gl.bindBuffer(gl.ARRAY_BUFFER, command.buffer.buffer);
      const strideBytes = command.stride * FLOAT_BYTES;
      const offsetBytes = command.offset * FLOAT_BYTES;
      gl.vertexAttribPointer(1, 4, gl.FLOAT, false, strideBytes, offsetBytes);
      gl.vertexAttribPointer(2, 4, gl.FLOAT, false, strideBytes, offsetBytes + 16);
      gl.drawArraysInstanced(gl.TRIANGLE_STRIP, 0, 4, command.count);
      drawCalls += 1;
    }
    gl.enable(gl.DEPTH_TEST);
    gl.bindVertexArray(null);
  };

  return {
    canvas,

    setLight(newLight) {
      if (newLight.direction) {
        // direction is the way the light travels; the shaders want the way to the light.
        const direction = normalizeVector(newLight.direction);
        light.toLight = [-direction[0], -direction[1], -direction[2]];
      }
      if (newLight.ambient !== undefined) {
        light.ambient = newLight.ambient;
      }
      lightMatrixIsCurrent = false;
    },

    setSceneBounds(minimum, maximum) {
      bounds.minimum = [minimum[0], minimum[1], minimum[2]];
      bounds.maximum = [maximum[0], maximum[1], maximum[2]];
      lightMatrixIsCurrent = false;
    },

    setGround(newGround) {
      if (!newGround) {
        ground = null;
        return;
      }
      const height = newGround.height ?? 0;
      const halfSize = newGround.halfSize ?? 500;
      ground = { color: newGround.color ?? 0xb9b4a8 };
      groundMesh.update(
        new Float32Array([-halfSize, height, -halfSize, -halfSize, height, halfSize, halfSize, height, halfSize, halfSize, height, -halfSize]),
        4, new Uint16Array([0, 1, 2, 0, 2, 3]), 6,
      );
    },

    createMesh,

    begin(camera, newClearColor = DEFAULT_CLEAR_COLOR) {
      if (state.lost) { return; }
      resizeCanvasToDisplaySize(canvas);
      camera.update(canvas.width / canvas.height);
      activeCamera = camera;
      clearColor = newClearColor;
      commands.length = 0;
      usedInstanceBuffers = 0;
      drawCalls = 0;
    },

    drawBoxes(data, count, solidOptions = {}) {
      queueSolids(KIND_BOXES, data, count, solidOptions);
    },

    drawSpheres(data, count, solidOptions = {}) {
      queueSolids(KIND_SPHERES, data, count, solidOptions);
    },

    drawMesh(mesh, color, meshOptions = {}) {
      if (state.lost) { return; }
      commands.push({
        kind: KIND_MESH,
        mesh,
        color,
        castShadow: meshOptions.castShadow ?? true,
        receiveShadow: meshOptions.receiveShadow ?? true,
        opacity: meshOptions.opacity ?? 1,
      });
    },

    drawLines(data, count, lineOptions = {}) {
      if (state.lost || count <= 0) { return; }
      const stride = lineOptions.stride ?? LINE3D_INSTANCE_FLOATS;
      commands.push({
        kind: KIND_LINES,
        buffer: uploadInstances(data, count * stride, (lineOptions.first ?? 0) * stride),
        count,
        stride,
        offset: lineOptions.offset ?? 0,
        widthPixels: lineOptions.widthPixels ?? 1.5,
        depthTest: lineOptions.depthTest ?? true,
      });
    },

    end() {
      if (state.lost || !activeCamera) { return; }
      if (!lightMatrixIsCurrent) {
        updateLightMatrix();
      }
      renderShadowPass();
      renderColorPass();
    },

    aspectRatio: () => canvas.clientWidth / Math.max(1, canvas.clientHeight),
    drawCallCount: () => drawCalls,

    dispose() {
      state.lost = true;
    },
  };
}
