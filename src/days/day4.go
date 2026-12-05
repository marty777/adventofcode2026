package days

import (
	"fmt"
	"strings"
)

// Returns the minimum sequence length that can produce the given barcode
// by searching for the minimum length that produces no contradictions between
// segments of the barcode
func day4_sequence_length(barcode []string) int {
	for sequence_length := 1; sequence_length < len(barcode); sequence_length++ {
		var contradictions = 0
		for i := range sequence_length {
			var assigned_char = "?"
			var contradiction = false
			for j := range (len(barcode) / sequence_length) + 1 {
				if j*sequence_length+i >= len(barcode) {
					continue
				}
				if barcode[j*sequence_length+i] != "?" {
					if assigned_char != "?" && barcode[j*sequence_length+i] != assigned_char {
						contradiction = true
					} else {
						assigned_char = barcode[j*sequence_length+i]
					}
				}
			}
			if contradiction {
				contradictions += 1
			}
		}
		if contradictions == 0 {
			return sequence_length
		}
	}
	return len(barcode)
}

func Day4(lines []string) {
	var part1 = 0
	var part2 = 0

	// Part 1
	var part2_sequence = make([]string, 0)
	for i := range lines {
		barcode := strings.Split(lines[i], "")
		for j := range barcode {
			part2_sequence = append(part2_sequence, barcode[j])
		}
		part1 += day4_sequence_length(barcode)
	}

	// Part 2
	part2 = day4_sequence_length(part2_sequence)

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
