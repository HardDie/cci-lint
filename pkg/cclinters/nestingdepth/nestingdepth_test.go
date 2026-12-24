package nestingdepth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
)

func TestDepth(t *testing.T) {
	analysistest.Run(t, "testdata", New(&config.NestingDepthSettings{Max: 2}), "a.c", "b.cpp")
}

func TestDefaults(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil), "limit.c")

	require.Len(t, issues, 1)
	assert.Equal(t, Name, issues[0].FromLinter)
	assert.Equal(t, 8, issues[0].Pos.Column)
}
