package days

import (
	"adventofcode2026/src/util"
	"fmt"
	"math"
	"strings"
)

// Given a sum of integers 1..x, compute x
func day8_inverse_triangular_num(sum uint64) uint64 {
	// sum = (x * (x+1))/2
	// x^2 + x - 2*sum = 0
	// By the quadratic formula, ignoring the negative result:
	// x = (-1 + sqrt(1 + 8*sum))/2
	// I had trouble getting an integer square root function to work,
	// but this rounded floating point version produces the right results
	return uint64(math.Ceil((-1.0 + math.Sqrt(1.0+8*float64(sum))) / 2.0))
}

// Compute the sum of positive integers 1..x
func day8_triangular_num(x uint64) uint64 {
	return (x * (x + 1)) / 2
}

// Recursively find the character in the original seed for the given index in
// the extended string
func day8_char_at_index(seed []string, index uint64) string {
	seed_len := uint64(len(seed))
	if seed_len >= index {
		return seed[index-1]
	}
	// The extended string grows in length as a sequence of triangular numbers,
	// plus the original seed length. Determine the number of steps to reach
	// the required string length for the given index, then find the
	// character's position in the previous string and recurse down. Note that
	// this doesn't require iterating over each previous step in the string
	// construction because the previous character position was set in a much
	// earlier string.

	// The number of steps for the string to reach the required length, and
	// also the length of the added sequence of letters at this step
	step := day8_inverse_triangular_num(index - seed_len)
	// Total length of the string at this step
	length_at_step_n := day8_triangular_num(step) + seed_len
	// Mapping of the index at this step to the position the previous step,
	// reversing the added string
	previous_index := step + length_at_step_n - index
	// Recurse to the character's position in previous strings until the
	// original seed is reached.
	return day8_char_at_index(seed, previous_index)
}

func Day8(lines []string) {
	var part1 = ""
	var part2 = ""
	seed := strings.Split(strings.Split(lines[0], " ")[1], "")
	start := uint64(util.IntsFromString(lines[1])[0])
	length := uint64(util.IntsFromString(lines[2])[0])

	// Part 1
	for i := range length {
		part1 += day8_char_at_index(seed, i+start)
	}
	// Part 2
	part2_offset := uint64(100000000000000)
	for i := range length {
		part2 += day8_char_at_index(seed, i+start+part2_offset)
	}

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
