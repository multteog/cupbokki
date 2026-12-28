// narrowphase2d.js: the mirror of narrowphase2d.bokki.

import { COLLIDER_FLOATS, CONTACT_FLOATS, PLANE_FLOATS, SHAPE_CIRCLE } from './body2d.js';

const AXIS_FACE_A_X = 0;
const AXIS_FACE_A_Y = 1;
const AXIS_FACE_B_X = 2;
const AXIS_FACE_B_Y = 3;
const AXIS_RELATIVE_TOLERANCE = 0.95;
const AXIS_ABSOLUTE_TOLERANCE = 0.01;

const clipPoints = new Float64Array(8);

function addContact(world, bodyA, bodyB, normalX, normalY, pointX, pointY, penetration) {
  const contactIndex = world.contactCount;
  if (contactIndex >= world.contactCapacity) {
    return;
  }
  const { contacts, contactBodies } = world;
  const contact = contactIndex * CONTACT_FLOATS;
  contacts[contact] = normalX;
  contacts[contact + 1] = normalY;
  contacts[contact + 2] = pointX;
  contacts[contact + 3] = pointY;
  contacts[contact + 4] = penetration;
  contactBodies[contactIndex * 2] = bodyA;
  contactBodies[contactIndex * 2 + 1] = bodyB;
  world.contactCount = contactIndex + 1;
}

export function collidePlanes(world) {
  const { colliders, inverseMass, planes, planeCount, worldBody, count, shapeKind } = world;
  for (let body = 0, collider = 0; body < count; body += 1, collider += COLLIDER_FLOATS) {
    const centerX = colliders[collider];
    const centerY = colliders[collider + 1];
    const radius = colliders[collider + 6];
    for (let planeIndex = 0; planeIndex < planeCount; planeIndex += 1) {
      const plane = planeIndex * PLANE_FLOATS;
      const normalX = planes[plane];
      const normalY = planes[plane + 1];
      const offset = planes[plane + 2];
      const distance = normalX * centerX + normalY * centerY - offset;
      if (distance >= radius || inverseMass[body] === 0) {
        continue;
      }
      if (shapeKind[body] === SHAPE_CIRCLE) {
        addContact(world, body, worldBody, -normalX, -normalY,
          centerX - normalX * distance, centerY - normalY * distance, radius - distance);
        continue;
      }
      const axisXX = colliders[collider + 2] * colliders[collider + 4];
      const axisXY = colliders[collider + 3] * colliders[collider + 4];
      const axisYX = -colliders[collider + 3] * colliders[collider + 5];
      const axisYY = colliders[collider + 2] * colliders[collider + 5];
      for (let corner = 0; corner < 4; corner += 1) {
        const signX = 1 - 2 * (corner & 1);
        const signY = 1 - (corner & 2);
        const cornerX = centerX + signX * axisXX + signY * axisYX;
        const cornerY = centerY + signX * axisXY + signY * axisYY;
        const depth = offset - (normalX * cornerX + normalY * cornerY);
        if (depth > 0) {
          addContact(world, body, worldBody, -normalX, -normalY, cornerX, cornerY, depth);
        }
      }
    }
  }
}

function collideCircles(world, bodyA, bodyB) {
  const { colliders } = world;
  const colliderA = bodyA * COLLIDER_FLOATS;
  const colliderB = bodyB * COLLIDER_FLOATS;
  const radiusA = colliders[colliderA + 4];
  const centerAX = colliders[colliderA];
  const centerAY = colliders[colliderA + 1];
  const differenceX = colliders[colliderB] - centerAX;
  const differenceY = colliders[colliderB + 1] - centerAY;
  const reach = radiusA + colliders[colliderB + 4];
  const distanceSquared = differenceX * differenceX + differenceY * differenceY;
  if (distanceSquared >= reach * reach) {
    return;
  }
  const distance = Math.sqrt(distanceSquared);
  let normalX = 0;
  let normalY = 1;
  if (distance > 0.000001) {
    normalX = differenceX / distance;
    normalY = differenceY / distance;
  }
  const penetration = reach - distance;
  const along = radiusA - 0.5 * penetration;
  addContact(world, bodyA, bodyB, normalX, normalY, centerAX + normalX * along, centerAY + normalY * along, penetration);
}

