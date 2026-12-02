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
	n_colors := len(colors)
	// Lookup of colors to index in the waypoint cycle
	color_lookup := make(map[string]int)
	for i, c := range colors {
		color_lookup[c] = i
	}
	// Part 1
	// Run the program
	program := strings.Split(lines[0], "")
	// Some input programs apparently do not contain all colors. Track colors
	// in the program for part 2
	program_colors := util.NewSet[string]()
	var position = 0
	for i := range program {
		program_colors.Add(program[i])
		next_color, _ := color_lookup[program[i]]
		next_dist := util.AbsMod((next_color - position), n_colors)
		if next_dist == 0 {
			next_dist = n_colors
		}
		position += next_dist
	}
	part1 = position

	// Part 2
	// If all colors are included in the instructions, infer the final distance
	// by counting characters.
	// [# colors] spaces moved per character in the sorted program, except for the
	// instructions that transition to a new letter, which move [# colors - 1] spaces.
	// Otherwise, sort and run the program. A faster way would be to determine the
	// number of spaces moved on individual transitions between letter types.
	if n_colors == program_colors.Len() {
		n_program_colors := program_colors.Len()
		transitioning_instructions := n_program_colors - 1
		part2 = (len(program)-transitioning_instructions)*n_colors + (n_colors-1)*(transitioning_instructions)
	} else {
		// optimal sorted program order of colors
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
	}

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
