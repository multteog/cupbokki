// narrowphase3d.js: the mirror of narrowphase3d.bokki; pointers into the transform array are offsets here.

import { CONTACT_FLOATS, PLANE_FLOATS, SHAPE_SPHERE, TRANSFORM_FLOATS } from './body3d.js';

const FEATURE_FACE_A = 0;
const FEATURE_FACE_B = 1;
const FEATURE_EDGES = 2;
const FACE_B_MARGIN = 0.005;
const EDGE_MARGIN = 0.015;
const VERTEX_FLOATS = 3;
const CONTACT_LIMIT = 4;

const rotation = new Float64Array(9);
const absolute = new Float64Array(9);
const offsetA = new Float64Array(3);
const offsetB = new Float64Array(3);
const polygon = new Float64Array(48);
const clipped = new Float64Array(48);

function addContact(world, bodyA, bodyB, normalX, normalY, normalZ, pointX, pointY, pointZ, penetration) {
  const contactIndex = world.contactCount;
  if (contactIndex >= world.contactCapacity) {
    return;
  }
  const { contacts, contactBodies } = world;
  const contact = contactIndex * CONTACT_FLOATS;
  contacts[contact] = normalX;
  contacts[contact + 1] = normalY;
  contacts[contact + 2] = normalZ;
  contacts[contact + 4] = pointX;
  contacts[contact + 5] = pointY;
  contacts[contact + 6] = pointZ;
  contacts[contact + 7] = penetration;
  contactBodies[contactIndex * 2] = bodyA;
  contactBodies[contactIndex * 2 + 1] = bodyB;
  world.contactCount = contactIndex + 1;
}

export function collidePlanes(world) {
  const { inverseMass, shapeKind, planes, planeCount, worldBody, transforms, count } = world;
  for (let body = 0, transform = 0; body < count; body += 1, transform += TRANSFORM_FLOATS) {
    const centerX = transforms[transform + 12];
    const centerY = transforms[transform + 13];
    const centerZ = transforms[transform + 14];
    const radius = transforms[transform + 15];
    for (let planeIndex = 0; planeIndex < planeCount; planeIndex += 1) {
      const plane = planeIndex * PLANE_FLOATS;
      const normalX = planes[plane];
      const normalY = planes[plane + 1];
      const normalZ = planes[plane + 2];
      const distance = normalX * centerX + normalY * centerY + normalZ * centerZ - planes[plane + 3];
      if (distance >= radius || inverseMass[body] === 0) {
        continue;
      }
      if (shapeKind[body] === SHAPE_SPHERE) {
        addContact(world, body, worldBody, -normalX, -normalY, -normalZ,
          centerX - normalX * distance, centerY - normalY * distance, centerZ - normalZ * distance, radius - distance);
        continue;
      }
      const reachX = transforms[transform + 3] * (normalX * transforms[transform] + normalY * transforms[transform + 1] + normalZ * transforms[transform + 2]);
      const reachY = transforms[transform + 7] * (normalX * transforms[transform + 4] + normalY * transforms[transform + 5] + normalZ * transforms[transform + 6]);
      const reachZ = transforms[transform + 11] * (normalX * transforms[transform + 8] + normalY * transforms[transform + 9] + normalZ * transforms[transform + 10]);
      for (let corner = 0; corner < 8; corner += 1) {
        const signX = 1 - 2 * (corner & 1);
        const signY = 1 - (corner & 2);
        const signZ = 1 - 0.5 * (corner & 4);
        const depth = -(distance + signX * reachX + signY * reachY + signZ * reachZ);
        if (depth > 0) {
          const scaleX = signX * transforms[transform + 3];
          const scaleY = signY * transforms[transform + 7];
          const scaleZ = signZ * transforms[transform + 11];
          addContact(world, body, worldBody, -normalX, -normalY, -normalZ,
            centerX + scaleX * transforms[transform] + scaleY * transforms[transform + 4] + scaleZ * transforms[transform + 8],
            centerY + scaleX * transforms[transform + 1] + scaleY * transforms[transform + 5] + scaleZ * transforms[transform + 9],
            centerZ + scaleX * transforms[transform + 2] + scaleY * transforms[transform + 6] + scaleZ * transforms[transform + 10], depth);
        }
      }
    }
  }
}

