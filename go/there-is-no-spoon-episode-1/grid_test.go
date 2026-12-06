package main

import "testing"

// Point tests

func TestPointString(t *testing.T) {
	expected := "(3, 4)"

	p := Point{X: 3, Y: 4}
	actual := p.String()

	if actual != expected {
		t.Errorf("String() = %v, expected %v", actual, expected)
	}
}

func TestIsOrigin(t *testing.T) {
	p := Point{X: 0, Y: 0}
	if !p.isOrigin() {
		t.Errorf("isOrigin() = false, expected true")
	}

	p = Point{X: 1, Y: 0}
	if p.isOrigin() {
		t.Errorf("isOrigin() = true, expected false")
	}
}

// Grid tests

func TestGridString(t *testing.T) {
	expected := "point 0: (1, 2)\npoint 1: (3, 4)\n"

	grid := Grid{
		Points: []Point{
			{X: 1, Y: 2},
			{X: 3, Y: 4},
		},
	}

	actual := grid.String()
	if actual != expected {
		t.Errorf("String() = %v, expected %v", actual, expected)
	}
}
func TestAddPoint(t *testing.T) {
	grid := Grid{}
	p := Point{X: 1, Y: 2}
	grid.AddPoint(p)

	if len(grid.Points) != 1 || grid.Points[0] != p {
		t.Errorf("AddPoint() failed, actual %v, expected %v", grid.Points, []Point{p})
	}
}

func TestFindNextRight(t *testing.T) {
	expected := Point{X: 2, Y: 0}

	grid := Grid{
		Points: []Point{
			{X: 0, Y: 0},
			{X: 2, Y: 0},
			{X: 5, Y: 0},
		},
	}

	actual := grid.FindNextRight(Point{X: 0, Y: 0})
	if actual != expected {
		t.Errorf("FindNextRight() = %v, expected %v", actual, expected)
	}
}

func TestFindNextBelow(t *testing.T) {
	expected := Point{X: 0, Y: 2}

	grid := Grid{
		Points: []Point{
			{X: 0, Y: 0},
			{X: 0, Y: 2},
			{X: 0, Y: 5},
		},
	}

	actual := grid.FindNextBelow(Point{X: 0, Y: 0})
	if actual != expected {
		t.Errorf("FindNextBelow() = %v, expected %v", actual, expected)
	}
}
