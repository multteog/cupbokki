import { t, sceneText, setupNavigation } from './i18n.js';
// application.js: what every example page runs — loads both backends, then either
// the benchmark (?bench=1) or the live scene: a frame loop with a fixed simulation
// step, the status panel, the backend toggle and the keys. An example's main.js
// supplies only its scene definition and how to draw it.
//
// Time per step is measured with performance.now() around backend.step() alone —
// no rendering, no state copying. See status/benchmark.js for the caveat about
// timer resolution; the panel shows the mean over the last 120 steps, which stays
// meaningful even when a single step is shorter than the timer's resolution.
// "render" is the CPU time of the example's render function (uploading buffers and
// issuing draw calls); the GPU finishes the frame asynchronously.
//
// What is read when: backend.step() every step; backend.buffers and backend.counts
// by the example's render every frame; backend.values and the example's onStatus
// only when the panel refreshes (five times a second) — a `values` getter may
// allocate, so nothing reads it per step or per frame.

import {
  BACKEND_WASM, BackendSwitcher, createConfiguration, createSceneBackends, listVariantNames, matchVariant,
  resolveVariant, snapCount,
} from './backend.js';
import { createInput } from './input.js';
import { parseUrlParameters } from './url_parameters.js';
import { loadWasmModule } from './wasm_loader.js';
import { runBenchmarkPage } from '../status/benchmark_page.js';
import { RollingStatistics } from '../status/rolling_statistics.js';
import { createStatusPanel } from '../status/status_panel.js';

const DEFAULT_FIXED_DELTA_SECONDS = 1 / 60;
const DEFAULT_MAXIMUM_STEPS_PER_FRAME = 4;
const MAXIMUM_FRAME_SECONDS = 0.25;
const PANEL_REFRESH_MILLISECONDS = 200;
const STATISTICS_WINDOW = 120;

/**
 * @typedef {Object} ExampleContext
 * Given to an example's setup function.
 *
 * @property {HTMLCanvasElement} canvas
 * @property {HTMLElement} container the stage; position children absolutely
 * @property {ReturnType<typeof createInput>} input
 * @property {ReturnType<typeof createStatusPanel>} panel
 * @property {import('./backend.js').SceneDefinition} definition
 * @property {() => any} getBackend the active backend
 * @property {() => any} getConfiguration the current configuration (frozen)
 * @property {(changes: Record<string, any>) => void} reconfigure merges fields into
 *   the configuration and builds the scene again (e.g. from a slider); the panel's
 *   bound controls and the variant select follow
 * @property {(name: string) => void} setVariant applies a declared variant: its configuration
 *   fields and, when it declares one, its default count
 * @property {() => void} restart
 */

/**
 * @typedef {Object} ExampleFrame
 * @property {any} backend the active backend: read buffers and counts from here, every frame
 * @property {number} frameSeconds real time since the previous frame
 * @property {number} timeSeconds simulated time since the last restart
 * @property {number} stepIndex steps since the last restart
 * @property {boolean} paused
 * @property {boolean} [comparisonPending] a separate timing worker is active
 */

/**
 * @typedef {Object} ExampleHooks
 * Returned by an example's setup function.
 *
 * @property {(frame: ExampleFrame) => void} render draws one frame
 * @property {(backend: any, deltaSeconds: number) => void} [beforeStep] feeds input into the backend before each step (not timed)
 * @property {(backend: any, configuration: any) => void} [onInitialize] after the scene was built or rebuilt
 * @property {(backend: any) => void} [onBackendChange] after the active backend changed
 * @property {(width: number, height: number) => void} [onResize] the canvas changed its displayed size
 *   (window resized, panel collapsed): fit a 2D camera again here
 * @property {(panel: ReturnType<typeof createStatusPanel>, backend: any) => void} [onStatus] called when the panel refreshes; set extra values here
 */

