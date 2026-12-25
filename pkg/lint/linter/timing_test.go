package linter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTiming(t *testing.T) {
	var none *Timing

	none.Add("a", time.Second)
	assert.Empty(t, none.All())

	timing := &Timing{}
	assert.Empty(t, timing.All())

	timing.Add("a", time.Second)
	timing.Add("a", time.Second)
	timing.Since("b", time.Now().Add(-time.Minute))

	all := timing.All()
	assert.Equal(t, 2*time.Second, all["a"])
	assert.GreaterOrEqual(t, all["b"], time.Minute)
}
