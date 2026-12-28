// mesh_builder.js: builds a NavigationMesh once, for both backends, from rectangles on a tile grid — flat ground merged out of free cells, or sloped pieces given by a terrain.
//
// A rectangle is { firstX, firstY, endX, endY, heights } in whole tiles (end is exclusive); heights are those of its corners
// (firstX firstY), (endX firstY), (endX endY), (firstX endY). Two rectangles are joined where their edges overlap and their
// surfaces meet at both ends of the overlap, so a cliff or the side of a ramp is not a way through.

import { CORNER_FLOATS, NavigationMesh, PLANE_FLOATS, PORTAL_FLOATS } from './navigation_mesh.js';

const HEIGHT_TOLERANCE = 1.0e-4;
const RECTANGLE_CORNERS = 4;
const NO_OWNER = -1;

/**
 * Covers the free cells with rectangles of one cell value each: a rectangle grows right as far as it can, then down while
 * the whole row matches.
 *
 * @param {Uint8Array} cells 0 is a wall
 * @param {number} width
 * @param {number} height
 * @returns {{ firstX: number, firstY: number, endX: number, endY: number, value: number, heights: number[] }[]}
 */
export function mergeFreeCells(cells, width, height) {
  const taken = new Uint8Array(width * height);
  const rectangles = [];
  for (let y = 0; y < height; y += 1) {
    for (let x = 0; x < width; x += 1) {
      if (cells[y * width + x] === 0 || taken[y * width + x] !== 0) {
        continue;
      }
      const value = cells[y * width + x];
      let endX = x + 1;
      while (endX < width && cells[y * width + endX] === value && taken[y * width + endX] === 0) {
        endX += 1;
      }
      let endY = y + 1;
      let rowIsFree = true;
      while (endY < height && rowIsFree) {
        for (let column = x; column < endX; column += 1) {
          if (cells[endY * width + column] !== value || taken[endY * width + column] !== 0) {
            rowIsFree = false;
            break;
          }
        }
        if (rowIsFree) {
          endY += 1;
        }
      }
      for (let row = y; row < endY; row += 1) {
        taken.fill(1, row * width + x, row * width + endX);
      }
      rectangles.push({ firstX: x, firstY: y, endX, endY, value, heights: [0, 0, 0, 0] });
    }
  }
  return rectangles;
}

function surfaceHeight(rectangle, x, y) {
  const [nearLow, farLow, , nearHigh] = rectangle.heights;
  const alongX = (x - rectangle.firstX) / (rectangle.endX - rectangle.firstX);
  const alongY = (y - rectangle.firstY) / (rectangle.endY - rectangle.firstY);
  return nearLow + (farLow - nearLow) * alongX + (nearHigh - nearLow) * alongY;
}

function collectLinks(rectangles, owners, width, height) {
  const links = rectangles.map(() => []);
  const sides = [
    { stepX: 1, stepY: 0, outX: 0, outY: -1 },
    { stepX: 0, stepY: 1, outX: 1, outY: 0 },
    { stepX: 1, stepY: 0, outX: 0, outY: 1 },
    { stepX: 0, stepY: 1, outX: -1, outY: 0 },
  ];
  rectangles.forEach((rectangle, index) => {
    const centerX = (rectangle.firstX + rectangle.endX) / 2;
    const centerY = (rectangle.firstY + rectangle.endY) / 2;
    for (const side of sides) {
      const edgeX = side.outX > 0 ? rectangle.endX : rectangle.firstX;
      const edgeY = side.outY > 0 ? rectangle.endY : rectangle.firstY;
      const length = side.stepX !== 0 ? rectangle.endX - rectangle.firstX : rectangle.endY - rectangle.firstY;
      const outsideX = side.outX > 0 ? rectangle.endX : rectangle.firstX + side.outX;
      const outsideY = side.outY > 0 ? rectangle.endY : rectangle.firstY + side.outY;
      let runStart = 0;
      let runOwner = NO_OWNER;
      for (let step = 0; step <= length; step += 1) {
        const tileX = (side.outX !== 0 ? outsideX : rectangle.firstX + step);
        const tileY = (side.outY !== 0 ? outsideY : rectangle.firstY + step);
        const inside = step < length && tileX >= 0 && tileY >= 0 && tileX < width && tileY < height;
        const owner = inside ? owners[tileY * width + tileX] : NO_OWNER;
        if (owner === runOwner) {
          continue;
        }
        if (runOwner !== NO_OWNER) {
          const firstX = edgeX + side.stepX * runStart;
          const firstY = edgeY + side.stepY * runStart;
          const secondX = edgeX + side.stepX * step;
          const secondY = edgeY + side.stepY * step;
          const neighbor = rectangles[runOwner];
          const firstHeight = surfaceHeight(rectangle, firstX, firstY);
          const secondHeight = surfaceHeight(rectangle, secondX, secondY);
          const meets = Math.abs(firstHeight - surfaceHeight(neighbor, firstX, firstY)) < HEIGHT_TOLERANCE
            && Math.abs(secondHeight - surfaceHeight(neighbor, secondX, secondY)) < HEIGHT_TOLERANCE;
          if (meets) {
            const secondIsLeft = (firstX - centerX) * (secondY - centerY) - (firstY - centerY) * (secondX - centerX) > 0;
            links[index].push(secondIsLeft
              ? { target: runOwner, portal: [secondX, secondY, secondHeight, firstX, firstY, firstHeight] }
              : { target: runOwner, portal: [firstX, firstY, firstHeight, secondX, secondY, secondHeight] });
          }
        }
        runStart = step;
        runOwner = owner;
      }
    }
  });
  return links;
}

