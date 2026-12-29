import { show } from '../engine/lab/display.js';
import { sceneDefinition } from './scene.js';
function setup({ ctx, slider, data, count, panel }) {
  let hz = 750,
    amp = 0.7;
  function wave() {
    let d = data(),
      n = count();
    for (let i = 0; i < n; i++)
      d[i + 4] =
        amp * Math.sin((2 * Math.PI * hz * i) / 48000) + 0.28 * Math.sin((2 * Math.PI * 2180 * i) / 48000);
  }
  const control = slider('Frequency · Hz', 40, 12000, 1, hz, (v) => {
    hz = v;
    wave();
  });
  slider('Amplitude', 0, 1, 0.01, amp, (v) => {
    amp = v;
    wave();
  });
  return {
    dragHint: 'Tune frequency',
    reset: wave,
    pointer(x) {
      hz = Math.max(40, Math.round(x * 12000));
      control.show(hz);
      wave();
    },
    draw(d, n) {
      ctx.fillStyle = '#f5f6fb';
      ctx.fillRect(0, 0, 960, 540);
      ctx.lineWidth = 3;
      ctx.strokeStyle = '#6282c4';
      ctx.beginPath();
      for (let x = 0; x < 960; x++) ctx.lineTo(x, 143 + 91 * d[4 + x]);
      ctx.stroke();
      let peak = 0,
        bin = 0;
      for (let x = 0; x < 160; x++) {
        let height = 0;
        for (let j = Math.floor((x * n) / 640); j < Math.floor(((x + 1) * n) / 640); j++) {
          let a = (Math.hypot(d[4 + 3 * n + j], d[4 + 4 * n + j]) * 2) / n;
          if (a > peak) {
            peak = a;
            bin = j;
          }
          height = Math.max(height, a);
        }
        let h = 4 + (195 * Math.log1p(120 * height)) / Math.log(121);
        ctx.fillStyle = height > 0.18 ? '#ef957a' : '#65bcb9';
        ctx.fillRect(x * 6, 478 - h, 4, h);
      }
      ctx.fillStyle = '#394b6e';
      ctx.font = '18px system-ui';
      ctx.fillText(Math.round((48000 * bin) / n) + ' Hz', 14, 285);
      for (let j = 0; j <= 12; j += 3) ctx.fillText(j + ' kHz', 10 + j * 74, 512);
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
