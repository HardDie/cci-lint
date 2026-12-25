package recursivesuffix

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
)

func TestFiles(t *testing.T) {
	analysistest.Run(t, "testdata", New(nil), "a.c", "functions.cpp", "classes.cpp")
}

func TestSuffix(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(&config.RecursiveSuffixSettings{Suffix: "Recursive"}), "suffix.c")

	require.Len(t, issues, 1)
	assert.Equal(t, Name, issues[0].FromLinter)
	assert.Equal(t, 6, issues[0].Pos.Column)
}
