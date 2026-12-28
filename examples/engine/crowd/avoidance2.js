// avoidance2.js: the mirror of avoidance2.bokki — optimal reciprocal collision avoidance (ORCA): a half-plane per neighbor, then a small linear program per agent.

const EPSILON = 0.00001;
const SMALLEST_LENGTH_SQUARED = 0.000000000001;

export const SCRATCH_FLOATS_PER_NEIGHBOR = 8;

let linePointX = new Float64Array(0);
let linePointY = new Float64Array(0);
let lineDirectionX = new Float64Array(0);
let lineDirectionY = new Float64Array(0);
let projectedPointX = new Float64Array(0);
let projectedPointY = new Float64Array(0);
let projectedDirectionX = new Float64Array(0);
let projectedDirectionY = new Float64Array(0);
let solutionX = 0;
let solutionY = 0;

// scratch is a Float64Array of limit * SCRATCH_FLOATS_PER_NEIGHBOR elements.
export function setScratch(scratch, limit) {
  linePointX = scratch.subarray(0, limit);
  linePointY = scratch.subarray(limit, limit * 2);
  lineDirectionX = scratch.subarray(limit * 2, limit * 3);
  lineDirectionY = scratch.subarray(limit * 3, limit * 4);
  projectedPointX = scratch.subarray(limit * 4, limit * 5);
  projectedPointY = scratch.subarray(limit * 5, limit * 6);
  projectedDirectionX = scratch.subarray(limit * 6, limit * 7);
  projectedDirectionY = scratch.subarray(limit * 7, limit * 8);
}

function solveOnLine(pointX, pointY, directionX, directionY, line, radius, optimalX, optimalY, optimizeDirection) {
  const anchorX = pointX[line];
  const anchorY = pointY[line];
  const alongX = directionX[line];
  const alongY = directionY[line];
  const projection = anchorX * alongX + anchorY * alongY;
  const discriminant = projection * projection + radius * radius - (anchorX * anchorX + anchorY * anchorY);
  if (discriminant < 0) {
    return false;
  }
  const root = Math.sqrt(discriminant);
  let lowest = -projection - root;
  let highest = -projection + root;
  for (let other = 0; other < line; other += 1) {
    const otherAlongX = directionX[other];
    const otherAlongY = directionY[other];
    const denominator = alongX * otherAlongY - alongY * otherAlongX;
    const numerator = otherAlongX * (anchorY - pointY[other]) - otherAlongY * (anchorX - pointX[other]);
    if (Math.abs(denominator) <= EPSILON) {
      if (numerator < 0) {
        return false;
      }
    } else {
      const crossing = numerator / denominator;
      if (denominator >= 0) {
        if (crossing < highest) { highest = crossing; }
      } else if (crossing > lowest) {
        lowest = crossing;
      }
      if (lowest > highest) {
        return false;
      }
    }
  }
  let chosen = 0;
  if (optimizeDirection) {
    chosen = optimalX * alongX + optimalY * alongY > 0 ? highest : lowest;
  } else {
    chosen = alongX * (optimalX - anchorX) + alongY * (optimalY - anchorY);
    if (chosen < lowest) { chosen = lowest; }
    if (chosen > highest) { chosen = highest; }
  }
  solutionX = anchorX + chosen * alongX;
  solutionY = anchorY + chosen * alongY;
  return true;
}

function solvePlanes(pointX, pointY, directionX, directionY, lineCount, radius, optimalX, optimalY, optimizeDirection) {
  const optimalSquared = optimalX * optimalX + optimalY * optimalY;
  if (optimizeDirection) {
    solutionX = optimalX * radius;
    solutionY = optimalY * radius;
  } else if (optimalSquared > radius * radius) {
    const shrink = radius / Math.sqrt(optimalSquared);
    solutionX = optimalX * shrink;
    solutionY = optimalY * shrink;
  } else {
    solutionX = optimalX;
    solutionY = optimalY;
  }
  for (let line = 0; line < lineCount; line += 1) {
    if (directionX[line] * (pointY[line] - solutionY) - directionY[line] * (pointX[line] - solutionX) > 0) {
      const keptX = solutionX;
      const keptY = solutionY;
      if (!solveOnLine(pointX, pointY, directionX, directionY, line, radius, optimalX, optimalY, optimizeDirection)) {
        solutionX = keptX;
        solutionY = keptY;
        return line;
      }
    }
  }
  return lineCount;
}

