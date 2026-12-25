package conditioncomplexity

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
)

func TestDefaults(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
}

func TestMax(t *testing.T) {
	checkFile(t, 1, "int x = a && b;\nint y = a && b || c; // want \"has 2 logical operators, max is 1\"\n")
	checkFile(t, 2, "int x = a && b;\nint y = a && b || c;\n")
}

func TestPosition(t *testing.T) {
	for src, column := range map[string]int{
		"int x = a && b || c; // want `has 2`\n":                       9,
		"int f() { if (a && b || c) {} } // want `has 2`\n":            15,
		"int f() { return ((/* */ a && b || c)); } // want `has 2`\n":  26,
		"int f() { return (a && b) || c; } // want `has 2`\n":          18,
		"int f() { return x == (a && b || c) + 1; } // want `has 2`\n": 18,
	} {
		assert.Equal(t, column, checkFile(t, 1, src), src)
	}
}

// Code that the parser does not understand is not reported, and neither is a part of it.
func TestProblem(t *testing.T) {
	checkFile(t, 1, "int f() { if (a && b && c && d @ @ ) {} }\n")
}

func TestLineEndings(t *testing.T) {
	assert.Equal(t, 9, checkFile(t, 1, "int x = a &&\\\r\n\tb || c; // want:-1 `has 2`\r\n"))
}

// checkFile returns the column of the first issue, or 0.
func checkFile(t *testing.T, highest int, src string) int {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.c"), []byte(src), 0o600))

	issues := analysistest.Run(t, dir, New(&config.ConditionComplexitySettings{Max: highest}))
	if len(issues) == 0 {
		return 0
	}

	return issues[0].Pos.Column
}