function collideCircleBox(world, circle, box) {
  const { colliders } = world;
  const colliderA = circle * COLLIDER_FLOATS;
  const colliderB = box * COLLIDER_FLOATS;
  const radius = colliders[colliderA + 4];
  const halfWidth = colliders[colliderB + 4];
  const halfHeight = colliders[colliderB + 5];
  const cosine = colliders[colliderB + 2];
  const sine = colliders[colliderB + 3];
  const boxX = colliders[colliderB];
  const boxY = colliders[colliderB + 1];
  const differenceX = colliders[colliderA] - boxX;
  const differenceY = colliders[colliderA + 1] - boxY;
  const localX = cosine * differenceX + sine * differenceY;
  const localY = cosine * differenceY - sine * differenceX;
  let closestX = Math.min(Math.max(localX, -halfWidth), halfWidth);
  let closestY = Math.min(Math.max(localY, -halfHeight), halfHeight);
  const outsideX = localX - closestX;
  const outsideY = localY - closestY;
  const distanceSquared = outsideX * outsideX + outsideY * outsideY;
  if (distanceSquared >= radius * radius) {
    return;
  }
  let normalLocalX = 0;
  let normalLocalY = 0;
  let penetration = 0;
  if (distanceSquared > 0.00000001) {
    const distance = Math.sqrt(distanceSquared);
    normalLocalX = -outsideX / distance;
    normalLocalY = -outsideY / distance;
    penetration = radius - distance;
  } else {
    const depthX = halfWidth - Math.abs(localX);
    const depthY = halfHeight - Math.abs(localY);
    if (depthX < depthY) {
      normalLocalX = localX < 0 ? 1 : -1;
      closestX = localX < 0 ? -halfWidth : halfWidth;
      penetration = radius + depthX;
    } else {
      normalLocalY = localY < 0 ? 1 : -1;
      closestY = localY < 0 ? -halfHeight : halfHeight;
      penetration = radius + depthY;
    }
  }
  addContact(world, circle, box,
    cosine * normalLocalX - sine * normalLocalY, sine * normalLocalX + cosine * normalLocalY,
    boxX + cosine * closestX - sine * closestY, boxY + sine * closestX + cosine * closestY, penetration);
}

function findIncidentEdge(halfWidth, halfHeight, centerX, centerY, cosine, sine, normalX, normalY) {
  const localNormalX = -(cosine * normalX + sine * normalY);
  const localNormalY = -(cosine * normalY - sine * normalX);
  let firstX = 0;
  let firstY = 0;
  let secondX = 0;
  let secondY = 0;
  if (Math.abs(localNormalX) > Math.abs(localNormalY)) {
    firstX = localNormalX < 0 ? -halfWidth : halfWidth;
    firstY = localNormalX < 0 ? halfHeight : -halfHeight;
    secondX = firstX;
    secondY = -firstY;
  } else {
    firstX = localNormalY < 0 ? -halfWidth : halfWidth;
    firstY = localNormalY < 0 ? -halfHeight : halfHeight;
    secondX = -firstX;
    secondY = firstY;
  }
  clipPoints[0] = centerX + cosine * firstX - sine * firstY;
  clipPoints[1] = centerY + sine * firstX + cosine * firstY;
  clipPoints[2] = centerX + cosine * secondX - sine * secondY;
  clipPoints[3] = centerY + sine * secondX + cosine * secondY;
}

