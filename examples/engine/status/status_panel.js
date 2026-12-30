import { t, language } from '../core/i18n.js';
// status_panel.js: the status panel every example shows — the same rows in the same
// order everywhere, so that numbers can be compared across examples at a glance:
//
//   backend · fps · step mean · step min/max · render · (step history) · wasm/js · ratio
//   entity count · pause / step / restart
//   the example's own values
//   the example's own controls
//
// The panel is a column of fixed width at the left side of the stage; the canvas
// takes the rest (page.css lays the stage out as a row), so the panel never covers
// the scene. It can be collapsed (button, or key H wired by the application); a
// small tab at the top left brings it back. One monochrome style, injected from here.

const STYLE_ELEMENT_ID = 'cupbokki-status-style';

/** Width of the panel column in CSS pixels. */
export const STATUS_PANEL_WIDTH_PIXELS = 300;

const STYLE = `
.status-panel {
  order: -1; flex: 0 0 ${STATUS_PANEL_WIDTH_PIXELS}px; width: ${STATUS_PANEL_WIDTH_PIXELS}px; height: 100%;
  overflow-x: hidden; overflow-y: auto; scrollbar-width: thin; scrollbar-color: #dce1ee #fcfcff;
  font: 13px/1.5 system-ui, sans-serif; font-variant-numeric: tabular-nums;
  color: #273550; background: #fcfcff; border-right: 1px solid #dce1ee;
  padding: 10px 12px 14px; user-select: none; font-variant-numeric: tabular-nums;
}
.status-panel[hidden] { display: none; }
.status-panel .status-header { display: flex; align-items: flex-start; justify-content: space-between; gap: 8px; margin: 0 0 8px; }
.status-panel .status-header h1 { margin: 0; }
.status-panel .status-header button { flex: 0 0 22px; width: 22px; padding: 0; }
.status-tab {
  position: absolute; left: 0; top: 12px; z-index: 10; height: 24px; padding: 0 8px; cursor: pointer;
  font: 12px/1 ui-monospace, "Cascadia Mono", Consolas, Menlo, monospace;
  color: #273550; background: #fcfcff; border: 1px solid #dce1ee; border-left: 0; border-radius: 6px;
}

.status-tab[hidden] { display: none; }
.status-panel * { box-sizing: border-box; }
.status-panel h1 { font-size: 16px; line-height: 1.35; font-weight: 650; margin: 0 0 14px; }
.status-panel .status-row { display: flex; justify-content: space-between; align-items: center; gap: 8px; min-height: 19px; }
.status-panel .status-controls .status-row { min-height: 25px; }
.status-panel .status-label { color: #596783; overflow-wrap: anywhere; }
.status-panel .status-value { text-align: right; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.status-panel .status-rule { border: 0; border-top: 1px solid #dce1ed; margin: 7px 0; }
.status-panel button, .status-panel input, .status-panel select {
  font: inherit; color: inherit; background: #f0f2fa; border: 1px solid #cbd3e3; border-radius: 6px;
  height: 22px; padding: 0 7px;
}
.status-panel button { cursor: pointer; }

.status-panel button:disabled { color: #666; cursor: default; background: #f0f2fa; }
.status-panel .status-backends { display: flex; }
.status-panel .status-backends button { width: 54px; margin-left: -1px; }
.status-panel .status-backends button.is-active { background: #273550; color: #ffffff; border-color: #273550; }
.status-panel .status-count { display: flex; gap: 3px; }
.status-panel .status-count input { width: 84px; text-align: right; appearance: textfield; -moz-appearance: textfield; }
.status-panel .status-count input::-webkit-inner-spin-button, .status-panel .status-count input::-webkit-outer-spin-button { -webkit-appearance: none; margin: 0; }
.status-panel .status-count button { width: 22px; padding: 0; }
.status-panel .status-buttons { display: flex; gap: 4px; margin-top: 4px; }
.status-panel .status-buttons button { flex: 1; padding: 0 2px; }
.status-panel canvas.status-sparkline { display: block; width: 100%; height: 34px; margin: 5px 0 4px; background: #eef2fb; border: 1px solid #dee3ef; }
.status-panel .status-verdict { font-weight: 600; }
.status-panel .status-message { color: #9a4d28; margin-top: 6px; white-space: normal; }
.status-panel .status-hint { color: #586882; margin-top: 6px; }
.status-panel .status-slider { display: flex; align-items: center; gap: 6px; }
.status-panel .status-slider span { min-width: 30px; text-align: right; color: #43516d; }
.status-panel input[type="range"] { width: 86px; padding: 0; accent-color: #697dc5; }
.status-panel input[type="checkbox"] { width: 14px; height: 14px; accent-color: #697dc5; }
.status-panel select { max-width: 165px; min-width: 0; }
`;

