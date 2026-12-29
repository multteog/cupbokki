import { show } from '../engine/lab/display.js';
import { sceneDefinition } from './scene.js';
function setup({ data, count, ctx, canvas, panel, slider, select }) {
  let label = 1,
    next = 0,
    history = [],
    epoch = 0,
    rate = 0.08;
  select('Class', ['Coral', 'Mint'], (i) => (label = i ? -1 : 1));
  panel.addConfigurationSlider('width', 'Neurons', { minimum: 2, maximum: 32, step: 1 });
  panel.addConfigurationSlider('layers', 'Hidden layers', { minimum: 1, maximum: 2, step: 1 });
  slider('Learning rate', 0.005, 0.25, 0.005, 0.08, (v) => (data()[1] = rate = v));
  let stamp = performance.now(),
    prev = 0;
  return {
    dragHint: 'Paint class',
    reset(d) {
      canvas.width = canvas.height = 640;
      history = [];
      prev = epoch = next = 0;
      d[1] = rate;
      stamp = performance.now();
    },
    pointer(x, y) {
      data().set([2 * x - 1, 2 * y - 1, label], 32 + 3 * (next++ % count()));
    },
    status(panel, d) {
      const now = performance.now();
      panel.setValue('Loss', d[3].toFixed(5));
      panel.setValue('Epochs/s', (((d[5] - prev) * 1000) / (now - stamp || 1)).toFixed(1));
      prev = d[5];
      stamp = now;
    },
    draw(d, n) {
      if (epoch !== d[5]) {
        history.push(d[3]);
        if (history.length > 120) history.shift();
        epoch = d[5];
      }
      const base = 32 + 3 * n,
        a = new Float64Array(32),
        b = new Float64Array(32);
      for (let y = 0; y < 64; y++)
        for (let x = 0; x < 64; x++) {
          let v = d[4];
          for (let j = 0; j < d[0]; j++) {
            let p = base + 35 * j,
              s = d[p] * (x / 32 - 0.984375) + d[p + 1] * (y / 32 - 0.984375) + d[p + 32];
            a[j] = s / Math.sqrt(1 + s * s);
          }
          if (d[2] === 2)
            for (let j = 0; j < d[0]; j++) {
              let p = base + 1120 + 35 * j,
                s = d[p + 32];
              for (let k = 0; k < d[0]; k++) s += d[p + k] * a[k];
              b[j] = s / Math.sqrt(1 + s * s);
            }
          for (let j = 0; j < d[0]; j++) v += d[base + 35 * j + 31] * (d[2] === 2 ? b[j] : a[j]);
          ctx.fillStyle = v > 0 ? '#f9dad0' : '#bee7e1';
          ctx.fillRect(x * 10, y * 10, 10, 10);
        }
      for (let i = 0; i < n; i++) {
        ctx.fillStyle = d[34 + 3 * i] > 0 ? '#d9694f' : '#178e89';
        ctx.beginPath();
        ctx.arc(320 * (1 + d[32 + i * 3]), 320 * (1 + d[33 + i * 3]), 4, 0, 7);
        ctx.fill();
        ctx.strokeStyle = 'white';
        ctx.stroke();
      }
      ctx.fillStyle = '#ffffffcf';
      ctx.fillRect(15, 535, 260, 90);
      ctx.strokeStyle = '#455787';
      ctx.beginPath();
      history.forEach((v, i) => ctx.lineTo(25 + i * 2, 615 - 70 * Math.min(1, v)));
      ctx.stroke();
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
