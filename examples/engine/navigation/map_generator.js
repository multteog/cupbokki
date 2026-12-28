// map_generator.js: builds the cells of a 2D map once, for both backends — sectors of caves, rooms, mazes and pillar fields joined by gates.
//
// cells[y * width + x] is 0 for a wall and 1 for free ground. The outermost ring is always wall, as grid_search wants.

import { createRandom } from '../core/random.js';

export const SECTOR_CELLS = 64;
const SECTOR_KINDS = ['cave', 'rooms', 'maze', 'pillars'];
const MINIMUM_ROOM_CELLS = 9;
const MAZE_PITCH = 4;

function fillRectangle(map, firstX, firstY, lastX, lastY, value) {
  for (let y = Math.max(1, firstY); y <= Math.min(map.height - 2, lastY); y += 1) {
    for (let x = Math.max(1, firstX); x <= Math.min(map.width - 2, lastX); x += 1) {
      map.cells[y * map.width + x] = value;
    }
  }
}

function carveCave(map, random, originX, originY, density) {
  const size = SECTOR_CELLS;
  const wallChance = 0.36 + 0.13 * density;
  let current = new Uint8Array(size * size);
  let next = new Uint8Array(size * size);
  for (let index = 0; index < current.length; index += 1) {
    current[index] = random.next() < wallChance ? 0 : 1;
  }
  for (let pass = 0; pass < 4; pass += 1) {
    for (let y = 0; y < size; y += 1) {
      for (let x = 0; x < size; x += 1) {
        let walls = 0;
        for (let offsetY = -1; offsetY <= 1; offsetY += 1) {
          for (let offsetX = -1; offsetX <= 1; offsetX += 1) {
            const neighborX = x + offsetX;
            const neighborY = y + offsetY;
            const outside = neighborX < 0 || neighborY < 0 || neighborX >= size || neighborY >= size;
            walls += outside || current[neighborY * size + neighborX] === 0 ? 1 : 0;
          }
        }
        next[y * size + x] = walls >= 5 ? 0 : 1;
      }
    }
    [current, next] = [next, current];
  }
  for (let y = 0; y < size; y += 1) {
    for (let x = 0; x < size; x += 1) {
      fillRectangle(map, originX + x, originY + y, originX + x, originY + y, current[y * size + x]);
    }
  }
}

function carveRooms(map, random, firstX, firstY, lastX, lastY, density) {
  const sizeX = lastX - firstX + 1;
  const sizeY = lastY - firstY + 1;
  const minimum = MINIMUM_ROOM_CELLS + Math.round(8 * (1 - density));
  const splitAlongX = sizeX > sizeY;
  const size = splitAlongX ? sizeX : sizeY;
  if (size < 2 * minimum + 1) {
    fillRectangle(map, firstX, firstY, lastX, lastY, 1);
    return;
  }
  const split = minimum + random.integer(size - 2 * minimum);
  const doorWidth = 2;
  if (splitAlongX) {
    const wallX = firstX + split;
    carveRooms(map, random, firstX, firstY, wallX - 1, lastY, density);
    carveRooms(map, random, wallX + 1, firstY, lastX, lastY, density);
    fillRectangle(map, wallX, firstY, wallX, lastY, 0);
    const doorY = firstY + 1 + random.integer(Math.max(1, sizeY - doorWidth - 2));
    fillRectangle(map, wallX - 1, doorY, wallX + 1, doorY + doorWidth - 1, 1);
  } else {
    const wallY = firstY + split;
    carveRooms(map, random, firstX, firstY, lastX, wallY - 1, density);
    carveRooms(map, random, firstX, wallY + 1, lastX, lastY, density);
    fillRectangle(map, firstX, wallY, lastX, wallY, 0);
    const doorX = firstX + 1 + random.integer(Math.max(1, sizeX - doorWidth - 2));
    fillRectangle(map, doorX, wallY - 1, doorX + doorWidth - 1, wallY + 1, 1);
  }
}

function carveMaze(map, random, originX, originY, density) {
  const rooms = SECTOR_CELLS / MAZE_PITCH;
  const corridor = density > 0.66 ? 2 : 3;
  const visited = new Uint8Array(rooms * rooms);
  const stack = [0];
  visited[0] = 1;
  const open = (roomX, roomY, towardX, towardY) => {
    const x = originX + roomX * MAZE_PITCH + 1;
    const y = originY + roomY * MAZE_PITCH + 1;
    fillRectangle(map, Math.min(x, x + towardX * MAZE_PITCH), Math.min(y, y + towardY * MAZE_PITCH),
      Math.max(x, x + towardX * MAZE_PITCH) + corridor - 1, Math.max(y, y + towardY * MAZE_PITCH) + corridor - 1, 1);
  };
  const steps = [[1, 0], [-1, 0], [0, 1], [0, -1]];
  fillRectangle(map, originX, originY, originX + SECTOR_CELLS - 1, originY + SECTOR_CELLS - 1, 0);
  while (stack.length > 0) {
    const room = stack[stack.length - 1];
    const roomX = room % rooms;
    const roomY = Math.floor(room / rooms);
    const choices = steps.filter(([stepX, stepY]) => {
      const nextX = roomX + stepX;
      const nextY = roomY + stepY;
      return nextX >= 0 && nextY >= 0 && nextX < rooms && nextY < rooms && visited[nextY * rooms + nextX] === 0;
    });
    if (choices.length === 0) {
      stack.pop();
      continue;
    }
    const [stepX, stepY] = choices[random.integer(choices.length)];
    open(roomX, roomY, stepX, stepY);
    visited[(roomY + stepY) * rooms + roomX + stepX] = 1;
    stack.push((roomY + stepY) * rooms + roomX + stepX);
  }
  const extraOpenings = Math.round(rooms * rooms * 0.12 * (1 - density) + 6);
  for (let index = 0; index < extraOpenings; index += 1) {
    const roomX = random.integer(rooms - 1);
    const roomY = random.integer(rooms - 1);
    const [stepX, stepY] = steps[random.integer(2) * 2];
    open(roomX, roomY, stepX, stepY);
  }
}

