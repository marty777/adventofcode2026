package days

import (
	"adventofcode2026/src/util"
	"fmt"
	"strings"
)

// Given the graph of neighboring nodes, assign all nodes to a square grid and return it
func day6_build_grid(graph *map[int]util.Set[int]) (util.DefaultDict[util.Vec2, int], map[int]util.Vec2, int, int) {
	grid := util.NewDefaultDict[util.Vec2](0)
	grid_lookup := make(map[int]util.Vec2)
	deltas := util.Adjacent4()
	// 1. Pick a corner (having 2 neighbors) to assign to coord (0,0)
	var start = 0
	var start_neighbor = 0
	for k, v := range *graph {
		if v.Len() == 2 {
			start = k
			start_neighbor = (*graph)[k].Elements()[0]
			break
		}
	}
	grid.Insert(util.NewVec2(0, 0), start)
	grid_lookup[start] = util.NewVec2(0, 0)

	// 2. Assign one neighbor of the starting corner to coord (0,1)
	grid.Insert(util.NewVec2(0, 1), start_neighbor)
	grid_lookup[start_neighbor] = util.NewVec2(0, 1)

	// 3. Continuing from (0,1), find assignments to the remaining edge and
	// corner positions in the grid based on neighbors of the preceeding node.
	var edge_node = start_neighbor
	var edge_pos = util.NewVec2(0, 1)
	for {
		neighbor_nodes := (*graph)[edge_node]
		for _, n := range neighbor_nodes.Elements() {
			_, contains := grid_lookup[n]
			if contains {
				continue
			}
			if (*graph)[n].Len() < 4 {
				edge_node = n
				edge_pos = edge_pos.Add(util.NewVec2(0, 1))
				grid.Insert(edge_pos, edge_node)
				grid_lookup[edge_node] = edge_pos
				break
			}
		}
		// Next corner reached
		if (*graph)[edge_node].Len() == 2 {
			break
		}
	}
	for {
		neighbor_nodes := (*graph)[edge_node]
		for _, n := range neighbor_nodes.Elements() {
			_, contains := grid_lookup[n]
			if contains {
				continue
			}
			if (*graph)[n].Len() < 4 {
				edge_node = n
				edge_pos = edge_pos.Add(util.NewVec2(1, 0))
				grid.Insert(edge_pos, edge_node)
				grid_lookup[edge_node] = edge_pos
				break
			}
		}
		// Next corner reached
		if (*graph)[edge_node].Len() == 2 {
			break
		}
	}
	for {
		neighbor_nodes := (*graph)[edge_node]
		for _, n := range neighbor_nodes.Elements() {
			_, contains := grid_lookup[n]
			if contains {
				continue
			}
			if (*graph)[n].Len() < 4 {
				edge_node = n
				edge_pos = edge_pos.Add(util.NewVec2(0, -1))
				grid.Insert(edge_pos, edge_node)
				grid_lookup[edge_node] = edge_pos
				break
			}
		}
		// Next corner reached
		if (*graph)[edge_node].Len() == 2 {
			break
		}
	}
	for {
		var assigned = false
		neighbor_nodes := (*graph)[edge_node]
		for _, n := range neighbor_nodes.Elements() {
			_, contains := grid_lookup[n]
			if contains {
				continue
			}
			if (*graph)[n].Len() < 4 {
				edge_node = n
				edge_pos = edge_pos.Add(util.NewVec2(-1, 0))
				grid.Insert(edge_pos, edge_node)
				grid_lookup[edge_node] = edge_pos
				assigned = true
				break
			}
		}
		// All edge positions assigned
		if !assigned {
			break
		}
	}

	var max_x = 0
	var max_y = 0
	for _, v := range grid_lookup {
		if v.X > max_x {
			max_x = v.X
		}
		if v.Y > max_y {
			max_y = v.Y
		}
	}
	// 4. For the remaining positions on the interior of the grid, assign
	// them in raster order
	for y := 1; y < max_y; y++ {
		for x := 1; x < max_x; x++ {
			coord := util.NewVec2(x, y)
			// neighbors := make([]int, 0)
			candidates := util.NewSet[int]()
			var n_count = 0
			for _, d := range deltas {
				neighbor_pos := coord.Add(d)
				if grid.ContainsKey(neighbor_pos) {
					assigned_neighbor := grid.Get(neighbor_pos)
					// neighbors = append(neighbors, grid.Get(neighbor_pos))
					n_count += 1
					if candidates.Len() == 0 {
						candidates = (*graph)[assigned_neighbor]
					} else {
						temp := (*graph)[assigned_neighbor]
						candidates = candidates.Intersection(&temp)
					}
				}
			}
			for _, c := range candidates.Elements() {
				_, contains := grid_lookup[c]
				if contains {
					candidates.Remove(c)
				}
			}
			if candidates.Len() == 1 {
				grid.Insert(coord, candidates.Elements()[0])
				grid_lookup[candidates.Elements()[0]] = coord
			}
		}
	}

	return grid, grid_lookup, max_x, max_y
}

func Day6(lines []string) {
	var part1 = 0
	var part2 = ""

	// Parse the graph
	graph := make(map[int]util.Set[int])
	for i := range lines {
		split := strings.Split(lines[i], "-")
		vals := util.IntsFromStrings(&split)
		main_val := vals[0][0]
		for j := range vals[1] {
			other_val := vals[1][j]
			_, ok := graph[main_val]
			if !ok {
				graph[main_val] = util.NewSet[int]()
			}
			graph[main_val].Add(other_val)
			_, ok2 := graph[other_val]
			if !ok2 {
				graph[other_val] = util.NewSet[int]()
			}
			graph[other_val].Add(main_val)
		}
	}

	// Map the graph onto a square grid
	grid, grid_lookup, max_x, max_y := day6_build_grid(&graph)

	// Part 1
	part1 = grid.Get(util.NewVec2(max_x/2, max_y/2))

	// Part 2
	// Try all rotations and reflections of the grid to find a final
	// configuration and translation that maps the 1, 2 and 3 nodes to
	// the required positions
	one_pos_after_transform := util.NewVec2(47, 30)
	two_pos_after_transform := util.NewVec2(29, 59)
	three_pos_after_transform := util.NewVec2(56, 35)

	for reflect := range 2 {
		for rotate := range 4 {
			one_pos := grid_lookup[1]
			two_pos := grid_lookup[2]
			three_pos := grid_lookup[3]
			final_pos := grid_lookup[2026]
			for range reflect {
				one_pos = one_pos.Reflect()
				two_pos = two_pos.Reflect()
				three_pos = three_pos.Reflect()
				final_pos = final_pos.Reflect()
			}
			for range rotate {
				one_pos = one_pos.Rot()
				two_pos = two_pos.Rot()
				three_pos = three_pos.Rot()
				final_pos = final_pos.Rot()
			}
			offset := one_pos_after_transform.Sub(one_pos)
			if two_pos.Add(offset) == two_pos_after_transform && three_pos.Add(offset) == three_pos_after_transform {
				final_pos = final_pos.Add(offset)
				part2 = fmt.Sprintf("%d,%d", final_pos.X, final_pos.Y)
			}
		}
	}

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
