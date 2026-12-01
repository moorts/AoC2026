package main

import (
	"slices"
	"sort"
	"strconv"
	"strings"
)

func day1_part1(data string) (result int) {
	ids_str := strings.Split(strings.TrimRight(data, "\n"), "\n")
	ids := make([]int, len(ids_str))

	for i, id := range ids_str {
		int_id, _ := strconv.ParseInt(id, 10, 64)
		ids[i] = int(int_id)
	}
	freqs := make(map[int]int)

	for _, id := range ids {
		freqs[id] += 1
	}

	sort.SliceStable(ids, func(i, j int) bool {
		return freqs[ids[i]] > freqs[ids[j]]
	})

	unique := slices.Compact(ids)

	return unique[0] * unique[1] * unique[2]
}

func day1_part2(data string) (result int) {
	ids_str := strings.Split(strings.TrimRight(data, "\n"), "\n")
	ids := make([]int, len(ids_str))

	for i, id := range ids_str {
		int_id, _ := strconv.ParseInt(id, 10, 64)
		ids[i] = int(int_id)
	}
	freqs := make(map[int]int)

	for _, id := range ids {
		freqs[id] += 1
	}

	sort.SliceStable(ids, func(i, j int) bool {
		return freqs[ids[i]] < freqs[ids[j]]
	})

	unique := slices.Compact(ids)

	return unique[0] * unique[1] * unique[2]
}
