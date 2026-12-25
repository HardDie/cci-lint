package switchcases

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func TestDefaults(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
	assert.Equal(t, 3, issues[0].Pos.Column)
}

const both = `int f(int x) {
	switch (x) {
		int a;
	case 1:
		a = 1;
	case 2:
		a = 2;
		/* on purpose */
	case 3:
		a = 3;
		/* fall through */
	default:
		return a;
	}
}
`

func TestSettings(t *testing.T) {
	const comment = "fall through"

	assert.Equal(t, []int{3}, lines(t, both, config.SwitchCasesSettings{Declarations: true, Comment: comment}))
	assert.Equal(t, []int{6, 9}, lines(t, both, config.SwitchCasesSettings{FallThrough: true, Comment: comment}))
	assert.Equal(t, []int{6, 12}, lines(t, both, config.SwitchCasesSettings{FallThrough: true, Comment: "on purpose"}))
	assert.Empty(t, lines(t, both, config.SwitchCasesSettings{Comment: comment}))
}

func TestCRLF(t *testing.T) {
	crlf := strings.ReplaceAll(both, "\n", "\r\n")

	assert.Equal(t, []int{3, 6, 9}, lines(t, crlf, config.NewDefault().Linters.Settings.SwitchCases))
}

// Code that the parser reads only with the help that the runner gives it.
func TestParserHelp(t *testing.T) {
	for name, tt := range map[string]struct {
		body string
		want []int
	}{
		"range":                        {"case 1 ... 5:\ng(1);\ndefault: ;", []int{4}},
		"macro without a semicolon":    {"case 1:\ng(1);\nRETURN_IF(x)\ncase 2:\ng(2);\ncase 3: ;", []int{7}},
		"any name without a semicolon": {"case 1: {\nif (x) g(1);\nnext(x)\n}\ncase 2: ;", nil},
		"macro at the end of a block":  {"case 1: {\ng(1);\nBREAK\n}\ncase 2: ;", nil},
		"split by #if": {
			"case 1:\n#ifdef A\nif (x) {\n#else\nif (!x) {\n#endif\ng(1);\n}\ncase 2: ;", []int{10},
		},
		"branch that is left out": {
			"case 1:\n#ifdef A\nif (x) {\ng(1);\n}\n#else\nif (!x)\ng(1);\nelse\n#endif\n\ncase 2: ;", nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			src := "int f(int x) { switch (x) {\n" + tt.body + "\n} }\n"
			assert.Equal(t, tt.want, lines(t, src, config.NewDefault().Linters.Settings.SwitchCases))
		})
	}
}

func TestBadComment(t *testing.T) {
	path := write(t, both)
	l := ccanalysis.NewLinter(New(&config.SwitchCasesSettings{Declarations: true, FallThrough: true, Comment: "("}))

	issues, err := l.Run(t.Context(), &linter.Context{Files: []string{path}})
	require.ErrorContains(t, err, "comment: error parsing regexp")
	assert.Len(t, issues, 1, "the other check still works")

	_, err = l.Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err, "told once")
}

func write(t *testing.T, src string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	return path
}

func lines(t *testing.T, src string, settings config.SwitchCasesSettings) []int {
	t.Helper()

	issues, err := ccanalysis.NewLinter(New(&settings)).Run(t.Context(), &linter.Context{
		Files:  []string{write(t, src)},
		Syntax: ccsyntax.Options{SplitConditionals: true, GuessMacros: true},
	})
	require.NoError(t, err)

	var res []int
	for _, i := range issues {
		res = append(res, i.Pos.Line)
	}

	return res
}

func TestNoReturn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.c")
	src := "void f(int a) {\n\tswitch (a) {\n\tcase 1:\n\t\tdie(\"a\");\n\tcase 2:\n\t\tgo();\n\tcase 3:\n\t\tbreak;\n\t}\n}\n"
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	for want, a := range map[int]*ccanalysis.Analyzer{2: New(nil), 1: New(nil, "die")} {
		issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}})
		require.NoError(t, err)
		assert.Len(t, issues, want)
	}
}
