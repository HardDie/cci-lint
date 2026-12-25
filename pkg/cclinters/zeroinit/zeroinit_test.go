package zeroinit

import (
	"fmt"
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

// both turns on all checks.
var both = config.ZeroInitSettings{Memset: true, Uninitialized: true}

func TestAll(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(&both))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
}

func TestNilSettings(t *testing.T) {
	assert.Equal(t, Name, New(nil).Name)
}

func TestSettings(t *testing.T) {
	const src = `void f(void)
{
	char a[4];%s
	int b[4];%s

	memset(a, 0, sizeof(a));%s
	b[0] = 1;
}
`

	const (
		array  = ` // want "array 'b' has no initializer"`
		memset = ` // want "initialize 'a' with"`
	)

	tests := map[string]struct {
		settings            config.ZeroInitSettings
		first, second, last string
	}{
		"off":           {},
		"memset":        {settings: config.ZeroInitSettings{Memset: true}, last: memset},
		"default":       {settings: config.NewDefault().Linters.Settings.ZeroInit, last: memset},
		"uninitialized": {settings: config.ZeroInitSettings{Uninitialized: true}, second: array},
		"both":          {settings: both, second: array, last: memset},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			text := fmt.Sprintf(src, tt.first, tt.second, tt.last)
			require.NoError(t, os.WriteFile(filepath.Join(dir, "a.c"), []byte(text), 0o600))
			analysistest.Run(t, dir, New(&tt.settings))
		})
	}
}

func TestPosition(t *testing.T) {
	dir := t.TempDir()
	src := "void f(void)\r\n{\r\n\tchar \\\r\n a[2], b[2]; // want \"'a'\"\r\n\tmemset(b, 0, \\\r\n\tsizeof(b)); // want:-1 \"'b'\"\r\n}\r\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.c"), []byte(src), 0o600))

	issues := analysistest.Run(t, dir, New(&both))
	require.Len(t, issues, 2)
}

// TestParserOptions checks code that the parser changes in real runs: it blanks unknown macros,
// and branches of #if that cut through a statement.
func TestParserOptions(t *testing.T) {
	tests := []struct {
		name, body string
		want       []string
	}{
		{"macro in front", "STATIC char a[2];\ng(a);", nil},
		{"macro for the initializer", "char a[2] ZEROED;\ng(a);", nil},
		{"macro with arguments", "ALIGN(16) char a[2];\ng(a);", []string{"3: array 'a' has no initializer"}},
		{
			"use in a branch that is left out",
			"char a[2];\n#ifdef A\nif (x) {\n#else\nif (g(a)) {\n#endif\ng(0);\n}\nmemset(a, 0, sizeof(a));",
			[]string{"3: array 'a' has no initializer"},
		},
		{
			"memset in a branch",
			"char a[2];\n#ifdef A\nmemset(a, 0, sizeof(a));\n#endif\ng(a);",
			[]string{"3: array 'a' has no initializer"},
		},
		{
			"both in a branch",
			"#ifdef A\nchar a[2];\nmemset(a, 0, sizeof(a));\n#endif",
			[]string{"5: initialize 'a' with {0} instead of memset"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "a.c")
			require.NoError(t, os.WriteFile(path, []byte("void f(int x)\n{\n"+tt.body+"\n}\n"), 0o600))

			issues, err := ccanalysis.NewLinter(New(&both)).Run(t.Context(), &linter.Context{
				Files:  []string{path},
				Syntax: ccsyntax.Options{SplitConditionals: true, GuessMacros: true},
			})
			require.NoError(t, err)

			var got []string
			for _, i := range issues {
				got = append(got, fmt.Sprintf("%d: %s", i.Pos.Line, i.Text))
			}

			assert.Equal(t, tt.want, got)
		})
	}
}