/**
 * @typedef {Object} ExampleDescription
 * @property {import('./backend.js').SceneDefinition} definition the example's sceneDefinition
 * @property {string} baseUrl import.meta.url of the example's main.js (scene.wasm is found beside it)
 * @property {(context: ExampleContext) => ExampleHooks | Promise<ExampleHooks>} setup creates renderer and camera
 * @property {number} [maximumStepsPerFrame] default 4; a slower simulation falls behind real time instead of freezing the page
 * @property {string} [stageId] id of the stage element; default "stage"
 */

/**
 * Shows an error on the page and in the console.
 *
 * @param {HTMLElement} container
 * @param {unknown} error
 */
function showError(container, error) {
  console.error(error);
  const element = document.createElement('div');
  element.className = 'page-error';
  element.textContent = t('Could not start the example') + '\n' + t(error instanceof Error ? error.message : String(error));
  container.appendChild(element);
}

/**
 * Starts an example page. Resolves once the scene runs (or the benchmark finished).
 *
 * @param {ExampleDescription} description
 * @returns {Promise<any>} the running application (also on window.example), or the benchmark result
 */
export async function runExample(description) {
  const container = document.getElementById(description.stageId ?? 'stage') ?? document.body;
  const parameters = parseUrlParameters(window.location.search);
  setupNavigation(description.definition);

  try {
    // Fails with a message that lists the variants when ?variant= names none of them.
    const definition = resolveVariant(description.definition, parameters.variant);
    const wasmUrl = new URL(definition.wasmFile ?? 'scene.wasm', description.baseUrl);
    const { backends, errors } = parameters.bench && definition.measure
      ? { backends: {}, errors: {} }
      : await createSceneBackends(definition, () => loadWasmModule(wasmUrl));

    if (parameters.bench) {
      return await runBenchmarkPage(description.definition, backends, errors, {
        variant: parameters.variant,
        set: parameters.set,
        counts: parameters.counts,
        steps: parameters.steps,
        warmup: parameters.warmup,
        seed: parameters.seed,
        agreement: parameters.agreement,
      }, container);
    }
    const application = await startScene(description, container, parameters, backends, errors);
    window.example = application;
    return application;
  } catch (error) {
    showError(container, error);
    throw error;
  }
}

/**
 * @param {ExampleDescription} description
 * @param {HTMLElement} container
 * @param {ReturnType<typeof parseUrlParameters>} parameters
 * @param {Record<string, any>} backends
 * @param {Record<string, string>} errors
 * @returns {Promise<any>}
 */
