import { attachCamera } from './camera.js';
import { runExample } from '../core/application.js';
import { createContext, createProgram } from '../render/webgl.js';

// The CPU backends produce the same linear-light sums. WebGL only displays them.
export function showTrace(definition, baseUrl) {
  runExample({
    definition, baseUrl, maximumStepsPerFrame: 1,
    setup(context) {
      const { canvas } = context;
      attachCamera(context);
      const { gl } = createContext(canvas);
      const { program, uniforms } = createProgram(gl, `#version 300 es
        out vec2 uv;
        void main() {
          vec2 p = vec2((gl_VertexID << 1) & 2, gl_VertexID & 2);
          uv = vec2(p.x, 1.0 - p.y);
          gl_Position = vec4(2.0 * p - 1.0, 0.0, 1.0);
        }`, `#version 300 es
        precision highp float;
        in vec2 uv;
        uniform highp sampler2D pixels;
        uniform float exposure;
        out vec4 color;
        void main() {
          vec3 radiance = texture(pixels, uv).rgb * exposure;
          color = vec4(sqrt(radiance / (0.82 + 0.46 * radiance)), 1.0);
        }`, {});
      canvas.style.objectFit = 'contain';
      canvas.style.cursor = 'grab';
      gl.useProgram(program);
      gl.bindTexture(gl.TEXTURE_2D, gl.createTexture());
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
      let image;
      let lastSample = -1;
      return {
        onInitialize(_, config) {
          lastSample = -1;
          const width = definition.renderWidth(config);
          if (image && width === canvas.width) { return; }
          canvas.width = width;
          canvas.height = canvas.width * 9 / 16;
          gl.viewport(0, 0, canvas.width, canvas.height);
          image = new Float32Array(canvas.width * canvas.height * 3);
          gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGB32F, canvas.width, canvas.height,
            0, gl.RGB, gl.FLOAT, null);
        },
        render({ backend }) {
          // Camera edits also need a sample when paused or above the 60 Hz step rate.
          if (backend.values.samples === 0) { backend.step(); }
          const n = backend.values.samples;
          if (n === lastSample) { return; }
          lastSample = n;
          image.set(backend.buffers.pixels);
          gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, 0, canvas.width, canvas.height, gl.RGB, gl.FLOAT, image);
          gl.uniform1f(uniforms.exposure, 1 / Math.max(1, n));
          gl.drawArrays(gl.TRIANGLES, 0, 3);
        },
        onStatus(panel) {
          panel.setValue('Sphere / light', 'Drag');
          panel.setValue('Orbit', 'Drag background');
          panel.setValue('Pan', 'Shift + drag');
          panel.setValue('Zoom', 'Wheel / pinch');
        },
      };
    },
  });
}
