// shaders2d.js: GLSL ES 3.00 sources of the 2D renderer. Flat single colors.
// Every instanced shape is a unit quad stretched by its instance attributes.

/** Turns the packed color float 0xRRGGBB into a vec3 in 0…1. */
export const UNPACK_COLOR_CHUNK = `
vec3 unpackColor(float packed) {
  float red = floor(packed / 65536.0);
  float green = floor((packed - red * 65536.0) / 256.0);
  float blue = packed - red * 65536.0 - green * 256.0;
  return vec3(red, green, blue) / 255.0;
}
`;

const VERTEX_HEADER = `#version 300 es
precision highp float;
uniform vec2 u_viewCenter;
uniform vec2 u_viewScale;
${UNPACK_COLOR_CHUNK}
vec3 soften(vec3 color) {
  return mix(color, vec3(0.94, 0.93, 1.0), 0.19);
}
vec4 toClip(vec2 world) {
  return vec4((world - u_viewCenter) * u_viewScale, 0.0, 1.0);
}
`;

const FRAGMENT_HEADER = `#version 300 es
precision highp float;
out vec4 outColor;
`;

export const RECTANGLE_VERTEX_SHADER = `${VERTEX_HEADER}
layout(location = 0) in vec2 a_corner;        // -1…1
layout(location = 1) in vec2 a_center;
layout(location = 2) in vec2 a_halfSize;
layout(location = 3) in float a_rotation;     // radians, counterclockwise
layout(location = 4) in float a_color;
flat out vec3 v_color;
void main() {
  vec2 local = a_corner * a_halfSize;
  float cosine = cos(a_rotation);
  float sine = sin(a_rotation);
  vec2 rotated = vec2(local.x * cosine - local.y * sine, local.x * sine + local.y * cosine);
  v_color = soften(unpackColor(a_color));
  gl_Position = toClip(a_center + rotated);
}
`;

export const FLAT_FRAGMENT_SHADER = `${FRAGMENT_HEADER}
flat in vec3 v_color;
uniform float u_opacity;
void main() {
  outColor = vec4(v_color, u_opacity);
}
`;

export const CIRCLE_VERTEX_SHADER = `${VERTEX_HEADER}
layout(location = 0) in vec2 a_corner;        // -1…1
layout(location = 1) in vec2 a_center;
layout(location = 2) in float a_radius;
layout(location = 3) in float a_color;
uniform float u_worldUnitsPerPixel;
flat out vec3 v_color;
flat out float v_radiusPixels;
out vec2 v_local;                             // pixels from the center
void main() {
  // One extra pixel around the disc holds the antialiased edge.
  float radiusPixels = a_radius / u_worldUnitsPerPixel;
  float quadPixels = radiusPixels + 1.0;
  v_local = a_corner * quadPixels;
  v_radiusPixels = radiusPixels;
  v_color = soften(unpackColor(a_color));
  gl_Position = toClip(a_center + a_corner * quadPixels * u_worldUnitsPerPixel);
}
`;

// Signed distance to the circle in pixels: coverage falls from 1 to 0 across one
// pixel at the edge, which gives a crisp, antialiased outline at any zoom.
export const CIRCLE_FRAGMENT_SHADER = `${FRAGMENT_HEADER}
flat in vec3 v_color;
flat in float v_radiusPixels;
in vec2 v_local;
uniform float u_opacity;
void main() {
  float coverage = clamp(v_radiusPixels - length(v_local) + 0.5, 0.0, 1.0);
  // A circle smaller than a pixel keeps its share of light instead of vanishing.
  coverage *= min(1.0, max(v_radiusPixels * 2.0, 0.35));
  if (coverage <= 0.0) {
    discard;
  }
  outColor = vec4(v_color, coverage * u_opacity);
}
`;

export const LINE_VERTEX_SHADER = `${VERTEX_HEADER}
layout(location = 0) in vec2 a_corner;        // x: -1 start … 1 end, y: -1…1 across
layout(location = 1) in vec2 a_start;
layout(location = 2) in vec2 a_end;
layout(location = 3) in float a_color;
uniform float u_halfWidth;                    // world units
flat out vec3 v_color;
void main() {
  vec2 along = a_end - a_start;
  float lengthAlong = length(along);
  vec2 direction = lengthAlong > 0.0 ? along / lengthAlong : vec2(1.0, 0.0);
  vec2 normal = vec2(-direction.y, direction.x);
  vec2 base = a_corner.x < 0.0 ? a_start : a_end;
  // Square caps: each end sticks out by half the width.
  vec2 world = base + direction * a_corner.x * u_halfWidth + normal * a_corner.y * u_halfWidth;
  v_color = soften(unpackColor(a_color));
  gl_Position = toClip(world);
}
`;

// Triangles: one color for the whole call, or one packed color per vertex that is
// interpolated across each triangle (a light that fades from its center).
export const TRIANGLE_VERTEX_SHADER = `${VERTEX_HEADER}
layout(location = 0) in vec2 a_position;
layout(location = 1) in float a_color;        // per vertex, only when u_useVertexColor is 1
uniform vec3 u_color;
uniform float u_useVertexColor;
out vec3 v_color;
void main() {
  v_color = u_useVertexColor > 0.5 ? unpackColor(a_color) : u_color;
  gl_Position = toClip(a_position);
}
`;

export const TRIANGLE_FRAGMENT_SHADER = `${FRAGMENT_HEADER}
in vec3 v_color;
uniform float u_opacity;
void main() {
  outColor = vec4(v_color, u_opacity);
}
`;
