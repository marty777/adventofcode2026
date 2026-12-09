package days

import (
	"adventofcode2026/src/util"
	"fmt"
	"slices"
	"strings"
)

const DAY9_N = 0
const DAY9_E = 1
const DAY9_S = 2
const DAY9_W = 3

type day9Cell struct {
	PossibleDirs   [4]bool
	ImpossibleDirs [4]bool
}

func day9_new_cell() day9Cell {
	return day9Cell{PossibleDirs: [4]bool{false, false, false, false},
		ImpossibleDirs: [4]bool{false, false, false, false}}
}

func (c day9Cell) Debug() string {
	return fmt.Sprintf("Possible %v, Impossble %v", c.PossibleDirs, c.ImpossibleDirs)
}

// A cell is solved if there are two directions that are both possible and
// not impossible, and two directions that are impossible and not possible
func (c day9Cell) is_solved() (bool, string) {
	var possible_dirs = 0
	var impossible_dirs = 0
	var contradictions = 0
	// opposites := [4]int{2, 3, 0, 1}
	for i := range 4 {

		if c.PossibleDirs[i] {
			possible_dirs += 1
		}
		if c.ImpossibleDirs[i] {
			impossible_dirs += 1
		}
		if c.PossibleDirs[i] == true && c.ImpossibleDirs[i] == true {
			contradictions += 1
		}
	}
	if contradictions != 0 {
		return false, "X"
	}

	if !(possible_dirs == 2 && impossible_dirs == 2 && contradictions == 0) {
		return false, "."
	}

	var char = ""
	if c.PossibleDirs[DAY9_N] && c.PossibleDirs[DAY9_S] {
		char = "|"
	} else if c.PossibleDirs[DAY9_E] && c.PossibleDirs[DAY9_W] {
		char = "-"
	} else if c.PossibleDirs[DAY9_S] && c.PossibleDirs[DAY9_E] {
		char = "F"
	} else if c.PossibleDirs[DAY9_S] && c.PossibleDirs[DAY9_W] {
		char = "7"
	} else if c.PossibleDirs[DAY9_N] && c.PossibleDirs[DAY9_E] {
		char = "L"
	} else if c.PossibleDirs[DAY9_N] && c.PossibleDirs[DAY9_W] {
		char = "J"
	} else {
		char = "X"
	}

	// var result = [2]int{0, 0}
	// var result_index = 0
	// for i := range 4 {
	// 	if c.PossibleDirs[i] {
	// 		result[result_index] = i
	// 		result_index += 1
	// 	}
	// }
	// The impossible and possible dirs must be in agreement
	return true, char
}

func day9_print_time(trace string, pos util.Vec2) int {
	base_cost := map[string]int{"|": 2, "-": 3, "F": 5, "7": 7, "L": 11, "J": 13}
	trace_cost, _ := base_cost[trace]
	return trace_cost * (1 + pos.Y + 1000*pos.X)
}

func day9_inference(base_trace util.DefaultDict[util.Vec2, string], width int, height int) map[util.Vec2]*day9Cell {
	traces := make(map[util.Vec2]*day9Cell)
	deltas := util.Adjacent4()
	arrows := strings.Split("^>v<", "")
	opposites := [4]int{2, 3, 0, 1}
	trace_types := make(map[string]string)
	trace_types["|"] = "^v"
	trace_types["-"] = "<>"
	trace_types["F"] = "v>"
	trace_types["7"] = "<v"
	trace_types["L"] = "^>"
	trace_types["J"] = "<^"
	for _, pos := range base_trace.Keys() {
		new_cell := day9_new_cell()
		traces[pos] = &new_cell
		base_char := base_trace.Get(pos)
		if base_char != "." {
			char_arrows := strings.Split(trace_types[base_char], "")
			for _, a := range char_arrows {
				traces[pos].PossibleDirs[slices.Index(arrows, a)] = true
				// traces[pos].ImpossibleDirs[opposites[slices.Index(arrows, a)]] = true
			}
			for i := range 4 {
				traces[pos].ImpossibleDirs[i] = !traces[pos].PossibleDirs[i]
			}
		}
	}

	for {
		var inferred_directions = 0
		var inferred_positions = 0
		for pos := range traces {
			solved, _ := traces[pos].is_solved()
			if solved {
				continue
			}
			for i, d := range deltas {
				neighbor := pos.Add(d)
				_, present := traces[neighbor]
				if !present {
					if !traces[pos].ImpossibleDirs[i] {
						inferred_directions += 1
						traces[pos].ImpossibleDirs[i] = true
					}
					continue
				}
				opposite_i := opposites[i]

				if traces[neighbor].ImpossibleDirs[opposite_i] {
					if !traces[pos].ImpossibleDirs[i] {
						inferred_directions += 1
						traces[pos].ImpossibleDirs[i] = true
					}
				}
				if traces[neighbor].PossibleDirs[opposite_i] {
					if !traces[pos].PossibleDirs[i] {
						inferred_directions += 1
						traces[pos].PossibleDirs[i] = true
					}
				}
			}

			// update with deductions
			var possible_dirs = 0
			var impossible_dirs = 0
			for i := range 4 {
				if traces[pos].PossibleDirs[i] {
					possible_dirs += 1
				}
				if traces[pos].ImpossibleDirs[i] {
					impossible_dirs += 1
				}
			}
			if possible_dirs == 2 && impossible_dirs < 2 {
				for i := range 4 {
					traces[pos].ImpossibleDirs[i] = !traces[pos].PossibleDirs[i]
				}
			} else if impossible_dirs == 2 && possible_dirs < 2 {
				for i := range 4 {
					traces[pos].PossibleDirs[i] = !traces[pos].ImpossibleDirs[i]
				}
			}

			solved2, _ := traces[pos].is_solved()
			if solved2 {
				inferred_positions += 1
			}
		}
		if inferred_directions == 0 && inferred_positions == 0 {
			break
		}
	}
	return traces
}

func day9_print(grid map[util.Vec2]*day9Cell, width int, height int) {
	for y := range height {
		for x := range width {
			pos := util.NewVec2(x, y)
			val, contains := grid[pos]
			if !contains {
				fmt.Print("#")
			} else {
				_, char := val.is_solved()
				fmt.Print(char)
			}
		}
		fmt.Println()
	}
}

// The password will be entirely within the 14142137th extension of the seed
func Day9(lines []string) {
	var part1 = 0
	// var part2 = ""

	traces := util.NewDefaultDict[string]("")
	traces.Insert("|", "^v")
	traces.Insert("-", "<>")
	traces.Insert("F", "v>")
	traces.Insert("7", "<v")
	traces.Insert("L", "^>")
	traces.Insert("J", "<^")

	// Initialize the grid in a default dict. Since the . character
	// is important and will need to be indexed, we set '#' as the default
	grid, width, height, err := util.ReadGridDict(&lines, "#")
	if err != nil {
		fmt.Println("Could not read grid:", err)
		return
	}

	inferred_grid := day9_inference(grid, width, height)

	//day9_print(inferred_grid, width, height)
	for pos := range inferred_grid {
		solved, char := inferred_grid[pos].is_solved()
		if solved {
			part1 += day9_print_time(char, pos)
		}
	}

	fmt.Println("Part 1: ", part1)
	// fmt.Println("Part 2: ", part2)
}
