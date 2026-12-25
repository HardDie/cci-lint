package ordering

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOrdering(t *testing.T) {
	assert.Empty(t, Keep(nil, 3))
	assert.Equal(t, []bool{true, true, true}, Keep([]int{0, 0, 2}, 3))

	// Moving the first item is less work than moving the others.
	ranks := []int{2, 0, 1, 1}
	keep := Keep(ranks, 3)
	assert.Equal(t, []bool{false, true, true, true}, keep)
	assert.Equal(t, 3, LastBelow(ranks, keep, 2))
	assert.Equal(t, -1, FirstAbove(ranks[:0], keep, 2))

	// Of two equal sets the one that ends first stays.
	ranks = []int{1, 0}
	keep = Keep(ranks, 2)
	assert.Equal(t, []bool{true, false}, keep)
	assert.Equal(t, 0, FirstAbove(ranks, keep, 0))
	assert.Equal(t, -1, LastBelow(ranks, keep, 0))
}
