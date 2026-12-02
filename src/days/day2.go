package days

import (
	"adventofcode2026/src/util"
	"fmt"
	"slices"
	"strings"
)

func Day2(lines []string) {
	var part1 = 0
	var part2 = 0
	colors := strings.Split("roygbv", "")
	// Lookup of colors to index in the waypoint cycle
	color_lookup := make(map[string]int)
	for i, c := range colors {
		color_lookup[c] = i
	}
	// Part 1
	// Run the program
	program := strings.Split(lines[0], "")
	var position = 0
	for i := range program {
		next_color, _ := color_lookup[program[i]]
		next_dist := util.AbsMod((next_color - position), len(colors))
		if next_dist == 0 {
			next_dist = len(colors)
		}
		position += next_dist
	}
	part1 = position

	// Part 2
	// Sort the program according to the optimal color order
	color_sort_reorder := strings.Split("rvbgyo", "")
	sorted_program := strings.Split(lines[0], "")
	slices.SortFunc(sorted_program, func(a, b string) int {
		return slices.Index(color_sort_reorder, a) - slices.Index(color_sort_reorder, b)
	})
	// Run the sorted program
	position = 0
	for i := range sorted_program {
		next_color, _ := color_lookup[sorted_program[i]]
		next_dist := util.AbsMod((next_color - position), len(colors))
		if next_dist == 0 {
			next_dist = len(colors)
		}
		position += next_dist
	}
	part2 = position

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
