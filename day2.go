package main

import (
	"fmt"
	"strings"
)

// ids_str := strings.Split(strings.TrimRight(data, "\n"), "\n")

func day2_part1(data string) int {
	data = strings.TrimRight(data, "\n")
	// pattern := "roygbv"

	indices := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	current := 'r'
	result := 0

	for _, symbol := range data {
		a := indices[symbol]
		b := indices[current]
		if a > b {
			result += a - b
		} else {
			result += 6 - b + a
		}
		current = symbol
		fmt.Println(a, b, current)
	}
	return result
}

func day2_part2(data string) int {
	data = strings.TrimRight(data, "\n")
	freqs := map[rune]int{}

	for _, symbol := range data {
		freqs[symbol] += 1
	}

	indices := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	current := 'r'
	result := 0

	colors := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	fmt.Println(freqs)

	for range data {
		ideal := current
		idx := indices[ideal]
		for freqs[ideal] == 0 {
			idx = idx - 1
			if idx < 0 {
				idx += 6
			}
			ideal = colors[idx]
		}
		freqs[ideal] -= 1
		fmt.Println(ideal)
		a := indices[ideal]
		b := indices[current]
		if a > b {
			result += a - b
		} else {
			result += 6 - b + a
		}
		current = ideal
	}
	return result
}
