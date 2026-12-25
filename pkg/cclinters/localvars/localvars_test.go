package localvars

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

func TestMax(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(&config.LocalVarsSettings{Max: 2}))

	for _, i := range issues {
		assert.Equal(t, Name, i.FromLinter)
	}

	require.NotEmpty(t, issues)
	assert.Equal(t, 5, issues[0].Pos.Column)
}

func TestVariables(t *testing.T) {
	for body, want := range map[string]int{
		"": 0,
		"int a, *b, c[3] = {0}, (*d)(void), *(*e)[2];":              5,
		"int g(int), *h(void); struct s *i(struct s *);":            0,
		"static int s; static const char *const names[] = {0};":     2,
		"extern int e; extern int t[];":                             0,
		"typedef int T; struct S { int a, b; }; enum { A, B };":     0,
		"struct S { int a, b; } s, *p;":                             2,
		"for (int i = 0, j = 1; i < j; i++) { int k; }":             3,
		"for (i = 0; i < 3; i++) if (i) { int k; } else { int l; }": 2,
		"switch (p) { case 1: { int a; } default: ; }":              1,
		"\n#if A\n int a;\n#elif B\n int a, b;\n#endif\n":           3,
		"a = b * c; f(a * b); T *t = 0;":                            1,
		"int a = sizeof(int[3]), b = ((struct S){ .c = 1 }).c;":     2,
	} {
		for _, lang := range []ccsyntax.Language{ccsyntax.C, ccsyntax.CPP} {
			assert.Equal(t, want, count(t, lang, body), "%v: %s", lang, body)
		}
	}

	assert.Equal(t, 1, count(t, ccsyntax.C, "int a = ({ int g(T); 1; });"))

	for body, want := range map[string]int{
		"T a(1), b{2}, c = T(3), d;":                      4,
		"T a(x), b(x, N::y);":                             2,
		"T a(); T b(int); T c(U x); T d(U *);":            0,
		"auto [a, b] = f(); const auto &[c, d] = g();":    4,
		"int &a = b; T &&c = d(); int A::*m;":             3,
		"for (auto x : v) { } for (auto &[k, w] : m) ;":   3,
		"for (int i = 0; auto x : v) ;":                   2,
		"if (int a = b) ; while (T *c = d) ;":             2,
		"if (int a = 1; a) ; switch (int b = 1; b) { }":   2,
		"auto l = [e = 1, &p](int q) { int in; };":        2,
		"try { int a; } catch (const E &e) { int b; }":    2,
		"using I = int; using namespace std;":             0,
		"static thread_local int a; constexpr int b = 1;": 2,
	} {
		assert.Equal(t, want, count(t, ccsyntax.CPP, body), body)
	}
}

func TestDefault(t *testing.T) {
	assert.Equal(t, 10, config.NewDefault().Linters.Settings.LocalVars.Max)
	assert.Equal(t, 11, count(t, ccsyntax.C, strings.Repeat("int a;", 11)))
	assert.Empty(t, analysistest.Run(t, "testdata", New(nil), "empty.c"))
}

func count(t *testing.T, lang ccsyntax.Language, body string) int {
	t.Helper()

	tree, err := ccsyntax.Parse(lang, []byte("void f(int p) {"+body+"}"))
	require.NoError(t, err)

	defer tree.Close()

	funcs := cfunc.All(tree)
	require.NotEmpty(t, funcs, "%s: %s", body, tree)

	return variables(funcs[0], lang)
}
