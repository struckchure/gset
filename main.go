package main

import (
	"fmt"
	"math"
)

type Point struct {
	Name string
	X    float64
	Y    float64
}

type PathStep struct {
	From     int
	To       int
	Distance float64
}

func euclideanDistance(a, b Point) float64 {
	return math.Sqrt(
		math.Pow(a.X-b.X, 2) +
			math.Pow(a.Y-b.Y, 2),
	)
}

func buildOptimalPath(points []Point, startIndex int) ([]PathStep, float64) {
	visited := make(map[int]bool)

	path := []PathStep{}

	current := startIndex

	visited[current] = true

	totalDistance := 0.0

	for len(visited) < len(points) {
		bestNext := -1

		shortest := math.Inf(1)

		for i := 0; i < len(points); i++ {
			if visited[i] {
				continue
			}

			distance := euclideanDistance(
				points[current],
				points[i],
			)

			if distance < shortest {
				shortest = distance
				bestNext = i
			}
		}

		if bestNext == -1 {
			break
		}

		path = append(path, PathStep{
			From:     current,
			To:       bestNext,
			Distance: shortest,
		})

		totalDistance += shortest

		current = bestNext

		visited[current] = true
	}

	return path, totalDistance
}

func main() {
	points := []Point{
		{Name: "p1", X: 1, Y: 10},
		{Name: "p2", X: 4.5, Y: 8.5},
		{Name: "p3", X: 2.5, Y: 7.5},
		{Name: "p4", X: 6, Y: 4},
	}

	path, total := buildOptimalPath(points, 1)

	fmt.Println("Travel Path:")

	for _, step := range path {
		fmt.Printf(
			"%s -> %s: %.2f\n",
			points[step.From].Name,
			points[step.To].Name,
			step.Distance,
		)
	}

	fmt.Printf("Total Distance: %.2f\n", total)
}
