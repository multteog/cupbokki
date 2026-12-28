// mesh_query.js: the mirror of mesh_query.bokki — one path query on a navigation mesh: corridor search, then the funnel.

import * as funnelModule from './funnel.js';
import * as meshSearch from './mesh_search.js';
import { ABSENT } from './navigation_mesh.js';

export function findRoute(mesh, search, funnel, startPolygon, startX, startY, startHeight, goalPolygon, goalX, goalY, goalHeight, includeCrossings) {
    funnel.pointCount = 0;
    funnel.pathLength = 0;
    if (startPolygon === ABSENT || goalPolygon === ABSENT) {
        return 0;
    }
    if (meshSearch.findCorridor(search, mesh, startPolygon, startX, startY, startHeight, goalPolygon, goalX, goalY, goalHeight) === 0) {
        return 0;
    }
    funnelModule.buildPortals(funnel, mesh, search.corridorLinks, search.corridorLength, startX, startY, startHeight, goalX, goalY, goalHeight, search.portalMargin);
    funnelModule.pullString(funnel);
    return funnelModule.writePoints(funnel, includeCrossings);
}
