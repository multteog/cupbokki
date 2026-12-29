import { t, sceneText, variantText } from '../core/i18n.js';
// benchmark_page.js: the ?bench=1 mode of an example page. No rendering: it runs the
// measurement core (benchmark.js), shows the result as a table, puts it on
// window.benchmarkResult and prints it to the console as one line of JSON that
// starts with "BENCHMARK_RESULT ".

import { formatBenchmarkTable, runBenchmark } from './benchmark.js';

/**
 * @param {string} tagName
 * @param {string} text
 * @param {string} [className]
 * @returns {HTMLElement}
 */
function createElement(tagName, text, className = '') {
  const element = document.createElement(tagName);
  element.textContent = text;
  if (className) { element.className = className; }
  return element;
}

/**
 * Runs the benchmark of a scene in the page.
 *
 * @param {import('../core/backend.js').SceneDefinition} definition
 * @param {Record<string, any>} backends
 * @param {Record<string, string>} errors backends that could not be created
 * @param {{ variant?: string, set?: Record<string, any>, counts?: number[], steps?: number, warmup?: number,
 *   seed?: number, agreement?: boolean }} options
 * @param {HTMLElement} container
 * @returns {Promise<any>} the result, also on window.benchmarkResult
 */
export async function runBenchmarkPage(definition, backends, errors, options, container) {
  const page = createElement('div', '', 'benchmark');
  container.appendChild(page);
  page.appendChild(createElement('h1', `${sceneText(definition)} — ${t('benchmark')}${options.variant ? ` · ${variantText(definition, options.variant)}` : ''}`));
  const progress = createElement('p', t('starting…'));
  page.appendChild(progress);

  window.benchmarkResult = null;
  window.benchmarkStatus = 'running';
  const measure = definition.measure ?? runBenchmark;
  const result = await measure(definition, backends, options, async (_message, sample) => {
    progress.textContent = sample
      ? [t('Measuring'), sample.name, sample.count, t(definition.entityLabel)].join(' ')
      : t('Checking results');
    // Let the page repaint between measurements.
    if (!definition.measure) { await new Promise((resolve) => setTimeout(resolve, 20)); }
  });
  result.errors ??= errors;
  for (const [name, message] of Object.entries(result.errors)) {
    page.appendChild(createElement('p', `${name} ${t('unavailable')}: ${message}`, 'is-failed'));
  }

  progress.textContent = [
    variantText(definition, result.variant),
    t('Warmup') + ' ' + result.warmup,
    t('Measured steps') + ' ' + result.steps,
    t('Time per step') + ' ' + (result.deltaSeconds * 1000).toFixed(2) + ' ms',
    t('Seed') + ' ' + result.seed,
    t('Timer resolution') + ' ' + result.timerResolution.toFixed(3) + ' ms',
  ].join(' · ');
  page.appendChild(createElement('pre', JSON.stringify(result.configuration)));

  const table = document.createElement('table');
  const formatted = formatBenchmarkTable(result);
  const headerRow = document.createElement('tr');
  for (const cell of formatted.header) { headerRow.appendChild(createElement('th', t(cell).replace(/median|mean/g, word => t(word)))); }
  table.appendChild(headerRow);
  for (const row of formatted.rows) {
    const tableRow = document.createElement('tr');
    for (const cell of row) { tableRow.appendChild(createElement('td', cell)); }
    table.appendChild(tableRow);
  }
  page.appendChild(table);
  if (result.wasmBytes) { page.appendChild(createElement('p', 'Wasm · ' + result.wasmBytes + ' B')); }

  if (result.agreement) {
    const { agreement } = result;
    page.appendChild(createElement(
      'p',
      `${t('Result agreement')} · ${agreement.steps} ${t('steps')} · ${agreement.count} ${t(result.entityLabel)} · ${t(agreement.passed ? 'PASSED' : 'FAILED')}`,
      agreement.passed ? 'is-passed' : 'is-failed',
    ));
    const lines = Object.entries(agreement.final.buffers).map(([name, buffer]) =>
      `${t(name).padEnd(18)} ${t('max abs')} ${buffer.maximumAbsolute.toExponential(2)}   ${t('max rel above abs tolerance')} ${buffer.maximumRelative.toExponential(2)}   ${t('mismatches')} ${buffer.mismatches} / ${buffer.compared}`);
    if (agreement.invariants) {
      lines.push(`${t('invariants')} ${JSON.stringify(agreement.invariants)}`);
    }
    page.appendChild(createElement('pre', lines.join('\n')));
  } else {
    page.appendChild(createElement('p', t('Result agreement') + ' · ' + t('not checked')));
  }
  page.appendChild(createElement('pre', `${result.environment.userAgent}\n${t('cross-origin isolated')} · ${t(result.environment.crossOriginIsolated ? 'yes' : 'no')}`));

  window.benchmarkResult = result;
  window.benchmarkStatus = 'done';
  console.log(`BENCHMARK_RESULT ${JSON.stringify(result)}`);
  return result;
}
