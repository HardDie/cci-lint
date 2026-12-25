package filelength

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

func TestTestdata(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(&config.FileLengthSettings{Max: 5}))

	require.Len(t, issues, 1)
	assert.Equal(t, result.Position{Filename: "long.c", Line: 1, Column: 1}, issues[0].Pos)
}

func TestLines(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want int
	}{
		{name: "empty", src: "", want: 0},
		{name: "one blank line", src: "\n", want: 1},
		{name: "line break at the end", src: "int a;\nint b;\n", want: 2},
		{name: "no line break at the end", src: "int a;\nint b;", want: 2},
		{name: "blank lines at the end", src: "int a;\n\n\n", want: 3},
		{name: "CRLF", src: "int a;\r\nint b;\r\n", want: 2},
		{name: "CR alone", src: "int a;\rint b;\n", want: 1},
		{name: "continuation", src: "#define A \\\n\t1\n", want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, lines([]byte(tt.src)))
		})
	}
}

func TestNew_Defaults(t *testing.T) {
	for _, settings := range []*config.FileLengthSettings{nil, {}} {
		for n, want := range map[int]int{1000: 0, 1001: 1} {
			path := filepath.Join(t.TempDir(), "a.c")
			require.NoError(t, os.WriteFile(path, []byte(strings.Repeat("\n", n)), 0o600))

			issues, err := ccanalysis.NewLinter(New(settings)).Run(t.Context(), &linter.Context{Files: []string{path}})
			require.NoError(t, err)
			assert.Len(t, issues, want, "%d lines", n)
		}
	}
}
