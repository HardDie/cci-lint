package cyclomatic

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
)

// With a limit of 0 each function is reported with its complexity.
func TestComplexity(t *testing.T) {
	analysistest.Run(t, "testdata", New(&config.ComplexitySettings{Max: 0}), "a.c", "b.cpp")
}

func TestDefaults(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil), "limit.c")

	require.Len(t, issues, 1)
	assert.Equal(t, Name, issues[0].FromLinter)
	assert.Equal(t, 5, issues[0].Pos.Column)
}
