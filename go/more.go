package rules

import (
	"maps"
	"slices"
)

// Names returns the keys in order.
func Names(ages map[string]int) []string { return slices.Sorted(maps.Keys(ages)) }

// Span returns the smallest and the largest of three.
func Span(a, b, c int) (int, int) { return min(a, b, c), max(a, b, c) }

// Squares returns the first n squares.
func Squares(n int) []int {
	squares := make([]int, 0, n)
	for i := range n {
		squares = append(squares, i*i)
	}
	return squares
}
