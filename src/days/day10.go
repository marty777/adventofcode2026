package days

import (
	"adventofcode2026/src/util"
	"container/heap"
	"fmt"
	"strings"
)

type day10Grid struct {
	Grid   util.DefaultDict[util.Vec2, string]
	Width  int
	Height int
}

type day10Part1State struct {
	Pos  util.Vec2
	Path string
}

type day10Part2State struct {
	Robots []util.Vec2
	Path   string
	FScore int
}

// PriorityQueue implementing heap interface.
type PriorityQueue []*day10Part2State

func (pq PriorityQueue) Len() int { return len(pq) }

// Sort the queue by FScore, then by path length
func (pq PriorityQueue) Less(i, j int) bool {
	if pq[i].FScore == pq[j].FScore {
		return len(pq[i].Path) < len(pq[j].Path)
	}
	return pq[i].FScore < pq[j].FScore
}
func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}
func (pq *PriorityQueue) Push(x any) {
	item := x.(*day10Part2State)
	*pq = append(*pq, item)
}
func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*pq = old[:n-1]
	return item
}

// Not particularly efficient, but use the string representation of
// robot positions as a comparable key for states
func (s day10Part2State) Key() string {
	var result = ""
	for r := range s.Robots {
		result += fmt.Sprintf("%s,", s.Robots[r])
	}
	return result
}

// Robot state heuristic is the maximum distance any robot is from a shelter
func day10_heuristic(positions []util.Vec2, distances *util.DefaultDict[util.Vec2, int]) int {
	var max = 0
	for _, pos := range positions {
		dist := distances.Get(pos)
		if dist > max {
			max = dist
		}
	}
	return max
}

// Find the shortest broadcast path that moves all robots to shelters using A*.
func day10_part2(grid day10Grid) string {
	dirs := strings.Split("URDL", "")
	deltas := util.Adjacent4()
	starts := make([]util.Vec2, 0)
	goals := make([]util.Vec2, 0)
	obstacles := util.NewSet[util.Vec2]()
	for y := 0; y < grid.Height; y++ {
		for x := 0; x < grid.Width; x++ {
			pos := util.NewVec2(x, y)
			if grid.Grid.Get(pos) == "@" {
				starts = append(starts, pos)
			} else if grid.Grid.Get(pos) == "S" {
				goals = append(goals, pos)
			} else if grid.Grid.Get(pos) == "#" {
				obstacles.Add(pos)
			}
		}
	}

	// Build a map of the shortest distances between each reachable point and a goal
	distances := util.NewDefaultDict[util.Vec2](-1)
	for _, g := range goals {
		dists := util.NewDefaultDict[util.Vec2](-1)
		frontier := make([]util.Vec2, 0)
		frontier_next := make([]util.Vec2, 0)
		frontier_next = append(frontier_next, g)
		var steps = 0
		for len(frontier_next) > 0 {
			frontier = frontier_next
			frontier_next = make([]util.Vec2, 0)
			for i := range frontier {
				pos := frontier[i]
				if dists.ContainsKey(pos) && dists.Get(pos) <= steps {
					continue
				}
				dists.Insert(pos, steps)
				for d := range dirs {
					next_pos := pos.Add(deltas[d])
					if !obstacles.Contains(next_pos) {
						frontier_next = append(frontier_next, next_pos)
					}
				}
			}
			steps += 1
		}
		for _, pos := range dists.Keys() {
			distances.Insert(pos, dists.Get(pos))
		}
	}

	// A*, with the heuristic prioritizing states with the smallest maximum
	// path distance between any robot and the nearest shelter, with ties
	// settled by shortest overall broadcast path to reach the state.
	start_state := day10Part2State{Robots: starts, Path: "", FScore: 0 + day10_heuristic(starts, &distances)}
	temp_goal_state := day10Part2State{Robots: goals, Path: ""}
	start_key := start_state.Key()
	goal_key := temp_goal_state.Key()
	g_score := util.NewDefaultDict[string](-1)
	g_score.Insert(start_key, 0)

	open_set := &PriorityQueue{}
	heap.Init(open_set)
	heap.Push(open_set, &start_state)
	open_set_keys := util.NewSet[string]()
	open_set_keys.Add(start_key)

	for open_set.Len() > 0 {
		state := heap.Pop(open_set).(*day10Part2State)
		state_key := state.Key()
		open_set_keys.Remove(state_key)

		if state_key == goal_key {
			return state.Path
		}
		for d := range dirs {
			next_positions := make([]util.Vec2, 0)
			for i := range len(state.Robots) {
				next_pos := state.Robots[i].Add(deltas[d])
				if obstacles.Contains(next_pos) {
					next_pos = state.Robots[i]
				}
				next_positions = append(next_positions, next_pos)
			}
			neighbor_state := day10Part2State{Robots: next_positions, Path: state.Path + dirs[d]}
			neighbor_key := neighbor_state.Key()
			temp_g_score := len(state.Path) + 1
			if g_score.Get(neighbor_key) == g_score.DefaultVal || temp_g_score < g_score.Get(neighbor_key) {
				g_score.Insert(neighbor_key, temp_g_score)
				f_score := temp_g_score + day10_heuristic(neighbor_state.Robots, &distances)
				neighbor_state.FScore = f_score
				if !open_set_keys.Contains(neighbor_key) {
					heap.Push(open_set, &neighbor_state)
					open_set_keys.Add(neighbor_key)
				}
			}
		}
	}
	return ""
}

// Find the shortest paths for each robot to reach a shelter using Dijkstra's
// algorithm, and return the path strings for each robot
func day10_part1(grid day10Grid) []string {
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
	// Dijkstra
	results := make([]string, len(starts))
	for r := range starts {
		seen := util.NewDefaultDict[util.Vec2](0)
		frontier := make([]day10Part1State, 0)
		frontier_next := make([]day10Part1State, 0)
		frontier_next = append(frontier_next, day10Part1State{Pos: starts[r], Path: ""})
		for len(frontier_next) > 0 {
			if results[r] != "" {
				break
			}
			frontier = frontier_next
			frontier_next = make([]day10Part1State, 0)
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
					next_state := day10Part1State{next_pos, state.Path + dirs[d]}
					frontier_next = append(frontier_next, next_state)
				}
			}
		}
	}
	return results
}

func Day10(lines []string) {
	var part1 = 1
	var part2 = 1
	var sections = util.Sections(&lines)
	grids := make([]day10Grid, 0)
	for i := range sections {
		grid, width, height, err := util.ReadGridDict(&sections[i], ".")
		if err != nil {
			fmt.Printf("Unable to parse grid %d: %s\n", i, err)
			return
		}
		grids = append(grids, day10Grid{Grid: grid, Width: width, Height: height})
	}
	// Part 1
	for g := range grids {
		paths := day10_part1(grids[g])
		var path_sum = 0
		for p := range paths {
			path_sum += len(paths[p])
		}
		part1 *= path_sum
	}
	// Part 2
	for g := range grids {
		part2 *= len(day10_part2(grids[g]))
	}

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
