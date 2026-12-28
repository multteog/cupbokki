// main.js: the page of the 3D pathfinding example — drawing and controls only. The searches are in engine/navigation
// (bokki script and JavaScript); scene.bokki and scene.js put them together.
//
// Left drag orbits, right or middle drag pans, the wheel zooms. A click on the terrain sends every agent there.

import { runExample } from '../engine/core/application.js';
import { Camera3d } from '../engine/core/camera3d.js';
import { intersectRayWithSurface, onClick, pointerRay } from '../engine/core/picking.js';
import { LINE3D_INSTANCE_FLOATS, SOLID_INSTANCE_FLOATS, createRenderer3d } from '../engine/render/renderer3d.js';
import { STATE_MASK, STATE_WALKING } from '../engine/navigation/agents.js';
import { heightAt, locate, ABSENT } from '../engine/navigation/navigation_mesh.js';
import { LEVEL_HEIGHT, createTerrainGeometry } from '../engine/navigation/terrain_generator.js';
import { TERRAIN_SIZE, WAYPOINT_LIMIT, sceneDefinition, worldFor } from './scene.js';

const SKY = [0.86, 0.91, 0.97];
const GROUND_COLOR = 0xe5e2dc;
const TERRAIN_PALETTE = { levels: [0xc9c2ae, 0xa9bd92, 0x8fb0c4, 0xd8b98c], ramp: 0xe6d9a8, cliff: 0x857d70 };
const BLOCK_COLOR = 0x9c5b45;
const MESH_LINE_COLOR = 0x2f5d8a;
const GOAL_COLOR = 0xffffff;
const PATH_COLORS = [0xf26522, 0x2196f3, 0xfbc02d, 0x388e3c, 0x9c27b0, 0xe91e63, 0x009090, 0xff7043];
const SHOWN_PATH_COUNT = 96;
const PATH_LIFT = 0.12;
const POSITION_FLOATS = 3;
const RAY_LENGTH = 900;

/**
 * The blocks of a terrain as box instances.
 *
 * @param {any} terrain
 * @returns {Float32Array}
 */
function createBlockInstances(terrain) {
  const boxes = new Float32Array(terrain.blocks.length * SOLID_INSTANCE_FLOATS);
  terrain.blocks.forEach((block, index) => {
    const halfX = (block.endX - block.firstX) / 2;
    const halfY = (block.endY - block.firstY) / 2;
    boxes.set([
      block.firstX + halfX, block.level * LEVEL_HEIGHT + block.tall / 2, block.firstY + halfY, BLOCK_COLOR,
      halfX, block.tall / 2, halfY, 0, 0, 0, 0, 1,
    ], index * SOLID_INSTANCE_FLOATS);
  });
  return boxes;
}

/**
 * The edges of the mesh polygons as line instances a little above the surface.
 *
 * @param {any} mesh a NavigationMesh
 * @returns {{ lines: Float32Array, lineCount: number }}
 */
function createMeshLines(mesh) {
  const lines = new Float32Array(mesh.cornerCount * LINE3D_INSTANCE_FLOATS);
  let lineCount = 0;
  for (let polygon = 0; polygon < mesh.polygonCount; polygon += 1) {
    const first = mesh.polygonFirstCorner[polygon];
    const end = mesh.polygonFirstCorner[polygon + 1];
    for (let corner = first; corner < end; corner += 1) {
      const next = corner + 1 < end ? corner + 1 : first;
      lines.set([
        mesh.polygonCorners[corner * 3], mesh.polygonCorners[corner * 3 + 2] + 0.05, mesh.polygonCorners[corner * 3 + 1], MESH_LINE_COLOR,
        mesh.polygonCorners[next * 3], mesh.polygonCorners[next * 3 + 2] + 0.05, mesh.polygonCorners[next * 3 + 1], 0,
      ], lineCount * LINE3D_INSTANCE_FLOATS);
      lineCount += 1;
    }
  }
  return { lines, lineCount };
}

/**
 * Where a ray first meets the walkable surface. The mesh answers for the level the ray is passing, so a terrace
 * above another one is found as well.
 *
 * @param {any} mesh
 * @param {{ origin: ArrayLike<number>, direction: ArrayLike<number> }} ray in renderer coordinates (y is up)
 * @returns {{ x: number, y: number } | null} the middle of the cell that was hit, in the ground plane of the mesh
 */
