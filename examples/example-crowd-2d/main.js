// main.js: the page of the 2D crowd example — drawing, the scenario and tool controls, and the pointer that sets goals, attracts or repels.

import { runExample } from '../engine/core/application.js';
import { Camera2d } from '../engine/core/camera2d.js';
import { COLOR_BY_GROUP, COLOR_BY_SPEED, COLOR_BY_STATE } from '../engine/crowd/appearance.js';
import { cellRuns, runRectangles } from '../engine/crowd/arena.js';
import { WALL } from '../engine/crowd/flow_field.js';
import * as crowdModule from '../engine/crowd/planar_crowd.js';
import { createRenderer2d } from '../engine/render/renderer2d.js';
import { sceneDefinition } from './scene.js';
import { FIELD_COUNT, arenaFor, setCommonGoal } from './scenarios.js';

const BACKGROUND = [0.935, 0.944, 0.96];
const FLOOR_COLOR = 0xe4e9f0;
const WALL_COLOR = 0x596273;
const GOAL_COLOR = 0x3f8f63;
const ATTRACTOR_COLOR = 0x5fd38a;
const REPELLER_COLOR = 0xff4d4d;
const TOOL_GOAL = 'goal';
const TOOL_ATTRACT = 'attract';
const TOOL_REPEL = 'repel';
const COLOR_MODES = { group: COLOR_BY_GROUP, speed: COLOR_BY_SPEED, state: COLOR_BY_STATE };

