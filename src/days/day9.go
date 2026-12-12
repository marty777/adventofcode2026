package days

import (
	"adventofcode2026/src/util"
	"fmt"
)

const DAY9_UNKNOWN = 0
const DAY9_VERT = 5
const DAY9_HORZ = 10
const DAY9_J = 9
const DAY9_7 = 12
const DAY9_F = 6
const DAY9_L = 3

func day9_has_dir(trace int, dir int) bool {
	dirs := [4]int{1, 2, 4, 8}
	return (trace & dirs[dir]) != 0
}

func day9_has_opposite_dir(trace int, dir int) bool {
	dirs := [4]int{4, 8, 1, 2}
	return (trace & dirs[dir]) != 0
}

func day9_int_to_char(cell_int int) string {
	switch cell_int {
	case DAY9_VERT:
		return "|"
	case DAY9_HORZ:
		return "-"
	case DAY9_J:
		return "J"
	case DAY9_7:
		return "7"
	case DAY9_F:
		return "F"
	case DAY9_L:
		return "L"
	default:
		return "?"
	}
}

func day9_char_to_int(char string) int {
	switch char {
	case "|":
		return DAY9_VERT
	case "-":
		return DAY9_HORZ
	case "J":
		return DAY9_J
	case "7":
		return DAY9_7
	case "F":
		return DAY9_F
	case "L":
		return DAY9_L
	default:
		return -1
	}
}

type day9InferenceCell struct {
	PossibleDirs   [4]bool
	ImpossibleDirs [4]bool
}

func (c day9InferenceCell) solved_int() (int, bool) {
	var possible_count = 0
	var impossible_count = 0
	for i := range 4 {
		if c.PossibleDirs[i] {
			possible_count += 1
		}
		if c.ImpossibleDirs[i] {
			impossible_count += 1
		}
	}
	// Not bothering to check for inconsistancies between the possible and
	// impossible groups
	if possible_count != 2 && impossible_count != 2 {
		return DAY9_UNKNOWN, false
	}
	if impossible_count == 2 {
		for i := range 4 {
			c.PossibleDirs[i] = !c.ImpossibleDirs[i]
		}
	}
	var val = 0
	for i := range 4 {
		if c.PossibleDirs[i] {
			val |= (1 << i)
		}
	}
	return val, true
}

func day9_new_inference_cell() day9InferenceCell {
	return day9InferenceCell{PossibleDirs: [4]bool{false, false, false, false}, ImpossibleDirs: [4]bool{false, false, false, false}}
}

func day9_print_grid(grid util.DefaultDict[util.Vec2, int], width int, height int) {
	for y := range height {
		for x := range width {
			pos := util.NewVec2(x, y)
			if !grid.ContainsKey(pos) {
				fmt.Print("#")
			} else if grid.Get(pos) == DAY9_UNKNOWN {
				fmt.Print(".")
			} else {
				fmt.Print(day9_int_to_char(grid.Get(pos)))
			}
		}
		fmt.Println()
	}
}

func day9_part1_inference(grid util.DefaultDict[util.Vec2, string], width int, height int) util.DefaultDict[util.Vec2, int] {
	deltas := util.Adjacent4()
	result_grid := util.NewDefaultDict[util.Vec2](-1)
	unknowns := util.NewSet[util.Vec2]()
	for y := range height {
		for x := range width {
			pos := util.NewVec2(x, y)
			if !grid.ContainsKey(pos) {
				continue
			}
			char := grid.Get(pos)
			if char == "." {
				result_grid.Insert(pos, DAY9_UNKNOWN)
				unknowns.Add(pos)
			} else {
				result_grid.Insert(pos, day9_char_to_int(char))
			}
		}
	}
	for {
		var inferences = 0
		for _, pos := range unknowns.Elements() {
			if result_grid.Get(pos) != 0 {
				continue
			}
			cell := day9_new_inference_cell()
			for d, delta := range deltas {
				neighbor := pos.Add(delta)
				if result_grid.ContainsKey(neighbor) {
					neighbor_val := result_grid.Get(neighbor)
					if neighbor_val == DAY9_UNKNOWN {
						continue
					}
					if day9_has_opposite_dir(result_grid.Get(neighbor), d) {
						cell.PossibleDirs[d] = true
					} else {
						cell.ImpossibleDirs[d] = true
					}
				} else {
					cell.ImpossibleDirs[d] = true
				}
			}
			val, solved := cell.solved_int()
			if solved {
				inferences += 1
				result_grid.Insert(pos, val)
			}
		}
		if inferences == 0 {
			break
		}
	}
	return result_grid
}

