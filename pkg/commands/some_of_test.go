package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSomeOf(t *testing.T) {
	assert.Equal(t, "a, b", someOf([]string{"a", "b"}))
	assert.Equal(t, "a, b, c, d, e, f", someOf([]string{"a", "b", "c", "d", "e", "f"}))
	assert.Equal(t, "a, b, c, d, e and 2 more linters", someOf([]string{"a", "b", "c", "d", "e", "f", "g"}))
}