function collideSpheres(world, bodyA, bodyB) {
  const { transforms } = world;
  const transformA = bodyA * TRANSFORM_FLOATS;
  const transformB = bodyB * TRANSFORM_FLOATS;
  const radiusA = transforms[transformA + 15];
  const differenceX = transforms[transformB + 12] - transforms[transformA + 12];
  const differenceY = transforms[transformB + 13] - transforms[transformA + 13];
  const differenceZ = transforms[transformB + 14] - transforms[transformA + 14];
  const reach = radiusA + transforms[transformB + 15];
  const distanceSquared = differenceX * differenceX + differenceY * differenceY + differenceZ * differenceZ;
  if (distanceSquared >= reach * reach) {
    return;
  }
  const distance = Math.sqrt(distanceSquared);
  let normalX = 0;
  let normalY = 1;
  let normalZ = 0;
  if (distance > 0.000001) {
    normalX = differenceX / distance;
    normalY = differenceY / distance;
    normalZ = differenceZ / distance;
  }
  const penetration = reach - distance;
  const along = radiusA - 0.5 * penetration;
  addContact(world, bodyA, bodyB, normalX, normalY, normalZ,
    transforms[transformA + 12] + normalX * along, transforms[transformA + 13] + normalY * along, transforms[transformA + 14] + normalZ * along, penetration);
}

function collideSphereBox(world, sphere, box) {
  const { transforms } = world;
  const transformA = sphere * TRANSFORM_FLOATS;
  const transformB = box * TRANSFORM_FLOATS;
  const radius = transforms[transformA + 15];
  const differenceX = transforms[transformA + 12] - transforms[transformB + 12];
  const differenceY = transforms[transformA + 13] - transforms[transformB + 13];
  const differenceZ = transforms[transformA + 14] - transforms[transformB + 14];
  const halfX = transforms[transformB + 3];
  const halfY = transforms[transformB + 7];
  const halfZ = transforms[transformB + 11];
  const localX = differenceX * transforms[transformB] + differenceY * transforms[transformB + 1] + differenceZ * transforms[transformB + 2];
  const localY = differenceX * transforms[transformB + 4] + differenceY * transforms[transformB + 5] + differenceZ * transforms[transformB + 6];
  const localZ = differenceX * transforms[transformB + 8] + differenceY * transforms[transformB + 9] + differenceZ * transforms[transformB + 10];
  let closestX = Math.min(Math.max(localX, -halfX), halfX);
  let closestY = Math.min(Math.max(localY, -halfY), halfY);
  let closestZ = Math.min(Math.max(localZ, -halfZ), halfZ);
  const outsideX = localX - closestX;
  const outsideY = localY - closestY;
  const outsideZ = localZ - closestZ;
  const distanceSquared = outsideX * outsideX + outsideY * outsideY + outsideZ * outsideZ;
  if (distanceSquared >= radius * radius) {
    return;
  }
  let normalLocalX = 0;
  let normalLocalY = 0;
  let normalLocalZ = 0;
  let penetration = 0;
  if (distanceSquared > 0.00000001) {
    const distance = Math.sqrt(distanceSquared);
    normalLocalX = -outsideX / distance;
    normalLocalY = -outsideY / distance;
    normalLocalZ = -outsideZ / distance;
    penetration = radius - distance;
  } else {
    const depthX = halfX - Math.abs(localX);
    const depthY = halfY - Math.abs(localY);
    const depthZ = halfZ - Math.abs(localZ);
    if (depthX <= depthY && depthX <= depthZ) {
      normalLocalX = localX < 0 ? 1 : -1;
      closestX = localX < 0 ? -halfX : halfX;
      penetration = radius + depthX;
    } else if (depthY <= depthZ) {
      normalLocalY = localY < 0 ? 1 : -1;
      closestY = localY < 0 ? -halfY : halfY;
      penetration = radius + depthY;
    } else {
      normalLocalZ = localZ < 0 ? 1 : -1;
      closestZ = localZ < 0 ? -halfZ : halfZ;
      penetration = radius + depthZ;
    }
  }
  addContact(world, sphere, box,
    normalLocalX * transforms[transformB] + normalLocalY * transforms[transformB + 4] + normalLocalZ * transforms[transformB + 8],
    normalLocalX * transforms[transformB + 1] + normalLocalY * transforms[transformB + 5] + normalLocalZ * transforms[transformB + 9],
    normalLocalX * transforms[transformB + 2] + normalLocalY * transforms[transformB + 6] + normalLocalZ * transforms[transformB + 10],
    transforms[transformB + 12] + closestX * transforms[transformB] + closestY * transforms[transformB + 4] + closestZ * transforms[transformB + 8],
    transforms[transformB + 13] + closestX * transforms[transformB + 1] + closestY * transforms[transformB + 5] + closestZ * transforms[transformB + 9],
    transforms[transformB + 14] + closestX * transforms[transformB + 2] + closestY * transforms[transformB + 6] + closestZ * transforms[transformB + 10], penetration);
}