// Solve the remaining cells on the partially inferred grid from part 1 using backtracking
func day9_part2(grid *util.DefaultDict[util.Vec2, int], width int, height int) {
	unknowns := make([]util.Vec2, 0)
	for y := range height {
		for x := range width {
			pos := util.NewVec2(x, y)
			if grid.ContainsKey(pos) && grid.Get(pos) == DAY9_UNKNOWN {
				unknowns = append(unknowns, pos)
			}
		}
	}
	day9_part2_backtracking(grid, &unknowns, 0)
}

// Return if a segment is a loop and the loop length if so. Used to determine if a potential
// trace assignment closes a small loop
func day9_segment_is_loop(grid *util.DefaultDict[util.Vec2, int], from util.Vec2) (bool, int) {
	deltas := util.Adjacent4()
	opposites := [4]int{2, 3, 0, 1}
	if !grid.ContainsKey(from) {
		return false, 0
	}
	start_val := grid.Get(from)
	if start_val == DAY9_UNKNOWN {
		return false, 0
	}
	var segment_length = 1
	var is_loop = true
	var dir = 0
	var pos = from
	for d := range 4 {
		if day9_has_dir(start_val, d) {
			dir = d
			break
		}
	}
	for {
		next_pos := pos.Add(deltas[dir])
		if next_pos == from {
			break
		}
		if !grid.ContainsKey(next_pos) {
			is_loop = false
			break
		}
		next_val := grid.Get(next_pos)
		if next_val == DAY9_UNKNOWN {
			is_loop = false
			break
		}
		if !day9_has_opposite_dir(next_val, dir) {
			is_loop = false
			break
		}
		for d := range 4 {
			if opposites[d] != dir && day9_has_dir(next_val, d) {
				dir = d
				break
			}
		}
		pos = next_pos
		segment_length += 1

	}
	return is_loop, segment_length
}

// Recurse over the unknown trace positions on the partially solved grid,
// making trace assignments and backtracking if an invalid state is reached
func day9_part2_backtracking(grid *util.DefaultDict[util.Vec2, int], unknowns *[]util.Vec2, unknown_index int) bool {
	if unknown_index >= len(*unknowns) {
		return true
	}
	pos := (*unknowns)[unknown_index]
	if !grid.ContainsKey(pos) {
		return false
	}
	if grid.Get(pos) != DAY9_UNKNOWN {
		return false
	}
	traces := [6]int{DAY9_VERT, DAY9_HORZ, DAY9_F, DAY9_7, DAY9_L, DAY9_J}
	deltas := util.Adjacent4()
	for _, t := range traces {
		var trace_valid = true
		for d, delta := range deltas {
			trace_has_dir := day9_has_dir(t, d)
			if !trace_valid {
				break
			}
			neighbor := pos.Add(delta)
			if !grid.ContainsKey(neighbor) {
				if trace_has_dir {
					trace_valid = false
					break
				}
				continue
			}
			neighbor_trace := grid.Get(neighbor)
			if neighbor_trace != DAY9_UNKNOWN {
				if trace_has_dir != day9_has_opposite_dir(neighbor_trace, d) {
					trace_valid = false
					break
				}
			}
		}
		if !trace_valid {
			continue
		}
		// Push trace
		(*grid).Insert(pos, t)
		// Test if this trace closes a small loop
		is_loop, loop_length := day9_segment_is_loop(grid, pos)
		if is_loop && loop_length < len((*grid).Keys()) {
			// Pop trace
			(*grid).Insert(pos, DAY9_UNKNOWN)
			continue
		}
		if day9_part2_backtracking(grid, unknowns, unknown_index+1) {
			return true
		}
		// Pop trace
		(*grid).Insert(pos, DAY9_UNKNOWN)
	}
	return false
}

func day9_score_grid(grid util.DefaultDict[util.Vec2, int]) int {
	costs := map[int]int{DAY9_VERT: 2, DAY9_HORZ: 3, DAY9_F: 5, DAY9_7: 7, DAY9_L: 11, DAY9_J: 13}
	var cost_sum = 0
	for _, pos := range grid.Keys() {
		val := grid.Get(pos)
		if val == DAY9_UNKNOWN {
			continue
		}
		cost_sum += costs[val] * (1 + pos.Y + 1000*pos.X)
	}
	return cost_sum
}

// The password will be entirely within the 14142137th extension of the seed
func Day9(lines []string) {
	var part1 int
	var part2 int

	grid, width, height, err := util.ReadGridDict(&lines, "#")
	if err != nil {
		fmt.Println("Could not read grid:", err)
		return
	}

	inferred_grid := day9_part1_inference(grid, width, height)
	part1 = day9_score_grid(inferred_grid)

	day9_part2(&inferred_grid, width, height)
	part2 = day9_score_grid(inferred_grid)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)

}
