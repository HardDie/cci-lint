package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/standards"
)

func TestRunStandards(t *testing.T) {
	out := filepath.Join(t.TempDir(), "standards-coverage.md")
	require.NoError(t, runStandards(out))

	data, err := os.ReadFile(out)
	require.NoError(t, err)

	for _, name := range standards.Names() {
		s, err := standards.Load(name)
		require.NoError(t, err)
		assert.Contains(t, string(data), "\n## "+s.Title+"\n")
	}
}

func TestRun(t *testing.T) {
	out := filepath.Join(t.TempDir(), "linters.md")
	require.NoError(t, run(out))

	data, err := os.ReadFile(out)
	require.NoError(t, err)

	assert.Contains(t, string(data), "| [clang-tidy](https://clang.llvm.org/extra/clang-tidy/) | ")
	assert.Regexp(t, `(?m)^\| \[line-length\]\(https://\S+\) \| .+ \| standard, fast \|  \|$`, string(data))
	assert.NotContains(t, string(data), "]()", "every linter needs a URL")
}
