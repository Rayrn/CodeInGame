// Global imports and variables - Traditionally, these vary per file, however due to CodeInGame bundling we condense
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// -----------------------
// PSEUDO: grid.go
// -----------------------

// Point represents a coordinate on the grid.
type Point struct {
	X int
	Y int
}

// String returns a string representation of the point.
func (p Point) String() string {
	return fmt.Sprintf("(%d, %d)", p.X, p.Y)
}

// isOrigin checks if the point is at the origin (0,0).
func (p Point) isOrigin() bool {
	return p.X == 0 && p.Y == 0
}

// Grid represents a collection of points on a 2D grid.
type Grid struct {
	Points []Point
}

// String returns a string representation of the grid.
func (g Grid) String() string {
	var sb strings.Builder

	for i, p := range g.Points {
		fmt.Fprintf(&sb, "point %d: %s\n", i, p)
	}

	return sb.String()
}

// AddPoint adds a new point to the grid.
func (g *Grid) AddPoint(p Point) {
	g.Points = append(g.Points, p)
}

// FindNextRight finds the nearest point to the right of the given origin on the same row. If no such point exists, it returns (-1, -1).
func (g Grid) FindNextRight(origin Point) Point {
	nearest := Point{X: -1, Y: -1}

	for _, candidate := range g.Points {
		// Skip candidates that are not on the same row or are not to the right of the origin.
		if candidate.Y != origin.Y || candidate.X <= origin.X {
			continue
		}

		// Update the nearest point if this candidate is to the right of the origin and closer than the current nearest.
		if nearest.X == -1 || candidate.X < nearest.X {
			nearest = candidate
		}
	}

	return nearest
}

// FindNextBelow finds the nearest point below the given origin in the same column. If no such point exists, it returns (-1, -1).
func (g Grid) FindNextBelow(origin Point) Point {
	nearest := Point{X: -1, Y: -1}

	for _, candidate := range g.Points {
		// Skip candidates that are not in the same column or are above the origin.
		if candidate.X != origin.X || candidate.Y <= origin.Y {
			continue
		}

		// Update the nearest point if this candidate is further below than the current nearest.
		if nearest.Y == -1 || candidate.Y < nearest.Y {
			nearest = candidate
		}
	}

	return nearest
}

// -----------------------
// EOPSEUDO: grid.go
// -----------------------

// -----------------------
// PSEUDO: main.go
// -----------------------

func debug(msg ...string) {
	for _, m := range msg {
		fmt.Fprintln(os.Stderr, m)
	}
}

func main() {
	// Setup scanner for reading input
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1000000), 1000000)

	// Read the width and height of the grid
	var width, height int

	scanner.Scan()
	fmt.Sscan(scanner.Text(), &width)

	scanner.Scan()
	fmt.Sscan(scanner.Text(), &height)

	// Populate the grid with points from the input
	grid := Grid{}
	for y := 0; y < height; y++ {
		scanner.Scan()
		line := scanner.Text()

		for x, char := range line {
			if char == '0' {
				grid.AddPoint(Point{X: x, Y: y})
			}
		}
	}

	// Uncomment the following line to debug the grid
	// debug("Debug:", grid.String())

	// Iterate over each point in the grid
	// Print each point with its nearest right and bottom neighbors
	for _, point := range grid.Points {
		right := grid.FindNextRight(point)
		below := grid.FindNextBelow(point)

		fmt.Printf("%d %d %d %d %d %d\n",
			point.X, point.Y,
			right.X, right.Y,
			below.X, below.Y,
		)
	}
}

// -----------------------
// EOPSEUDO: main.go
// -----------------------
