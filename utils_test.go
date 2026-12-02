package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestFmapAddOne(t *testing.T) {
	addOne := func(x int) int {
		return x + 1
	}

	list1 := []int{1, 2, 3, 4, 5}
	expected1 := []int{2, 3, 4, 5, 6}
	actual1 := fmap(list1, addOne)

	if !slices.Equal(actual1, expected1) {
		t.Errorf("Expected: %v, but got: %v", expected1, actual1)
	}
}

func TestSumInt(t *testing.T) {
	list := []int{1, 2, 3, 4, 5, -1, -2, 4}
	expected := 16
	actual := sum(list)

	if expected != actual {
		t.Errorf("Expected: %v, but go: %v", expected, actual)
	}
}

func TestSumString(t *testing.T) {
	list := []string{"hello", " ", "there"}
	expected := "hello there"
	actual := sum(list)

	if expected != actual {
		t.Errorf("Expected: %v, but go: %v", expected, actual)
	}
}

func TestDijkstra(t *testing.T) {
	nodes := []int{0, 1, 2, 3, 4}

	adj_array := map[int][]int{
		0: []int{1, 2},
		1: []int{0, 4, 2},
		2: []int{0, 3, 1},
		3: []int{2, 4},
		4: []int{1, 3},
	}

	weights := map[int][]int{
		0: []int{4, 8},
		1: []int{4, 6, 3},
		2: []int{8, 2, 3},
		3: []int{2, 10},
		4: []int{6, 10},
	}

	g := &Graph[int]{
		nodes:        nodes,
		neighbors:    adj_array,
		edge_weights: weights,
	}

	path1 := g.shortestPath(0, 3)
	path2 := g.shortestPath(0, 4)

	fmt.Println(path1)
	fmt.Println(path2)
}