function clipPolygon(source, target, vertexCount, coordinate, direction, limit) {
  let kept = 0;
  for (let index = 0; index < vertexCount; index += 1) {
    const current = index * VERTEX_FLOATS;
    const following = ((index + 1) % vertexCount) * VERTEX_FLOATS;
    const currentDistance = direction * source[current + coordinate] - limit;
    const followingDistance = direction * source[following + coordinate] - limit;
    if (currentDistance <= 0) {
      const copied = kept * VERTEX_FLOATS;
      target[copied] = source[current];
      target[copied + 1] = source[current + 1];
      target[copied + 2] = source[current + 2];
      kept += 1;
    }
    if (currentDistance * followingDistance < 0) {
      const ratio = currentDistance / (currentDistance - followingDistance);
      const crossing = kept * VERTEX_FLOATS;
      target[crossing] = source[current] + ratio * (source[following] - source[current]);
      target[crossing + 1] = source[current + 1] + ratio * (source[following + 1] - source[current + 1]);
      target[crossing + 2] = source[current + 2] + ratio * (source[following + 2] - source[current + 2]);
      kept += 1;
    }
  }
  return kept;
}

function farthestVertex(vertexCount, directionU, directionV) {
  let best = 0;
  let bestScore = -1.0e30;
  for (let index = 0; index < vertexCount; index += 1) {
    const score = clipped[index * VERTEX_FLOATS] * directionU + clipped[index * VERTEX_FLOATS + 1] * directionV;
    if (score > bestScore) {
      bestScore = score;
      best = index;
    }
  }
  return best;
}

