package main

import (
	"reflect"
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

func TestFrequencyTable(t *testing.T) {
	input := []int{1, 2, 3, 2, 1, 5, 7, 4, 3, 3, 1, 2, 3}

	expected := map[int]int{
		1: 3,
		2: 3,
		3: 4,
		4: 1,
		5: 1,
		7: 1,
	}

	actual := FrequencyTable(input)

	if !reflect.DeepEqual(expected, actual) {
		t.Errorf("Expected: %v, but got: %v", expected, actual)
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
	path3 := g.shortestPath(0, 0)

	expected_path1 := []int{0, 1, 2, 3}
	expected_path2 := []int{0, 1, 4}
	expected_path3 := []int{0}

	expected_cost1 := 9
	expected_cost2 := 10
	expected_cost3 := 0

	if !slices.Equal(expected_path1, path1.path) {
		t.Errorf("Expected: %v, but go: %v", expected_path1, path1.path)
	}

	if !slices.Equal(expected_path2, path2.path) {
		t.Errorf("Expected: %v, but go: %v", expected_path2, path2.path)
	}

	if !slices.Equal(expected_path3, path3.path) {
		t.Errorf("Expected: %v, but go: %v", expected_path3, path3.path)
	}

	if expected_cost1 != path1.cost {
		t.Errorf("Expected: %v, but go: %v", expected_cost1, path1.cost)
	}

	if expected_cost2 != path2.cost {
		t.Errorf("Expected: %v, but go: %v", expected_cost2, path2.cost)
	}

	if expected_cost3 != path3.cost {
		t.Errorf("Expected: %v, but go: %v", expected_cost3, path3.cost)
	}

}
