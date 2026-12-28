// main.js: the page of the 2D pathfinding example — drawing and controls only. The searches are in engine/navigation
// (bokki script and JavaScript); scene.bokki and scene.js put them together.
//
// Left button: the tool chosen in the panel (send everyone to a goal, build walls, remove walls).
// Right or middle button: pan. Wheel: zoom. F: whole map. ?variant=grid|jump|mesh chooses the search at start.

import { runExample } from '../engine/core/application.js';
import { Camera2d } from '../engine/core/camera2d.js';
import { CIRCLE_INSTANCE_FLOATS, LINE_INSTANCE_FLOATS, createRenderer2d } from '../engine/render/renderer2d.js';
import { STATE_MASK, STATE_WALKING } from '../engine/navigation/agents.js';
import { MAP_SIZE, WAYPOINT_LIMIT, sceneDefinition } from './scene.js';

const WALL_COLOR = [0.66, 0.72, 0.81];
const FLOOR_COLOR = 0xf6f4ed;
const MESH_LINE_COLOR = 0x596fa4;
const GOAL_COLOR = 0xffffff;
const PATH_COLORS = [0xf26522, 0x42a5f5, 0xfbc02d, 0x4ece44, 0xa855f7, 0xf4807f, 0x26a69a, 0xff9d6a];
const SHOWN_PATH_COUNT = 160;
const BRUSH_RADIUS = 2.6;
const POSITION_FLOATS = 3;
const RECTANGLE_CORNERS = 4;
const HOME_MARGIN = 1.03;

/**
 * The polygons of a mesh as triangles (the floor) and their edges as line instances (the mesh, drawn faintly).
 *
 * @param {any} mesh a NavigationMesh
 * @returns {{ positions: Float32Array, indices: Uint32Array, lines: Float32Array, lineCount: number }}
 */
