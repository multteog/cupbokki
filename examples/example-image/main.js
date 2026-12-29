import { show } from '../engine/lab/display.js';
import { sceneDefinition } from './scene.js';
function setup({ canvas, ctx, data, count, slider, select, panel, t }) {
  let photo,
    frame,
    split = 0.48,
    filter = 0,
    strength = 1;
  function source() {
    const d = data(),
      w = (canvas.width = d[0]),
      h = (canvas.height = count() / w);
    if (photo) {
      const s = Math.max(w / photo.width, h / photo.height);
      ctx.drawImage(
        photo,
        (w - photo.width * s) / 2,
        (h - photo.height * s) / 2,
        photo.width * s,
        photo.height * s,
      );
    } else {
      ctx.fillStyle = '#dae7f5';
      ctx.fillRect(0, 0, w, h);
      for (let i = 0; i < 40; i++) {
        let x = w * (0.5 + 0.44 * Math.sin(i * 37)),
          y = h * (0.5 + 0.44 * Math.cos(i * 13)),
          r = h * (0.05 + (0.11 * (i % 6)) / 5);
        const grad = ctx.createRadialGradient(x - r * 0.32, y - r * 0.4, 0, x, y, r);
        grad.addColorStop(0, '#fffaed');
        grad.addColorStop(1, ['#ef987c', '#5fb9b4', '#868bd8', '#f1be57'][i % 4]);
        ctx.fillStyle = grad;
        ctx.beginPath();
        ctx.arc(x, y, r, 0, 7);
        ctx.fill();
      }
    }
    frame = ctx.getImageData(0, 0, w, h);
    d.set(frame.data, 4);
    d.set(frame.data, 4 + w * h * 4);
    d[1] = filter;
    d[2] = strength;
  }
  const input = document.createElement('input');
  input.type = 'file';
  input.accept = 'image/*';
  async function open(file) {
    if (!file) return;
    try {
      const next = await createImageBitmap(file);
      photo?.close();
      photo = next;
      panel.setValue('Image', next.width + ' × ' + next.height);
      source();
    } catch {
      panel.setValue('Image', t('Invalid image'));
    }
  }
  input.onchange = () => open(input.files[0]);
  panel.addButton('Open image', () => input.click());
  canvas.ondragover = (e) => e.preventDefault();
  canvas.ondrop = (e) => {
    e.preventDefault();
    open(e.dataTransfer.files[0]);
  };
  select('Filter', ['Gaussian blur', 'Sobel edges', 'Sharpen', 'Bloom'], (i) => (data()[1] = filter = i));
  slider('Strength', 0, 3, 0.05, 1, (v) => (data()[2] = strength = v));
  const control = slider('Split', 0, 1, 0.01, split, (v) => (split = v));
  return {
    dragHint: 'Move divider',
    reset: source,
    pointer(x) {
      split = x;
      control.show(x);
    },
    draw(d, n) {
      const w = canvas.width,
        line = Math.round(w * split);
      for (let i = 0; i < n; i++) {
        let j = 4 * (i + (i % w < line ? 0 : n)) + 4;
        for (let k = 0; k < 3; k++) frame.data[4 * i + k] = d[j + k];
      }
      ctx.putImageData(frame, 0, 0);
      ctx.fillStyle = 'white';
      ctx.fillRect(line, 0, Math.ceil(w / 500), canvas.height);
    },
  };
}
show(sceneDefinition, import.meta.url, setup);