function collideFace(world, bodyA, bodyB, reference, incident, axis, side, flip) {
  const { transforms } = world;
  const referenceAxis = reference + axis * 4;
  const normalX = side * transforms[referenceAxis];
  const normalY = side * transforms[referenceAxis + 1];
  const normalZ = side * transforms[referenceAxis + 2];
  const tangentU = reference + ((axis + 1) % 3) * 4;
  const tangentV = reference + ((axis + 2) % 3) * 4;
  const faceX = transforms[reference + 12] + normalX * transforms[referenceAxis + 3];
  const faceY = transforms[reference + 13] + normalY * transforms[referenceAxis + 3];
  const faceZ = transforms[reference + 14] + normalZ * transforms[referenceAxis + 3];

  let incidentAxis = 0;
  let strongest = 0;
  for (let candidate = 0; candidate < 3; candidate += 1) {
    const candidateAxis = incident + candidate * 4;
    const facing = normalX * transforms[candidateAxis] + normalY * transforms[candidateAxis + 1] + normalZ * transforms[candidateAxis + 2];
    if (Math.abs(facing) > Math.abs(strongest)) {
      strongest = facing;
      incidentAxis = candidate;
    }
  }
  const incidentNormal = incident + incidentAxis * 4;
  const edgeU = incident + ((incidentAxis + 1) % 3) * 4;
  const edgeV = incident + ((incidentAxis + 2) % 3) * 4;
  const toward = strongest < 0 ? transforms[incidentNormal + 3] : -transforms[incidentNormal + 3];
  const centerX = transforms[incident + 12] + toward * transforms[incidentNormal] - faceX;
  const centerY = transforms[incident + 13] + toward * transforms[incidentNormal + 1] - faceY;
  const centerZ = transforms[incident + 14] + toward * transforms[incidentNormal + 2] - faceZ;
  const halfU = transforms[tangentU + 3];
  const halfV = transforms[tangentV + 3];
  for (let vertex = 0; vertex < 4; vertex += 1) {
    const scaleU = vertex === 1 || vertex === 2 ? -transforms[edgeU + 3] : transforms[edgeU + 3];
    const scaleV = vertex >= 2 ? -transforms[edgeV + 3] : transforms[edgeV + 3];
    const cornerX = centerX + scaleU * transforms[edgeU] + scaleV * transforms[edgeV];
    const cornerY = centerY + scaleU * transforms[edgeU + 1] + scaleV * transforms[edgeV + 1];
    const cornerZ = centerZ + scaleU * transforms[edgeU + 2] + scaleV * transforms[edgeV + 2];
    polygon[vertex * VERTEX_FLOATS] = cornerX * transforms[tangentU] + cornerY * transforms[tangentU + 1] + cornerZ * transforms[tangentU + 2];
    polygon[vertex * VERTEX_FLOATS + 1] = cornerX * transforms[tangentV] + cornerY * transforms[tangentV + 1] + cornerZ * transforms[tangentV + 2];
    polygon[vertex * VERTEX_FLOATS + 2] = -(cornerX * normalX + cornerY * normalY + cornerZ * normalZ);
  }
  let vertexCount = clipPolygon(polygon, clipped, 4, 0, 1, halfU);
  vertexCount = clipPolygon(clipped, polygon, vertexCount, 0, -1, halfU);
  vertexCount = clipPolygon(polygon, clipped, vertexCount, 1, 1, halfV);
  vertexCount = clipPolygon(clipped, polygon, vertexCount, 1, -1, halfV);

  let below = 0;
  for (let vertex = 0; vertex < vertexCount; vertex += 1) {
    if (polygon[vertex * VERTEX_FLOATS + 2] >= 0) {
      clipped[below * VERTEX_FLOATS] = polygon[vertex * VERTEX_FLOATS];
      clipped[below * VERTEX_FLOATS + 1] = polygon[vertex * VERTEX_FLOATS + 1];
      clipped[below * VERTEX_FLOATS + 2] = polygon[vertex * VERTEX_FLOATS + 2];
      below += 1;
    }
  }
  if (below === 0) {
    return;
  }
  let chosen0 = 0;
  let chosen1 = 1;
  let chosen2 = 2;
  let chosen3 = 3;
  let emitted = below;
  if (below > CONTACT_LIMIT) {
    chosen0 = farthestVertex(below, halfV, halfU);
    chosen1 = farthestVertex(below, -halfV, halfU);
    chosen2 = farthestVertex(below, -halfV, -halfU);
    chosen3 = farthestVertex(below, halfV, -halfU);
    emitted = CONTACT_LIMIT;
  }
  for (let order = 0; order < emitted; order += 1) {
    const pick = order === 0 ? chosen0 : order === 1 ? chosen1 : order === 2 ? chosen2 : chosen3;
    if (below > CONTACT_LIMIT && ((order > 0 && pick === chosen0) || (order > 1 && pick === chosen1) || (order > 2 && pick === chosen2))) {
      continue;
    }
    const alongU = clipped[pick * VERTEX_FLOATS];
    const alongV = clipped[pick * VERTEX_FLOATS + 1];
    const depth = clipped[pick * VERTEX_FLOATS + 2];
    addContact(world, bodyA, bodyB, flip * normalX, flip * normalY, flip * normalZ,
      faceX + alongU * transforms[tangentU] + alongV * transforms[tangentV] - 0.5 * depth * normalX,
      faceY + alongU * transforms[tangentU + 1] + alongV * transforms[tangentV + 1] - 0.5 * depth * normalY,
      faceZ + alongU * transforms[tangentU + 2] + alongV * transforms[tangentV + 2] - 0.5 * depth * normalZ, depth);
  }
}

