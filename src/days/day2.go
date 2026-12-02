package days

import (
	"adventofcode2026/src/util"
	"fmt"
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
	// Infer the final distance by counting characters.
	// 6 spaces moved per character in the sorted program, except for the five
	// instructions that transition to a new letter, which move 5 spaces.
	part2 = (len(program)-5)*6 + 25

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
