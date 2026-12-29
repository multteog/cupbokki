// mesh_search.js: the mirror of mesh_search.bokki — A* over the polygons of a navigation mesh, entering each polygon at the point of its portal nearest the straight line to the goal.

import * as indexedHeap from '../../common/collections/indexed_heap.js';
import { PORTAL_FLOATS } from './navigation_mesh.js';

const GENERATION_LIMIT = 0x7FFFFFF0;
const PARALLEL_LIMIT = 1.0e-9;

export class MeshSearch {
    constructor() {
        this.capacity = 0;
        this.costs = new Float64Array(0);
        this.entryX = new Float64Array(0);
        this.entryY = new Float64Array(0);
        this.entryHeight = new Float64Array(0);
        this.parents = new Uint32Array(0);
        this.parentLinks = new Uint32Array(0);
        this.states = new Uint32Array(0);
        this.corridorLinks = new Uint32Array(0);
        this.heap = new indexedHeap.IndexedHeap();
        this.generation = 0;
        this.corridorLength = 0;
        this.expandedCount = 0;
        this.climbPenalty = 0;
        this.portalMargin = 0;
        this.margins = new Float64Array(0);
    }
}

export function initialize(search, mesh, climbPenalty, portalMargin) {
    const polygonCapacity = mesh.polygonCount;
    search.margins = new Float64Array(mesh.linkCount);
    search.capacity = polygonCapacity;
    search.costs = new Float64Array(polygonCapacity);
    search.entryX = new Float64Array(polygonCapacity);
    search.entryY = new Float64Array(polygonCapacity);
    search.entryHeight = new Float64Array(polygonCapacity);
    search.parents = new Uint32Array(polygonCapacity);
    search.parentLinks = new Uint32Array(polygonCapacity);
    search.states = new Uint32Array(polygonCapacity);
    search.corridorLinks = new Uint32Array(polygonCapacity);
    indexedHeap.initialize(search.heap, new Float32Array(polygonCapacity), new Uint32Array(polygonCapacity),
        new Uint32Array(polygonCapacity), polygonCapacity, polygonCapacity);
    search.generation = 0;
    search.corridorLength = 0;
    search.expandedCount = 0;
    search.climbPenalty = climbPenalty;
    search.portalMargin = portalMargin;
}

export function findCorridor(search, mesh, startPolygon, startX, startY, startHeight, goalPolygon, goalX, goalY, goalHeight) {
    const polygonFirstLink = mesh.polygonFirstLink;
    const linkTargets = mesh.linkTargets;
    const linkPortals = mesh.linkPortals;
    const costs = search.costs;
    const entryX = search.entryX;
    const entryY = search.entryY;
    const entryHeight = search.entryHeight;
    const parents = search.parents;
    const parentLinks = search.parentLinks;
    const states = search.states;
    const heap = search.heap;
    const climbPenalty = search.climbPenalty;
    // Cache one fraction per directed portal for both A* and the funnel.
    const margins = search.margins;
    if (search.generation === 0) {
        for (let edge = 0; edge < mesh.linkCount; edge += 1) {
            const p = edge * PORTAL_FLOATS;
            const dx = linkPortals[p + 3] - linkPortals[p];
            const dy = linkPortals[p + 4] - linkPortals[p + 1];
            const length = Math.sqrt(dx * dx + dy * dy);
            margins[edge] = 0.5;
            if (length > 0) {
                margins[edge] = Math.min(0.5, search.portalMargin / length);
            }
        }
    }
    if (search.generation >= GENERATION_LIMIT) {
        states.fill(0);
        search.generation = 0;
    }
    search.generation += 1;
    const openState = search.generation << 1;
    const closedState = openState | 1;
    let expanded = 0;
    let found = false;

    indexedHeap.clear(heap);
    costs[startPolygon] = 0;
    entryX[startPolygon] = startX;
    entryY[startPolygon] = startY;
    entryHeight[startPolygon] = startHeight;
    parents[startPolygon] = startPolygon;
    states[startPolygon] = openState;
    indexedHeap.pushOrDecrease(heap, 0, startPolygon);

    while (heap.count > 0) {
        const current = indexedHeap.pop(heap);
        if (current === goalPolygon) {
            found = true;
            break;
        }
        states[current] = closedState;
        expanded += 1;
        const cost = costs[current];
        const fromX = entryX[current];
        const fromY = entryY[current];
        const fromHeight = entryHeight[current];
        const towardX = goalX - fromX;
        const towardY = goalY - fromY;
        const lastLink = polygonFirstLink[current + 1];
        for (let link = polygonFirstLink[current]; link < lastLink; link += 1) {
            const target = linkTargets[link];
            const state = states[target];
            if (state === closedState) {
                continue;
            }
            const portal = link * PORTAL_FLOATS;
            const leftX = linkPortals[portal];
            const leftY = linkPortals[portal + 1];
            const leftHeight = linkPortals[portal + 2];
            const alongX = linkPortals[portal + 3] - leftX;
            const alongY = linkPortals[portal + 4] - leftY;
            const margin = margins[link];
            const denominator = towardX * alongY - towardY * alongX;
            let fraction = margin;
            if (Math.abs(denominator) > PARALLEL_LIMIT) {
                fraction = ((leftX - fromX) * towardY - (leftY - fromY) * towardX) / denominator;
            } else if (margin < 0.5) {
                fraction = ((fromX - leftX) * alongX + (fromY - leftY) * alongY) / (alongX * alongX + alongY * alongY);
            }
            if (fraction < margin) {
                fraction = margin;
            }
            if (fraction > 1 - margin) {
                fraction = 1 - margin;
            }
            const pointX = leftX + fraction * alongX;
            const pointY = leftY + fraction * alongY;
            const pointHeight = leftHeight + fraction * (linkPortals[portal + 5] - leftHeight);
            const stepX = pointX - fromX;
            const stepY = pointY - fromY;
            const climb = pointHeight - fromHeight;
            const newCost = cost + Math.sqrt(stepX * stepX + stepY * stepY + climb * climb) + climbPenalty * Math.abs(climb);
            if (state !== openState || newCost < costs[target]) {
                costs[target] = newCost;
                entryX[target] = pointX;
                entryY[target] = pointY;
                entryHeight[target] = pointHeight;
                parents[target] = current;
                parentLinks[target] = link;
                states[target] = openState;
                const remainingX = goalX - pointX;
                const remainingY = goalY - pointY;
                const remainingHeight = goalHeight - pointHeight;
                const remaining = Math.sqrt(remainingX * remainingX + remainingY * remainingY + remainingHeight * remainingHeight);
                indexedHeap.pushOrDecrease(heap, Math.fround(newCost + remaining), target);
            }
        }
    }
    indexedHeap.clear(heap);
    search.expandedCount += expanded;
    search.corridorLength = 0;
    if (!found) {
        return 0;
    }
    const corridorLinks = search.corridorLinks;
    let length = 0;
    let polygon = goalPolygon;
    while (polygon !== startPolygon) {
        polygon = parents[polygon];
        length += 1;
    }
    let slot = length;
    polygon = goalPolygon;
    while (slot > 0) {
        slot -= 1;
        corridorLinks[slot] = parentLinks[polygon];
        polygon = parents[polygon];
    }
    search.corridorLength = length;
    return 1;
}
