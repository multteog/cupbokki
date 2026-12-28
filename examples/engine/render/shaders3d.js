// shaders3d.js: GLSL ES 3.00 sources of the 3D renderer. Interpolated colors, one
// directional light, one shadow map. The same vertex shaders serve the depth pass
// (u_viewProjection is then the light's matrix) and the color pass.

import { UNPACK_COLOR_CHUNK } from './shaders2d.js';

const VERTEX_HEADER = `#version 300 es
precision highp float;
uniform mat4 u_viewProjection;
${UNPACK_COLOR_CHUNK}
`;

// Boxes and spheres: a unit shape scaled, rotated by a quaternion and moved.
// A quaternion of all zeros rotates nothing, so zeroed memory is a valid instance.
export const SOLID_VERTEX_SHADER = `${VERTEX_HEADER}
layout(location = 0) in vec3 a_position;        // unit shape, -1…1
layout(location = 1) in vec3 a_normal;
layout(location = 2) in vec4 a_positionColor;   // x y z, color
layout(location = 3) in vec4 a_scale;           // half extents or radii x y z, unused
layout(location = 4) in vec4 a_rotation;        // quaternion x y z w
out vec3 v_world;
out vec3 v_normal;
out vec3 v_local;
out vec3 v_color;
vec3 rotate(vec4 quaternion, vec3 vector) {
  return vector + 2.0 * cross(quaternion.xyz, cross(quaternion.xyz, vector) + quaternion.w * vector);
}
void main() {
  vec3 world = a_positionColor.xyz + rotate(a_rotation, a_position * a_scale.xyz);
  v_world = world;
  v_normal = rotate(a_rotation, a_normal / max(a_scale.xyz, vec3(1e-6)));
  v_local = a_position;
  v_color = unpackColor(a_positionColor.w);
  gl_Position = u_viewProjection * vec4(world, 1.0);
}
`;

// Indexed meshes share area-weighted normals and vertex colors.
export const MESH_VERTEX_SHADER = `${VERTEX_HEADER}
layout(location = 0) in vec3 a_position;
layout(location = 1) in float a_color;          // per vertex, only when u_useVertexColor is 1
uniform vec3 u_color;
layout(location = 2) in vec3 a_normal;
uniform float u_useVertexColor;
out vec3 v_world;
out vec3 v_normal;
out vec3 v_local;
out vec3 v_color;
void main() {
  v_world = a_position;
  v_normal = dot(a_normal, a_normal) > 1e-24 ? normalize(a_normal) : vec3(0.0, 1.0, 0.0);
  v_local = vec3(0.0);
  v_color = u_useVertexColor > 0.5 ? unpackColor(a_color) : u_color;
  gl_Position = u_viewProjection * vec4(a_position, 1.0);
}
`;

// Line segments with a width in pixels, built from a quad in clip space.
export const LINE_VERTEX_SHADER = `${VERTEX_HEADER}
layout(location = 0) in vec2 a_corner;          // x: -1 start … 1 end, y: -1…1 across
layout(location = 1) in vec4 a_start;           // x y z, color
layout(location = 2) in vec4 a_end;             // x y z, unused
uniform vec2 u_viewport;                        // pixels
uniform float u_widthPixels;
out vec3 v_color;
void main() {
  const float NEAR_W = 0.0005;
  vec4 clipStart = u_viewProjection * vec4(a_start.xyz, 1.0);
  vec4 clipEnd = u_viewProjection * vec4(a_end.xyz, 1.0);
  // Cut the segment at the near plane, or the division below turns it inside out.
  if (clipStart.w < NEAR_W && clipEnd.w > NEAR_W) {
    clipStart = mix(clipStart, clipEnd, (NEAR_W - clipStart.w) / (clipEnd.w - clipStart.w));
  } else if (clipEnd.w < NEAR_W && clipStart.w > NEAR_W) {
    clipEnd = mix(clipEnd, clipStart, (NEAR_W - clipEnd.w) / (clipStart.w - clipEnd.w));
  }
  vec2 screenStart = clipStart.xy / clipStart.w * u_viewport;
  vec2 screenEnd = clipEnd.xy / clipEnd.w * u_viewport;
  vec2 along = screenEnd - screenStart;
  float lengthAlong = length(along);
  vec2 direction = lengthAlong > 0.0 ? along / lengthAlong : vec2(1.0, 0.0);
  vec2 normal = vec2(-direction.y, direction.x);
  vec4 clip = a_corner.x < 0.0 ? clipStart : clipEnd;
  clip.xy += normal * a_corner.y * u_widthPixels / u_viewport * clip.w;
  clip.z -= 0.0004 * clip.w;                    // stay visible on the surface it lies on
  v_color = unpackColor(a_start.w);
  gl_Position = clip;
}
`;