function collideEdges(world, bodyA, bodyB, transformA, transformB, first, second, penetration) {
  const { transforms } = world;
  const axisA = transformA + first * 4;
  const axisB = transformB + second * 4;
  let normalX = transforms[axisA + 1] * transforms[axisB + 2] - transforms[axisA + 2] * transforms[axisB + 1];
  let normalY = transforms[axisA + 2] * transforms[axisB] - transforms[axisA] * transforms[axisB + 2];
  let normalZ = transforms[axisA] * transforms[axisB + 1] - transforms[axisA + 1] * transforms[axisB];
  let scale = 1 / Math.sqrt(normalX * normalX + normalY * normalY + normalZ * normalZ);
  if (normalX * (transforms[transformB + 12] - transforms[transformA + 12]) + normalY * (transforms[transformB + 13] - transforms[transformA + 13])
    + normalZ * (transforms[transformB + 14] - transforms[transformA + 14]) < 0) {
    scale = -scale;
  }
  normalX *= scale;
  normalY *= scale;
  normalZ *= scale;
  let pointAX = transforms[transformA + 12];
  let pointAY = transforms[transformA + 13];
  let pointAZ = transforms[transformA + 14];
  let pointBX = transforms[transformB + 12];
  let pointBY = transforms[transformB + 13];
  let pointBZ = transforms[transformB + 14];
  for (let other = 0; other < 3; other += 1) {
    if (other !== first) {
      const sideA = transformA + other * 4;
      const reachA = normalX * transforms[sideA] + normalY * transforms[sideA + 1] + normalZ * transforms[sideA + 2] < 0 ? -transforms[sideA + 3] : transforms[sideA + 3];
      pointAX += reachA * transforms[sideA];
      pointAY += reachA * transforms[sideA + 1];
      pointAZ += reachA * transforms[sideA + 2];
    }
    if (other !== second) {
      const sideB = transformB + other * 4;
      const reachB = normalX * transforms[sideB] + normalY * transforms[sideB + 1] + normalZ * transforms[sideB + 2] < 0 ? -transforms[sideB + 3] : transforms[sideB + 3];
      pointBX -= reachB * transforms[sideB];
      pointBY -= reachB * transforms[sideB + 1];
      pointBZ -= reachB * transforms[sideB + 2];
    }
  }
  const betweenX = pointAX - pointBX;
  const betweenY = pointAY - pointBY;
  const betweenZ = pointAZ - pointBZ;
  const cosine = rotation[first * 3 + second];
  const alongA = transforms[axisA] * betweenX + transforms[axisA + 1] * betweenY + transforms[axisA + 2] * betweenZ;
  const alongB = transforms[axisB] * betweenX + transforms[axisB + 1] * betweenY + transforms[axisB + 2] * betweenZ;
  const denominator = 1 - cosine * cosine;
  const stepA = (cosine * alongB - alongA) / denominator;
  const stepB = (alongB - cosine * alongA) / denominator;
  addContact(world, bodyA, bodyB, normalX, normalY, normalZ,
    0.5 * (pointAX + stepA * transforms[axisA] + pointBX + stepB * transforms[axisB]),
    0.5 * (pointAY + stepA * transforms[axisA + 1] + pointBY + stepB * transforms[axisB + 1]),
    0.5 * (pointAZ + stepA * transforms[axisA + 2] + pointBZ + stepB * transforms[axisB + 2]), penetration);
}