function createMeshGeometry(mesh) {
  const polygonCount = mesh.polygonCount;
  const positions = new Float32Array(polygonCount * RECTANGLE_CORNERS * 2);
  const indices = new Uint32Array(polygonCount * 6);
  const lines = new Float32Array(polygonCount * RECTANGLE_CORNERS * LINE_INSTANCE_FLOATS);
  for (let polygon = 0; polygon < polygonCount; polygon += 1) {
    const first = polygon * RECTANGLE_CORNERS;
    for (let corner = 0; corner < RECTANGLE_CORNERS; corner += 1) {
      const next = (corner + 1) % RECTANGLE_CORNERS;
      const x = mesh.polygonCorners[(first + corner) * 3];
      const y = mesh.polygonCorners[(first + corner) * 3 + 1];
      positions[(first + corner) * 2] = x;
      positions[(first + corner) * 2 + 1] = y;
      lines.set([x, y, mesh.polygonCorners[(first + next) * 3], mesh.polygonCorners[(first + next) * 3 + 1], MESH_LINE_COLOR],
        (first + corner) * LINE_INSTANCE_FLOATS);
    }
    indices.set([first, first + 1, first + 2, first, first + 2, first + 3], polygon * 6);
  }
  return { positions, indices, lines, lineCount: polygonCount * RECTANGLE_CORNERS };
}

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,
  maximumStepsPerFrame: 1,

  setup({ canvas, input, panel, getBackend, getConfiguration, reconfigure }) {
    const renderer = createRenderer2d(canvas);
    const camera = new Camera2d();
    const showWholeMap = () => camera.fit(0, 0, MAP_SIZE, MAP_SIZE, renderer.aspectRatio(), HOME_MARGIN);
    showWholeMap();
    camera.attach(input, canvas, { panButtons: 6 });
    input.onKeyDown('KeyF', showWholeMap);

    let tool = 'goal';
    let shownMode = getConfiguration().mode;
    let showMesh = shownMode === 'mesh';
    let showPaths = true;
    let geometry = null;
    let geometryMesh = null;
    const goalMarker = new Float32Array(2 * CIRCLE_INSTANCE_FLOATS);
    let goalMarkerCount = 0;
    const pathLines = new Float32Array(SHOWN_PATH_COUNT * WAYPOINT_LIMIT * LINE_INSTANCE_FLOATS);

    // The search is the scene's variant: the engine's panel offers it and ?variant=… chooses it.
    panel.addConfigurationSlider('density', 'obstacle density', { minimum: 0, maximum: 1, step: 0.05 });
    panel.addButton('new map', () => reconfigure({ seed: getConfiguration().seed + 1 }));
    panel.addSelect('left button', [
      { value: 'goal', label: 'goal for everyone' }, { value: 'wall', label: 'build walls' }, { value: 'erase', label: 'remove walls' },
    ], tool, (value) => { tool = value; });
    const meshCheckbox = panel.addCheckbox('show nav-mesh', showMesh, (value) => { showMesh = value; });
    panel.addCheckbox('show paths', showPaths, (value) => { showPaths = value; });

    const useTool = (pointer, isFirstTouch) => {
      const backend = getBackend();
      const [x, y] = camera.screenToWorld(pointer.x, pointer.y, canvas.clientWidth, canvas.clientHeight);
      if (tool === 'goal') {
        if (isFirstTouch && backend.setCommonGoal(x, y)) {
          goalMarker.set([Math.floor(x) + 0.5, Math.floor(y) + 0.5, 1.9, GOAL_COLOR, Math.floor(x) + 0.5, Math.floor(y) + 0.5, 1.2, 0x111318]);
          goalMarkerCount = 2;
        }
      } else {
        backend.paint(x, y, BRUSH_RADIUS, tool === 'wall' ? 0 : 1);
      }
    };
    input.onPointerDown((pointer, event) => { if (event.button === 0) { useTool(pointer, true); } });
    input.onDrag((deltaX, deltaY, pointer) => { if ((pointer.buttons & 1) !== 0) { useTool(pointer, false); } });

    /**
     * The remaining way of the first agents as line instances.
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
        const first = agent * WAYPOINT_LIMIT * POSITION_FLOATS;
        for (let cursor = waypointCursors[agent]; cursor < waypointCounts[agent]; cursor += 1) {
          const toX = waypoints[first + cursor * POSITION_FLOATS];
          const toY = waypoints[first + cursor * POSITION_FLOATS + 1];
          pathLines.set([fromX, fromY, toX, toY, PATH_COLORS[agent & 7]], lineCount * LINE_INSTANCE_FLOATS);
          lineCount += 1;
          fromX = toX;
          fromY = toY;
        }
      }
      return lineCount;
    };

    return {
      beforeStep(backend) {
        backend.commitMap();
      },

      onInitialize(backend, configuration) {
        goalMarkerCount = 0;
        if (configuration.mode !== shownMode) {
          // The nav-mesh is shown with the search that uses it.
          shownMode = configuration.mode;
          showMesh = shownMode === 'mesh';
          meshCheckbox.checked = showMesh;
        }
      },

      onResize: showWholeMap,

      render({ backend }) {
        backend.commitMap();
        if (backend.mesh !== geometryMesh) {
          geometryMesh = backend.mesh;
          geometry = createMeshGeometry(geometryMesh);
        }
        renderer.begin(camera, WALL_COLOR);
        renderer.drawIndexedTriangles(geometry.positions, geometry.positions.length / 2, geometry.indices, geometry.indices.length, FLOOR_COLOR, 1);
        if (showMesh) {
          renderer.drawLines(geometry.lines, geometry.lineCount, { widthPixels: 1, opacity: 0.32 });
        }
        if (showPaths) {
          renderer.drawLines(pathLines, fillPathLines(backend), { widthPixels: 1.25, opacity: 0.6 });
        }
        renderer.drawCircles(goalMarker, goalMarkerCount);
        renderer.drawCircles(backend.buffers.circles, backend.counts.circles);
        renderer.end();
      },

      onStatus(statusPanel, backend) {
        const status = window.example ? window.example.status() : null;
        const queries = backend.values.queries;
        if (status && queries > 0) {
          statusPanel.setValue('µs per query', (status.step.mean * 1000) / queries);
        }
        statusPanel.setValue('agents', backend.counts.circles);
        statusPanel.setValue('mesh polygons', backend.mesh ? backend.mesh.polygonCount : 0);
        statusPanel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
