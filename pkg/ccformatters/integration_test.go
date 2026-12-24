//go:build integration

package ccformatters

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccformatters/clangformat"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result/processors"
	"github.com/HardDie/cci-lint/pkg/toolrun"
	"github.com/HardDie/cci-lint/pkg/tools"
	"github.com/HardDie/cci-lint/pkg/tools/tooltest"
)

// "run --fix" must write the same as "fmt". CCI_LINT_CORPUS may name a directory with more sources.
func TestIntegration_FixIsFormat(t *testing.T) {
	const tool = "clang-format"

	root := os.Getenv("CCI_LINT_CORPUS")
	if root == "" {
		root = filepath.Join("..", "cclinters")
	}

	dir := t.TempDir()
	lc := &linter.Context{
		BaseDir: dir, Pool: toolrun.NewPool(0),
		Tools: map[string]tools.Program{tool: tooltest.Program(t, tool)},
	}

	require.NoError(t, filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if ext := filepath.Ext(path); err != nil || d.IsDir() || ext != ".c" && ext != ".cpp" && ext != ".h" && ext != ".hpp" {
			return err
		}

		rel, err := filepath.Rel(root, path)
		require.NoError(t, err)

		src, err := os.ReadFile(path)
		require.NoError(t, err)

		file := filepath.Join(dir, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o750))
		require.NoError(t, os.WriteFile(file, src, 0o600))

		lc.Files = append(lc.Files, file)

		return nil
	}))

	style := "{BasedOnStyle: LLVM, IndentWidth: 3, ColumnLimit: 60, InsertBraces: true, SortIncludes: CaseInsensitive}"
	formatters := []Formatter{clangformat.New(&config.ClangFormatSettings{Style: style, FallbackStyle: "none"})}

	changes, err := Format(t.Context(), lc, formatters)
	require.NoError(t, err)
	require.NotEmpty(t, changes)

	issues, err := LinterConfigs(formatters)[0].Linter.Run(t.Context(), lc)
	require.NoError(t, err)

	left, err := processors.NewFixer(logutils.NewStderrLog(&bytes.Buffer{}, false)).Process(issues)
	require.NoError(t, err)
	assert.Empty(t, left)

	for _, c := range changes {
		got, err := os.ReadFile(c.File)
		require.NoError(t, err)
		assert.True(t, bytes.Equal(c.New, got), c.File)
	}

	t.Logf("%d issues in %d files", len(issues), len(changes))
}
