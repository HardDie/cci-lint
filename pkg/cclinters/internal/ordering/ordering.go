// Package ordering finds the fewest items to move so that a list is in order.
//
// Items are given by their ranks, which start at 0. Those of the same rank may be in any order.
package ordering

import "slices"

// Keep marks the largest set of items that is in order; ranks are below n. Of equal sets it takes
// the one that ends first, so that the later items are the wrong ones.
func Keep(ranks []int, n int) []bool {
	var (
		size = make([]int, len(ranks)) // of the best set that ends with the item
		prev = make([]int, len(ranks))
		last = make([]int, n) // the end of the best set for each rank
		keep = make([]bool, len(ranks))
	)

	for r := range last {
		last[r] = -1
	}

	best := func(ends []int) int {
		res := -1

		for _, i := range ends {
			if i >= 0 && (res < 0 || size[i] > size[res] || size[i] == size[res] && i < res) {
				res = i
			}
		}

		return res
	}

	for i, rank := range ranks {
		prev[i], size[i] = best(last[:rank+1]), 1
		if prev[i] >= 0 {
			size[i] += size[prev[i]]
		}

		last[rank] = i
	}

	for i := best(last); i >= 0; i = prev[i] {
		keep[i] = true
	}

	return keep
}

// FirstAbove returns the first item that stays and belongs below rank, or -1.
func FirstAbove(ranks []int, keep []bool, rank int) int {
	for i, r := range ranks {
		if keep[i] && r > rank {
			return i
		}
	}

	return -1
}

// LastBelow returns the last item that stays and belongs above rank, or -1.
func LastBelow(ranks []int, keep []bool, rank int) int {
	for i, r := range slices.Backward(ranks) {
		if keep[i] && r < rank {
			return i
		}
	}

	return -1
}