function labelComponents(links) {
  const components = new Uint32Array(links.length).fill(0xFFFFFFFF);
  let componentCount = 0;
  const stack = [];
  for (let start = 0; start < links.length; start += 1) {
    if (components[start] !== 0xFFFFFFFF) {
      continue;
    }
    components[start] = componentCount;
    stack.push(start);
    while (stack.length > 0) {
      const polygon = stack.pop();
      for (const link of links[polygon]) {
        if (components[link.target] === 0xFFFFFFFF) {
          components[link.target] = componentCount;
          stack.push(link.target);
        }
      }
    }
    componentCount += 1;
  }
  return components;
}

/**
 * @param {{ width: number, height: number, rectangles: any[], locatorCellSize?: number }} description tiles are one world unit wide
 * @returns {NavigationMesh & { rectangles: any[] }}
 */
export function buildMesh(description) {
  const { width, height, rectangles } = description;
  const locatorCellSize = description.locatorCellSize ?? 2;
  const owners = new Int32Array(width * height).fill(NO_OWNER);
  rectangles.forEach((rectangle, index) => {
    for (let y = rectangle.firstY; y < rectangle.endY; y += 1) {
      owners.fill(index, y * width + rectangle.firstX, y * width + rectangle.endX);
    }
  });
  const links = collectLinks(rectangles, owners, width, height);
  const polygonCount = rectangles.length;
  const linkCount = links.reduce((total, list) => total + list.length, 0);

  const mesh = new NavigationMesh();
  mesh.rectangles = rectangles;
  mesh.polygonCount = polygonCount;
  mesh.linkCount = linkCount;
  mesh.cornerCount = polygonCount * RECTANGLE_CORNERS;
  mesh.polygonFirstLink = new Uint32Array(polygonCount + 1);
  mesh.linkTargets = new Uint32Array(linkCount);
  mesh.linkPortals = new Float32Array(linkCount * PORTAL_FLOATS);
  mesh.polygonFirstCorner = new Uint32Array(polygonCount + 1);
  mesh.polygonCorners = new Float32Array(mesh.cornerCount * CORNER_FLOATS);
  mesh.polygonPlanes = new Float32Array(polygonCount * PLANE_FLOATS);
  mesh.polygonComponents = labelComponents(links);

  let nextLink = 0;
  rectangles.forEach((rectangle, index) => {
    mesh.polygonFirstLink[index] = nextLink;
    for (const link of links[index]) {
      mesh.linkTargets[nextLink] = link.target;
      mesh.linkPortals.set(link.portal, nextLink * PORTAL_FLOATS);
      nextLink += 1;
    }
    const { firstX, firstY, endX, endY, heights } = rectangle;
    mesh.polygonFirstCorner[index] = index * RECTANGLE_CORNERS;
    mesh.polygonCorners.set([
      firstX, firstY, heights[0], endX, firstY, heights[1], endX, endY, heights[2], firstX, endY, heights[3],
    ], index * RECTANGLE_CORNERS * CORNER_FLOATS);
    const slopeX = (heights[1] - heights[0]) / (endX - firstX);
    const slopeY = (heights[3] - heights[0]) / (endY - firstY);
    mesh.polygonPlanes.set([slopeX, slopeY, heights[0] - slopeX * firstX - slopeY * firstY], index * PLANE_FLOATS);
  });
  mesh.polygonFirstLink[polygonCount] = nextLink;
  mesh.polygonFirstCorner[polygonCount] = mesh.cornerCount;

  const columns = Math.ceil(width / locatorCellSize);
  const rows = Math.ceil(height / locatorCellSize);
  const counts = new Uint32Array(columns * rows + 1);
  const forEachLocatorCell = (rectangle, visit) => {
    const lastColumn = Math.ceil(rectangle.endX / locatorCellSize) - 1;
    const lastRow = Math.ceil(rectangle.endY / locatorCellSize) - 1;
    for (let row = Math.floor(rectangle.firstY / locatorCellSize); row <= lastRow; row += 1) {
      for (let column = Math.floor(rectangle.firstX / locatorCellSize); column <= lastColumn; column += 1) {
        visit(row * columns + column);
      }
    }
  };
  rectangles.forEach((rectangle) => forEachLocatorCell(rectangle, (cell) => { counts[cell + 1] += 1; }));
  for (let cell = 0; cell < columns * rows; cell += 1) {
    counts[cell + 1] += counts[cell];
  }
  const fill = counts.slice(0, columns * rows);
  mesh.locatorFirst = counts;
  mesh.locatorPolygons = new Uint32Array(counts[columns * rows]);
  rectangles.forEach((rectangle, index) => forEachLocatorCell(rectangle, (cell) => {
    mesh.locatorPolygons[fill[cell]] = index;
    fill[cell] += 1;
  }));
  mesh.locatorOriginX = 0;
  mesh.locatorOriginY = 0;
  mesh.locatorInverseCellSize = 1 / locatorCellSize;
  mesh.locatorColumns = columns;
  mesh.locatorRows = rows;
  return mesh;
}
