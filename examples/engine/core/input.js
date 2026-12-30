// input.js: keyboard, pointer and wheel state of one element, with handlers.
// Positions are CSS pixels relative to the element's top-left corner.

/**
 * @typedef {Object} PointerState
 * @property {number} x
 * @property {number} y
 * @property {number} buttons bit mask as in PointerEvent.buttons (1 left, 2 right, 4 middle)
 * @property {boolean} inside whether the pointer is over the element
 */

/**
 * Listens on an element (pointer, wheel) and on the window (keys).
 * Keys are identified by KeyboardEvent.code, e.g. "KeyB", "Space", "ArrowLeft".
 *
 * @param {HTMLElement} element
 * @returns {{
 *   pointer: PointerState,
 *   isKeyDown: (code: string) => boolean,
 *   onKeyDown: (code: string, handler: (event: KeyboardEvent) => void) => void,
 *   onPointerDown: (handler: (pointer: PointerState, event: PointerEvent) => void) => void,
 *   onPointerMove: (handler: (pointer: PointerState, event: PointerEvent) => void) => void,
 *   onPointerUp: (handler: (pointer: PointerState, event: PointerEvent) => void) => void,
 *   onDrag: (handler: (deltaX: number, deltaY: number, pointer: PointerState, event: PointerEvent) => void) => void,
 *   onWheel: (handler: (deltaY: number, pointer: PointerState, event: WheelEvent) => void) => void,
 *   dispose: () => void,
 * }}
 */
export function createInput(element) {
  /** @type {PointerState} */
  const pointer = { x: 0, y: 0, buttons: 0, inside: false };
  const keysDown = new Set();
  const keyHandlers = new Map();
  const handlers = { down: [], move: [], up: [], drag: [], wheel: [] };
  const abortController = new AbortController();
  const listenerOptions = { signal: abortController.signal };

  const updatePointer = (event) => {
    const bounds = element.getBoundingClientRect();
    pointer.x = event.clientX - bounds.left;
    pointer.y = event.clientY - bounds.top;
    pointer.buttons = event.buttons;
  };

  element.addEventListener('pointerdown', (event) => {
    updatePointer(event);
    element.setPointerCapture(event.pointerId);
    for (const handler of handlers.down) { handler(pointer, event); }
  }, listenerOptions);

  element.addEventListener('pointermove', (event) => {
    const previousX = pointer.x;
    const previousY = pointer.y;
    updatePointer(event);
    pointer.inside = true;
    for (const handler of handlers.move) { handler(pointer, event); }
    if (pointer.buttons !== 0) {
      for (const handler of handlers.drag) { handler(pointer.x - previousX, pointer.y - previousY, pointer, event); }
    }
  }, listenerOptions);

  element.addEventListener('pointerup', (event) => {
    updatePointer(event);
    for (const handler of handlers.up) { handler(pointer, event); }
  }, listenerOptions);

  element.addEventListener('pointerleave', () => { pointer.inside = false; }, listenerOptions);
  element.addEventListener('contextmenu', (event) => event.preventDefault(), listenerOptions);

  element.addEventListener('wheel', (event) => {
    event.preventDefault();
    updatePointer(event);
    for (const handler of handlers.wheel) { handler(event.deltaY, pointer, event); }
  }, { signal: abortController.signal, passive: false });

  window.addEventListener('keydown', (event) => {
    const target = event.target;
    const shortcut = event.code === 'KeyB' && (target instanceof HTMLSelectElement
      || (target instanceof HTMLInputElement && target.type === 'range'));
    const isTyping = !shortcut && (target instanceof HTMLInputElement || target instanceof HTMLSelectElement
      || target instanceof HTMLTextAreaElement || target?.isContentEditable);
    if (isTyping || event.ctrlKey || event.metaKey || event.altKey) {
      return;
    }
    const isRepeat = keysDown.has(event.code);
    keysDown.add(event.code);
    const handler = keyHandlers.get(event.code);
    if (handler && !isRepeat) {
      event.preventDefault();
      handler(event);
    }
  }, listenerOptions);

  window.addEventListener('keyup', (event) => { keysDown.delete(event.code); }, listenerOptions);
  window.addEventListener('blur', () => { keysDown.clear(); }, listenerOptions);

  return {
    pointer,
    isKeyDown: (code) => keysDown.has(code),
    onKeyDown: (code, handler) => { keyHandlers.set(code, handler); },
    onPointerDown: (handler) => { handlers.down.push(handler); },
    onPointerMove: (handler) => { handlers.move.push(handler); },
    onPointerUp: (handler) => { handlers.up.push(handler); },
    onDrag: (handler) => { handlers.drag.push(handler); },
    onWheel: (handler) => { handlers.wheel.push(handler); },
    dispose: () => abortController.abort(),
  };
}
