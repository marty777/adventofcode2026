package days

import (
	"adventofcode2026/src/util"
	"fmt"
	"strings"
)

const DAY12_NOT_FOUND int = -2
const DAY12_UNREACHABLE int = -1

type day12NodeState struct {
	Pos util.Vec2
	Dir int
}

type day12MundaneState struct {
	Pos  util.Vec2
	Dist int
}

type day12RecursiveCacheKey struct {
	Depth    int
	Room     string
	StartDir int
	EndDir   int
}

type day12RecursiveState struct {
	Pos      util.Vec2
	StartDir int
	EndDir   int
	Dist     int
}

type day12Room struct {
	Name               string
	Dim                int
	Recursive          [][]string
	Mundane            [][]string
	MundanePathLengths [4][4]int
}

// Return the day12Room for the given sections of the input file
func day12_room(sections *[][]string, start_index int) day12Room {
	name := strings.Split((*sections)[start_index][0], "")[6]
	recursive := util.ReadGrid(&(*sections)[start_index+1])
	mundane := util.ReadGrid(&(*sections)[start_index+2])

	dim := len(mundane)
	opening_coords := [4]util.Vec2{
		{X: dim / 2, Y: 0},
		{X: dim - 1, Y: dim / 2},
		{X: dim / 2, Y: dim - 1},
		{X: 0, Y: dim / 2}}
	// Determine shortest paths between all openings on the mundane grid
	mundane_path_lengths := [4][4]int{
		{DAY12_NOT_FOUND, DAY12_NOT_FOUND, DAY12_NOT_FOUND, DAY12_NOT_FOUND},
		{DAY12_NOT_FOUND, DAY12_NOT_FOUND, DAY12_NOT_FOUND, DAY12_NOT_FOUND},
		{DAY12_NOT_FOUND, DAY12_NOT_FOUND, DAY12_NOT_FOUND, DAY12_NOT_FOUND},
		{DAY12_NOT_FOUND, DAY12_NOT_FOUND, DAY12_NOT_FOUND, DAY12_NOT_FOUND},
	}
	deltas := util.Adjacent4()
	for d1 := range 4 {
		for d2 := range 4 {
			if d1 == d2 {
				// path length of zero
				mundane_path_lengths[d1][d2] = 0
				continue
			}
			if mundane_path_lengths[d1][d2] != DAY12_NOT_FOUND {
				continue
			}
			// Use Dijkstra's algorithm to find the shortest distance between
			// entrances of the mundane room at directions d1 and d2, if
			// possible
			var path_length = DAY12_UNREACHABLE
			goal := opening_coords[d2]
			seen := make(map[util.Vec2]int)
			frontier := make([]day12MundaneState, 0)
			frontier_next := make([]day12MundaneState, 1)
			frontier_next[0] = day12MundaneState{Pos: opening_coords[d1], Dist: 0}
			for len(frontier_next) > 0 {
				if path_length > 0 {
					break
				}
				frontier = frontier_next
				frontier_next = make([]day12MundaneState, 0)
				for i := range frontier {
					node := frontier[i]
					seen_dist, found := seen[node.Pos]
					if found && seen_dist <= node.Dist {
						continue
					}
					seen[node.Pos] = node.Dist
					// Since all distances between positions are 1, the first
					// to reach the goal has the shortest distance
					if node.Pos == goal {
						path_length = node.Dist
						break
					}
					for d := range 4 {
						next_pos := node.Pos.Add(deltas[d])
						if next_pos.X < 0 || next_pos.X >= dim || next_pos.Y < 0 || next_pos.Y >= dim {
							continue
						}
						if mundane[next_pos.Y][next_pos.X] == "#" {
							continue
						}
						frontier_next = append(frontier_next, day12MundaneState{Pos: next_pos, Dist: node.Dist + 1})
					}
				}
			}
			mundane_path_lengths[d1][d2] = path_length
			mundane_path_lengths[d2][d1] = path_length
		}
	}
	return day12Room{Name: name, Dim: dim, Recursive: recursive, Mundane: mundane, MundanePathLengths: mundane_path_lengths}
}

