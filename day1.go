package main

import (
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

	keys := make([]int, 0, len(freqs))

	for _, id := range ids {
		freqs[id] += 1
	}

	for key := range freqs {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return freqs[keys[i]] > freqs[keys[j]]
	})

	return keys[0] * keys[1] * keys[2]
}

func day1_part2(data string) (result int) {
	ids_str := strings.Split(strings.TrimRight(data, "\n"), "\n")
	ids := make([]int, len(ids_str))

	for i, id := range ids_str {
		int_id, _ := strconv.ParseInt(id, 10, 64)
		ids[i] = int(int_id)
	}
	freqs := make(map[int]int)

	keys := make([]int, 0, len(freqs))

	for _, id := range ids {
		freqs[id] += 1
	}

	for key := range freqs {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return freqs[keys[i]] < freqs[keys[j]]
	})

	return keys[0] * keys[1] * keys[2]
}