function clipSegment(source, target, normalX, normalY, offset) {
  const firstDistance = normalX * clipPoints[source] + normalY * clipPoints[source + 1] - offset;
  const secondDistance = normalX * clipPoints[source + 2] + normalY * clipPoints[source + 3] - offset;
  let kept = 0;
  if (firstDistance <= 0) {
    clipPoints[target] = clipPoints[source];
    clipPoints[target + 1] = clipPoints[source + 1];
    kept = 1;
  }
  if (secondDistance <= 0) {
    clipPoints[target + kept * 2] = clipPoints[source + 2];
    clipPoints[target + kept * 2 + 1] = clipPoints[source + 3];
    kept += 1;
  }
  if (firstDistance * secondDistance < 0) {
    const ratio = firstDistance / (firstDistance - secondDistance);
    clipPoints[target + kept * 2] = clipPoints[source] + ratio * (clipPoints[source + 2] - clipPoints[source]);
    clipPoints[target + kept * 2 + 1] = clipPoints[source + 1] + ratio * (clipPoints[source + 3] - clipPoints[source + 1]);
    kept += 1;
  }
  return kept;
}

function collideBoxes(world, bodyA, bodyB) {
  const { colliders } = world;
  const colliderA = bodyA * COLLIDER_FLOATS;
  const colliderB = bodyB * COLLIDER_FLOATS;
  const halfWidthA = colliders[colliderA + 4];
  const halfHeightA = colliders[colliderA + 5];
  const halfWidthB = colliders[colliderB + 4];
  const halfHeightB = colliders[colliderB + 5];
  const centerAX = colliders[colliderA];
  const centerAY = colliders[colliderA + 1];
  const centerBX = colliders[colliderB];
  const centerBY = colliders[colliderB + 1];
  const cosineA = colliders[colliderA + 2];
  const sineA = colliders[colliderA + 3];
  const cosineB = colliders[colliderB + 2];
  const sineB = colliders[colliderB + 3];
  const differenceX = centerBX - centerAX;
  const differenceY = centerBY - centerAY;
  const localAX = cosineA * differenceX + sineA * differenceY;
  const localAY = cosineA * differenceY - sineA * differenceX;
  const localBX = cosineB * differenceX + sineB * differenceY;
  const localBY = cosineB * differenceY - sineB * differenceX;
  const absoluteCosine = Math.abs(cosineA * cosineB + sineA * sineB);
  const absoluteSine = Math.abs(cosineA * sineB - sineA * cosineB);

  const faceAX = Math.abs(localAX) - halfWidthA - (absoluteCosine * halfWidthB + absoluteSine * halfHeightB);
  const faceAY = Math.abs(localAY) - halfHeightA - (absoluteSine * halfWidthB + absoluteCosine * halfHeightB);
  if (faceAX > 0 || faceAY > 0) {
    return;
  }
  const faceBX = Math.abs(localBX) - halfWidthB - (absoluteCosine * halfWidthA + absoluteSine * halfHeightA);
  const faceBY = Math.abs(localBY) - halfHeightB - (absoluteSine * halfWidthA + absoluteCosine * halfHeightA);
  if (faceBX > 0 || faceBY > 0) {
    return;
  }

  let axis = AXIS_FACE_A_X;
  let separation = faceAX;
  if (faceAY > AXIS_RELATIVE_TOLERANCE * separation + AXIS_ABSOLUTE_TOLERANCE * halfHeightA) {
    axis = AXIS_FACE_A_Y;
    separation = faceAY;
  }
  if (faceBX > AXIS_RELATIVE_TOLERANCE * separation + AXIS_ABSOLUTE_TOLERANCE * halfWidthB) {
    axis = AXIS_FACE_B_X;
    separation = faceBX;
  }
  if (faceBY > AXIS_RELATIVE_TOLERANCE * separation + AXIS_ABSOLUTE_TOLERANCE * halfHeightB) {
    axis = AXIS_FACE_B_Y;
  }

  let normalX = 0;
  let normalY = 0;
  let frontNormalX = 0;
  let frontNormalY = 0;
  let front = 0;
  let sideNormalX = 0;
  let sideNormalY = 0;
  let sideCenter = 0;
  let sideExtent = 0;
  if (axis === AXIS_FACE_A_X) {
    const direction = localAX < 0 ? -1 : 1;
    normalX = cosineA * direction;
    normalY = sineA * direction;
    frontNormalX = normalX;
    frontNormalY = normalY;
    front = centerAX * frontNormalX + centerAY * frontNormalY + halfWidthA;
    sideNormalX = -sineA;
    sideNormalY = cosineA;
    sideCenter = centerAX * sideNormalX + centerAY * sideNormalY;
    sideExtent = halfHeightA;
    findIncidentEdge(halfWidthB, halfHeightB, centerBX, centerBY, cosineB, sineB, frontNormalX, frontNormalY);
  } else if (axis === AXIS_FACE_A_Y) {
    const direction = localAY < 0 ? -1 : 1;
    normalX = -sineA * direction;
    normalY = cosineA * direction;
    frontNormalX = normalX;
    frontNormalY = normalY;
    front = centerAX * frontNormalX + centerAY * frontNormalY + halfHeightA;
    sideNormalX = cosineA;
    sideNormalY = sineA;
    sideCenter = centerAX * sideNormalX + centerAY * sideNormalY;
    sideExtent = halfWidthA;
    findIncidentEdge(halfWidthB, halfHeightB, centerBX, centerBY, cosineB, sineB, frontNormalX, frontNormalY);
  } else if (axis === AXIS_FACE_B_X) {
    const direction = localBX < 0 ? -1 : 1;
    normalX = cosineB * direction;
    normalY = sineB * direction;
    frontNormalX = -normalX;
    frontNormalY = -normalY;
    front = centerBX * frontNormalX + centerBY * frontNormalY + halfWidthB;
    sideNormalX = -sineB;
    sideNormalY = cosineB;
    sideCenter = centerBX * sideNormalX + centerBY * sideNormalY;
    sideExtent = halfHeightB;
    findIncidentEdge(halfWidthA, halfHeightA, centerAX, centerAY, cosineA, sineA, frontNormalX, frontNormalY);
  } else {
    const direction = localBY < 0 ? -1 : 1;
    normalX = -sineB * direction;
    normalY = cosineB * direction;
    frontNormalX = -normalX;
    frontNormalY = -normalY;
    front = centerBX * frontNormalX + centerBY * frontNormalY + halfHeightB;
    sideNormalX = cosineB;
    sideNormalY = sineB;
    sideCenter = centerBX * sideNormalX + centerBY * sideNormalY;
    sideExtent = halfWidthB;
    findIncidentEdge(halfWidthA, halfHeightA, centerAX, centerAY, cosineA, sineA, frontNormalX, frontNormalY);
  }

  if (clipSegment(0, 4, -sideNormalX, -sideNormalY, sideExtent - sideCenter) < 2) {
    return;
  }
  if (clipSegment(4, 0, sideNormalX, sideNormalY, sideExtent + sideCenter) < 2) {
    return;
  }
  for (let point = 0; point < 2; point += 1) {
    const pointX = clipPoints[point * 2];
    const pointY = clipPoints[point * 2 + 1];
    const depth = front - (frontNormalX * pointX + frontNormalY * pointY);
    if (depth >= 0) {
      addContact(world, bodyA, bodyB, normalX, normalY,
        pointX + 0.5 * depth * frontNormalX, pointY + 0.5 * depth * frontNormalY, depth);
    }
  }
}

export function collidePairs(world) {
  const { pairs, shapeKind, pairCount } = world;
  for (let pairIndex = 0; pairIndex < pairCount; pairIndex += 1) {
    const bodyA = pairs[pairIndex * 2];
    const bodyB = pairs[pairIndex * 2 + 1];
    if (shapeKind[bodyA] === SHAPE_CIRCLE) {
      if (shapeKind[bodyB] === SHAPE_CIRCLE) {
        collideCircles(world, bodyA, bodyB);
      } else {
        collideCircleBox(world, bodyA, bodyB);
      }
    } else if (shapeKind[bodyB] === SHAPE_CIRCLE) {
      collideCircleBox(world, bodyB, bodyA);
    } else {
      collideBoxes(world, bodyA, bodyB);
    }
  }
}
