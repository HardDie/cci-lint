package pointerchecks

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
)

func TestTestdata(t *testing.T) {
	s := config.NewDefault().Linters.Settings.PointerChecks
	s.Parameters = true

	issues := analysistest.Run(t, "testdata", New(&s))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
}

func TestNilSettings(t *testing.T) {
	assert.Equal(t, Name, New(nil).Name)
}

// run checks src with the parser options of a real run.
func run(t *testing.T, src string, s config.PointerChecksSettings) []string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	var macros []ccsyntax.Macro

	for _, spec := range []string{"_In_", "_In_opt_", "_Out_writes_()"} {
		m, err := ccsyntax.ParseMacro(spec)
		require.NoError(t, err)

		macros = append(macros, m)
	}

	issues, err := ccanalysis.NewLinter(New(&s)).Run(t.Context(), &linter.Context{
		Files: []string{path}, Syntax: ccsyntax.Options{
			Macros: ccsyntax.NewMacroTable(macros...), SplitConditionals: true, GuessMacros: true,
		},
	})
	require.NoError(t, err)

	var got []string
	for _, issue := range issues {
		got = append(got, fmt.Sprintf("%d:%d: %s", issue.Pos.Line, issue.Pos.Column, issue.Text))
	}

	return got
}

func TestSettings(t *testing.T) {
	const (
		src       = "void f_raw(int *p) {\n*p = 1;\nchar *q = malloc(1), *r = get(1);\n*q = *r;\n}\n"
		parameter = "2:2: parameter 'p' is used without a check for NULL"
		malloc    = "4:2: result of 'malloc' in 'q' is used without a check for NULL"
		get       = "4:7: result of 'get' in 'r' is used without a check for NULL"
	)

	alloc := []string{"malloc"}

	tests := []struct {
		name     string
		settings config.PointerChecksSettings
		want     []string
	}{
		{"default", config.NewDefault().Linters.Settings.PointerChecks, []string{malloc}},
		{"off", config.PointerChecksSettings{Alloc: alloc}, nil},
		{"parameters", config.PointerChecksSettings{Parameters: true, Alloc: alloc}, []string{parameter}},
		{"results", config.PointerChecksSettings{Results: true, Alloc: alloc}, []string{malloc}},
		{"own function", config.PointerChecksSettings{Results: true, Alloc: []string{"get"}}, []string{get}},
		{"no functions", config.PointerChecksSettings{Results: true}, nil},
		{
			"ignored", config.PointerChecksSettings{
				Parameters: true, Results: true, Alloc: alloc, IgnoreFunctions: []string{"^x", "_raw$"},
			}, nil,
		},
		{
			"other ignored", config.PointerChecksSettings{
				Parameters: true, Results: true, Alloc: alloc, IgnoreFunctions: []string{"^raw"},
			}, []string{parameter, malloc},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, run(t, src, tt.settings))
			assert.Equal(t, tt.want, run(t, strings.ReplaceAll(src, "\n", "\r\n"), tt.settings))
		})
	}
}

func TestIgnoredNames(t *testing.T) {
	for pattern, want := range map[string]int{"^A::f$": 0, "^f$": 0, "^A$": 1} {
		path := filepath.Join(t.TempDir(), "a.cpp")
		require.NoError(t, os.WriteFile(path, []byte("int A::f(int *p) { return *p; }\n"), 0o600))

		s := config.PointerChecksSettings{Parameters: true, IgnoreFunctions: []string{pattern}}
		issues, err := ccanalysis.NewLinter(New(&s)).Run(t.Context(), &linter.Context{Files: []string{path}})
		require.NoError(t, err)
		assert.Len(t, issues, want, pattern)
	}
}

// TestUnparsed has code that the parser only understands after a part of it was left out.
func TestUnparsed(t *testing.T) {
	tests := []struct {
		name, src string
		want      []string
	}{
		{"macro without a semicolon", "int f(int *p) {\nCHECK_PTR(p)\nreturn *p;\n}\n", nil},
		{"other macro without a semicolon", "int f(int *p) {\nTRACE(p)\nreturn *p;\n}\n", []string{"3:9: parameter 'p'"}},
		{
			"annotations", "int f(_In_ int *p,\n_In_opt_ int *q,\n_Out_writes_(2) int *r) {\nreturn *p +\n*q +\n*r;\n}\n",
			[]string{"5:2: parameter 'q'"},
		},
		{
			"check cut by #if", "int f(int *p, int a) {\n#ifdef A\nif (p) {\n#else\nif (a) {\n#endif\nreturn *p;\n}\nreturn 0;\n}\n",
			nil,
		},
		{
			"use cut by #if", "int f(int *p, int a) {\n#ifdef A\nif (*p) {\n#else\nif (a) {\n#endif\nreturn *p;\n}\nreturn 0;\n}\n",
			[]string{"3:6: parameter 'p'"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(t, tt.src, config.PointerChecksSettings{Parameters: true})
			for i := range got {
				got[i] = strings.TrimSuffix(got[i], " is used without a check for NULL")
			}

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestInvalidRegex(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte("int a;\n"), 0o600))

	l := ccanalysis.NewLinter(New(&config.PointerChecksSettings{Parameters: true, IgnoreFunctions: []string{"("}}))

	_, err := l.Run(t.Context(), &linter.Context{Files: []string{path, path}})
	require.ErrorContains(t, err, "ignore-functions: ")
	assert.Equal(t, 1, strings.Count(err.Error(), "ignore-functions"))
}

// The result of malloc does not get out of a branch that ends the program.
func TestNoReturn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.c")
	src := "void f(int n, char *q) {\n\tchar *p;\n\tif (n) { p = q; } else { p = malloc(n); die(); }\n\t*p = 1;\n}\n"
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	for want, a := range map[int]*ccanalysis.Analyzer{1: New(nil), 0: New(nil, "die")} {
		issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}})
		require.NoError(t, err)
		assert.Len(t, issues, want)
	}
}
