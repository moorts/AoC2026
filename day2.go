package main

import (
	"slices"
	"strings"
)

func day2_part1(data string) int {
	data = strings.TrimRight(data, "\n")
	colors := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	current := 'r'
	result := 0

	for _, symbol := range data {
		a := slices.Index(colors, symbol)
		b := slices.Index(colors, current)
		diff := a - b
		if diff <= 0 {
			diff += 6
		}
		result += diff
		current = symbol
	}
	return result
}

func day2_part2(data string) int {
	data = strings.TrimRight(data, "\n")
	freqs := map[rune]int{}

	for _, symbol := range data {
		freqs[symbol] += 1
	}

	current := 'r'
	result := 0

	colors := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	for range data {
		ideal := current
		idx := slices.Index(colors, ideal)
		for freqs[ideal] == 0 {
			idx = idx - 1
			if idx < 0 {
				idx += 6
			}
			ideal = colors[idx]
		}
		freqs[ideal] -= 1
		a := slices.Index(colors, ideal)
		b := slices.Index(colors, current)
		diff := a - b
		if diff <= 0 {
			diff += 6
		}
		result += diff
		current = ideal
	}
	return result
}

func day2(part int, data string) int {
	if part == 1 {
		return day2_part1(data)
	} else {
		return day2_part2(data)
	}
}
