package todocomments

import (
	"fmt"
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
)

func TestTestdata(t *testing.T) {
	analysistest.Run(t, "testdata", New(nil))
}

func TestRun(t *testing.T) {
	long := strings.Repeat("é", 100)

	tests := []struct {
		name     string
		src      string
		keywords []string
		want     []string
	}{
		{name: "column in a line comment", src: "int a;\n  //  TODO: x\n", want: []string{"2:7 TODO: x"}},
		{name: "column in a block", src: "\t/* a\r\n\t * TODO: x\r\n\tFIXME */", want: []string{"2:5 TODO: x", "3:2 FIXME"}},
		{name: "after a doxygen mark", src: "/// \\todo x\n", want: []string{"1:6 todo x"}},
		{name: "one issue per line", src: "// TODO FIXME TODO\n", want: []string{"1:4 TODO FIXME TODO"}},
		{name: "continued line comment", src: "// TODO: a \\\nFIXME: b\n", want: []string{"1:4 TODO: a", "2:1 FIXME: b"}},
		{name: "unterminated", src: "/* TODO: x", want: []string{"1:4 TODO: x"}},
		{name: "long", src: "// TODO " + long, want: []string{"1:4 TODO " + long[:2*75] + "..."}},
		{name: "not utf-8", src: "// TODO caf\xe9 x", want: []string{"1:4 TODO caf? x"}},
		{name: "not utf-8 after the keyword", src: "// TODO\xe9", want: []string{"1:4 TODO?"}},
		{name: "letter after the keyword", src: "// TODOé", want: nil},
		{name: "empty comments", src: "//\n/**/\n/***/\n// @\n", want: nil},
		{name: "own keywords", src: "// HACK: a\n// TODO: b\n// @bug c\n// NB! d\n", keywords: []string{"HACK", "@bug", " ", "NB!"}, want: []string{"1:4 HACK: a", "3:5 bug c", "4:4 NB! d"}},
		{name: "lower case keyword", src: "// hack a\n// HACK a\n// HACK: a\n", keywords: []string{"hack"}, want: []string{"1:4 hack a", "3:4 HACK: a"}},
		{name: "no keywords", src: "// TODO: b\n", keywords: []string{}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "a.c")
			require.NoError(t, os.WriteFile(path, []byte(tt.src), 0o600))

			a := New(nil)
			if tt.keywords != nil {
				a = New(&config.TodoCommentsSettings{Keywords: tt.keywords})
			}

			issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}})
			require.NoError(t, err)

			var got []string
			for _, i := range issues {
				got = append(got, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, i.Text))
			}

			assert.Equal(t, tt.want, got)
		})
	}
}
