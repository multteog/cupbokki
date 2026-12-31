import { runExample } from '../core/application.js';
import { t } from '../core/i18n.js';
export const clamp = (x, min = 0, max = 1) => Math.max(min, Math.min(max, x));
function workerMeasurement(baseUrl) {
  return async (_definition, _backends, options, progress) => {
    const worker = new Worker(new URL('./worker.js', import.meta.url), { type: 'module' });
    try {
      return await new Promise((resolve, reject) => {
        worker.onerror = (e) => reject(new Error(e.message));
        worker.onmessage = ({ data }) => {
          if (data.failure) {
            reject(new Error(data.failure));
            return;
          }
          if (data.result) {
            data.result.errors = data.errors;
            resolve(data.result);
            return;
          }
          progress(data.message, data.sample);
        };
        worker.postMessage({ sceneUrl: new URL('scene.js', baseUrl).href, options });
      });
    } finally {
      worker.terminate();
    }
  };
}
export function show(definition, baseUrl, setup, context = '2d') {
  return runExample({
    definition: { ...definition, measure: workerMeasurement(baseUrl) },
    baseUrl,
    maximumStepsPerFrame: 1,
    setup({ canvas, panel, getBackend, getConfiguration }) {
      const ctx = canvas.getContext(context, { alpha: false, antialias: true });
      canvas.style.objectFit = 'contain';
      const data = () => getBackend().buffers.data;
      const count = () => getConfiguration().count;
      const resets = [];
      const slider = (label, min, max, step, value, change) => {
        const control = panel.addSlider(label, { minimum: min, maximum: max, step, value }, change);
        resets.push(() => change(Number(control.value)));
        return control;
      };
      const select = (label, items, change) => {
        const control = panel.addSelect(
          label,
          items.map((label, i) => ({ label, value: String(i) })),
          '0',
          (v) => change(+v),
        );
        resets.push(() => change(Number(control.value)));
        return control;
      };
      let held = null;
      const pointer = (event, start) => {
        const rect = canvas.getBoundingClientRect(),
          scale = Math.min(rect.width / canvas.width, rect.height / canvas.height);
        const x = (event.clientX - rect.left - rect.width / 2) / (canvas.width * scale) + 0.5;
        const y = (event.clientY - rect.top - rect.height / 2) / (canvas.height * scale) + 0.5;
        if (start && (x < 0 || x > 1 || y < 0 || y > 1)) return;
        if (start) {
          held = event.pointerId;
          canvas.setPointerCapture(event.pointerId);
        }
        view.pointer?.(clamp(x), clamp(y), start, event);
      };
      canvas.addEventListener('pointerdown', (e) => pointer(e, true));
      canvas.addEventListener('pointermove', (e) => {
        if (held === e.pointerId) pointer(e, false);
      });
      canvas.addEventListener('lostpointercapture', (event) => {
        if (held !== event.pointerId) return;
        held = null;
        view.release?.();
      });
      const view = setup({ ctx, canvas, panel, data, count, slider, select, t, getConfiguration });
      panel.setValue('Drag', view.dragHint);
      canvas.setAttribute('aria-label', t(view.dragHint));
      return {
        onInitialize(backend, { count }) {
          canvas.width = 960;
          canvas.height = 540;
          view.reset?.(backend.buffers.data, count);
          for (const reset of resets) reset();
        },
        render(frame) {
          view.draw(frame.backend.buffers.data, count(), frame);
        },
        onStatus(panel, backend) {
          view.status?.(panel, backend.buffers.data, count());
        },
      };
    },
  });
}