function carvePillars(map, random, originX, originY, density) {
  fillRectangle(map, originX, originY, originX + SECTOR_CELLS - 1, originY + SECTOR_CELLS - 1, 1);
  const pillarCount = Math.round(30 + 150 * density);
  for (let index = 0; index < pillarCount; index += 1) {
    const sizeX = 1 + random.integer(4);
    const sizeY = 1 + random.integer(4);
    const x = originX + 1 + random.integer(SECTOR_CELLS - sizeX - 2);
    const y = originY + 1 + random.integer(SECTOR_CELLS - sizeY - 2);
    fillRectangle(map, x, y, x + sizeX - 1, y + sizeY - 1, 0);
  }
}

function carveGate(map, x, y, stepX, stepY) {
  for (const direction of [1, -1]) {
    let gateX = direction > 0 ? x : x - stepX;
    let gateY = direction > 0 ? y : y - stepY;
    for (let length = 0; length < SECTOR_CELLS / 2; length += 1) {
      const reachedGround = length > 1 && map.cells[gateY * map.width + gateX] === 1
        && map.cells[(gateY + stepX) * map.width + gateX + stepY] === 1;
      fillRectangle(map, gateX - stepY, gateY - stepX, gateX + stepY, gateY + stepX, 1);
      if (reachedGround) {
        break;
      }
      gateX += stepX * direction;
      gateY += stepY * direction;
    }
  }
}

function keepLargestRegion(map) {
  const { cells, width, height } = map;
  const labels = new Int32Array(width * height).fill(-1);
  const queue = new Uint32Array(width * height);
  let bestLabel = -1;
  let bestSize = 0;
  let labelCount = 0;
  for (let start = 0; start < cells.length; start += 1) {
    if (cells[start] === 0 || labels[start] >= 0) {
      continue;
    }
    let head = 0;
    let tail = 0;
    queue[tail] = start;
    tail += 1;
    labels[start] = labelCount;
    while (head < tail) {
      const cell = queue[head];
      head += 1;
      for (const neighbor of [cell - 1, cell + 1, cell - width, cell + width]) {
        if (cells[neighbor] !== 0 && labels[neighbor] < 0) {
          labels[neighbor] = labelCount;
          queue[tail] = neighbor;
          tail += 1;
        }
      }
    }
    if (tail > bestSize) {
      bestSize = tail;
      bestLabel = labelCount;
    }
    labelCount += 1;
  }
  for (let cell = 0; cell < cells.length; cell += 1) {
    if (labels[cell] !== bestLabel) {
      cells[cell] = 0;
    }
  }
  return bestSize;
}

/**
 * @param {{ width: number, height: number, seed: number, density: number }} options width and height are multiples of SECTOR_CELLS; density is 0 … 1
 * @returns {{ cells: Uint8Array, width: number, height: number, freeCount: number }}
 */
export function generateMap(options) {
  const { width, height, seed } = options;
  const density = Math.max(0, Math.min(1, options.density));
  const random = createRandom(seed * 7919 + 17);
  const map = { cells: new Uint8Array(width * height), width, height, freeCount: 0 };
  const sectorsX = width / SECTOR_CELLS;
  const sectorsY = height / SECTOR_CELLS;
  for (let sectorY = 0; sectorY < sectorsY; sectorY += 1) {
    for (let sectorX = 0; sectorX < sectorsX; sectorX += 1) {
      const originX = sectorX * SECTOR_CELLS;
      const originY = sectorY * SECTOR_CELLS;
      const kind = SECTOR_KINDS[(sectorX + sectorY * 3 + random.integer(2) + seed) % SECTOR_KINDS.length];
      if (kind === 'cave') {
        carveCave(map, random, originX, originY, density);
      } else if (kind === 'rooms') {
        fillRectangle(map, originX, originY, originX + SECTOR_CELLS - 1, originY + SECTOR_CELLS - 1, 0);
        carveRooms(map, random, originX + 1, originY + 1, originX + SECTOR_CELLS - 2, originY + SECTOR_CELLS - 2, density);
      } else if (kind === 'maze') {
        carveMaze(map, random, originX, originY, density);
      } else {
        carvePillars(map, random, originX, originY, density);
      }
    }
  }
  for (let sectorY = 0; sectorY < sectorsY; sectorY += 1) {
    for (let sectorX = 0; sectorX < sectorsX; sectorX += 1) {
      const middleX = sectorX * SECTOR_CELLS + SECTOR_CELLS / 2 + random.integer(16) - 8;
      const middleY = sectorY * SECTOR_CELLS + SECTOR_CELLS / 2 + random.integer(16) - 8;
      if (sectorX > 0) {
        carveGate(map, sectorX * SECTOR_CELLS, middleY, 1, 0);
      }
      if (sectorY > 0) {
        carveGate(map, middleX, sectorY * SECTOR_CELLS, 0, 1);
      }
    }
  }
  for (let x = 0; x < width; x += 1) {
    map.cells[x] = 0;
    map.cells[(height - 1) * width + x] = 0;
  }
  for (let y = 0; y < height; y += 1) {
    map.cells[y * width] = 0;
    map.cells[y * width + width - 1] = 0;
  }
  map.freeCount = keepLargestRegion(map);
  return map;
}
