package conditionalcode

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
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

func TestDefaults(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
}

func check(t *testing.T, src string, s config.ConditionalCodeSettings) []result.Issue {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.c"), []byte(src), 0o600))

	return analysistest.Run(t, dir, New(&s))
}

func TestSettings(t *testing.T) {
	const (
		// The enum is in the function, and so is a block around another enum.
		before = "void f(void) {\nenum a {\n#if A "
		middle = "\nX,\n#endif\nY };\n#if B "
		inner  = "\nenum b {\n#if C "
		after  = "\nZ,\n#endif\nW };\n#endif\n}\n"
	)

	tests := []struct {
		name                string
		settings            config.ConditionalCodeSettings
		first, second, last string
	}{
		{"off", config.ConditionalCodeSettings{}, "", "", ""},
		{
			"functions", config.ConditionalCodeSettings{Functions: true},
			`// want "function 'f'"`, `// want "function 'f'"`, "",
		},
		{
			"enums", config.ConditionalCodeSettings{Enums: true},
			`// want "enum 'a'"`, "", `// want "enum 'b'"`,
		},
		{
			"both", config.ConditionalCodeSettings{Functions: true, Enums: true},
			`// want "enum 'a'"`, `// want "function 'f'"`, "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check(t, before+tt.first+middle+tt.second+inner+tt.last+after, tt.settings)
		})
	}
}

func TestPosition(t *testing.T) {
	src := strings.ReplaceAll("void f(void)\n{\n\t# if A // want \"#if in function 'f'\"\n\tg();\n\t# endif\n}\n", "\n", "\r\n")

	issues := check(t, src, config.ConditionalCodeSettings{Functions: true})
	require.Len(t, issues, 1)
	assert.Equal(t, 3, issues[0].Pos.Line)
	assert.Equal(t, 2, issues[0].Pos.Column)
}

// TestSplits checks blocks that cut through a statement, a list or a function. They are blanked
// before parsing, with an option that is on by default in the config but not in analysistest.
func TestSplits(t *testing.T) {
	tests := []struct {
		name, file, src string
		want            []string
	}{
		{
			"statement", "a.c", "void f(int a) {\n#ifdef A\nif (a) {\n#else\nif (!a) {\n#endif\ng(a);\n}\n}\n",
			[]string{"2: #ifdef in function 'f'"},
		},
		{
			"arguments", "a.c", "void f(int a) {\ng(a\n#ifdef A\n+ 1\n#endif\n);\n}\n",
			[]string{"3: #ifdef in function 'f'"},
		},
		{
			"initializer", "a.c", "void f(void) {\nint a[] = {\n#if 0\n1,\n#endif\n2 };\n}\n",
			[]string{"3: #if in function 'f'"},
		},
		{
			"enum with #else", "a.c", "enum e {\nA,\n#ifdef B\nB,\n#if C\nC,\n#endif\n#else\nD,\n#endif\nE\n#if F\n, F\n#endif\n};\n",
			[]string{"3: #ifdef in enum 'e'", "12: #if in enum 'e'"},
		},
		{
			"signature", "a.c", "#ifdef A\nvoid f(int a)\n#else\nvoid f(void)\n#endif\n{\n#if B\ng();\n#endif\n}\n",
			[]string{"7: #if in function 'f'"},
		},
		{
			"signature with the brace", "a.c", "#ifdef A\nvoid f(int a) {\n#else\nvoid f(void) {\n#endif\ng();\n}\n",
			nil,
		},
		{
			"closing brace", "a.c", "void f(void) {\ng(1);\n#ifdef A\n#if B\ng(2);\n#endif\n}\n#else\n}\n#endif\n",
			[]string{"4: #if in function 'f'"},
		},
		{
			"initializers of a constructor", "a.cpp", "S::S()\n: a(1)\n#ifdef B\n, b(2)\n#endif\n{\n#ifdef B\ng();\n#endif\n}\n",
			[]string{"7: #ifdef in function 'S::S'"},
		},
		{
			"initializers of a function try block", "a.cpp", "S::S() try\n: a(1)\n#ifdef B\n, b(2)\n#endif\n{\n#ifdef B\ng();\n#endif\n} catch (...) { }\n",
			[]string{"7: #ifdef in function 'S::S'"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tt.file)
			require.NoError(t, os.WriteFile(path, []byte(tt.src), 0o600))

			issues, err := ccanalysis.NewLinter(New(nil)).Run(t.Context(), &linter.Context{
				Files: []string{path}, Syntax: ccsyntax.Options{SplitConditionals: true},
			})
			require.NoError(t, err)

			var got []string
			for _, issue := range issues {
				got = append(got, fmt.Sprintf("%d: %s", issue.Pos.Line, issue.Text))
			}

			assert.Equal(t, tt.want, got)
		})
	}
}
