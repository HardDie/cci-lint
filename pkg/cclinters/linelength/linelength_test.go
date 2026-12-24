package linelength

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		{name: "bad tab width", line: "\tx", tabWidth: 0, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Width([]byte(tt.line), tt.tabWidth))
		})
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.c")
	content := "int a;\r\n" + // CRLF is not counted
		"\tint bb;\n" + // tab to 4 + 7 = 11
		"int ccccccc;\n" // 12
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	l := New(&config.LineLengthSettings{Max: 10, TabWidth: 4})

	issues, err := l.Run(context.Background(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	assert.Equal(t, []result.Issue{
		{FromLinter: "line-length", Text: "line is 11 characters long, max is 10", Pos: result.Position{Filename: path, Line: 2, Column: 1}},
		{FromLinter: "line-length", Text: "line is 12 characters long, max is 10", Pos: result.Position{Filename: path, Line: 3, Column: 1}},
	}, issues)
}

func TestRun_MissingFile(t *testing.T) {
	_, err := New(nil).Run(context.Background(), &linter.Context{Files: []string{filepath.Join(t.TempDir(), "nope.c")}})
	require.ErrorContains(t, err, "can't read")
}

func TestRun_Canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := New(nil).Run(ctx, &linter.Context{Files: []string{"x.c"}})
	require.ErrorIs(t, err, context.Canceled)
}

func TestNew_Defaults(t *testing.T) {
	l := New(&config.LineLengthSettings{})
	assert.Equal(t, 120, l.max)
	assert.Equal(t, 1, l.tabWidth)
	assert.Equal(t, "line-length", l.Name())
}
