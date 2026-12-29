// Mirror proxy_grid.bokki. Reverse scatter keeps each cell in body order.
export function scatter(grid, count, proxyBody, slotBody) {
  const { cellCount, cellStart, cellItems, itemCell } = grid;
  grid.itemCount = count;
  let running = 0;
  for (let cell = 0; cell < cellCount; cell += 1) {
    running += cellStart[cell];
    cellStart[cell] = running;
  }
  cellStart[cellCount] = running;
  for (let proxy = count - 1; proxy >= 0; proxy -= 1) {
    const slot = --cellStart[itemCell[proxy]];
    cellItems[slot] = proxy;
    slotBody[slot] = proxyBody[proxy];
  }
}
