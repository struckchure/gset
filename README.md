# Greedy Sequential Edge Traversal (GSET)

## Overview

While working on a routing problem involving multiple coordinate points, I explored a simple heuristic (didn't know that was what it's called at the time, i went in on instincts) approach for determining an efficient traversal order between points.

The original motivation came from a logistics/travel optimization scenario where:

- A traveler starts from one point
- Every point must be visited exactly once
- The route must remain continuous
- The total travel distance should be minimized

The approach developed here is a lightweight greedy traversal strategy based on pairwise distances.

Although simple, it relates closely to several well-known optimization and graph traversal algorithms.

---

# Problem Statement

Given a set of coordinate points:

```text
p1 (1,10)
p2 (4.5, 8.5)
p3 (2.5, 7.5)
p4 (6, 4)
```

Determine:

1. The most efficient traversal order
2. A continuous travel path
3. A minimal travel distance
4. A route where every point is visited only once

---

# Initial Observation

The first step is calculating pairwise distances between all points.

For Euclidean coordinates:

```math
Distance(A,B) = √((x₂-x₁)² + (y₂-y₁)²)
```

For geographic coordinates (latitude/longitude), the Haversine formula should be used instead.

---

# Pairwise Distances

| Edge    | Distance |
| ------- | -------- |
| p2 → p3 | 2.24     |
| p1 → p3 | 2.92     |
| p1 → p2 | 3.81     |
| p2 → p4 | 4.74     |
| p3 → p4 | 5.70     |
| p1 → p4 | 7.81     |

The number of unique pair combinations for `n` points is:

```math
n(n-1)/2
```

For 4 points:

```math
4(4-1)/2 = 6
```

---

# Core Idea

The key insight was:

> The next travel point should always be selected from the shortest available unvisited connection from the current point.

This creates a continuous traversal path while greedily minimizing local travel distance.

---

# Traversal Rules

## Rule 1 — Visit Once

A point cannot be visited more than once.

---

## Rule 2 — Continuous Traversal

Every next edge must originate from the current position.

Example:

```text
p2 → p3 → p1 → p4
```

Valid because:

- p2 connects to p3
- p3 connects to p1
- p1 connects to p4

---

## Rule 3 — Prefer Shortest Available Edge

When multiple next moves are available:

Choose the shortest unvisited edge.

---

# Example Result

Starting from `p2`:

```text
p2 → p3 = 2.24
p3 → p1 = 2.92
p1 → p4 = 7.81
```

Total:

```text
12.97
```

---

# Algorithm Classification

This approach is best classified as:

## Greedy Sequential Edge Traversal (GSET)

Characteristics:

- Greedy
- Local optimization
- Sequential traversal
- Continuous path generation
- Non-exhaustive search

---

# Relation To Existing Algorithms

## 1. Travelling Salesman Problem (TSP)

The problem strongly relates to the Travelling Salesman Problem.

TSP attempts to:

- Visit every node exactly once
- Minimize total travel distance
- Often return to the origin point

However:

- Classical TSP seeks a globally optimal solution
- GSET is heuristic-based
- GSET prioritizes computational simplicity over perfect optimality

---

## 2. Nearest Neighbor Heuristic

The closest existing algorithmic relative is:

### Nearest Neighbor (NN)

Nearest Neighbor works by:

1. Starting at a node
2. Visiting the nearest unvisited node
3. Repeating until all nodes are visited

GSET behaves similarly.

The primary difference is that the research began from analyzing sorted pairwise edges rather than directly from node traversal.

---

## 3. Greedy Algorithms

The approach belongs to the broader category of greedy algorithms.

Greedy algorithms:

- Make the locally optimal choice
- Hope local optimality produces good global results
- Avoid exhaustive computation

Advantages:

- Fast
- Easy to implement
- Low memory usage
- Good approximations for medium-sized datasets

Disadvantages:

- Can become trapped in local minima
- Does not guarantee globally optimal solutions

---

## 4. Minimum Spanning Tree (MST)

Initially, the approach resembled MST algorithms such as:

- Kruskal's Algorithm
- Prim's Algorithm

However, MST differs because:

| MST                                | GSET                       |
| ---------------------------------- | -------------------------- |
| Connects all nodes                 | Traverses all nodes        |
| Does not require sequential travel | Requires continuous travel |
| Produces trees                     | Produces paths             |
| May branch                         | No branching               |

An MST may minimize connectivity cost while still producing an invalid travel route.

Example:

```text
p2 → p3
p1 → p3
p2 → p4
```

This connects all nodes but does not form a valid sequential traversal.

---

# Time Complexity

## Pairwise Distance Generation

```text
O(n²)
```

## Sorting Distances

```text
O(n² log n)
```

## Greedy Traversal

```text
O(n²)
```

Overall complexity:

```text
O(n² log n)
```

This is significantly cheaper than brute-force TSP.

---

# Comparison With Brute Force TSP

Brute-force TSP complexity:

```text
O(n!)
```

GSET complexity:

```text
O(n² log n)
```

This makes GSET practical for:

- Delivery systems
- Campus logistics
- Fleet routing
- Lightweight navigation systems
- Real-time route estimation

---

# Geographic Coordinates

For real-world maps, Euclidean distance becomes inaccurate because Earth is spherical.

Instead, the Haversine formula should be used.

Haversine calculates:

- Great-circle distance
- Real geographic travel approximation
- Latitude/longitude distance

---

# Potential Improvements

Several enhancements could improve route quality.

## 1. 2-opt Optimization

After generating an initial route:

- Swap route edges
- Remove crossing paths
- Reduce total distance

---

## 2. Multi-Start Search

Run the algorithm from:

- Every possible starting point
- Select the shortest final route

This significantly improves greedy heuristics.

---

## 3. Weighted Constraints

Additional costs could include:

- Traffic
- Road quality
- Fuel cost
- Elevation
- Travel time

---

## 4. Real Road Networks

Instead of direct-line distance:

- Use actual road graph traversal
- Integrate A\*
- Integrate Dijkstra
- Integrate map APIs

---

# Practical Use Cases

## Logistics

- Dispatch routing
- Delivery planning
- Campus delivery systems
- Fleet coordination

## Robotics

- Waypoint traversal
- Autonomous navigation
- Drone route planning

## Games

- NPC movement
- AI patrol routes
- Procedural navigation

## Mapping Systems

- Lightweight route recommendations
- Offline route planning
- Embedded navigation systems

---

# Conclusion

Greedy Sequential Edge Traversal (GSET) is a lightweight heuristic traversal strategy inspired by pairwise distance analysis.

Although it does not guarantee globally optimal routes like exact TSP solvers, it provides:

- Fast execution
- Simplicity
- Practical route quality
- Scalability for medium-sized datasets

The approach aligns closely with:

- Nearest Neighbor Heuristic
- Greedy graph traversal
- Approximate TSP solving

Its simplicity makes it useful for real-world systems where computational efficiency matters more than perfect optimality.