function collideBoxes(world, bodyA, bodyB) {
  const { transforms } = world;
  const transformA = bodyA * TRANSFORM_FLOATS;
  const transformB = bodyB * TRANSFORM_FLOATS;
  const differenceX = transforms[transformB + 12] - transforms[transformA + 12];
  const differenceY = transforms[transformB + 13] - transforms[transformA + 13];
  const differenceZ = transforms[transformB + 14] - transforms[transformA + 14];
  let best = -1.0e30;
  let bestFeature = FEATURE_FACE_A;
  let bestFirst = 0;
  let bestSecond = 0;
  for (let first = 0; first < 3; first += 1) {
    const axisA = transformA + first * 4;
    offsetA[first] = differenceX * transforms[axisA] + differenceY * transforms[axisA + 1] + differenceZ * transforms[axisA + 2];
    for (let second = 0; second < 3; second += 1) {
      const axisB = transformB + second * 4;
      const cosine = transforms[axisA] * transforms[axisB] + transforms[axisA + 1] * transforms[axisB + 1] + transforms[axisA + 2] * transforms[axisB + 2];
      rotation[first * 3 + second] = cosine;
      absolute[first * 3 + second] = Math.abs(cosine) + 0.000001;
    }
    const separation = Math.abs(offsetA[first]) - transforms[transformA + first * 4 + 3]
      - (transforms[transformB + 3] * absolute[first * 3] + transforms[transformB + 7] * absolute[first * 3 + 1] + transforms[transformB + 11] * absolute[first * 3 + 2]);
    if (separation > 0) {
      return;
    }
    if (separation > best) {
      best = separation;
      bestFirst = first;
    }
  }
  for (let second = 0; second < 3; second += 1) {
    const faceB = transformB + second * 4;
    offsetB[second] = differenceX * transforms[faceB] + differenceY * transforms[faceB + 1] + differenceZ * transforms[faceB + 2];
    const separation = Math.abs(offsetB[second]) - transforms[faceB + 3]
      - (transforms[transformA + 3] * absolute[second] + transforms[transformA + 7] * absolute[3 + second] + transforms[transformA + 11] * absolute[6 + second]);
    if (separation > 0) {
      return;
    }
    if (separation > best + FACE_B_MARGIN) {
      best = separation;
      bestFeature = FEATURE_FACE_B;
      bestSecond = second;
    }
  }
  for (let first = 0; first < 3; first += 1) {
    const nextA = (first + 1) % 3;
    const afterA = (first + 2) % 3;
    for (let second = 0; second < 3; second += 1) {
      const nextB = (second + 1) % 3;
      const afterB = (second + 2) % 3;
      const lengthSquared = 1 - rotation[first * 3 + second] * rotation[first * 3 + second];
      if (lengthSquared > 0.001) {
        const gap = (Math.abs(offsetA[afterA] * rotation[nextA * 3 + second] - offsetA[nextA] * rotation[afterA * 3 + second])
          - (transforms[transformA + nextA * 4 + 3] * absolute[afterA * 3 + second] + transforms[transformA + afterA * 4 + 3] * absolute[nextA * 3 + second])
          - (transforms[transformB + nextB * 4 + 3] * absolute[first * 3 + afterB] + transforms[transformB + afterB * 4 + 3] * absolute[first * 3 + nextB]));
        if (gap > 0) return;
        // Normalization cannot increase a nonpositive gap.
        if (gap <= best + EDGE_MARGIN) continue;
        const separation = gap / Math.sqrt(lengthSquared);
        if (separation > best + EDGE_MARGIN) {
          best = separation;
          bestFeature = FEATURE_EDGES;
          bestFirst = first;
          bestSecond = second;
        }
      }
    }
  }

  if (bestFeature === FEATURE_FACE_A) {
    collideFace(world, bodyA, bodyB, transformA, transformB, bestFirst, offsetA[bestFirst] < 0 ? -1 : 1, 1);
  } else if (bestFeature === FEATURE_FACE_B) {
    collideFace(world, bodyA, bodyB, transformB, transformA, bestSecond, offsetB[bestSecond] < 0 ? 1 : -1, -1);
  } else {
    collideEdges(world, bodyA, bodyB, transformA, transformB, bestFirst, bestSecond, -best);
  }
}

export function collidePairs(world) {
  const { pairs, shapeKind, pairCount } = world;
  for (let pairIndex = 0; pairIndex < pairCount; pairIndex += 1) {
    const bodyA = pairs[pairIndex * 2];
    const bodyB = pairs[pairIndex * 2 + 1];
    if (shapeKind[bodyA] === SHAPE_SPHERE) {
      if (shapeKind[bodyB] === SHAPE_SPHERE) {
        collideSpheres(world, bodyA, bodyB);
      } else {
        collideSphereBox(world, bodyA, bodyB);
      }
    } else if (shapeKind[bodyB] === SHAPE_SPHERE) {
      collideSphereBox(world, bodyB, bodyA);
    } else {
      collideBoxes(world, bodyA, bodyB);
    }
  }
}
