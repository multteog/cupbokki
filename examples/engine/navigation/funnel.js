// funnel.js: the mirror of funnel.bokki — pulls the shortest path through a corridor of portals tight and lays it on the surface.

import { PORTAL_FLOATS } from './navigation_mesh.js';

export const POINT_FLOATS = 3;
const SAME_POINT_LIMIT = 1.0e-12;
const PARALLEL_LIMIT = 1.0e-12;

export class Funnel {
    constructor() {
        this.capacity = 0;
        this.portals = new Float64Array(0);
        this.corners = new Float64Array(0);
        this.cornerPortals = new Uint32Array(0);
        this.points = new Float32Array(0);
        this.portalCount = 0;
        this.cornerCount = 0;
        this.pointCount = 0;
        this.pathLength = 0;
    }
}

export function initialize(funnel, polygonCapacity) {
    const capacity = polygonCapacity + 2;
    funnel.capacity = capacity;
    funnel.portals = new Float64Array(capacity * PORTAL_FLOATS);
    funnel.corners = new Float64Array(capacity * POINT_FLOATS);
    funnel.cornerPortals = new Uint32Array(capacity);
    funnel.points = new Float32Array(capacity * 2 * POINT_FLOATS);
    funnel.portalCount = 0;
    funnel.cornerCount = 0;
    funnel.pointCount = 0;
    funnel.pathLength = 0;
}

function setPortal(portals, index, leftX, leftY, leftHeight, rightX, rightY, rightHeight) {
    const portal = index * PORTAL_FLOATS;
    portals[portal] = leftX;
    portals[portal + 1] = leftY;
    portals[portal + 2] = leftHeight;
    portals[portal + 3] = rightX;
    portals[portal + 4] = rightY;
    portals[portal + 5] = rightHeight;
}

export function buildPortals(funnel, mesh, corridorLinks, corridorLength, startX, startY, startHeight, goalX, goalY, goalHeight, portalMargin) {
    const portals = funnel.portals;
    const linkPortals = mesh.linkPortals;
    setPortal(portals, 0, startX, startY, startHeight, startX, startY, startHeight);
    for (let index = 0; index < corridorLength; index += 1) {
        const source = corridorLinks[index] * PORTAL_FLOATS;
        const leftX = linkPortals[source];
        const leftY = linkPortals[source + 1];
        const leftHeight = linkPortals[source + 2];
        const alongX = linkPortals[source + 3] - leftX;
        const alongY = linkPortals[source + 4] - leftY;
        const alongHeight = linkPortals[source + 5] - leftHeight;
        let margin = portalMargin / Math.sqrt(alongX * alongX + alongY * alongY);
        if (margin > 0.5) {
            margin = 0.5;
        }
        const far = 1 - margin;
        setPortal(portals, index + 1,
            leftX + margin * alongX, leftY + margin * alongY, leftHeight + margin * alongHeight,
            leftX + far * alongX, leftY + far * alongY, leftHeight + far * alongHeight);
    }
    setPortal(portals, corridorLength + 1, goalX, goalY, goalHeight, goalX, goalY, goalHeight);
    funnel.portalCount = corridorLength + 2;
    return funnel.portalCount;
}

function turn(fromX, fromY, throughX, throughY, toX, toY) {
    return (throughX - fromX) * (toY - fromY) - (throughY - fromY) * (toX - fromX);
}

function isSamePoint(firstX, firstY, secondX, secondY) {
    const differenceX = firstX - secondX;
    const differenceY = firstY - secondY;
    return differenceX * differenceX + differenceY * differenceY < SAME_POINT_LIMIT;
}

function addCorner(funnel, x, y, height, portalIndex) {
    const corners = funnel.corners;
    const count = funnel.cornerCount;
    if (count > 0 && isSamePoint(corners[(count - 1) * POINT_FLOATS], corners[(count - 1) * POINT_FLOATS + 1], x, y)) {
        funnel.cornerPortals[count - 1] = portalIndex;
        return;
    }
    corners[count * POINT_FLOATS] = x;
    corners[count * POINT_FLOATS + 1] = y;
    corners[count * POINT_FLOATS + 2] = height;
    funnel.cornerPortals[count] = portalIndex;
    funnel.cornerCount = count + 1;
}