function solveRelaxed(lineCount, firstLine, radius) {
  let depth = 0;
  for (let line = firstLine; line < lineCount; line += 1) {
    const alongX = lineDirectionX[line];
    const alongY = lineDirectionY[line];
    const anchorX = linePointX[line];
    const anchorY = linePointY[line];
    if (alongX * (anchorY - solutionY) - alongY * (anchorX - solutionX) > depth) {
      let projectedCount = 0;
      for (let other = 0; other < line; other += 1) {
        const otherAlongX = lineDirectionX[other];
        const otherAlongY = lineDirectionY[other];
        const otherAnchorX = linePointX[other];
        const otherAnchorY = linePointY[other];
        const determinant = alongX * otherAlongY - alongY * otherAlongX;
        let crossX = 0;
        let crossY = 0;
        if (Math.abs(determinant) <= EPSILON) {
          if (alongX * otherAlongX + alongY * otherAlongY > 0) {
            continue;
          }
          crossX = 0.5 * (anchorX + otherAnchorX);
          crossY = 0.5 * (anchorY + otherAnchorY);
        } else {
          const distance = (otherAlongX * (anchorY - otherAnchorY) - otherAlongY * (anchorX - otherAnchorX)) / determinant;
          crossX = anchorX + distance * alongX;
          crossY = anchorY + distance * alongY;
        }
        const bisectorX = otherAlongX - alongX;
        const bisectorY = otherAlongY - alongY;
        const inverse = 1 / Math.sqrt(Math.max(bisectorX * bisectorX + bisectorY * bisectorY, SMALLEST_LENGTH_SQUARED));
        projectedPointX[projectedCount] = crossX;
        projectedPointY[projectedCount] = crossY;
        projectedDirectionX[projectedCount] = bisectorX * inverse;
        projectedDirectionY[projectedCount] = bisectorY * inverse;
        projectedCount += 1;
      }
      const keptX = solutionX;
      const keptY = solutionY;
      if (solvePlanes(projectedPointX, projectedPointY, projectedDirectionX, projectedDirectionY, projectedCount, radius,
        -alongY, alongX, true) < projectedCount) {
        solutionX = keptX;
        solutionY = keptY;
      }
      depth = alongX * (anchorY - solutionY) - alongY * (anchorX - solutionX);
    }
  }
}

function buildLine(line, relativeX, relativeY, relativeVelocityX, relativeVelocityY, velocityX, velocityY,
  combinedRadius, inverseHorizon, inverseStep, agentIsFirst) {
  const distanceSquared = relativeX * relativeX + relativeY * relativeY;
  const combinedSquared = combinedRadius * combinedRadius;
  let directionX = 0;
  let directionY = 0;
  let changeX = 0;
  let changeY = 0;
  let inverseTime = inverseHorizon;
  let useCircle = false;
  if (distanceSquared <= combinedSquared) {
    inverseTime = inverseStep;
    useCircle = true;
  }
  const cutX = relativeVelocityX - inverseTime * relativeX;
  const cutY = relativeVelocityY - inverseTime * relativeY;
  const cutSquared = cutX * cutX + cutY * cutY;
  if (!useCircle) {
    const along = cutX * relativeX + cutY * relativeY;
    useCircle = along < 0 && along * along > combinedSquared * cutSquared;
  }
  if (useCircle) {
    let unitX = 1;
    let unitY = 0;
    let cutLength = 0;
    if (cutSquared > SMALLEST_LENGTH_SQUARED) {
      cutLength = Math.sqrt(cutSquared);
      unitX = cutX / cutLength;
      unitY = cutY / cutLength;
    } else if (!agentIsFirst) {
      unitX = -1;
    }
    directionX = unitY;
    directionY = -unitX;
    const amount = combinedRadius * inverseTime - cutLength;
    changeX = amount * unitX;
    changeY = amount * unitY;
  } else {
    const leg = Math.sqrt(distanceSquared - combinedSquared);
    if (relativeX * cutY - relativeY * cutX > 0) {
      directionX = (relativeX * leg - relativeY * combinedRadius) / distanceSquared;
      directionY = (relativeX * combinedRadius + relativeY * leg) / distanceSquared;
    } else {
      directionX = -(relativeX * leg + relativeY * combinedRadius) / distanceSquared;
      directionY = -(relativeY * leg - relativeX * combinedRadius) / distanceSquared;
    }
    const onLeg = relativeVelocityX * directionX + relativeVelocityY * directionY;
    changeX = onLeg * directionX - relativeVelocityX;
    changeY = onLeg * directionY - relativeVelocityY;
  }
  linePointX[line] = velocityX + 0.5 * changeX;
  linePointY[line] = velocityY + 0.5 * changeY;
  lineDirectionX[line] = directionX;
  lineDirectionY[line] = directionY;
}

export function solve(count, positionX, positionY, velocityX, velocityY, preferredX, preferredY, radius, speedLimit,
  neighborCount, neighborIndex, limit, timeHorizon, deltaSeconds, nextX, nextY) {
  const inverseHorizon = 1 / timeHorizon;
  const inverseStep = 1 / deltaSeconds;
  let built = 0;
  for (let agent = 0; agent < count; agent += 1) {
    const lineCount = neighborCount[agent];
    const base = agent * limit;
    const x = positionX[agent];
    const y = positionY[agent];
    const ownVelocityX = velocityX[agent];
    const ownVelocityY = velocityY[agent];
    const ownRadius = radius[agent];
    for (let line = 0; line < lineCount; line += 1) {
      const neighbor = neighborIndex[base + line];
      buildLine(line, positionX[neighbor] - x, positionY[neighbor] - y,
        ownVelocityX - velocityX[neighbor], ownVelocityY - velocityY[neighbor], ownVelocityX, ownVelocityY,
        ownRadius + radius[neighbor], inverseHorizon, inverseStep, agent < neighbor);
    }
    built += lineCount;
    const topSpeed = speedLimit[agent];
    const failed = solvePlanes(linePointX, linePointY, lineDirectionX, lineDirectionY, lineCount, topSpeed,
      preferredX[agent], preferredY[agent], false);
    if (failed < lineCount) {
      solveRelaxed(lineCount, failed, topSpeed);
    }
    nextX[agent] = solutionX;
    nextY[agent] = solutionY;
  }
  return built;
}