async function startScene(description, container, parameters, backends, errors) {
  const baseDefinition = description.definition;
  const definition = resolveVariant(baseDefinition, parameters.variant);
  const fixedDeltaSeconds = definition.fixedDeltaSeconds ?? DEFAULT_FIXED_DELTA_SECONDS;
  const maximumStepsPerFrame = description.maximumStepsPerFrame ?? DEFAULT_MAXIMUM_STEPS_PER_FRAME;

  let canvas = /** @type {HTMLCanvasElement | null} */ (container.querySelector('canvas.scene'));
  if (!canvas) {
    canvas = document.createElement('canvas');
    canvas.className = 'scene';
    container.appendChild(canvas);
  }

  const switcher = new BackendSwitcher(backends, parameters.backend ?? BACKEND_WASM);
  let configuration = createConfiguration(definition, { ...parameters.set, count: parameters.count, seed: parameters.seed });

  const stepSamples = new RollingStatistics(STATISTICS_WINDOW);
  const frameSamples = new RollingStatistics(60);
  const renderSamples = new RollingStatistics(60);
  const comparison = {};
  let job;
  let deadline;

  function clearComparison() {
    clearTimeout(deadline);
    job?.terminate();
    job = undefined;
    for (const key of Object.keys(comparison)) delete comparison[key];
  }

  function compare() {
    if (job || switcher.availableNames().length < 2) return;
    clearComparison();
    comparison.pending = true;
    refreshPanel();
    let worker;
    const finish = result => {
      if (job !== worker) return;
      clearComparison();
      Object.assign(comparison, result);
      refreshPanel();
    };
    try {
      worker = new Worker(new URL('../status/compare_worker.js', import.meta.url), { type: 'module' });
      job = worker;
      deadline = setTimeout(() => finish({ failed: t('Comparison timed out') }), 60000);
      worker.onmessage = event => finish(event.data);
      worker.onerror = event => finish({ failed: event.message || 'Worker error' });
      worker.onmessageerror = () => finish({ failed: 'Worker message error' });
      worker.postMessage({
        sceneUrl: new URL('scene.js', description.baseUrl).href,
        wasmUrl: new URL(definition.wasmFile ?? 'scene.wasm', description.baseUrl).href,
        config: configuration, dt: fixedDeltaSeconds,
      });
    } catch (error) {
      finish({ failed: String(error) });
    }
  }
  const state = {
    paused: parameters.paused,
    accumulatorSeconds: 0,
    timeSeconds: 0,
    stepIndex: 0,
    stepsLastFrame: 0,
    lastFrameTime: 0,
    lastPanelTime: 0,
    running: true,
  };

  /** @type {ExampleHooks} */
  let hooks = { render() {} };

  const stepOnce = () => {
    const backend = switcher.active;
    if (hooks.beforeStep) {
      hooks.beforeStep(backend, fixedDeltaSeconds);
    }
    const before = performance.now();
    backend.step(fixedDeltaSeconds);
    stepSamples.add(performance.now() - before);
    state.timeSeconds += fixedDeltaSeconds;
    state.stepIndex += 1;
  };

  const initialize = () => {
    switcher.initialize(configuration);
    state.accumulatorSeconds = 0;
    state.timeSeconds = 0;
    state.stepIndex = 0;
    stepSamples.reset();
    if (hooks.onInitialize) {
      hooks.onInitialize(switcher.active, configuration);
    }
    panel.syncConfiguration(configuration, matchVariant(baseDefinition, configuration));
  };

  const application = {
    definition,
    switcher,
    state,
    stepSamples,
    comparison,
    get backend() { return switcher.active; },
    get configuration() { return configuration; },
    /** The declared variant the configuration corresponds to, or null. */
    get variant() { return matchVariant(baseDefinition, configuration); },

    /** Makes a backend active; the scene continues from the same state. */
    setBackend(name) {
      if (switcher.switchTo(name)) {
        stepSamples.reset();
        if (hooks.onBackendChange) {
          hooks.onBackendChange(switcher.active);
        }
        refreshPanel();
        compare();
      }
    },
    toggleBackend() {
      const names = switcher.availableNames();
      application.setBackend(names[(names.indexOf(switcher.activeName) + 1) % names.length]);
    },
    /** Builds the scene again with another entity count. */
    setCount(count) {
      application.reconfigure({ count });
    },
    /** Merges fields into the configuration and builds the scene again. */
    reconfigure(changes) {
      const merged = { ...configuration, ...changes };
      merged.count = snapCount(baseDefinition, merged.count, merged);
      configuration = Object.freeze(merged);
      clearComparison();
      initialize();
      refreshPanel();
    },
    /** Applies a declared variant: its configuration fields and, when it declares one, its default count. */
    setVariant(name) {
      const variant = (baseDefinition.variants ?? {})[name];
      if (!variant) {
        throw new Error(`no variant "${name}"; there are: ${listVariantNames(baseDefinition).join(', ')}`);
      }
      application.reconfigure({
        ...(variant.configuration ?? {}),
        ...(variant.defaultCount !== undefined ? { count: variant.defaultCount } : {}),
      });
    },
    restart() {
      initialize();
      refreshPanel();
    },
    setPaused(paused) {
      state.paused = paused;
      state.accumulatorSeconds = 0;
      refreshPanel();
    },
    /** Advances the simulation by whole steps, paused or not. */
    advance(steps = 1) {
      for (let index = 0; index < steps; index += 1) {
        stepOnce();
      }
    },
    // Measure completed draws, including the synchronization cost. Advance the
    // simulation outside each timed interval so changing geometry is exercised.
    benchmarkRender(warmup = 5, steps = 30) {
      if (!state.paused || !Number.isInteger(steps) || steps < 1 || !Number.isInteger(warmup) || warmup < 0) {
        throw new Error('Pause first and specify integer warmup >= 0 and steps >= 1');
      }
      const gl = canvas.getContext('webgl2');
      const pixel = new Uint8Array(4);
      const samples = [];
      for (let index = -warmup; index < steps; index++) {
        stepOnce();
        const start = performance.now();
        hooks.render({ backend: switcher.active, frameSeconds: fixedDeltaSeconds,
          timeSeconds: state.timeSeconds, stepIndex: state.stepIndex, paused: true });
        gl.readPixels(0, 0, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, pixel);
        const elapsed = performance.now() - start;
        if (gl.isContextLost() || gl.getError() !== gl.NO_ERROR) { throw new Error('WebGL render failed'); }
        if (index >= 0) { samples.push(elapsed); }
      }
      const sorted = samples.slice().sort((left, right) => left - right);
      return { width: canvas.width, height: canvas.height, warmup, steps, samples,
        median: (sorted[(steps - 1) >> 1] + sorted[steps >> 1]) / 2, p95: sorted[Math.ceil(0.95 * steps) - 1] };
    },
    /** The numbers the panel shows, for scripts and tests. */
    status() {
      return {
        backend: switcher.activeName,
        variant: matchVariant(baseDefinition, configuration),
        configuration,
        count: configuration.count,
        paused: state.paused,
        stepIndex: state.stepIndex,
        step: stepSamples.summary(),
        frame: frameSamples.summary(),
        render: renderSamples.summary(),
        comparison: { ...comparison },
        values: { ...(switcher.active.values ?? {}) },
      };
    },
    stop() {
      clearComparison();
      state.running = false;
    },
  };

  const panel = createStatusPanel(container, {
    title: sceneText(definition),
    entityLabel: definition.entityLabel ?? 'entities',
    counts: definition.counts,
    backendNames: switcher.availableNames(),
    onCompare: compare,
    onBackend: (name) => application.setBackend(name),
    onCount: (count) => application.setCount(count),
    onPause: () => application.setPaused(!state.paused),
    onRestart: () => application.restart(),
    onStepOnce: () => { if (state.paused) { application.advance(1); } },
    variants: listVariantNames(baseDefinition).map((name) => ({ value: name, label: baseDefinition.variants[name].label ?? name })),
    variantLabel: baseDefinition.variantLabel,
    onVariant: (name) => application.setVariant(name),
    onConfigure: (changes) => application.reconfigure(changes),
  });
  panel.setVisible(parameters.panel);
  if (!parameters.panel) {
    document.querySelector('.scene-nav')?.setAttribute('hidden', '');
  }
  const errorNames = Object.keys(errors);
  if (errorNames.length > 0) {
    panel.setMessage(errorNames.map((name) => `${name.toUpperCase()} ${t('unavailable')}: ${errors[name]}`).join(' '));
  }

  const input = createInput(canvas);
  input.onKeyDown('KeyB', () => application.toggleBackend());
  input.onKeyDown('Space', () => application.setPaused(!state.paused));
  input.onKeyDown('KeyR', () => application.restart());
  input.onKeyDown('KeyN', () => { if (state.paused) { application.advance(1); } });
  let panelHidden = !parameters.panel;
  input.onKeyDown('KeyH', () => {
    if (panelHidden || panel.isCollapsed()) {
      panelHidden = false;
      document.querySelector('.scene-nav')?.removeAttribute('hidden');
      panel.setVisible(true);
      panel.setCollapsed(false);
    } else {
      panel.setCollapsed(true);
    }
  });
  const stepCount = (direction) => {
    const sorted = [...definition.counts].sort((left, right) => left - right);
    const candidates = sorted.filter((count) => (direction > 0 ? count > configuration.count : count < configuration.count));
    if (candidates.length > 0) {
      application.setCount(direction > 0 ? candidates[0] : candidates[candidates.length - 1]);
    }
  };
  input.onKeyDown('BracketLeft', () => stepCount(-1));
  input.onKeyDown('BracketRight', () => stepCount(1));

  function refreshPanel() {
    const stepSummary = stepSamples.summary();
    const frameSummary = frameSamples.summary();
    panel.update({
      backendName: switcher.activeName,
      framesPerSecond: frameSummary.mean > 0 ? 1000 / frameSummary.mean : 0,
      frameMilliseconds: frameSummary.mean,
      step: stepSummary,
      stepsPerFrame: state.stepsLastFrame,
      renderMilliseconds: renderSamples.summary().mean,
      count: configuration.count,
      paused: state.paused,
      comparison,
      stepSamples,
    });
    const values = switcher.active.values;
    if (values) {
      for (const label of Object.keys(values)) {
        panel.setValue(label, values[label]);
      }
    }
    if (hooks.onStatus) {
      hooks.onStatus(panel, switcher.active);
    }
  }

  hooks = await description.setup({
    canvas,
    container,
    input,
    panel,
    definition,
    getBackend: () => switcher.active,
    getConfiguration: () => configuration,
    reconfigure: (changes) => application.reconfigure(changes),
    setVariant: (name) => application.setVariant(name),
    restart: () => application.restart(),
  });

  initialize();
  // The canvas is as wide as the panel leaves: when that changes, 2D cameras fit again.
  let knownWidth = canvas.clientWidth;
  let knownHeight = canvas.clientHeight;
  new ResizeObserver(() => {
    if (canvas.clientWidth === knownWidth && canvas.clientHeight === knownHeight) {
      return;
    }
    knownWidth = canvas.clientWidth;
    knownHeight = canvas.clientHeight;
    if (hooks.onResize && knownWidth > 0 && knownHeight > 0) {
      hooks.onResize(knownWidth, knownHeight);
    }
  }).observe(canvas);
  if (parameters.advance > 0) {
    application.advance(parameters.advance);
  }

  const frame = (now) => {
    if (!state.running) {
      return;
    }
    const frameMilliseconds = state.lastFrameTime > 0 ? now - state.lastFrameTime : 1000 / 60;
    state.lastFrameTime = now;
    frameSamples.add(frameMilliseconds);

    let steps = 0;
    if (!state.paused) {
      state.accumulatorSeconds += Math.min(frameMilliseconds / 1000, MAXIMUM_FRAME_SECONDS);
      while (state.accumulatorSeconds >= fixedDeltaSeconds && steps < maximumStepsPerFrame) {
        stepOnce();
        state.accumulatorSeconds -= fixedDeltaSeconds;
        steps += 1;
      }
      if (steps === maximumStepsPerFrame) {
        // The simulation cannot keep up with real time: drop the backlog.
        state.accumulatorSeconds = 0;
      }
    }
    state.stepsLastFrame = steps;

    const renderStart = performance.now();
    hooks.render({
      backend: switcher.active,
      frameSeconds: frameMilliseconds / 1000,
      timeSeconds: state.timeSeconds,
      stepIndex: state.stepIndex,
      paused: state.paused,
      comparisonPending: !!comparison.pending,
    });
    renderSamples.add(performance.now() - renderStart);

    if (now - state.lastPanelTime >= PANEL_REFRESH_MILLISECONDS) {
      state.lastPanelTime = now;
      refreshPanel();
    }
    requestAnimationFrame(frame);
  };
  refreshPanel();
  requestAnimationFrame(frame);
  return application;
}
