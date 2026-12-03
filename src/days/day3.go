package days

import (
	"adventofcode2026/src/util"
	"fmt"
)

type Day3Square struct {
	Origin util.Vec2
	Dim    util.Vec2
}

type Day3SkewSquare struct {
	Points [4]util.Vec2
}

// Convert the given four corners to a Day3SkewSquare with the corners in
// raster order.
func day3_corners_to_skew_square(a, b, c, d util.Vec2, width int, height int) Day3SkewSquare {
	// get corners in raster order
	var points [4](util.Vec2)
	var index = 0
	for y := range height {
		for x := range width {
			coord := util.NewVec2(x, y)
			if a == coord || b == coord || c == coord || d == coord {
				points[index] = coord
				index += 1
			}
			if index > 3 {
				break
			}
		}
	}
	return Day3SkewSquare{Points: points}
}

func Day3(lines []string) {

	// Read the grid
	grid, width, height, err := util.ReadGridDict(&lines, ".")
	if err != nil {
		fmt.Printf("Error reading grid: %s\n", err)
		return
	}
	// Get tree positions in raster order
	trees := make([]util.Vec2, 0)
	for y := range height {
		for x := range width {
			pos := util.NewVec2(x, y)
			if grid.ContainsKey(pos) {
				trees = append(trees, pos)
			}
		}
	}

	// Count squares by iterating over tree positions and finding opposite
	// corners a square's dimensions away, with corresponding other corners
	// present in the grid
	squares := util.NewSet[Day3Square]()

	for i := range trees {
		for j := i + 1; j < len(trees); j++ {

			top_left := trees[i]
			bottom_right := trees[j]
			if top_left.X >= bottom_right.X || top_left.Y >= bottom_right.Y {
				continue
			}
			square_width := bottom_right.X - top_left.X
			square_height := bottom_right.Y - top_left.Y
			if square_height != square_width {
				continue
			}
			top_right := top_left.Add(util.NewVec2(square_width, 0))
			bottom_left := top_left.Add(util.NewVec2(0, square_height))
			if grid.ContainsKey(top_right) && grid.ContainsKey(bottom_left) {
				squares.Add(Day3Square{top_left, util.NewVec2(square_width, square_height)})
			}
		}
	}
	part1 := squares.Len()

	// Part 2 - I like this twist
	// Find two corners of a skewed square by iterating over pairs of trees and
	// finding pairs where there are the other two corresponding corner trees
	skew_squares := util.NewSet[Day3SkewSquare]()
	for i := range trees {
		for j := i + 1; j < len(trees); j++ {
			coordA := trees[i]
			coordB := trees[j]
			vecA := coordA.Sub(coordB)
			vecB := vecA.Rot()
			coordC := coordB.Add(vecB)
			coordD := coordA.Add(vecB)
			if grid.ContainsKey(coordC) && grid.ContainsKey(coordD) {
				skew_squares.Add(day3_corners_to_skew_square(coordA, coordB, coordC, coordD, width, height))
			}
		}
	}
	part2 := skew_squares.Len()

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
