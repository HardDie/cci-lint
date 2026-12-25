package macrostyle

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
)

func TestParentheses(t *testing.T) {
	analysistest.Run(t, filepath.Join("testdata", "parentheses"), New(&config.MacroStyleSettings{Parentheses: true}))
}

func TestArguments(t *testing.T) {
	analysistest.Run(t, filepath.Join("testdata", "arguments"), New(&config.MacroStyleSettings{Arguments: true}))
}

func TestUnknownNames(t *testing.T) {
	analysistest.Run(t, filepath.Join("testdata", "names"), New(&config.MacroStyleSettings{UnknownNames: true}))
}

func TestConstants(t *testing.T) {
	analysistest.Run(t, filepath.Join("testdata", "constants"), New(&config.MacroStyleSettings{Constants: true}))
}

func TestFunctions(t *testing.T) {
	analysistest.Run(t, filepath.Join("testdata", "functions"),
		New(&config.MacroStyleSettings{Functions: true, IgnoreFunctions: []string{"^IGNORED_"}}))
}

func TestBadRegex(t *testing.T) {
	a := New(&config.MacroStyleSettings{IgnoreFunctions: []string{"("}})
	pass := &ccanalysis.Pass{}

	require.ErrorContains(t, a.Run(pass), "ignore-functions: ")
	require.NoError(t, a.Run(pass), "the error is returned once")
}

// Each setting reports only what it is for, and all of them are off by default.
func TestIndependent(t *testing.T) {
	const src = "#define TEN 10\n#define MAX(a, b) ((a) > (b) ? a : b + n)\nint x = MAX(i++, 1);\n"

	tests := []struct {
		settings *config.MacroStyleSettings
		want     []string
	}{
		{nil, nil},
		{&config.MacroStyleSettings{Parentheses: true}, []string{"parameter 'b' of macro 'MAX' needs parentheses"}},
		{&config.MacroStyleSettings{Arguments: true}, []string{"argument of macro 'MAX' has a side effect: 'i++'"}},
		{&config.MacroStyleSettings{UnknownNames: true}, []string{"macro 'MAX' uses 'n', which is neither a parameter nor known in this file"}},
		{&config.MacroStyleSettings{Constants: true}, []string{"macro 'TEN' is a constant, use an enum or const"}},
		{&config.MacroStyleSettings{IgnoreFunctions: []string{"A"}}, nil},
	}
	for _, tt := range tests {
		var got []string
		for _, issue := range lint(t, tt.settings, src) {
			got = append(got, issue.Text)
		}

		assert.Equal(t, tt.want, got)
	}
}

func TestCRLF(t *testing.T) {
	all := &config.MacroStyleSettings{Parentheses: true, Arguments: true, UnknownNames: true, Constants: true}
	issues := lint(t, all, "#define A(x) (x\\\r\n + n\\\r\n)\r\n#define B \"b\"\r\n#define C(x)\r\nint y = C(i\\\r\n = 1);\r\n")

	require.Len(t, issues, 4)
	assert.Equal(t, "parameter 'x' of macro 'A' needs parentheses", issues[0].Text)
	assert.Equal(t, "argument of macro 'C' has a side effect: 'i = 1'", issues[1].Text)
	assert.Equal(t, "macro 'A' uses 'n', which is neither a parameter nor known in this file", issues[2].Text)
	assert.Equal(t, "macro 'B' is a constant, use an enum or const", issues[3].Text)
}