export function pullString(funnel) {
    const portals = funnel.portals;
    const portalCount = funnel.portalCount;
    let apexX = portals[0];
    let apexY = portals[1];
    let leftX = apexX;
    let leftY = apexY;
    let leftHeight = portals[2];
    let rightX = apexX;
    let rightY = apexY;
    let rightHeight = leftHeight;
    let leftIndex = 0;
    let rightIndex = 0;
    funnel.cornerCount = 0;
    addCorner(funnel, apexX, apexY, leftHeight, 0);
    let index = 1;
    while (index < portalCount) {
        const portal = index * PORTAL_FLOATS;
        const newLeftX = portals[portal];
        const newLeftY = portals[portal + 1];
        const newRightX = portals[portal + 3];
        const newRightY = portals[portal + 4];
        if (turn(apexX, apexY, rightX, rightY, newRightX, newRightY) >= 0) {
            if (isSamePoint(apexX, apexY, rightX, rightY) || turn(apexX, apexY, leftX, leftY, newRightX, newRightY) < 0) {
                rightX = newRightX;
                rightY = newRightY;
                rightHeight = portals[portal + 5];
                rightIndex = index;
            } else {
                addCorner(funnel, leftX, leftY, leftHeight, leftIndex);
                apexX = leftX;
                apexY = leftY;
                rightX = apexX;
                rightY = apexY;
                rightHeight = leftHeight;
                rightIndex = leftIndex;
                index = leftIndex + 1;
                continue;
            }
        }
        if (turn(apexX, apexY, leftX, leftY, newLeftX, newLeftY) <= 0) {
            if (isSamePoint(apexX, apexY, leftX, leftY) || turn(apexX, apexY, rightX, rightY, newLeftX, newLeftY) > 0) {
                leftX = newLeftX;
                leftY = newLeftY;
                leftHeight = portals[portal + 2];
                leftIndex = index;
            } else {
                addCorner(funnel, rightX, rightY, rightHeight, rightIndex);
                apexX = rightX;
                apexY = rightY;
                leftX = apexX;
                leftY = apexY;
                leftHeight = rightHeight;
                leftIndex = rightIndex;
                index = rightIndex + 1;
                continue;
            }
        }
        index += 1;
    }
    const goal = (portalCount - 1) * PORTAL_FLOATS;
    addCorner(funnel, portals[goal], portals[goal + 1], portals[goal + 2], portalCount - 1);
    return funnel.cornerCount;
}

function addPoint(funnel, x, y, height) {
    const points = funnel.points;
    const point = funnel.pointCount * POINT_FLOATS;
    points[point] = x;
    points[point + 1] = y;
    points[point + 2] = height;
    funnel.pointCount += 1;
}

export function writePoints(funnel, includeCrossings) {
    const portals = funnel.portals;
    const corners = funnel.corners;
    const cornerPortals = funnel.cornerPortals;
    const cornerCount = funnel.cornerCount;
    let length = 0;
    let previousX = corners[0];
    let previousY = corners[1];
    let previousHeight = corners[2];
    funnel.pointCount = 0;
    addPoint(funnel, previousX, previousY, previousHeight);
    for (let corner = 1; corner < cornerCount; corner += 1) {
        const cornerX = corners[corner * POINT_FLOATS];
        const cornerY = corners[corner * POINT_FLOATS + 1];
        const cornerHeight = corners[corner * POINT_FLOATS + 2];
        if (includeCrossings !== 0) {
            const startX = previousX;
            const startY = previousY;
            const lastPortal = cornerPortals[corner];
            for (let index = cornerPortals[corner - 1] + 1; index < lastPortal; index += 1) {
                const portal = index * PORTAL_FLOATS;
                const leftX = portals[portal];
                const leftY = portals[portal + 1];
                const leftHeight = portals[portal + 2];
                const leftSide = turn(startX, startY, cornerX, cornerY, leftX, leftY);
                const rightSide = turn(startX, startY, cornerX, cornerY, portals[portal + 3], portals[portal + 4]);
                const span = leftSide - rightSide;
                let fraction = 0.5;
                if (Math.abs(span) > PARALLEL_LIMIT) {
                    fraction = leftSide / span;
                }
                if (fraction < 0) {
                    fraction = 0;
                }
                if (fraction > 1) {
                    fraction = 1;
                }
                const crossingX = leftX + fraction * (portals[portal + 3] - leftX);
                const crossingY = leftY + fraction * (portals[portal + 4] - leftY);
                const crossingHeight = leftHeight + fraction * (portals[portal + 5] - leftHeight);
                const stepX = crossingX - previousX;
                const stepY = crossingY - previousY;
                const stepHeight = crossingHeight - previousHeight;
                length += Math.sqrt(stepX * stepX + stepY * stepY + stepHeight * stepHeight);
                addPoint(funnel, crossingX, crossingY, crossingHeight);
                previousX = crossingX;
                previousY = crossingY;
                previousHeight = crossingHeight;
            }
        }
        const lastX = cornerX - previousX;
        const lastY = cornerY - previousY;
        const lastHeight = cornerHeight - previousHeight;
        length += Math.sqrt(lastX * lastX + lastY * lastY + lastHeight * lastHeight);
        addPoint(funnel, cornerX, cornerY, cornerHeight);
        previousX = cornerX;
        previousY = cornerY;
        previousHeight = cornerHeight;
    }
    funnel.pathLength = length;
    return funnel.pointCount;
}
