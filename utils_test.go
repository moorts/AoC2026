package main

import (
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
	adj_array := map[int][]int{{{1, 4}, {2, 8}}, {{0, 4}, {4, 6}, {2,3}}, {{0, 8}, {3, 2}, {1,3}}, {{2, 2}, {4, 10}}, {{1, 6}, {3, 10}}}, src = 0 
}
