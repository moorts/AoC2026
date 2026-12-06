package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func day6_part1(data string) int {
	lines := strings.Split(strings.TrimRight(data, "\n"), "\n")

	adj_list := map[int][]int{}
	for _, line := range lines {
		parts := strings.Split(line, "-")
		src, _ := strconv.Atoi(parts[0])
		for _, id := range strings.Split(parts[1], ",") {
			dst, _ := strconv.Atoi(id)
			adj_list[src] = append(adj_list[src], dst)

			if !slices.Contains(adj_list[dst], src) {
				adj_list[dst] = append(adj_list[dst], src)
			}
		}
	}

	// id equidistant to all corners

	distances := map[int]int{}
	possible := map[int]bool{}

	for k, _ := range adj_list {
		distances[k] = -1
		possible[k] = true
	}

	g := &Graph[int]{
		neighbors: adj_list,
	}

	for src, v := range adj_list {
		if len(v) == 2 {
			dijkstra_result := g.shortestPaths(src)

			for dst, distance := range dijkstra_result.dist {
				if distances[dst] == -1 {
					distances[dst] = distance
				} else if distances[dst] != distance {
					possible[dst] = false
				}
			}
		}
	}

	for k, v := range possible {
		if v {
			return k
		}
	}

	return -1
}

type Point struct {
	y int
	x int
}

func day6_part2(data string) int {
	lines := strings.Split(strings.TrimRight(data, "\n"), "\n")

	adj_list := map[int][]int{}
	for _, line := range lines {
		parts := strings.Split(line, "-")
		src, _ := strconv.Atoi(parts[0])
		for _, id := range strings.Split(parts[1], ",") {
			dst, _ := strconv.Atoi(id)
			adj_list[src] = append(adj_list[src], dst)

			if !slices.Contains(adj_list[dst], src) {
				adj_list[dst] = append(adj_list[dst], src)
			}
		}
	}

	// id equidistant to all corners

	g := &Graph[int]{
		neighbors: adj_list,
	}
	// dijkstra_result := g.shortestPaths(src)

	ids := []int{1, 2, 3}

	test := false

	ys := []int{}
	xs := []int{}

	target := 2026

	if test {
		target = 7
	}

	if test {
		ys = []int{11, 10, 12}
		xs = []int{20, 22, 20}
	} else {
		ys = []int{47, 29, 56}
		xs = []int{30, 59, 35}
	}

	possible := map[Point]bool{}

	for i, light := range ids {
		y := ys[i]
		x := xs[i]

		dist := g.shortestPath(light, target).cost
		new_possible := map[Point]bool{}

		for dy := 0; dy <= dist; dy++ {
			dx := dist - dy

			p1 := Point{
				y: y + dy,
				x: x + dx,
			}
			p2 := Point{
				y: y + dy,
				x: x - dx,
			}
			p3 := Point{
				y: y - dy,
				x: x + dx,
			}

			p4 := Point{
				y: y - dy,
				x: x - dx,
			}

			if i == 0 {
				new_possible[p1] = true
				new_possible[p2] = true
				new_possible[p3] = true
				new_possible[p4] = true
			} else {
				new_possible[p1] = possible[p1]
				new_possible[p2] = possible[p2]
				new_possible[p3] = possible[p3]
				new_possible[p4] = possible[p4]
			}
		}
		possible = new_possible
	}

	for point, v := range possible {
		if v {
			fmt.Println(point.y, point.x)
		}
	}

	return -1
}

func day6(level int, data string) int {
	if level == 1 {
		return day6_part1(data)
	}
	return day6_part2(data)
}