/**
 * @param {string} tagName
 * @param {string} [className]
 * @param {string} [text]
 * @returns {HTMLElement}
 */
function createElement(tagName, className = '', text = '') {
  const element = document.createElement(tagName);
  if (className) { element.className = className; }
  if (text) { element.textContent = t(text); }
  return element;
}

/**
 * Formats milliseconds with a sensible number of digits.
 *
 * @param {number} milliseconds
 * @returns {string}
 */
export function formatMilliseconds(milliseconds) {
  if (!Number.isFinite(milliseconds)) { return '—'; }
  if (milliseconds >= 100) { return milliseconds.toFixed(0); }
  if (milliseconds >= 10) { return milliseconds.toFixed(1); }
  if (milliseconds >= 1) { return milliseconds.toFixed(2); }
  return milliseconds.toFixed(3);
}

/**
 * Formats a number for a value row: integers with thousands separators, others with three significant digits.
 *
 * @param {number | string} value
 * @returns {string}
 */
export function formatValue(value) {
  if (typeof value !== 'number') { return String(value); }
  if (!Number.isFinite(value)) { return '—'; }
  if (Number.isInteger(value)) { return value.toLocaleString(language); }
  return Math.abs(value) >= 100 ? value.toFixed(0) : value.toPrecision(3);
}

/**
 * @typedef {Object} StatusPanelOptions
 * @property {string} title
 * @property {string} entityLabel what the count counts
 * @property {number[]} counts the counts − and + step through; typed values are kept inside their range
 * @property {() => void} onCompare
 * @property {string[]} backendNames available backends, in button order
 * @property {(name: string) => void} onBackend
 * @property {(count: number) => void} onCount
 * @property {() => void} onPause toggles pause
 * @property {() => void} onRestart
 * @property {() => void} onStepOnce advances one step while paused
 * @property {{ value: string, label: string }[]} [variants] the scene's variants; a select is shown when there are any
 * @property {string} [variantLabel] label of that select; default "variant"
 * @property {(name: string) => void} [onVariant] a variant was chosen
 * @property {(changes: Record<string, any>) => void} [onConfigure] a control bound to a configuration field changed
 * @property {(collapsed: boolean) => void} [onCollapse] the panel was collapsed or expanded
 */

/**
 * @typedef {string | number | { value: string | number, label: string }} SelectChoice
 */

/**
 * @typedef {Object} StatusSnapshot
 * @property {string} backendName
 * @property {number} framesPerSecond
 * @property {number} frameMilliseconds
 * @property {{ count: number, mean: number, minimum: number, maximum: number }} step simulation time per step
 * @property {number} stepsPerFrame
 * @property {number} renderMilliseconds
 * @property {number} count
 * @property {boolean} paused
 * @property {{ wasm?: number, js?: number, pending?: boolean, failed?: string }} comparison paired step medians
 * @property {import('./rolling_statistics.js').RollingStatistics} stepSamples
 */

/**
 * Builds the status panel inside a container (the stage: positioned, laid out as a row).
 *
 * Controls: addCheckbox / addSelect / addSlider / addButton call a handler.
 * addConfigurationSelect / addConfigurationSlider / addConfigurationCheckbox are bound
 * to one field of the scene's configuration: a change calls options.onConfigure with
 * { field: value } (the application then rebuilds the scene), and syncConfiguration
 * sets every bound control from a configuration — so the controls also show what
 * ?variant=…, ?set.field=… or a script's reconfigure() chose.
 *
 * @param {HTMLElement} container
 * @param {StatusPanelOptions} options
 * @returns {{
 *   element: HTMLElement,
 *   update: (snapshot: StatusSnapshot) => void,
 *   setValue: (label: string, value: number | string) => void,
 *   addCheckbox: (label: string, initial: boolean, onChange: (value: boolean) => void) => HTMLInputElement,
 *   addSelect: (label: string, choices: SelectChoice[], initial: string, onChange: (value: string) => void) => HTMLSelectElement,
 *   addSlider: (label: string, range: { minimum: number, maximum: number, step?: number, value: number }, onChange: (value: number) => void) => HTMLInputElement,
 *   addButton: (label: string, onClick: () => void) => HTMLButtonElement,
 *   addConfigurationSelect: (field: string, label: string, choices: SelectChoice[]) => HTMLSelectElement,
 *   addConfigurationSlider: (field: string, label: string, range: { minimum: number, maximum: number, step?: number }) => HTMLInputElement,
 *   addConfigurationCheckbox: (field: string, label: string, values?: [any, any]) => HTMLInputElement,
 *   syncConfiguration: (configuration: Record<string, any>, variantName: string | null) => void,
 *   setMessage: (text: string) => void,
 *   setVisible: (visible: boolean) => void,
 *   setCollapsed: (collapsed: boolean) => void,
 *   isCollapsed: () => boolean,
 * }}
 */