// Recursively find the shortest path within the given room at this depth
// between the entrances in the start and end directions. Note that depth zero
// is the mundane version of the room
func day12_part1_recursion(depth int, room_name string, start_dir int, end_dir int, rooms *map[string]day12Room, cache *map[day12RecursiveCacheKey]int) int {

	deltas := util.Adjacent4()
	direction_opposites := [4]int{2, 3, 0, 1}
	// Return the cached distance if previously determined
	key := day12RecursiveCacheKey{Depth: depth, Room: room_name, StartDir: start_dir, EndDir: end_dir}
	cached_dist, found := (*cache)[key]
	if found {
		return cached_dist
	}
	// If at depth zero, find the distance from the previously computed
	// list of shortest paths in the room mundane map, add to the cache
	// and return
	if depth == 0 {
		dist := (*rooms)[room_name].MundanePathLengths[start_dir][end_dir]
		(*cache)[key] = dist
		return (*cache)[key]
	}
	// Otherwise, find the shortest path across the given room at this depth
	// between the start and end entrances in the given directions using
	// Dikstra's algorithm
	room := (*rooms)[room_name]
	var start_pos = util.NewVec2(0, 0)
	switch start_dir {
	case 0:
		start_pos.X = room.Dim / 2
		start_pos.Y = 0
	case 1:
		start_pos.X = room.Dim - 1
		start_pos.Y = room.Dim / 2
	case 2:
		start_pos.X = room.Dim / 2
		start_pos.Y = room.Dim - 1
	case 3:
		start_pos.X = 0
		start_pos.Y = room.Dim / 2
	}
	var end_pos = util.NewVec2(0, 0)
	switch end_dir {
	case 0:
		end_pos.X = room.Dim / 2
		end_pos.Y = 0
	case 1:
		end_pos.X = room.Dim - 1
		end_pos.Y = room.Dim / 2
	case 2:
		end_pos.X = room.Dim / 2
		end_pos.Y = room.Dim - 1
	case 3:
		end_pos.X = 0
		end_pos.Y = room.Dim / 2
	}
	start_deeper_room_name := room.Recursive[start_pos.Y][start_pos.X]
	seen := make(map[day12NodeState]int)
	frontier := make([]day12RecursiveState, 0)
	frontier_next := make([]day12RecursiveState, 0)
	// Start exploring the three non-start directions from the starting position
	for dir_offset := range 3 {
		start_dist := day12_part1_recursion(depth-1, start_deeper_room_name, start_dir, (start_dir+1+dir_offset)%4, rooms, cache)
		if start_dist != DAY12_NOT_FOUND && start_dist != DAY12_UNREACHABLE {
			frontier_next = append(frontier_next, day12RecursiveState{
				Pos:      start_pos,
				StartDir: start_dir,
				EndDir:   (start_dir + 1 + dir_offset) % 4,
				Dist:     start_dist})
		}
	}
	for len(frontier_next) > 0 {
		frontier = frontier_next
		frontier_next = make([]day12RecursiveState, 0)
		for i := range frontier {
			state := frontier[i]
			state_key := day12NodeState{Pos: state.Pos, Dir: state.EndDir}
			seen_dist, is_seen := seen[state_key]
			if is_seen && seen_dist <= state.Dist {
				continue
			}
			seen[state_key] = state.Dist
			next_start_dir := direction_opposites[state.EndDir]
			for next_end_dir := range deltas {
				if next_end_dir == next_start_dir {
					continue
				}
				next_pos := state.Pos.Add(deltas[state.EndDir])
				if !next_pos.InBounds(room.Dim, room.Dim) {
					continue
				}
				next_deeper_room_name := room.Recursive[next_pos.Y][next_pos.X]
				next_step_dist := day12_part1_recursion(depth-1, next_deeper_room_name, direction_opposites[state.EndDir], next_end_dir, rooms, cache)
				if next_step_dist == DAY12_UNREACHABLE || next_step_dist == DAY12_NOT_FOUND {
					continue
				}
				// Distance is + 1 to step to the next room
				next_dist := state.Dist + next_step_dist + 1
				frontier_next = append(frontier_next, day12RecursiveState{
					Pos:      next_pos,
					StartDir: direction_opposites[state.EndDir],
					EndDir:   next_end_dir,
					Dist:     next_dist})
			}
		}
	}
	var dist = DAY12_NOT_FOUND
	end_dist, end_seen := seen[day12NodeState{Pos: end_pos, Dir: end_dir}]
	if end_seen {
		dist = end_dist
	}
	(*cache)[key] = dist
	return (*cache)[key]
}

func Day12(lines []string) {
	// Parse the rooms and find shortest paths through the mundane grids
	// between all pair of entrances
	sections := util.Sections(&lines)
	rooms := make(map[string]day12Room)
	for i := 0; i < len(sections); i += 4 {
		room := day12_room(&sections, i)
		rooms[room.Name] = room
	}
	// Recursively traverse room "T" to depth 8 (+ 1 for the mundane layer)
	// going from direction East (3) to West (1).
	// Note that this is greatly simplified by the fact that no recursive room
	// has reachable exits anywhere other than the one middle border position
	// in each direction.
	recursive_distances_cache := make(map[day12RecursiveCacheKey]int)
	part1 := day12_part1_recursion(9, "T", 3, 1, &rooms, &recursive_distances_cache)
	fmt.Println("Part 1: ", part1)
}
