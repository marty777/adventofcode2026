package days

import (
	"adventofcode2026/src/util"
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func Day1(lines []string) {
	// Parse the input
	ints := util.IntsFromStrings(&lines)
	// Count instances of each number in the list
	var histogram = util.NewDefaultDict[int](0)
	for i := range ints {
		histogram.Insert(ints[i][0], histogram.Get(ints[i][0])+1)
	}
	// Sort the numbers in the list by frequency of occurence
	sorted := slices.SortedFunc(maps.Keys(histogram.Dict), func(a, b int) int {
		return cmp.Compare(histogram.Dict[a], histogram.Dict[b])
	})
	num_keys := histogram.Len()
	part1 := sorted[num_keys-1] * sorted[num_keys-2] * sorted[num_keys-3]
	part2 := sorted[0] * sorted[1] * sorted[2]

	fmt.Println("Part 1: ", part1)
	fmt.Println("Part 2: ", part2)
}
