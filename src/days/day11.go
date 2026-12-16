package days

import (
	"adventofcode2026/src/util"
	"fmt"
	"slices"
	"strings"
)

type day11Instruction struct {
	IsConditional  bool
	Condition      string
	ConditionVal   int64
	InstructionOp  string
	InstructionVal int64
	InstructionPos int
	Str            string
}

func (i day11Instruction) String() string {
	return i.Str
}

// Parse a line of the instructions
func day11Line(line string) day11Instruction {
	var instruction = day11Instruction{}
	instruction.Str = line
	ints := util.IntsFromString(line)
	if strings.Contains(line, "if") {
		instruction.IsConditional = true
		if_split := strings.Split(line, " if ")
		right := if_split[1]
		if strings.Contains(right, "<") {
			instruction.Condition = "<"
		} else {
			instruction.Condition = ">"
		}
		instruction.ConditionVal = int64(ints[1])
	}
	words := strings.Split(line, " ")
	if strings.Contains(line, "+") {
		instruction.InstructionOp = "+"
	} else {
		instruction.InstructionOp = "-"
	}
	if words[2] == "acc" {
		instruction.InstructionPos = 0
	} else {
		instruction.InstructionPos = 1
	}
	instruction.InstructionVal = int64(ints[0])
	return instruction
}

// Apply the given instruction to val and return it
func day11_apply_instruction(val int64, instructions *[]day11Instruction, step int) int64 {
	inst := (*instructions)[step]
	var acc = val
	var execute_inst = true
	if inst.IsConditional {
		switch inst.Condition {
		case "<":
			execute_inst = acc < inst.ConditionVal
		case ">":
			execute_inst = acc > inst.ConditionVal
		}
	}
	if execute_inst {
		switch inst.InstructionOp {
		case "+":
			if inst.InstructionPos == 0 {
				acc += inst.InstructionVal
			} else {
				acc = inst.InstructionVal + acc
			}
		case "-":
			if inst.InstructionPos == 0 {
				acc -= inst.InstructionVal
			} else {
				acc = inst.InstructionVal - acc
			}
		}
	}
	return acc
}

// Apply the inverse of the given instruction, ignoring the conditional
func day11_reverse_instruction(val int64, instructions *[]day11Instruction, step int) int64 {
	inst := (*instructions)[step]
	var acc = int64(0)
	switch inst.InstructionOp {
	case "+":
		if inst.InstructionPos == 0 {
			// val = acc + X
			// -> acc = val - X
			acc = val - inst.InstructionVal
		} else {
			// val = X + acc
			// -> acc = val - X
			acc = val - inst.InstructionVal
		}
	case "-":
		if inst.InstructionPos == 0 {
			// val = acc - X
			// -> acc = val + X
			acc = val + inst.InstructionVal
		} else {
			// val = X - acc
			// -> acc = X - val
			acc = inst.InstructionVal - val
		}
	}
	return acc
}

// The branches of the input instructions are too numerous to follow each
// individual integer in a tree approach that reverses the instructions. Track
// ranges of possible values instead starting from the range [2026,2026]
func day11_part2(instructions *[]day11Instruction) int64 {
	ranges := make([][2]int64, 0)
	ranges = append(ranges, [2]int64{2026, 2026})
	for step := len(*instructions) - 1; step >= 0; step -= 1 {
		inst := (*instructions)[step]
		next_ranges := make([][2]int64, 0)
		for i := range ranges {
			low := ranges[i][0]
			high := ranges[i][1]
			reversed_low := day11_reverse_instruction(low, instructions, step)
			reversed_high := day11_reverse_instruction(high, instructions, step)
			next_low := min(reversed_low, reversed_high)
			next_high := max(reversed_low, reversed_high)
			if !inst.IsConditional {
				next_ranges = append(next_ranges, [2]int64{min(next_low, next_high), max(next_low, next_high)})
			} else {
				// Split the range based on the condition
				if inst.Condition == "<" {
					low = max(low, inst.ConditionVal)
					next_high = min(next_high, inst.ConditionVal-1)
				} else {
					high = min(high, inst.ConditionVal)
					next_low = max(next_low, inst.ConditionVal+1)
				}
				if low <= high {
					next_ranges = append(next_ranges, [2]int64{low, high})
				}
				if next_low <= next_high {
					next_ranges = append(next_ranges, [2]int64{next_low, next_high})
				}
			}
		}
		ranges = next_ranges
		// Merge ranges if possible
		for {
			var merges = 0
			merged_ranges := make([][2]int64, 0)
			for i := 0; i < len(ranges); i++ {
				var merged = false
				for j := i + 1; j < len(ranges); j++ {
					// test for overlap
					var mergeable = false
					if ranges[j][0] < ranges[i][0] && ranges[j][1] >= ranges[i][0]-1 {
						mergeable = true
					} else if ranges[j][1] > ranges[i][1] && ranges[j][0] <= ranges[i][1]+1 {
						mergeable = true
					} else if ranges[j][0] >= ranges[i][0] && ranges[j][1] <= ranges[i][1] {
						mergeable = true
					} else if ranges[j][0] <= ranges[i][0] && ranges[j][1] >= ranges[i][1] {
						mergeable = true
					}
					if mergeable {
						merged_low := min(ranges[i][0], ranges[j][0])
						merged_high := max(ranges[i][1], ranges[j][1])
						merged_ranges = append(merged_ranges, [2]int64{merged_low, merged_high})
						merges += 1
						merged = true
						ranges = slices.Delete(ranges, j, j+1)
						break
					}
				}
				if merged {
					continue
				} else {
					merged_ranges = append(merged_ranges, [2]int64{ranges[i][0], ranges[i][1]})
				}
			}
			ranges = merged_ranges
			if merges == 0 {
				break
			}
		}
	}
	// Return the sum of the numbres of elements in each range
	var part2_sum = int64(0)
	for i := range ranges {
		part2_sum += ranges[i][1] - ranges[i][0] + 1
	}
	return part2_sum
}

func Day11(lines []string) {
	var part1 = int64(0)
	var part2 = int64(0)
	instructions := make([]day11Instruction, 0)
	for _, line := range lines {
		instructions = append(instructions, day11Line(line))
	}

	part1 = 2026
	for i := range instructions {
		part1 = day11_apply_instruction(part1, &instructions, i)
	}
	part2 = day11_part2(&instructions)

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