export const DEPTH_FRAGMENT_SHADER = `#version 300 es
precision highp float;
void main() {
}
`;

export const UNLIT_FRAGMENT_SHADER = `#version 300 es
precision highp float;
in vec3 v_color;
uniform float u_opacity;
out vec4 outColor;
void main() {
  outColor = vec4(v_color, u_opacity);
}
`;

// Ambient plus diffuse from one directional light, times the shadow. The shadow
// lookup moves the surface point along its normal by about a texel (more at
// grazing angles) instead of using a large depth bias: no acne on lit faces and
// the shadow still starts right at the foot of the object. Four compare taps with
// hardware bilinear filtering give an edge about one texel wide — soft at contact.
export const LIT_FRAGMENT_SHADER = `#version 300 es
precision highp float;
precision highp sampler2DShadow;
in vec3 v_world;
in vec3 v_normal;
in vec3 v_local;
in vec3 v_color;
uniform vec3 u_toLight;
uniform mat4 u_lightMatrix;
uniform sampler2DShadow u_shadowMap;
uniform float u_shadowTexel;          // 1 / shadow map size
uniform float u_normalBias;           // world size of one shadow texel
uniform float u_ambient;
uniform float u_pattern;              // 1: darken alternate octants (shows a sphere's rotation)
uniform float u_shadows;              // 0: no shadow lookup
uniform float u_opacity;
out vec4 outColor;

float shadowAt(vec3 world, vec3 normal, float facing) {
  float slope = sqrt(clamp(1.0 - facing * facing, 0.0, 1.0));
  vec3 biased = world + normal * u_normalBias * (0.6 + 1.8 * slope);
  vec4 lightClip = u_lightMatrix * vec4(biased, 1.0);
  vec3 coordinate = lightClip.xyz * 0.5 + 0.5;
  if (any(lessThan(coordinate, vec3(0.0))) || any(greaterThan(coordinate, vec3(1.0)))) {
    return 1.0;
  }
  float offset = 1.15 * u_shadowTexel;
  float sum = texture(u_shadowMap, coordinate + vec3(-offset, -offset, 0.0));
  sum += texture(u_shadowMap, coordinate + vec3(offset, -offset, 0.0));
  sum += texture(u_shadowMap, coordinate + vec3(-offset, offset, 0.0));
  sum += texture(u_shadowMap, coordinate + vec3(offset, offset, 0.0));
  return sum * 0.25;
}

void main() {
  vec3 normal = normalize(v_normal) * (gl_FrontFacing ? 1.0 : -1.0);
  float facing = dot(normal, u_toLight);
  float lit = 0.0;
  if (facing > 0.0) {
    lit = u_shadows > 0.5 ? shadowAt(v_world, normal, facing) : 1.0;
  }
  // Retain broad skylight on the shadowed side of curved surfaces.
  float diffuse = max(facing, 0.0) * mix(0.32, 1.0, lit);
  float sky = 0.5 + 0.5 * normal.y;
  float ambient = mix(u_ambient, 1.0, 0.29) * mix(0.76, 1.0, sky);
  vec3 color = v_color;
  if (u_pattern > 0.5) {
    color *= 0.97 + 0.03 * smoothstep(-0.08, 0.08, v_local.x * v_local.y * v_local.z);
  }
  vec3 tint = mix(vec3(0.65, 0.72, 0.94), vec3(0.93, 0.94, 1.0), sky);
  vec3 pastel = mix(color, vec3(1.0, 0.985, 0.965), 0.32);
  vec3 shade = pastel * ambient + tint * 0.155;
  outColor = vec4(mix(shade, pastel, diffuse), u_opacity);
}
`;
