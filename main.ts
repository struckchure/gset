type Point = {
  name: string;
  x: number;
  y: number;
};

type PathStep = {
  from: number;
  to: number;
  distance: number;
};

function euclideanDistance(a: Point, b: Point): number {
  return Math.sqrt((a.x - b.x) ** 2 + (a.y - b.y) ** 2);
}

function buildOptimalPath(
  points: Point[],
  startIndex: number = 0,
): {
  path: PathStep[];
  totalDistance: number;
} {
  const visited = new Set<number>();

  const path: PathStep[] = [];

  let current = startIndex;

  visited.add(current);

  let totalDistance = 0;

  while (visited.size < points.length) {
    let bestNext: number | null = null;

    let shortest = Infinity;

    for (let i = 0; i < points.length; i++) {
      if (visited.has(i)) continue;

      const distance = euclideanDistance(points[current], points[i]);

      if (distance < shortest) {
        shortest = distance;
        bestNext = i;
      }
    }

    if (bestNext === null) {
      break;
    }

    path.push({
      from: current,
      to: bestNext,
      distance: shortest,
    });

    totalDistance += shortest;

    current = bestNext;

    visited.add(current);
  }

  return {
    path,
    totalDistance,
  };
}

const points: Point[] = [
  { name: "p1", x: 1, y: 10 },
  { name: "p2", x: 4.5, y: 8.5 },
  { name: "p3", x: 2.5, y: 7.5 },
  { name: "p4", x: 6, y: 4 },
];

const result = buildOptimalPath(points, 1);

console.log("Travel Path:");

for (const step of result.path) {
  console.log(
    `${points[step.from].name} -> ${points[step.to].name}: ${step.distance.toFixed(2)}`,
  );
}

console.log(`Total Distance: ${result.totalDistance.toFixed(2)}`);
