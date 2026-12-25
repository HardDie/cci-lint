package voidparams

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/result/processors"
)

func TestTestdata(t *testing.T) {
	a := New()
	assert.Equal(t, "void-params", a.Name)
	analysistest.Run(t, "testdata", a)
}

// fix returns the file after one run with --fix, and the issues before it.
func fix(t *testing.T, name, src string, opts ccsyntax.Options) (string, []result.Issue) {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New()).Run(t.Context(), &linter.Context{Files: []string{path}, Syntax: opts})
	require.NoError(t, err)

	fixer := processors.NewFixer(logutils.NewStderrLog(&bytes.Buffer{}, false))
	_, err = processors.Run(issues, processors.NewSortResults(), fixer)
	require.NoError(t, err)

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return string(data), issues
}

func TestFix(t *testing.T) {
	for src, want := range map[string]string{
		"int f();\r\nint g( ) { }\r\n":                     "int f(void);\r\nint g(void) { }\r\n",
		"struct A { A(); ~A() = default; int m()const; };": "struct A { A(void); ~A(void) = default; int m(void)const; };",
		"A::operator char *() { return 0; }":               "A::operator char *(void) { return 0; }",
		"int A::operator()() { return 0; }":                "int A::operator()(void) { return 0; }",
		"int f(\n);":                                       "int f(void);",
		"struct A { int (*f())(); };":                      "struct A { int (*f(void))(); };",
		"int f(/* none */);":                               "int f(/* none */);",
		// C code may read this file too.
		"#ifdef __cplusplus\n#endif\nint f();\n": "#ifdef __cplusplus\n#endif\nint f();\n",
	} {
		got, issues := fix(t, "a.cpp", src, ccsyntax.Options{})
		assert.Equal(t, want, got, "%q", src)
		assert.NotEmpty(t, issues, "%q", src)
	}

	// Calls with arguments are valid after "int f();" in C.
	const src = "int f();\nint g() { return f(1); }\n"

	got, issues := fix(t, "a.c", src, ccsyntax.Options{})
	assert.Equal(t, src, got)
	assert.Len(t, issues, 2)
}

func TestNotEmpty(t *testing.T) {
	macro, err := ccsyntax.ParseMacro("NOTHING_AT_ALL(...)")
	require.NoError(t, err)

	opts := ccsyntax.Options{Macros: ccsyntax.NewMacroTable(macro)}

	// The macro is not in the tree.
	for _, src := range []string{
		"int f(NOTHING_AT_ALL(int ==));",
		"int f(NOTHING_AT_ALL(int ==) /* a */);",
		"int f(\n#if A\nint a\n#endif\n);",
	} {
		_, issues := fix(t, "a.cpp", src, opts)
		assert.Empty(t, issues, "%q", src)
	}
}
