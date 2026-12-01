package main

import (
	"container/heap"
	"fmt"
)

type Summable interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~string
}

func debug[T any](value T) {
	fmt.Printf("%q\n", value)
}

func fmap[IN any, OUT any](slice []IN, f func(IN) OUT) (result []OUT) {
	n := len(slice)
	result = make([]OUT, n, n)
	for i, element := range slice {
		result[i] = f(element)
	}
	return
}

func sum[IN Summable](slice []IN) (result IN) {
	for _, element := range slice {
		result += element
	}
	return
}

func reduce[IN any, OUT any](slice []IN, initial OUT, f func(OUT, IN) OUT) OUT {
	acc := initial
	for _, element := range slice {
		acc = f(acc, element)
	}
	return acc
}

type Graph[T comparable] struct {
	nodes        []T
	node_weights map[T]int
	neighbors    map[T][]T
	edge_weights map[T][]int
}

func (g *Graph[T]) shortestPath(source T, destination T) []T {
	pq := make(PriorityQueue[T], 1)
	pq[0] = &Item[T]{
		value:    source,
		priority: 0,
		index:    0,
	}
	heap.Init(&pq)
	prev := map[T]T{}
	dist := map[T]int{}
	dist[source] = 0

	for pq.Len() > 0 {
		current := pq.Pop().(*Item[T])
		if current.value == destination {
			break
		}
		for i, node := range g.neighbors[current.value] {
			edge_weight := g.edge_weights[current.value][i]

			new_distance := dist[current.value] + edge_weight
			old_distance, ok := dist[node]
			if !ok || new_distance < old_distance {
				dist[node] = new_distance
				prev[node] = current.value

				new_item := &Item[T]{
					value:    node,
					priority: new_distance,
				}
				heap.Push(&pq, new_item)
			}
		}
	}

	// Backtrack to find shortest path
	path := []T{}

	predecessor, ok := prev[destination]

	for ok && predecessor != source {
		predecessor, ok = prev[destination]
		path = append(path, predecessor)
	}

	return path
}
