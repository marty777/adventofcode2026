package days

import (
	"adventofcode2026/src/util"
	"fmt"
	"slices"
	"strings"
)

// Naive but good enoough for this. Return all combinations of elements
// in sequences of length n where elements may repeat.
func day5_combinations_with_replacement(n int, elements []int) [][]int {
	if n == 0 || len(elements) == 0 {
		return [][]int{}
	}
	permutations := make([][]int, 0)
	for i := range elements {
		permutations = append(permutations, []int{elements[i]})
	}
	for size := 2; size <= n; size += 1 {
		next_permutations := make([][]int, 0)
		for i := range elements {
			for j := range permutations {
				p := slices.Clone(permutations[j])
				next_permutations = append(next_permutations, append(p, elements[i]))
			}
		}
		permutations = next_permutations
	}
	return permutations
}

// Evaluate and return the resulting value from the given value the button
// press indicated by button_index
func day5_button(buttons *[]string, button_ints *[][]int, button_index int, val int) int {

	if strings.Contains((*buttons)[button_index], "*") {
		return val * (*button_ints)[button_index][0]

	} else if strings.Contains((*buttons)[button_index], "/") {
		return val / (*button_ints)[button_index][0]
	} else if strings.Contains((*buttons)[button_index], "->") {
		var digits = util.NumToDigits(val, 10, 0)
		for i := range digits {
			if digits[i] == (*button_ints)[button_index][0] {
				digits[i] = (*button_ints)[button_index][1]
			}
		}
		return util.DigitsToNum(&digits, 10)
	} else if (*buttons)[button_index] == "[oct]" {
		digits := util.NumToDigits(val, 8, 0)
		return util.DigitsToNum(&digits, 10)
	} else if (*buttons)[button_index] == "[bksp]" {
		var digits = util.NumToDigits(val, 10, 0)
		if len(digits) == 0 {
			return 0
		}
		digits = digits[0 : len(digits)-1]
		if len(digits) > 0 {
			return util.DigitsToNum(&digits, 10)
		} else {
			return 0
		}
	} else {
		var digits = util.NumToDigits(val, 10, 0)
		digits = append(digits, (*button_ints)[button_index][0])
		return util.DigitsToNum(&digits, 10)
	}
}

func Day5(lines []string) {
	var part1 = 0
	var part2 = 0

	buttons := strings.Split(lines[0], " ")
	button_ints := util.IntsFromStrings(&buttons)
	button_indices := make([]int, len(buttons))
	for i := range len(buttons) {
		button_indices[i] = i
	}

	// Part 1
	// For all possible cominations of between 1 and 3 button presses, evaluate
	// and store the distinct resulting values in a set
	val_set1 := util.NewSet[int]()
	for n_buttons := 1; n_buttons < 4; n_buttons++ {
		combinations := day5_combinations_with_replacement(n_buttons, button_indices)
		for c := range combinations {
			var val = 0
			for i := range n_buttons {
				val = day5_button(&buttons, &button_ints, combinations[c][i], val)
			}
			if !val_set1.Contains(val) {
				part1 += val
				val_set1.Add(val)
			}
		}
	}

	// Part 2
	// Flood fill the space of distinct integers produced from possible
	// combinations of button presses, terminating repeated branches
	val_set2 := util.NewSet[int]()
	frontier := make([]int, 0)
	frontier_next := make([]int, 0)
	frontier_next = append(frontier_next, 0)
	for len(frontier_next) > 0 {
		frontier = frontier_next
		frontier_next = make([]int, 0)
		for len(frontier) > 0 {
			val := frontier[len(frontier)-1]
			frontier = frontier[:len(frontier)-1]
			if val_set2.Contains(val) {
				continue
			}
			part2 += val
			val_set2.Add(val)
			for i := range buttons {
				next_val := day5_button(&buttons, &button_ints, i, val)
				// Do not follow or record vals with more than 4 digits
				digits := util.NumToDigits(next_val, 10, 0)
				if len(digits) > 4 {
					continue
				}
				frontier_next = append(frontier_next, next_val)
			}
		}
	}

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