runExample({
  definition: sceneDefinition,
  baseUrl: import.meta.url,

  setup({ canvas, input, panel, getBackend, getConfiguration }) {
    const renderer = createRenderer2d(canvas);
    const camera = new Camera2d({ halfHeight: 60 });
    // The left button belongs to the tool; right or middle drag pans, the wheel zooms.
    camera.attach(input, canvas, { panButtons: 6 });

    let arena = arenaFor(getConfiguration());
    let floor = new Float32Array(6);
    let walls = new Float32Array(0);
    let wallCount = 0;
    let goalRectangles = new Float32Array(0);
    let goalCount = 0;
    let paths = new Float32Array(0);
    let tool = TOOL_GOAL;
    let colorMode = 'group';
    let avoidanceOverride = null;
    const influenceCircle = new Float32Array(4);

    const fitCamera = () => {
      const half = (arena.columns * arena.cellSize) / 2;
      camera.fit(-half, -half, half, half, renderer.aspectRatio(), 1.03);
    };
    input.onKeyDown('KeyF', fitCamera);

    const rebuildGoalRectangles = (backend) => {
      const cellCount = arena.columns * arena.rows;
      const merged = new Uint8Array(cellCount);
      const { goals } = backend.buffers;
      for (let route = 0; route < FIELD_COUNT; route += 1) {
        for (let cell = 0; cell < cellCount; cell += 1) {
          merged[cell] |= goals[route * cellCount + cell];
        }
      }
      const runs = cellRuns(merged, arena, (value) => value !== 0);
      goalRectangles = runRectangles(runs, arena, GOAL_COLOR);
      goalCount = runs.length;
      paths = runRectangles(cellRuns(backend.buffers.corridors, arena, v => v !== 0), arena, 0xe8a35a);
    };

    const applyOverrides = (backend) => {
      const { parameters } = backend.buffers;
      parameters[crowdModule.COLOR_MODE] = COLOR_MODES[colorMode];
      if (avoidanceOverride !== null) {
        parameters[crowdModule.AVOIDANCE] = avoidanceOverride ? 1 : 0;
      }
      backend.refreshCircles();
    };

    // The scenario is the scene's variant: the engine's panel offers it and ?variant=… chooses it.
    let shownScenario = getConfiguration().scenario;
    panel.addSelect('left button', [
      { value: TOOL_GOAL, label: 'set a goal for all' },
      { value: TOOL_ATTRACT, label: 'attract (hold)' },
      { value: TOOL_REPEL, label: 'repel and panic (hold)' },
    ], tool, (value) => { tool = value; });
    panel.addSelect('color', ['group', 'speed', 'state'], colorMode, (value) => {
      colorMode = value;
      applyOverrides(getBackend());
    });
    const avoidanceCheckbox = panel.addCheckbox('collision avoidance', true, (value) => {
      avoidanceOverride = value;
      applyOverrides(getBackend());
    });

    const pointerWorld = (pointer) => camera.screenToWorld(pointer.x, pointer.y, canvas.clientWidth, canvas.clientHeight);
    const setInfluence = (pointer, strength) => {
      const { parameters } = getBackend().buffers;
      const [x, y] = pointerWorld(pointer);
      parameters[crowdModule.INFLUENCE_X] = x;
      parameters[crowdModule.INFLUENCE_Y] = y;
      parameters[crowdModule.INFLUENCE_STRENGTH] = strength;
    };
    const influenceStrengthOf = () => (tool === TOOL_ATTRACT ? 0.85 : tool === TOOL_REPEL ? -1 : 0);
    input.onPointerDown((pointer, event) => {
      if (event.button !== 0) {
        return;
      }
      if (tool === TOOL_GOAL) {
        const backend = getBackend();
        const [x, y] = pointerWorld(pointer);
        setCommonGoal(backend.buffers, arena, x, y);
        backend.rebuild();
        rebuildGoalRectangles(backend);
      } else {
        setInfluence(pointer, influenceStrengthOf());
      }
    });
    input.onPointerMove((pointer) => {
      if ((pointer.buttons & 1) !== 0 && tool !== TOOL_GOAL) {
        setInfluence(pointer, influenceStrengthOf());
      }
    });
    input.onPointerUp((pointer, event) => {
      if (event.button === 0) {
        getBackend().buffers.parameters[crowdModule.INFLUENCE_STRENGTH] = 0;
      }
    });

    return {
      onInitialize(backend, configuration) {
        arena = arenaFor(configuration);
        if (configuration.scenario !== shownScenario) {
          // Another scenario decides for itself whether agents avoid each other.
          shownScenario = configuration.scenario;
          avoidanceOverride = null;
        }
        const half = (arena.columns * arena.cellSize) / 2;
        floor = new Float32Array([0, 0, half, half, 0, FLOOR_COLOR]);
        const runs = cellRuns(backend.buffers.baseCosts, arena, (value) => value === WALL);
        walls = runRectangles(runs, arena, WALL_COLOR);
        wallCount = runs.length;
        rebuildGoalRectangles(backend);
        avoidanceCheckbox.checked = avoidanceOverride ?? backend.buffers.parameters[crowdModule.AVOIDANCE] !== 0;
        applyOverrides(backend);
        fitCamera();
      },

      onResize: fitCamera,

      render({ backend }) {
        const { parameters } = backend.buffers;
        renderer.begin(camera, BACKGROUND);
        renderer.drawRectangles(floor, 1);
        renderer.drawRectangles(paths, paths.length / 6, { opacity: 0.78 });
        renderer.drawRectangles(goalRectangles, goalCount, { opacity: 0.55 });
        renderer.drawRectangles(walls, wallCount);
        const strength = parameters[crowdModule.INFLUENCE_STRENGTH];
        if (strength !== 0) {
          influenceCircle.set([parameters[crowdModule.INFLUENCE_X], parameters[crowdModule.INFLUENCE_Y],
            parameters[crowdModule.INFLUENCE_RADIUS], strength > 0 ? ATTRACTOR_COLOR : REPELLER_COLOR]);
          renderer.drawCircles(influenceCircle, 1, { opacity: 0.16 });
        }
        renderer.drawCircles(backend.buffers.circles, backend.counts.circles);
        renderer.end();
      },

      onStatus() {
        panel.setValue('draw calls', renderer.drawCallCount());
      },
    };
  },
});
