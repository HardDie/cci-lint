package commentedcode

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func TestTestdata(t *testing.T) {
	a := New(nil)
	assert.Equal(t, Name, a.Name)
	analysistest.Run(t, "testdata", a, "body.c", "body.cpp")
	analysistest.Run(t, "testdata", New(&config.CommentedCodeSettings{WholeFile: true}), "whole.cpp")
}

// positions returns the line and column of each issue in src.
func positions(t *testing.T, src string, opts ccsyntax.Options) [][2]int {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(nil)).Run(t.Context(), &linter.Context{Files: []string{path}, Syntax: opts})
	require.NoError(t, err)

	var res [][2]int
	for _, i := range issues {
		res = append(res, [2]int{i.Pos.Line, i.Pos.Column})
	}

	return res
}

func TestPosition(t *testing.T) {
	for src, want := range map[string][][2]int{
		"\t// text\n\t//  g(1);\n":             {{3, 6}},
		"\t// text\r\n\t//  g(1);\r\n":         {{3, 6}},
		"\tg(2); // g(1);\n":                   {{2, 8}},
		"/* text\r\n * more\r\n */ /* g(1);*/": {{4, 5}},
		"/*\r\n * g(1);\r\n * g(2);\r\n */":    {{3, 4}},
		"// g(1); \\\n g(2);\n":                {{2, 1}},
		"/* g(1);\n":                           nil,
		"// g(1);\n\n// g(2);\n":               {{2, 1}, {4, 1}},
		"g(3); // g(1);\n// g(2);\n":           {{2, 7}, {3, 1}},
	} {
		assert.Equal(t, want, positions(t, "void f(void) {\n"+src+"\n}\n", ccsyntax.Options{}), "%q", src)
	}
}

// A comment is found in each branch of a conditional, also if the branch is not parsed.
func TestSplits(t *testing.T) {
	const src = `void f(int a)
{
#ifdef X
	if (a) {
		// g(1);
#else
	if (!a) {
		// g(2);
#endif
		g(3);
	}
}
`

	got := positions(t, src, ccsyntax.Options{SplitConditionals: true, GuessMacros: true})
	assert.Equal(t, [][2]int{{5, 3}, {8, 3}}, got)
}
