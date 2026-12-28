// main.js: the page of the 2D ray casting example — draws walls, the visibility polygons of the lights and the
// first-person strip, and lets the pointer carry the first light. The ray casting is in scene.bokki (WASM) and
// scene.js (JavaScript).

import { runExample } from '../engine/core/application.js';
import { Camera2d } from '../engine/core/camera2d.js';
import { packColor } from '../engine/core/color.js';
import {
  BLEND_ADD, CIRCLE_INSTANCE_FLOATS, LINE_INSTANCE_FLOATS, RECTANGLE_INSTANCE_FLOATS, createRenderer2d,
} from '../engine/render/renderer2d.js';
import { createFirstPersonView } from './first_person_view.js';
import { generateScene, sceneDefinition } from './scene.js';

const BACKGROUND = [0.135, 0.16, 0.24];
const WALL_COLOR = packColor(0.27, 0.3, 0.37);
const SHAPE_COLOR = packColor(0.62, 0.72, 0.86);
const VIEWER_COLOR = packColor(1, 1, 1);
const LIGHT_COLORS = [0xffd27a, 0xff9a5a, 0x6fd3ff, 0x8dff9a, 0xff7ad9, 0xb9a3ff];
const LIGHT_FLOATS = 4;
const HEADING_SPEED = 0.35;
const TILE_MAP_MODE = 3;
const FALLOFF_LIMIT = 30;
const FALLOFF_SHADES = 64;
const LIGHT_STRENGTH = 2.0;
const STRIP_HEIGHT_SHARE = 0.16;
const STRIP_GAP = 2;
const MINIMUM_LIGHT_OPACITY = 0.05;
const MAXIMUM_LIGHT_OPACITY = 0.75;

/**
 * Every light color in FALLOFF_SHADES brightness steps from black to full, packed: the color of a polygon vertex
 * is looked up by how far from its light it is.
 */
const LIGHT_SHADES = LIGHT_COLORS.map((color) => {
  const shades = new Float32Array(FALLOFF_SHADES + 1);
  for (let shade = 0; shade <= FALLOFF_SHADES; shade += 1) {
    const share = shade / FALLOFF_SHADES;
    shades[shade] = packColor((((color >> 16) & 255) / 255) * share, (((color >> 8) & 255) / 255) * share, ((color & 255) / 255) * share);
  }
  return shades;
});

/**
 * The triangles of `lights` visibility polygons that follow each other in one vertex array: per polygon its center
 * (vertex 0) and raysPerLight points around it.
 *
 * @param {number} lights
 * @param {number} raysPerLight
 * @returns {Uint32Array}
 */
