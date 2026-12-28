// traffic.js: the mirror of traffic.bokki — keeps a crowd of agents asking for paths: whose turn it is, where each one starts, which goal it gets.

import * as agentsModule from './agents.js';
import * as meshQuery from './mesh_query.js';
import * as navigationMesh from './navigation_mesh.js';
import * as random from '../../common/random/random.js';

const GOAL_ATTEMPTS = 16;
const RETURN_ATTEMPTS = 64;
const LOCATE_TOLERANCE = 0.001;
const POSITION_FLOATS = agentsModule.POSITION_FLOATS;

export class Traffic {
    constructor() {
        this.mesh = null;
        this.agents = null;
        this.generator = null;
        this.width = 0;
        this.height = 0;
        this.cursor = 0;
        this.queryCount = 0;
        this.failedCount = 0;
        this.pathLengthSum = 0;
    }
}

export function initialize(traffic, mesh, agents, generator, width, height) {
    traffic.mesh = mesh;
    traffic.agents = agents;
    traffic.generator = generator;
    traffic.width = width;
    traffic.height = height;
    traffic.cursor = 0;
    beginStep(traffic);
}

export function beginStep(traffic) {
    traffic.queryCount = 0;
    traffic.failedCount = 0;
    traffic.pathLengthSum = 0;
}

export function nextAgent(traffic) {
    const agent = traffic.cursor;
    traffic.cursor = agent + 1;
    if (traffic.cursor >= traffic.agents.count) {
        traffic.cursor = 0;
    }
    return agent;
}

export function anchor(traffic, agent) {
    const mesh = traffic.mesh;
    const agents = traffic.agents;
    const position = agent * POSITION_FLOATS;
    let polygon = navigationMesh.locateTolerant(mesh, agents.positions[position], agents.positions[position + 1], agents.positions[position + 2], LOCATE_TOLERANCE);
    for (let attempt = 0; attempt < RETURN_ATTEMPTS && polygon === navigationMesh.ABSENT; attempt += 1) {
        const x = random.below(traffic.generator, traffic.width) + 0.5;
        const y = random.below(traffic.generator, traffic.height) + 0.5;
        polygon = navigationMesh.locate(mesh, x, y, 0);
        if (polygon !== navigationMesh.ABSENT) {
            agents.positions[position] = x;
            agents.positions[position + 1] = y;
            agents.positions[position + 2] = navigationMesh.heightAt(mesh, polygon, x, y);
            agents.waypointCounts[agent] = 0;
            agents.waypointCursors[agent] = 0;
            agents.states[agent] = agentsModule.STATE_NEEDS_GOAL;
        }
    }
    return polygon;
}

export function chooseGoal(traffic, agent, startPolygon) {
    const mesh = traffic.mesh;
    const agents = traffic.agents;
    const goal = agent * POSITION_FLOATS;
    const component = mesh.polygonComponents[startPolygon];
    agents.states[agent] = agentsModule.STATE_NEEDS_PATH;
    for (let attempt = 0; attempt < GOAL_ATTEMPTS; attempt += 1) {
        const x = random.below(traffic.generator, traffic.width) + 0.5;
        const y = random.below(traffic.generator, traffic.height) + 0.5;
        const polygon = navigationMesh.locate(mesh, x, y, 0);
        if (polygon !== navigationMesh.ABSENT && mesh.polygonComponents[polygon] === component) {
            agents.goals[goal] = x;
            agents.goals[goal + 1] = y;
            agents.goals[goal + 2] = navigationMesh.heightAt(mesh, polygon, x, y);
            return polygon;
        }
    }
    agents.goals[goal] = agents.positions[goal];
    agents.goals[goal + 1] = agents.positions[goal + 1];
    agents.goals[goal + 2] = agents.positions[goal + 2];
    return startPolygon;
}

export function ensureGoal(traffic, agent, startPolygon) {
    const mesh = traffic.mesh;
    const agents = traffic.agents;
    if ((agents.states[agent] & agentsModule.STATE_MASK) === agentsModule.STATE_NEEDS_GOAL) {
        return chooseGoal(traffic, agent, startPolygon);
    }
    const goal = agent * POSITION_FLOATS;
    const polygon = navigationMesh.locate(mesh, agents.goals[goal], agents.goals[goal + 1], agents.goals[goal + 2]);
    if (polygon === navigationMesh.ABSENT || mesh.polygonComponents[polygon] !== mesh.polygonComponents[startPolygon]) {
        return chooseGoal(traffic, agent, startPolygon);
    }
    return polygon;
}

export function finishQuery(traffic, agent, points, pointCount, pathLength) {
    const agents = traffic.agents;
    traffic.queryCount += 1;
    if (pointCount === 0) {
        traffic.failedCount += 1;
        agents.waypointCounts[agent] = 0;
        agents.waypointCursors[agent] = 0;
        agents.states[agent] = agentsModule.STATE_NEEDS_GOAL;
        return;
    }
    agentsModule.setPath(agents, agent, points, pointCount);
    traffic.pathLengthSum += pathLength;
}

export function planOnMesh(traffic, search, funnel, agent, includeCrossings) {
    const startPolygon = anchor(traffic, agent);
    if (startPolygon === navigationMesh.ABSENT) {
        return;
    }
    const goalPolygon = ensureGoal(traffic, agent, startPolygon);
    const agents = traffic.agents;
    const position = agent * POSITION_FLOATS;
    const pointCount = meshQuery.findRoute(traffic.mesh, search, funnel, startPolygon,
        agents.positions[position], agents.positions[position + 1], agents.positions[position + 2],
        goalPolygon, agents.goals[position], agents.goals[position + 1], agents.goals[position + 2], includeCrossings);
    finishQuery(traffic, agent, funnel.points, pointCount, funnel.pathLength);
}

export function planBatchOnMesh(traffic, search, funnel, queryCount, includeCrossings) {
    for (let query = 0; query < queryCount; query += 1) {
        planOnMesh(traffic, search, funnel, nextAgent(traffic), includeCrossings);
    }
}

