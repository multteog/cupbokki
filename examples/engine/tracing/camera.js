import { dragObject, initialObjects, pickObject, pointerRay } from './objects.js';

// Rotate the original eye (0, 2.45, 6.4) about the subject at (0, 0.85, 0).
// Zoom and pan on the image plane so the eye cannot enter a sphere.
export function viewParameters({ yaw = 0, pitch = 0, zoom = 1, panX = 0, panY = 0 } = {}) {
  const cy = Math.cos(yaw), sy = Math.sin(yaw);
  const cp = Math.cos(pitch), sp = Math.sin(pitch);
  const radius = 6.4 * cp - 1.6 * sp;
  return [radius * sy, 0.85 + 1.6 * cp + 6.4 * sp, radius * cy,
    cy, sy, cp, sp, zoom, panX, panY + 0.25 * (zoom - 1)];
}

const clamp = (value, low, high) => Math.max(low, Math.min(high, value));

export function attachCamera({
  canvas, input, panel, reconfigure,
  requestFrame = requestAnimationFrame, cancelFrame = cancelAnimationFrame,
}) {
  const pointers = new Map();
  let view = {};
  let objects = initialObjects;
  let pick = null;
  const ray = e => pointerRay(canvas, viewParameters(view), e);
  const update = preview => reconfigure({ camera: view, objects, preview });
  let frame = 0;
  let settle = 0;
  const reset = () => {
    clearTimeout(settle);
    cancelFrame(frame);
    frame = 0;
    pick = null;
    view = {};
    update(false);
  };
  const move = changes => {
    view = { ...view, ...changes };
    // Coalesce all input since the previous display frame.
    if (!frame) {
      frame = requestFrame(() => {
        frame = 0;
        update(true);
      });
    }
    clearTimeout(settle);
    settle = setTimeout(() => {
      cancelFrame(frame);
      frame = 0;
      update(false);
    }, 150);
  };
  const zoomBy = factor => move({ zoom: clamp((view.zoom ?? 1) * factor, 0.18, 2.2) });
  const pan = (dx, dy, scale) => move({
    panX: clamp((view.panX ?? 0) - dx * scale, -0.8, 0.8),
    panY: clamp((view.panY ?? 0) + dy * scale, -0.5, 0.5),
  });
  input.onPointerDown((_, e) => {
    pointers.set(e.pointerId, e);
    pick = pointers.size === 1 && !e.shiftKey && !(e.buttons & 6)
      ? pickObject(objects, ray(e)) : null;
    canvas.style.cursor = pick ? 'move' : 'grabbing';
  });
  input.onPointerMove((_, e) => {
    const prev = pointers.get(e.pointerId);
    if (!prev) {
      if (!pointers.size) { canvas.style.cursor = pickObject(objects, ray(e)) ? 'move' : 'grab'; }
      return;
    }
    pointers.set(e.pointerId, e);
    const dx = e.clientX - prev.clientX, dy = e.clientY - prev.clientY;
    if (!dx && !dy) { return; }
    const width = Math.max(1, Math.min(canvas.clientWidth, canvas.clientHeight * 16 / 9));
    const scale = 1.04 * (view.zoom ?? 1) / width;
    if (pointers.size === 2) {
      const other = [...pointers.values()].find(p => p.pointerId !== e.pointerId);
      const gap = p => Math.hypot(p.clientX - other.clientX, p.clientY - other.clientY);
      if (gap(e) > 1 && gap(prev) > 1) { zoomBy(gap(prev) / gap(e)); }
      pan(dx / 2, dy / 2, scale);
    } else if (pick) {
      const current = ray(e);
      if (!current) { return; }
      const next = dragObject(objects, pick, current);
      if (objects !== next) {
        objects = next;
        move({});
      }
    } else if (e.buttons & 6 || e.shiftKey) {
      pan(dx, dy, scale);
    } else {
      move({
        yaw: (view.yaw ?? 0) - dx * 5 / width,
        pitch: clamp((view.pitch ?? 0) + dy * 4 / width, -0.235, 1.26),
      });
    }
  });
  const release = e => {
    pointers.delete(e.pointerId);
    if (!pointers.size) { pick = null; canvas.style.cursor = 'grab'; }
  };
  input.onPointerUp((_, e) => release(e));
  canvas.addEventListener('lostpointercapture', release);
  canvas.addEventListener('pointercancel', release);
  input.onWheel((delta, _, e) => {
    if (!pick) { zoomBy(Math.exp(delta * (e.deltaMode ? 0.04 : 0.0014))); }
  });
  input.onKeyDown('Home', reset);
  canvas.addEventListener('dblclick', reset);
  panel.addButton('Reset view', reset);
  panel.addButton('Reset scene', () => {
    objects = initialObjects;
    reset();
  });
}
