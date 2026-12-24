package linelength

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

func TestWidth(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		tabWidth int
		want     int
	}{
		{name: "ascii", line: "int x;", tabWidth: 1, want: 6},
		{name: "empty", line: "", tabWidth: 4, want: 0},
		{name: "tab width 1", line: "\tx", tabWidth: 1, want: 2},
		{name: "tab to stop", line: "\tx", tabWidth: 8, want: 9},
		{name: "tab after text", line: "ab\tx", tabWidth: 4, want: 5},
		{name: "two tabs", line: "\t\t", tabWidth: 4, want: 8},
		{name: "utf8 is one column per rune", line: "// привет", tabWidth: 1, want: 9},
		{name: "bad utf8 is one column per byte", line: "\xe9\xe9x", tabWidth: 1, want: 3},
		{name: "bad tab width", line: "\tx", tabWidth: 0, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Width([]byte(tt.line), tt.tabWidth))
		})
	}
}

func TestTestdata(t *testing.T) {
	analysistest.Run(t, "testdata", New(&config.LineLengthSettings{Max: 60, TabWidth: 4}))
}

func check(t *testing.T, a *ccanalysis.Analyzer, content string) []result.Issue {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	for i := range issues {
		issues[i].Pos.Filename = ""
	}

	return issues
}

func TestRun(t *testing.T) {
	content := "int a;\r\n" + // CRLF is not counted
		"int dddd;\r\n" + // 9
		"\tint bb;\n" + // tab to 4 + 7 = 11
		"int ccccccc;" // 12, no line break

	assert.Equal(t, []result.Issue{
		{FromLinter: "line-length", Text: "line is 11 characters long, max is 9", Pos: result.Position{Line: 3, Column: 1}},
		{FromLinter: "line-length", Text: "line is 12 characters long, max is 9", Pos: result.Position{Line: 4, Column: 1}},
	}, check(t, New(&config.LineLengthSettings{Max: 9, TabWidth: 4}), content))
}

func TestNew_Defaults(t *testing.T) {
	line := func(n int) string { return "\t" + string(make([]byte, n-1)) + "\n" }

	for _, settings := range []*config.LineLengthSettings{nil, {}} {
		a := New(settings)
		assert.Equal(t, "line-length", a.Name)

		issues := check(t, a, line(120)+line(121))
		require.Len(t, issues, 1)
		assert.Equal(t, "line is 121 characters long, max is 120", issues[0].Text)
		assert.Equal(t, 2, issues[0].Pos.Line)
	}
}
