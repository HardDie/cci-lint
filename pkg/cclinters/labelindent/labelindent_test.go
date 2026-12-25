package labelindent

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/result/processors"
)

func TestTestdata(t *testing.T) {
	analysistest.Run(t, "testdata", New(&config.LabelIndentSettings{Spaces: 1}))
}

// fix returns the file after one run with --fix, and the issues before it.
func fix(t *testing.T, s *config.LabelIndentSettings, src string) (string, []result.Issue) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(s)).Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	fixer := processors.NewFixer(logutils.NewStderrLog(&bytes.Buffer{}, false))
	_, err = processors.Run(slices.Clone(issues), processors.NewSortResults(), fixer)
	require.NoError(t, err)

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return string(data), issues
}

func TestFix(t *testing.T) {
	const src = "void f(void)\r\n{\r\na:\r\n b:\r\n\t\tc: g();\r\n}\r\n"

	for spaces, want := range map[int]string{
		0: "void f(void)\r\n{\r\na:\r\nb:\r\nc: g();\r\n}\r\n",
		1: "void f(void)\r\n{\r\n a:\r\n b:\r\n c: g();\r\n}\r\n",
		4: "void f(void)\r\n{\r\n    a:\r\n    b:\r\n    c: g();\r\n}\r\n",
	} {
		s := &config.LabelIndentSettings{Spaces: spaces}
		got, issues := fix(t, s, src)
		assert.Equal(t, want, got)
		assert.NotEmpty(t, issues)

		_, issues = fix(t, s, got)
		assert.Empty(t, issues)
	}
}

func TestDefault(t *testing.T) {
	_, issues := fix(t, nil, "void f(void)\n{\na:\n b:\n\tg();\n}\n")

	require.Len(t, issues, 1)
	assert.Equal(t, "label 'b' has 1 space before it, want nothing", issues[0].Text)
	assert.Equal(t, 4, issues[0].Pos.Line)
	assert.Equal(t, 2, issues[0].Pos.Column)
}
