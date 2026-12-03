package main

import (
	"fmt"
	"strings"
)

func day3_part1(data string) int {
	grid := strings.Split(strings.TrimRight(data, "\n"), "\n")
	n := len(grid)
	m := len(grid[0])

	fmt.Println(n == m)

	result := 0

	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if grid[i][j] != '#' {
				continue
			}
			for dx := 1; dx < n-i && dx < m-j; dx++ {
				if grid[i][j+dx] == '#' && grid[i+dx][j] == '#' && grid[i+dx][j+dx] == '#' {
					result += 1
				}
			}
		}
	}
	return result
}

func day3_part2(data string) int {
	grid := strings.Split(strings.TrimRight(data, "\n"), "\n")
	n := len(grid)
	m := len(grid[0])

	result := 0

	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if grid[i][j] != '#' {
				continue
			}
			for dx := 1; dx < n-i; dx++ {
				for dy := 0; dy < m-j; dy++ {
					if i-dy < 0 || i+dx-dy < 0 || j+dx+dy >= n {
						continue
					}
					if grid[i+dx][j+dy] == '#' && grid[i-dy][j+dx] == '#' && grid[i+dx-dy][j+dx+dy] == '#' {
						result += 1
					}
				}
			}
		}
	}
	return result
}

func day3(part int, data string) int {
	if part == 1 {
		return day3_part1(data)
	} else {
		return day3_part2(data)
	}
}
