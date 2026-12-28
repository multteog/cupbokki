// agents.js: the mirror of agents.bokki — agents that each hold a goal and a short list of waypoints and walk along it.

export const POSITION_FLOATS = 3;
export const STATE_NEEDS_GOAL = 0;
export const STATE_NEEDS_PATH = 1;
export const STATE_WALKING = 2;
export const STATE_MASK = 0xFF;
export const PATH_IS_COMPLETE = 0x100;
const WALL_PROBE = 0.001;

export class AgentSet {
    constructor() {
        this.count = 0;
        this.waypointLimit = 0;
        this.positions = new Float32Array(0);
        this.goals = new Float32Array(0);
        this.speeds = new Float32Array(0);
        this.waypoints = new Float32Array(0);
        this.waypointCounts = new Uint32Array(0);
        this.waypointCursors = new Uint32Array(0);
        this.states = new Uint32Array(0);
    }
}

export function initialize(agents, count, waypointLimit) {
    agents.count = count;
    agents.waypointLimit = waypointLimit;
    agents.positions = new Float32Array(count * POSITION_FLOATS);
    agents.goals = new Float32Array(count * POSITION_FLOATS);
    agents.speeds = new Float32Array(count);
    agents.waypoints = new Float32Array(count * waypointLimit * POSITION_FLOATS);
    agents.waypointCounts = new Uint32Array(count);
    agents.waypointCursors = new Uint32Array(count);
    agents.states = new Uint32Array(count);
}

export function setPath(agents, agent, points, pointCount) {
    const limit = agents.waypointLimit;
    let kept = pointCount > 0 ? pointCount - 1 : 0;
    let state = STATE_WALKING | PATH_IS_COMPLETE;
    if (kept > limit) {
        kept = limit;
        state = STATE_WALKING;
    }
    if (kept === 0) {
        state = pointCount > 0 ? STATE_NEEDS_GOAL : STATE_NEEDS_PATH;
    }
    const waypoints = agents.waypoints;
    const first = agent * limit * POSITION_FLOATS;
    const floatCount = kept * POSITION_FLOATS;
    for (let index = 0; index < floatCount; index += 1) {
        waypoints[first + index] = points[POSITION_FLOATS + index];
    }
    agents.waypointCounts[agent] = kept;
    agents.waypointCursors[agent] = 0;
    agents.states[agent] = state;
}

export function isInsideWall(cells, width, x, y) {
    const low = Math.floor(y - WALL_PROBE) * width;
    const high = Math.floor(y + WALL_PROBE) * width;
    const left = Math.floor(x - WALL_PROBE);
    const right = Math.floor(x + WALL_PROBE);
    return cells[low + left] === 0 && cells[low + right] === 0 && cells[high + left] === 0 && cells[high + right] === 0 ? 1 : 0;
}

export function advance(agents, deltaSeconds, cells, width) {
    const count = agents.count;
    const limit = agents.waypointLimit;
    const positions = agents.positions;
    const speeds = agents.speeds;
    const waypoints = agents.waypoints;
    const waypointCounts = agents.waypointCounts;
    const waypointCursors = agents.waypointCursors;
    const states = agents.states;
    let arrivals = 0;
    for (let agent = 0; agent < count; agent += 1) {
        const state = states[agent];
        if ((state & STATE_MASK) !== STATE_WALKING) {
            continue;
        }
        const position = agent * POSITION_FLOATS;
        let x = positions[position];
        let y = positions[position + 1];
        let height = positions[position + 2];
        let remaining = speeds[agent] * deltaSeconds;
        let cursor = waypointCursors[agent];
        const waypointCount = waypointCounts[agent];
        const first = agent * limit * POSITION_FLOATS;
        while (cursor < waypointCount) {
            const waypoint = first + cursor * POSITION_FLOATS;
            const stepX = waypoints[waypoint] - x;
            const stepY = waypoints[waypoint + 1] - y;
            const stepHeight = waypoints[waypoint + 2] - height;
            const distance = Math.sqrt(stepX * stepX + stepY * stepY + stepHeight * stepHeight);
            if (distance > remaining) {
                const fraction = remaining / distance;
                x += stepX * fraction;
                y += stepY * fraction;
                height += stepHeight * fraction;
                break;
            }
            x = waypoints[waypoint];
            y = waypoints[waypoint + 1];
            height = waypoints[waypoint + 2];
            remaining -= distance;
            cursor += 1;
        }
        if (cells !== null && isInsideWall(cells, width, x, y) !== 0) {
            states[agent] = STATE_NEEDS_PATH;
            continue;
        }
        positions[position] = x;
        positions[position + 1] = y;
        positions[position + 2] = height;
        waypointCursors[agent] = cursor;
        if (cursor >= waypointCount) {
            states[agent] = (state & PATH_IS_COMPLETE) !== 0 ? STATE_NEEDS_GOAL : STATE_NEEDS_PATH;
            arrivals += 1;
        }
    }
    return arrivals;
}
