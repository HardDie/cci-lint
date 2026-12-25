package yoda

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
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/result/processors"
)

func TestNever(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
	assert.Equal(t, 6, issues[0].Pos.Column)
}

func TestAlways(t *testing.T) {
	const src = `int f(int x, int *p) {
	return p == NULL && // want "^constant 'NULL' should be on the left of '=='$"
		x != -1 && // want "constant '-1' should be on the left of '!='"
		0 == x && RED != x && x == x && 0 == 1;
}
`

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.c"), []byte(src), 0o600))

	issues := analysistest.Run(t, dir, New(&config.YodaSettings{Style: config.YodaAlways}))
	assert.Equal(t, 14, issues[0].Pos.Column)
}

// fix returns the file after one run with --fix, and the issues before it.
func fix(t *testing.T, name, src, style string, opts ccsyntax.Options) (string, []result.Issue) {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	a := New(&config.YodaSettings{Style: style})
	issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}, Syntax: opts})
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
		"0 == x":                      "x == 0",
		"0==x":                        "x==0",
		"NULL != p->next[i]":          "p->next[i] != NULL",
		"0 /* a */ == // b\r\n\t*p":   "*p /* a */ == // b\r\n\t0",
		"0 \\\n\t== x":                "x \\\n\t== 0",
		"a && 0 == x + 1 || b":        "a && x + 1 == 0 || b",
		"0 == a < b":                  "a < b == 0",
		"-1 == (f(A | 1, b))":         "(f(A | 1, b)) == -1",
		"0 == (x & FLAG)":             "(x & FLAG) == 0",
		"'a' == (char)x":              "(char)x == 'a'",
		"0 == sizeof x":               "sizeof x == 0",
		"0 == x++":                    "x++ == 0",
		"0 == -x":                     "-x == 0",
		"0 == p->SIZE":                "p->SIZE == 0",
		"1 == a[0 == x]":              "a[0 == x] == 1", // the inner one is left for the next run
		"a &0 == b":                   "a &b == 0",
		"0 == x /* a */ && /* b */ y": "x == 0 /* a */ && /* b */ y",
	} {
		got, issues := fix(t, "a.c", "int v = "+src+";\n", config.YodaNever, ccsyntax.Options{})
		assert.Equal(t, "int v = "+want+";\n", got)
		assert.NotEmpty(t, issues)
	}

	got, _ := fix(t, "a.c", "int v = *p == 0;", config.YodaAlways, ccsyntax.Options{})
	assert.Equal(t, "int v = 0 == *p;", got)

	got, _ = fix(t, "a.c", "0 == x", config.YodaNever, ccsyntax.Options{})
	assert.Equal(t, "0 == x", got)
}

func TestNoFix(t *testing.T) {
	for _, src := range []string{
		"int v = 0 == a == b;",
		"int v = RED == x;",
		"int v = 0 == HAS(x);",
		"int v = 0 == low(x);",
		"int v = 0 == low(x)->a;",
		"int v = 0 == a + SIZE;",
		"int v = 0 == (struct s){ 1 };",
		"int f(void) { return-1 == x; }",
		"int v = a &0 == &b;",
		"int v = 0 == f(({\n#ifdef A\n\ta();\n#endif\n\tb; }));",
	} {
		got, issues := fix(t, "a.c", src, config.YodaNever, ccsyntax.Options{})
		assert.Equal(t, src, got)
		assert.NotEmpty(t, issues, "%q", src)
	}

	// The operand of == is another ==.
	const chain = "int v = a == b == 0;"

	got, issues := fix(t, "a.c", chain, config.YodaAlways, ccsyntax.Options{})
	assert.Equal(t, chain, got)
	assert.Len(t, issues, 1)

	const overloaded = "int v = 0 == x;"

	got, issues = fix(t, "a.cpp", overloaded, config.YodaNever, ccsyntax.Options{})
	assert.Equal(t, overloaded, got)
	assert.Len(t, issues, 1)
}

// What the parser left out may belong to an operand.
func TestNoFix_Unread(t *testing.T) {
	macro, err := ccsyntax.ParseMacro("__odd")
	require.NoError(t, err)

	opts := ccsyntax.Options{Macros: ccsyntax.NewMacroTable(macro), SplitConditionals: true}

	for _, src := range []string{
		"int v = 0 == __odd x y;",
		"int f(void) { if (0 == __odd x) { } }",
		"int f(void) { if (__odd 0 == x) { } }",
		"int f(void) { if (0 == x /* a */ __odd) { } }",
		"int f(void) { if (0 == x\n#ifdef A\n\t+ 1\n#endif\n\t) { } }",
		"int f(void) { if (0 ==\n#ifdef A\n\tx\n#else\n\ty\n#endif\n\t) { } }",
	} {
		got, _ := fix(t, "a.c", src, config.YodaNever, opts)
		assert.Equal(t, src, got)
	}
}
