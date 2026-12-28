// navigation_mesh.js: the mirror of navigation_mesh.bokki — convex polygons joined by portals, with a grid that finds the polygon under a point.

export const ABSENT = 0xFFFFFFFF;
export const PORTAL_FLOATS = 6;
export const CORNER_FLOATS = 3;
export const PLANE_FLOATS = 3;
const NUDGE_COUNT = 4;
const NUDGE_X = [1, -1, 1, -1];
const NUDGE_Y = [1, 1, -1, -1];

export class NavigationMesh {
    constructor() {
        this.polygonCount = 0;
        this.linkCount = 0;
        this.cornerCount = 0;
        this.polygonFirstLink = new Uint32Array(1);
        this.linkTargets = new Uint32Array(0);
        this.linkPortals = new Float32Array(0);
        this.polygonFirstCorner = new Uint32Array(1);
        this.polygonCorners = new Float32Array(0);
        this.polygonPlanes = new Float32Array(0);
        this.polygonComponents = new Uint32Array(0);
        this.locatorOriginX = 0;
        this.locatorOriginY = 0;
        this.locatorInverseCellSize = 1;
        this.locatorColumns = 0;
        this.locatorRows = 0;
        this.locatorFirst = new Uint32Array(1);
        this.locatorPolygons = new Uint32Array(0);
    }
}

export function containsPoint(mesh, polygon, x, y) {
    const corners = mesh.polygonCorners;
    const first = mesh.polygonFirstCorner[polygon] * CORNER_FLOATS;
    const end = mesh.polygonFirstCorner[polygon + 1] * CORNER_FLOATS;
    let previousX = corners[end - CORNER_FLOATS];
    let previousY = corners[end - CORNER_FLOATS + 1];
    for (let corner = first; corner < end; corner += CORNER_FLOATS) {
        const cornerX = corners[corner];
        const cornerY = corners[corner + 1];
        if ((cornerX - previousX) * (y - previousY) - (cornerY - previousY) * (x - previousX) < 0) {
            return 0;
        }
        previousX = cornerX;
        previousY = cornerY;
    }
    return 1;
}

export function heightAt(mesh, polygon, x, y) {
    const planes = mesh.polygonPlanes;
    const plane = polygon * PLANE_FLOATS;
    return planes[plane] * x + planes[plane + 1] * y + planes[plane + 2];
}

export function locate(mesh, x, y, height) {
    const column = Math.floor((x - mesh.locatorOriginX) * mesh.locatorInverseCellSize);
    const row = Math.floor((y - mesh.locatorOriginY) * mesh.locatorInverseCellSize);
    if (column < 0 || row < 0 || column >= mesh.locatorColumns || row >= mesh.locatorRows) {
        return ABSENT;
    }
    const cell = row * mesh.locatorColumns + column;
    const end = mesh.locatorFirst[cell + 1];
    let best = ABSENT;
    let bestDistance = Infinity;
    for (let entry = mesh.locatorFirst[cell]; entry < end; entry += 1) {
        const polygon = mesh.locatorPolygons[entry];
        if (containsPoint(mesh, polygon, x, y) !== 0) {
            const distance = Math.abs(heightAt(mesh, polygon, x, y) - height);
            if (distance < bestDistance) {
                best = polygon;
                bestDistance = distance;
            }
        }
    }
    return best;
}

export function locateTolerant(mesh, x, y, height, tolerance) {
    let polygon = locate(mesh, x, y, height);
    for (let nudge = 0; nudge < NUDGE_COUNT && polygon === ABSENT; nudge += 1) {
        polygon = locate(mesh, x + NUDGE_X[nudge] * tolerance, y + NUDGE_Y[nudge] * tolerance, height);
    }
    return polygon;
}
