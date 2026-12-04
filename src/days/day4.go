package days

import (
	"adventofcode2026/src/util"
	"fmt"
	"math"
	"strings"
)

// Replace the ? characters in a sequence with one iteration over all possible
// sequences of replacement colors
func day4_replace(short_code []string, padding int, iterator int, colors *[]string) []string {
	var result = make([]string, len(short_code))
	digits := util.NumToDigits(iterator, len(*colors), padding)
	var digit_index = 0
	for i := range short_code {
		if short_code[i] == "?" {
			result[i] = (*colors)[digits[digit_index]]
			digit_index += 1
		} else {
			result[i] = short_code[i]
		}
	}
	return result
}

// Test if the given repeating sequence is compatible an original sequence
func day4_repeat(sequence *[]string, original_sequence *[]string) bool {
	var matches = true
	for i := range *original_sequence {
		if (*original_sequence)[i] == "?" {
			continue
		} else {
			if (*original_sequence)[i] != (*sequence)[i%len(*sequence)] {
				matches = false
				break
			}
		}
	}
	return matches
}

func Day4(lines []string) {
	var part1 = 0
	var part2 = 0

	// Part 1
	alphabet := strings.Split("roygbv", "")
	var part2_sequence = make([]string, 0)
	for i := range lines {
		barcode := strings.Split(lines[i], "")
		for j := range barcode {
			part2_sequence = append(part2_sequence, barcode[j])
		}
		var found = false
		for window := 1; window <= len(barcode); window++ {
			// naive way
			short_code := barcode[0:window]
			var wildcards = 0
			for j := 0; j < len(short_code); j++ {
				if short_code[j] == "?" {
					wildcards += 1
				}
			}
			iterator_max := int(math.Pow(float64(len(alphabet)), float64(wildcards)))
			for j := range iterator_max {
				short_replacement := day4_replace(short_code, wildcards, j, &alphabet)
				if day4_repeat(&short_replacement, &barcode) {
					found = true
					break
				}
			}
			if found {
				part1 += window
				break
			}
		}
	}

	// Part 2
	// Overlay subsequences of the main sequence at various widths
	// to find a length of a repeating sequence where the subsequences
	// do not contradict a repetition of that length
	for window := 1; window <= len(part2_sequence); window++ {
		// Build an array of subsequences of the given window size
		var stacked = make([][]string, 0)
		for i := 0; i < len(part2_sequence); i += 1 {
			start := i * window
			var end = i*window + window
			if end >= len(part2_sequence) {
				end = len(part2_sequence) - 1
			}
			if start >= end {
				continue
			}
			stacked = append(stacked, part2_sequence[start:end])
		}
		var contradictions = 0
		for j := range window {
			var candidate = "?"
			var candidate_okay = true
			for i := range stacked {

				if len(stacked[i]) <= j {
					continue
				}
				// fmt.Println(stacked[i], i, j, len(stacked[i]))
				if stacked[i][j] == "?" {
					continue
				}
				if stacked[i][j] != "?" {
					if candidate == "?" {
						candidate = stacked[i][j]
						continue
					} else if stacked[i][j] == candidate {
						continue
					} else {
						candidate_okay = false
					}
				}
			}
			if !candidate_okay {
				contradictions += 1
			}
		}
		if contradictions == 0 {
			part2 = window
			break
		}
	}

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