function createFanIndices(lights, raysPerLight) {
  const indices = new Uint32Array(lights * raysPerLight * 3);
  let position = 0;
  for (let light = 0; light < lights; light += 1) {
    const center = light * (raysPerLight + 1);
    for (let ray = 0; ray < raysPerLight; ray += 1) {
      indices[position] = center;
      indices[position + 1] = center + 1 + ray;
      indices[position + 2] = center + 1 + ((ray + 1) % raysPerLight);
      position += 3;
    }
  }
  return indices;
}

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,

  setup({ canvas, input, panel, getConfiguration }) {
    const renderer = createRenderer2d(canvas);
    const [mapColumns, mapRows] = sceneDefinition.mapSize;
    const camera = new Camera2d();
    // The first-person strip lies below the map, as wide as the map; the camera shows both.
    const stripHeight = mapColumns * STRIP_HEIGHT_SHARE;
    const stripBottom = -(stripHeight + STRIP_GAP);
    const fitCamera = () => camera.fit(0, showFirstPerson ? stripBottom : 0, mapColumns, mapRows, renderer.aspectRatio(), 1.03);
    camera.attach(input, canvas);
    input.onKeyDown('KeyF', fitCamera);

    const pointer = { x: 0, y: 0, moved: false };
    input.onPointerMove((state) => {
      if (state.buttons === 0) {
        [pointer.x, pointer.y] = camera.screenToWorld(state.x, state.y, canvas.clientWidth, canvas.clientHeight);
        pointer.moved = true;
      }
    });

    let showPolygons = true;
    let showFirstPerson = true;
    // How walls are found is the scene's variant: the engine's panel offers it and ?variant=… chooses it.
    panel.addConfigurationSelect('raysPerLight', 'rays per light', [128, 256, 512, 1024, 2048]);
    panel.addConfigurationSelect('shapes', 'shapes', [0, 30, 120, 480, 1920]);
    panel.addConfigurationSelect('reach', 'light reach', [12, 24, { value: 250, label: 'unlimited' }]);
    panel.addCheckbox('light polygons', showPolygons, (value) => { showPolygons = value; });
    panel.addCheckbox('first-person view', showFirstPerson, (value) => {
      showFirstPerson = value;
      fitCamera();
    });

    const firstPerson = createFirstPersonView();
    let scene = generateScene(getConfiguration());
    let walls = new Float32Array(0);
    let wallCount = 0;
    let shapeLines = new Float32Array(0);
    let fanIndices = new Uint32Array(0);
    let polygonColors = new Float32Array(0);
    let falloffDistance = FALLOFF_LIMIT;
    let lightCircles = new Float32Array(0);
    const viewerLines = new Float32Array(2 * LINE_INSTANCE_FLOATS);
    const viewerRing = new Float32Array(2 * CIRCLE_INSTANCE_FLOATS);

    const groupStart = (group, lights) => Math.floor((group * lights) / LIGHT_COLORS.length);

    return {
      onInitialize(backend, configuration) {
        scene = generateScene(configuration);
        fitCamera();
        wallCount = scene.tiles.reduce((total, tile) => total + (tile !== 0 ? 1 : 0), 0);
        walls = new Float32Array(wallCount * RECTANGLE_INSTANCE_FLOATS);
        let wall = 0;
        scene.tiles.forEach((tile, index) => {
          if (tile !== 0) {
            walls.set([(index % scene.columns) + 0.5, Math.floor(index / scene.columns) + 0.5, 0.5, 0.5, 0, WALL_COLOR], wall * RECTANGLE_INSTANCE_FLOATS);
            wall += 1;
          }
        });
        const shapeSegments = scene.segmentCount - scene.tileSegmentCount;
        shapeLines = new Float32Array(shapeSegments * LINE_INSTANCE_FLOATS);
        for (let index = 0; index < shapeSegments; index += 1) {
          const segment = scene.tileSegmentCount + index;
          shapeLines.set([
            scene.startX[segment], scene.startY[segment],
            scene.startX[segment] + scene.deltaX[segment], scene.startY[segment] + scene.deltaY[segment], SHAPE_COLOR,
          ], index * LINE_INSTANCE_FLOATS);
        }
        fanIndices = createFanIndices(scene.lightCount, scene.raysPerLight);
        polygonColors = new Float32Array(scene.lightCount * (scene.raysPerLight + 1));
        falloffDistance = Math.min(configuration.reach, FALLOFF_LIMIT);
        lightCircles = new Float32Array(scene.lightCount * CIRCLE_INSTANCE_FLOATS);
      },

      beforeStep(backend) {
        const insideMap = pointer.x > 1 && pointer.y > 1 && pointer.x < mapColumns - 1 && pointer.y < mapRows - 1;
        backend.setPointer(pointer.x, pointer.y, pointer.moved && input.pointer.inside && insideMap ? 1 : 0);
      },

      onResize: fitCamera,

      render({ backend, timeSeconds }) {
        const { lights, polygons, hitDistance, hitIdentifier, hitNormalX } = backend.buffers;
        const lightCount = backend.counts.lights;
        const raysPerLight = backend.counts.raysPerLight;
        const pointsPerLight = raysPerLight + 1;
        renderer.begin(camera, BACKGROUND);

        if (showPolygons) {
          // Light adds up: every polygon is brightest at its light and fades to black at falloffDistance, and all
          // of them are one additive draw call, so that where many lights reach, their colors sum instead of
          // covering each other.
          const shadesPerDistance = FALLOFF_SHADES / falloffDistance;
          for (let group = 0; group < LIGHT_COLORS.length; group += 1) {
            const shades = LIGHT_SHADES[group];
            for (let light = groupStart(group, lightCount); light < groupStart(group + 1, lightCount); light += 1) {
              const firstPoint = light * pointsPerLight;
              const firstRay = light * raysPerLight;
              polygonColors[firstPoint] = shades[FALLOFF_SHADES];
              for (let ray = 0; ray < raysPerLight; ray += 1) {
                const shade = FALLOFF_SHADES - hitDistance[firstRay + ray] * shadesPerDistance;
                polygonColors[firstPoint + 1 + ray] = shades[shade > 0 ? shade | 0 : 0];
              }
            }
          }
          const opacity = Math.max(MINIMUM_LIGHT_OPACITY, Math.min(MAXIMUM_LIGHT_OPACITY, LIGHT_STRENGTH / Math.sqrt(lightCount)));
          renderer.drawIndexedTriangles(
            polygons, lightCount * pointsPerLight, fanIndices, lightCount * raysPerLight * 3, LIGHT_COLORS[0],
            { opacity, blend: BLEND_ADD, colors: polygonColors },
          );
        }
        renderer.drawRectangles(walls, wallCount);
        renderer.drawLines(shapeLines, shapeLines.length / LINE_INSTANCE_FLOATS, { widthPixels: 1.5 });

        for (let group = 0; group < LIGHT_COLORS.length; group += 1) {
          for (let light = groupStart(group, lightCount); light < groupStart(group + 1, lightCount); light += 1) {
            lightCircles.set([lights[light * LIGHT_FLOATS], lights[light * LIGHT_FLOATS + 1], 0.22, LIGHT_COLORS[group]], light * CIRCLE_INSTANCE_FLOATS);
          }
        }
        renderer.drawCircles(lightCircles, lightCount);

        if (showFirstPerson) {
          // The first light is the viewer; it looks around slowly. Its field of view is drawn on the map as well.
          const heading = timeSeconds * HEADING_SPEED;
          const anglePerRay = (2 * Math.PI) / raysPerLight;
          const middleRay = Math.round(heading / anglePerRay - 0.5);
          const quarter = Math.round(raysPerLight / 8);
          [quarter, -quarter].forEach((offset, edge) => {
            const ray = (((middleRay + offset) % raysPerLight) + raysPerLight) % raysPerLight;
            viewerLines.set([lights[0], lights[1], polygons[(ray + 1) * 2], polygons[(ray + 1) * 2 + 1], VIEWER_COLOR], edge * LINE_INSTANCE_FLOATS);
          });
          renderer.drawLines(viewerLines, 2, { widthPixels: 1.25, opacity: 0.8 });
          viewerRing.set([lights[0], lights[1], 0.55, VIEWER_COLOR, lights[0], lights[1], 0.36, LIGHT_COLORS[0]]);
          renderer.drawCircles(viewerRing, 2);

          const rectangles = firstPerson.fill({
            hitDistance, hitIdentifier, hitNormalX, raysPerLight, heading,
            tileSegmentCount: scene.tileSegmentCount,
            tilesOnly: getConfiguration().mode === TILE_MAP_MODE,
            left: 0,
            bottom: stripBottom,
            width: mapColumns,
            height: stripHeight,
          });
          renderer.drawRectangles(firstPerson.instances, rectangles);
        }
        renderer.end();
      },

      onStatus() {
        panel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