function pickSurface(mesh, ray) {
  const hit = intersectRayWithSurface(ray, (x, z, rayHeight) => {
    const polygon = locate(mesh, x, z, rayHeight);
    return polygon === ABSENT ? null : heightAt(mesh, polygon, x, z);
  }, { maximumDistance: RAY_LENGTH });
  return hit ? { x: Math.floor(hit.point[0]) + 0.5, y: Math.floor(hit.point[2]) + 0.5 } : null;
}

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,
  maximumStepsPerFrame: 2,

  setup({ canvas, input, panel, getBackend, getConfiguration, reconfigure }) {
    const renderer = createRenderer3d(canvas);
    const camera = new Camera3d({ yaw: 0.62, pitch: 0.72, far: 2000 });
    // The whole terrain, whatever the shape of the canvas.
    const fitCamera = () => camera.fitSphere([TERRAIN_SIZE / 2, 0, TERRAIN_SIZE / 2], TERRAIN_SIZE * 0.62, canvas.clientWidth / Math.max(1, canvas.clientHeight));
    fitCamera();
    input.onKeyDown('KeyF', fitCamera);
    camera.attach(input, canvas);
    renderer.setLight({ direction: [-0.72, -0.7, -0.42], ambient: 0.34 });
    renderer.setSceneBounds([0, -0.5, 0], [TERRAIN_SIZE, 4 * LEVEL_HEIGHT + 2, TERRAIN_SIZE]);
    renderer.setGround({ height: -0.06, color: GROUND_COLOR });
    const terrainMesh = renderer.createMesh();

    let world = null;
    let blocks = new Float32Array(0);
    let meshLines = { lines: new Float32Array(0), lineCount: 0 };
    let showMesh = false;
    let showPaths = true;
    const goalMarker = new Float32Array(SOLID_INSTANCE_FLOATS);
    let goalMarkerCount = 0;
    const pathLines = new Float32Array(SHOWN_PATH_COUNT * WAYPOINT_LIMIT * LINE3D_INSTANCE_FLOATS);

    panel.addConfigurationSlider('density', 'obstacle density', { minimum: 0, maximum: 1, step: 0.05 });
    panel.addButton('new terrain', () => reconfigure({ seed: getConfiguration().seed + 1 }));
    panel.addCheckbox('show nav-mesh', showMesh, (value) => { showMesh = value; });
    panel.addCheckbox('show paths', showPaths, (value) => { showPaths = value; });

    // A click, not the drag that turns the camera, sends everyone to the clicked spot.
    onClick(input, (pointer) => {
      const backend = getBackend();
      const point = pickSurface(backend.mesh, pointerRay(camera, pointer, canvas));
      if (point && backend.setCommonGoal(point.x, point.y)) {
        const height = heightAt(backend.mesh, locate(backend.mesh, point.x, point.y, 0), point.x, point.y);
        goalMarker.set([point.x, height + 1.6, point.y, GOAL_COLOR, 0.35, 1.6, 0.35, 0, 0, 0, 0, 1]);
        goalMarkerCount = 1;
      }
    });

    /**
     * The remaining way of the first agents as line instances just above the surface.
     *
     * @param {any} backend
     * @returns {number} lines written
     */
    const fillPathLines = (backend) => {
      const { positions, waypoints, waypointCounts, waypointCursors, states } = backend.buffers;
      const shown = Math.min(SHOWN_PATH_COUNT, states.length);
      let lineCount = 0;
      for (let agent = 0; agent < shown; agent += 1) {
        if ((states[agent] & STATE_MASK) !== STATE_WALKING) {
          continue;
        }
        let fromX = positions[agent * POSITION_FLOATS];
        let fromY = positions[agent * POSITION_FLOATS + 1];
        let fromHeight = positions[agent * POSITION_FLOATS + 2];
        const first = agent * WAYPOINT_LIMIT * POSITION_FLOATS;
        for (let cursor = waypointCursors[agent]; cursor < waypointCounts[agent]; cursor += 1) {
          const toX = waypoints[first + cursor * POSITION_FLOATS];
          const toY = waypoints[first + cursor * POSITION_FLOATS + 1];
          const toHeight = waypoints[first + cursor * POSITION_FLOATS + 2];
          pathLines.set([fromX, fromHeight + PATH_LIFT, fromY, PATH_COLORS[agent & 7], toX, toHeight + PATH_LIFT, toY, 0],
            lineCount * LINE3D_INSTANCE_FLOATS);
          lineCount += 1;
          fromX = toX;
          fromY = toY;
          fromHeight = toHeight;
        }
      }
      return lineCount;
    };

    return {
      onInitialize(backend, configuration) {
        const nextWorld = worldFor(configuration);
        goalMarkerCount = 0;
        if (nextWorld === world) {
          return;
        }
        world = nextWorld;
        const geometry = createTerrainGeometry(world.terrain, TERRAIN_PALETTE);
        terrainMesh.update(geometry.positions, geometry.vertexCount, geometry.indices, geometry.indexCount, geometry.colors);
        blocks = createBlockInstances(world.terrain);
        meshLines = createMeshLines(world.mesh);
      },

      onResize: fitCamera,

      render({ backend }) {
        renderer.begin(camera, SKY);
        renderer.drawMesh(terrainMesh, TERRAIN_PALETTE.levels[0]);
        renderer.drawBoxes(blocks, blocks.length / SOLID_INSTANCE_FLOATS);
        renderer.drawSpheres(backend.buffers.solids, backend.counts.spheres, { pattern: false });
        renderer.drawBoxes(goalMarker, goalMarkerCount);
        if (showMesh) {
          renderer.drawLines(meshLines.lines, meshLines.lineCount, { widthPixels: 1 });
        }
        if (showPaths) {
          renderer.drawLines(pathLines, fillPathLines(backend), { widthPixels: 1.75 });
        }
        renderer.end();
      },

      onStatus(statusPanel, backend) {
        const status = window.example ? window.example.status() : null;
        const queries = backend.values.queries;
        if (status && queries > 0) {
          statusPanel.setValue('µs per query', (status.step.mean * 1000) / queries);
        }
        statusPanel.setValue('agents', backend.counts.spheres);
        statusPanel.setValue('mesh polygons', backend.mesh ? backend.mesh.polygonCount : 0);
        statusPanel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
