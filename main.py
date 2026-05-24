import math


def euclidean_distance(a, b):
    return math.sqrt((a["x"] - b["x"]) ** 2 + (a["y"] - b["y"]) ** 2)


def build_optimal_path(points, start_index=0):
    visited = set()
    path = []
    current = start_index

    visited.add(current)

    total_distance = 0

    while len(visited) < len(points):
        best_next = None
        shortest = float("inf")

        for i in range(len(points)):
            if i in visited:
                continue

            distance = euclidean_distance(points[current], points[i])

            if distance < shortest:
                shortest = distance
                best_next = i

        path.append({"from": current, "to": best_next, "distance": shortest})

        total_distance += shortest

        current = best_next

        visited.add(current)

    return path, total_distance


points = [
    {"name": "p1", "x": 1, "y": 10},
    {"name": "p2", "x": 4.5, "y": 8.5},
    {"name": "p3", "x": 2.5, "y": 7.5},
    {"name": "p4", "x": 6, "y": 4},
]

path, total = build_optimal_path(points, 1)

print("Travel Path:")

for step in path:
    print(
        f"{points[step['from']]['name']} -> "
        f"{points[step['to']]['name']}: "
        f"{step['distance']:.2f}"
    )

print(f"Total Distance: {total:.2f}")
