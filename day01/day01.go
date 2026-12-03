package day01

import (
	"slices"
	"strconv"
	"strings"
)

func IDsByCount(input string) []int {
	counts := map[int]int{}
	for _, f := range strings.Fields(input) {
		id, _ := strconv.Atoi(f)
		counts[id]++
	}

	ids := make([]int, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b int) int {
		return counts[b] - counts[a]
	})

	return ids
}

func Part1(input string) int {
	ids := IDsByCount(input)

	return ids[0] * ids[1] * ids[2]
}

func Part2(input string) int {
	ids := IDsByCount(input)
	n := len(ids)

	return ids[n-1] * ids[n-2] * ids[n-3]
}
