import { runExample } from '../core/application.js';
import { createContext, createProgram } from '../render/webgl.js';

// The CPU backends produce the same linear-light sums. WebGL only displays them.
export function showTrace(definition, baseUrl) {
  runExample({
    definition, baseUrl, maximumStepsPerFrame: 1,
    setup({ canvas }) {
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
      canvas.style.cursor = 'default';
      gl.useProgram(program);
      gl.bindTexture(gl.TEXTURE_2D, gl.createTexture());
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
      let image;
      let lastSample = -1;
      return {
        onInitialize(_, config) {
          canvas.width = definition.widthFor(config.count);
          canvas.height = canvas.width * 9 / 16;
          gl.viewport(0, 0, canvas.width, canvas.height);
          image = new Float32Array(config.count * 3);
          gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGB32F, canvas.width, canvas.height,
            0, gl.RGB, gl.FLOAT, null);
          lastSample = -1;
        },
        render({ backend }) {
          const n = backend.values.samples;
          if (n === lastSample) { return; }
          lastSample = n;
          image.set(backend.buffers.pixels);
          gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, 0, canvas.width, canvas.height, gl.RGB, gl.FLOAT, image);
          gl.uniform1f(uniforms.exposure, 1 / Math.max(1, n));
          gl.drawArrays(gl.TRIANGLES, 0, 3);
        },
        onStatus(panel, backend) {
          panel.setValue('samples per pixel', backend.values.samples);
        },
      };
    },
  });
}
