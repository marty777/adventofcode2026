package days

import (
	"adventofcode2026/src/util"
	"fmt"
	"strings"
)

type day11Grid struct {
	Grid   util.DefaultDict[util.Vec2, string]
	Width  int
	Height int
}

type day11Part1State struct {
	Pos  util.Vec2
	Path string
}

func day10_part1(grid day11Grid) []string {
	dirs := strings.Split("URDL", "")
	deltas := util.Adjacent4()
	starts := make([]util.Vec2, 0)
	goals := util.NewSet[util.Vec2]()
	obstacles := util.NewSet[util.Vec2]()

	for y := 0; y < grid.Height; y++ {
		for x := 0; x < grid.Width; x++ {
			pos := util.NewVec2(x, y)
			if grid.Grid.Get(pos) == "@" {
				starts = append(starts, pos)
			} else if grid.Grid.Get(pos) == "S" {
				goals.Add(pos)
			} else if grid.Grid.Get(pos) == "#" {
				obstacles.Add(pos)
			}
		}
	}
	results := make([]string, len(starts))
	for r := range starts {
		// Dijkstra
		seen := util.NewDefaultDict[util.Vec2](0)
		frontier := make([]day11Part1State, 0)
		frontier_next := make([]day11Part1State, 0)
		frontier_next = append(frontier_next, day11Part1State{Pos: starts[r], Path: ""})
		for len(frontier_next) > 0 {
			if results[r] != "" {
				break
			}
			frontier = frontier_next
			frontier_next = make([]day11Part1State, 0)
			for i := range frontier {
				state := frontier[i]
				if seen.ContainsKey(state.Pos) {
					continue
				}
				seen.Insert(state.Pos, len(state.Path))
				if goals.Contains(state.Pos) {
					results[r] = state.Path
					break
				}
				for d := range dirs {
					next_pos := state.Pos.Add(deltas[d])
					if obstacles.Contains(next_pos) {
						continue
					}
					next_state := day11Part1State{next_pos, state.Path + dirs[d]}
					frontier_next = append(frontier_next, next_state)
				}
			}
		}
	}
	return results
}

func Day10(lines []string) {
	var part1 = 1
	// var part2 = 1
	var sections = util.Sections(&lines)
	grids := make([]day11Grid, 0)
	for i := range sections {
		grid, width, height, err := util.ReadGridDict(&sections[i], ".")
		if err != nil {
			fmt.Printf("Unable to parse grid %d: %s\n", i, err)
			return
		}
		grids = append(grids, day11Grid{Grid: grid, Width: width, Height: height})
	}

	for g := range grids {
		paths := day10_part1(grids[g])
		var path_sum = 0
		for p := range paths {
			path_sum += len(paths[p])
		}
		part1 *= path_sum
	}

	fmt.Println("Part 1: ", part1)
	// fmt.Println("Part 2: ", part2)
}