export function createStatusPanel(container, options) {
  if (!document.getElementById(STYLE_ELEMENT_ID)) {
    const style = createElement('style');
    style.id = STYLE_ELEMENT_ID;
    style.textContent = STYLE;
    document.head.appendChild(style);
  }

  const panel = createElement('div', 'status-panel');
  const header = createElement('div', 'status-header');
  header.appendChild(createElement('h1', '', options.title));
  const collapseButton = /** @type {HTMLButtonElement} */ (createElement('button', '', '«'));
  collapseButton.type = 'button';
  collapseButton.title = t('Hide the panel (key H)');
  header.appendChild(collapseButton);
  panel.appendChild(header);
  const tab = /** @type {HTMLButtonElement} */ (createElement('button', 'status-tab', '» status'));
  tab.type = 'button';
  tab.title = t('Show the panel (key H)');
  tab.hidden = true;
  let collapsed = false;
  let visible = true;
  const applyVisibility = () => {
    panel.hidden = collapsed || !visible;
    tab.hidden = !(collapsed && visible);
  };
  const setCollapsed = (value) => {
    if (collapsed === value) { return; }
    collapsed = value;
    applyVisibility();
    if (options.onCollapse) { options.onCollapse(collapsed); }
  };
  collapseButton.addEventListener('click', () => setCollapsed(true));
  tab.addEventListener('click', () => { visible = true; setCollapsed(false); });

  /**
   * @param {string} label
   * @param {HTMLElement} [content]
   * @param {HTMLElement} [parent]
   * @returns {HTMLElement} the value element
   */
  const addRow = (label, content, parent = panel) => {
    const row = createElement('div', 'status-row');
    row.appendChild(createElement('span', 'status-label', label));
    const value = content ?? createElement('span', 'status-value', '—');
    const control = value.matches('select,input') ? value : value.querySelector('select,input');
    if (control) { control.setAttribute('aria-label', t(label)); }
    row.appendChild(value);
    parent.appendChild(row);
    return value;
  };

  // Backend toggle.
  const backendButtons = new Map();
  const backendGroup = createElement('div', 'status-backends');
  for (const name of ['wasm', 'js']) {
    const button = /** @type {HTMLButtonElement} */ (createElement('button', '', name.toUpperCase()));
    button.type = 'button';
    button.disabled = !options.backendNames.includes(name);
    button.title = t('Switch the simulation backend (key B)');
    button.addEventListener('click', () => options.onBackend(name));
    backendButtons.set(name, button);
    backendGroup.appendChild(button);
  }
  addRow('backend [B]', backendGroup);

  // Entity count.
  const countGroup = createElement('div', 'status-count');
  const lessButton = /** @type {HTMLButtonElement} */ (createElement('button', '', '−'));
  const moreButton = /** @type {HTMLButtonElement} */ (createElement('button', '', '+'));
  const countField = /** @type {HTMLInputElement} */ (createElement('input'));
  countField.type = 'number';
  countField.setAttribute('aria-label', t(options.entityLabel));
  const sortedCounts = [...options.counts].sort((left, right) => left - right);
  countField.min = String(sortedCounts[0]);
  countField.max = String(sortedCounts[sortedCounts.length - 1]);
  let shownCount = sortedCounts[0];
  lessButton.type = 'button';
  moreButton.type = 'button';
  lessButton.title = t('Fewer (key [)');
  moreButton.title = t('More (key ])');
  lessButton.addEventListener('click', () => {
    const smaller = sortedCounts.filter((count) => count < shownCount);
    if (smaller.length > 0) { options.onCount(smaller[smaller.length - 1]); }
  });
  moreButton.addEventListener('click', () => {
    const larger = sortedCounts.filter((count) => count > shownCount);
    if (larger.length > 0) { options.onCount(larger[0]); }
  });
  countField.addEventListener('change', () => {
    const typed = Math.round(Number(countField.value));
    if (Number.isFinite(typed)) {
      options.onCount(Math.max(sortedCounts[0], Math.min(sortedCounts[sortedCounts.length - 1], typed)));
    }
  });
  countGroup.append(lessButton, countField, moreButton);

  const framesValue = addRow('fps · frame');
  const stepMeanValue = addRow('step mean');
  const stepRangeValue = addRow('step min · max');
  const renderValue = addRow('render');
  const sparkline = /** @type {HTMLCanvasElement} */ (createElement('canvas', 'status-sparkline'));
  sparkline.title = t('Simulation time of the last steps');
  panel.appendChild(sparkline);
  const comparisonTimes = addRow('wasm · js');
  const comparisonVerdict = addRow('ratio', createElement('button', 'status-verdict'));
  comparisonVerdict.type = 'button';
  comparisonVerdict.addEventListener('click', options.onCompare);
  comparisonTimes.title = t('Median step times at current settings');
  comparisonVerdict.setAttribute('aria-live', 'polite');

  panel.appendChild(createElement('hr', 'status-rule'));
  addRow(options.entityLabel, countGroup);

  const buttons = createElement('div', 'status-buttons');
  const pauseButton = /** @type {HTMLButtonElement} */ (createElement('button', '', 'Pause'));
  const stepButton = /** @type {HTMLButtonElement} */ (createElement('button', '', 'Step'));
  const restartButton = /** @type {HTMLButtonElement} */ (createElement('button', '', 'Restart'));
  pauseButton.type = 'button';
  stepButton.type = 'button';
  restartButton.type = 'button';
  pauseButton.title = t('Pause or continue (Space)');
  stepButton.title = t('One step while paused (N)');
  restartButton.title = t('Build the scene again from its seed (R)');
  pauseButton.addEventListener('click', () => options.onPause());
  stepButton.addEventListener('click', () => options.onStepOnce());
  restartButton.addEventListener('click', () => options.onRestart());
  buttons.append(pauseButton, stepButton, restartButton);
  panel.appendChild(buttons);

  // Rows and controls an example adds.
  const customRule = createElement('hr', 'status-rule');
  customRule.hidden = true;
  panel.appendChild(customRule);
  const customValues = createElement('div', 'status-values');
  const controlsRule = createElement('hr', 'status-rule');
  controlsRule.hidden = true;
  const customControls = createElement('div', 'status-controls');
  panel.append(customValues, controlsRule, customControls);
  const showControls = () => {
    controlsRule.hidden = valueElements.size === 0;
    customRule.hidden = false;
  };

  /** Controls bound to a configuration field: how to show a configuration's value. */
  /** @type {{ field: string, show: (value: any) => void }[]} */
  const boundControls = [];

  /**
   * @param {SelectChoice[]} choices
   * @returns {{ select: HTMLSelectElement, valueOf: Map<string, any> }}
   */
  const createSelect = (choices) => {
    const select = /** @type {HTMLSelectElement} */ (createElement('select'));
    const valueOf = new Map();
    for (const choice of choices) {
      const option = /** @type {HTMLOptionElement} */ (createElement('option'));
      const value = typeof choice === 'object' ? choice.value : choice;
      option.value = String(value);
      option.textContent = t(typeof choice === 'object' ? choice.label : String(choice));
      valueOf.set(option.value, value);
      select.appendChild(option);
    }
    return { select, valueOf };
  };

  /**
   * Shows a value in a select; a value that is not among the choices gets a disabled entry of its own.
   *
   * @param {HTMLSelectElement} select
   * @param {any} value
   * @param {string} [missingLabel]
   */
  const showInSelect = (select, value, missingLabel) => {
    const text = String(value);
    const extra = select.querySelector('option[data-extra]');
    if (extra) { extra.remove(); }
    if (![...select.options].some((option) => option.value === text)) {
      const option = /** @type {HTMLOptionElement} */ (createElement('option', '', missingLabel ?? text));
      option.value = text;
      option.dataset.extra = '1';
      option.disabled = true;
      select.appendChild(option);
    }
    select.value = text;
  };

  /**
   * @param {{ minimum: number, maximum: number, step?: number }} range
   * @returns {{ group: HTMLElement, slider: HTMLInputElement, show: (value: number) => void }}
   */
  const createSlider = (range) => {
    const group = createElement('span', 'status-slider');
    const slider = /** @type {HTMLInputElement} */ (createElement('input'));
    const readout = createElement('span');
    slider.type = 'range';
    slider.min = String(range.minimum);
    slider.max = String(range.maximum);
    slider.step = String(range.step ?? 'any');
    const show = (value) => {
      slider.value = String(value);
      slider.title = String(value);
      readout.textContent = formatValue(Number(value));
    };
    slider.addEventListener('input', () => {
      slider.title = slider.value;
      readout.textContent = formatValue(Number(slider.value));
    });
    // Setting slider.value from a script (an example's own key handler) keeps the readout right at the next sync.
    group.append(slider, readout);
    return { group, slider, show };
  };

  /** @type {HTMLSelectElement | null} */
  let variantSelect = null;
  if (options.variants && options.variants.length > 0) {
    const created = createSelect(options.variants);
    variantSelect = created.select;
    variantSelect.title = t('A named configuration of this scene (?variant=name)');
    variantSelect.addEventListener('change', () => {
      if (options.onVariant) { options.onVariant(variantSelect.value); }
    });
    addRow(options.variantLabel ?? 'variant', variantSelect, customControls);
    controlsRule.hidden = true;
    customRule.hidden = false;
  }
  const message = createElement('div', 'status-message');
  message.hidden = true;
  panel.appendChild(message);
  /** @type {Map<string, HTMLElement>} */
  const valueElements = new Map();

  // A clicked button must not keep the focus, or the Space key (pause) would press it again.
  panel.addEventListener('click', (event) => {
    if (event.target instanceof HTMLButtonElement) {
      event.target.blur();
    }
  });
  container.append(panel, tab);

  const drawSparkline = (stepSamples) => {
    const ratio = Math.min(window.devicePixelRatio || 1, 2);
    const width = Math.round(sparkline.clientWidth * ratio);
    const height = Math.round(sparkline.clientHeight * ratio);
    if (sparkline.width !== width || sparkline.height !== height) {
      sparkline.width = width;
      sparkline.height = height;
    }
    const context = sparkline.getContext('2d');
    context.clearRect(0, 0, width, height);
    const summary = stepSamples.summary();
    if (summary.count === 0) { return; }
    const top = Math.max(summary.maximum * 1.15, 1e-6);
    const barWidth = width / stepSamples.capacity;
    context.fillStyle = '#6387bf';
    stepSamples.forEach((value, position) => {
      const barHeight = Math.max(1, (value / top) * height);
      context.fillRect(position * barWidth, height - barHeight, Math.max(1, barWidth - 0.5), barHeight);
    });
    // The mean as a line across.
    context.fillStyle = '#93a4c4';
    context.fillRect(0, Math.round(height - (summary.mean / top) * height), width, 1);
  };

  return {
    element: panel,

    update(snapshot) {
      for (const [name, button] of backendButtons) {
        button.classList.toggle('is-active', name === snapshot.backendName);
      }
      shownCount = snapshot.count;
      if (document.activeElement !== countField) {
        countField.value = String(snapshot.count);
      }
      framesValue.textContent = `${snapshot.framesPerSecond.toFixed(0)} · ${formatMilliseconds(snapshot.frameMilliseconds)} ms`;
      if (snapshot.step.count > 0) {
        stepMeanValue.textContent = `${formatMilliseconds(snapshot.step.mean)} ms`;
        stepRangeValue.textContent = `${formatMilliseconds(snapshot.step.minimum)} · ${formatMilliseconds(snapshot.step.maximum)} ms`;
      } else {
        stepMeanValue.textContent = '—';
        stepRangeValue.textContent = '—';
      }
      renderValue.textContent = `${formatMilliseconds(snapshot.renderMilliseconds)} ms`;
      pauseButton.textContent = t(snapshot.paused ? 'Continue' : 'Pause');
      stepButton.disabled = !snapshot.paused;
      drawSparkline(snapshot.stepSamples);

      const wasmMedian = snapshot.comparison.wasm;
      const jsMedian = snapshot.comparison.js;
      const hasBoth = wasmMedian !== undefined && jsMedian !== undefined && wasmMedian > 0 && jsMedian > 0;
      comparisonTimes.textContent = `${wasmMedian !== undefined ? formatMilliseconds(wasmMedian) : '—'} · ${jsMedian !== undefined ? formatMilliseconds(jsMedian) : '—'} ms`;
      const unavailable = options.backendNames.length < 2;
      comparisonVerdict.disabled = unavailable || !!snapshot.comparison.pending;
      comparisonVerdict.title = snapshot.comparison.failed || t('Median step times at current settings');
      if (hasBoth) {
        const ratio = jsMedian / wasmMedian;
        comparisonVerdict.textContent = 'JS ÷ Wasm ' + (ratio < 0.01 ? '<0.01' : ratio.toFixed(2)) + '×';
      } else {
        const label = unavailable ? 'one backend only' : snapshot.comparison.pending ? 'Measuring…'
          : snapshot.comparison.failed ? 'Retry comparison' : 'Compare (B)';
        comparisonVerdict.textContent = t(label);
      }
    },

    setValue(label, value) {
      let element = valueElements.get(label);
      if (!element) {
        customRule.hidden = false;
        element = addRow(label, undefined, customValues);
        valueElements.set(label, element);
        controlsRule.hidden = customControls.childElementCount === 0;
      }
      const text = t(formatValue(value));
      if (element.textContent !== text) {
        element.textContent = text;
      }
    },

    addCheckbox(label, initial, onChange) {
      showControls();
      const checkbox = /** @type {HTMLInputElement} */ (createElement('input'));
      checkbox.type = 'checkbox';
      checkbox.checked = initial;
      checkbox.addEventListener('change', () => onChange(checkbox.checked));
      addRow(label, checkbox, customControls);
      return checkbox;
    },

    addSelect(label, choices, initial, onChange) {
      showControls();
      const { select } = createSelect(choices);
      select.value = initial;
      select.addEventListener('change', () => onChange(select.value));
      addRow(label, select, customControls);
      return select;
    },

    addSlider(label, range, onChange) {
      showControls();
      const { group, slider, show } = createSlider(range);
      show(range.value);
      slider.addEventListener('input', () => onChange(Number(slider.value)));
      // An example that moves the slider itself (a key that changes the same value) calls slider.show(value).
      /** @type {any} */ (slider).show = show;
      addRow(label, group, customControls);
      return slider;
    },

    addConfigurationSelect(field, label, choices) {
      showControls();
      const { select, valueOf } = createSelect(choices);
      select.addEventListener('change', () => {
        if (options.onConfigure) { options.onConfigure({ [field]: valueOf.get(select.value) }); }
      });
      boundControls.push({ field, show: (value) => showInSelect(select, value) });
      addRow(label, select, customControls);
      return select;
    },

    addConfigurationSlider(field, label, range) {
      showControls();
      const { group, slider, show } = createSlider(range);
      // The scene is rebuilt when the slider is let go, not for every value on the way.
      slider.addEventListener('change', () => {
        if (options.onConfigure) { options.onConfigure({ [field]: Number(slider.value) }); }
      });
      boundControls.push({ field, show });
      addRow(label, group, customControls);
      return slider;
    },

    addConfigurationCheckbox(field, label, values = [false, true]) {
      showControls();
      const checkbox = /** @type {HTMLInputElement} */ (createElement('input'));
      checkbox.type = 'checkbox';
      checkbox.addEventListener('change', () => {
        if (options.onConfigure) { options.onConfigure({ [field]: values[checkbox.checked ? 1 : 0] }); }
      });
      boundControls.push({ field, show: (value) => { checkbox.checked = value === values[1]; } });
      addRow(label, checkbox, customControls);
      return checkbox;
    },

    syncConfiguration(configuration, variantName) {
      for (const control of boundControls) {
        if (configuration[control.field] !== undefined) {
          control.show(configuration[control.field]);
        }
      }
      if (variantSelect) {
        showInSelect(variantSelect, variantName ?? '', 'custom');
      }
    },

    addButton(label, onClick) {
      showControls();
      const button = /** @type {HTMLButtonElement} */ (createElement('button', '', label));
      button.type = 'button';
      button.style.width = '100%';
      button.style.marginTop = '4px';
      button.addEventListener('click', onClick);
      customControls.appendChild(button);
      return button;
    },

    setMessage(text) {
      message.hidden = text === '';
      message.textContent = text;
    },

    setVisible(value) {
      visible = value;
      applyVisibility();
    },

    setCollapsed,
    isCollapsed: () => collapsed || !visible,
  };
}
