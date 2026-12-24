package cognitive

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

func TestFiles(t *testing.T) {
	analysistest.Run(t, "testdata", New(&config.ComplexitySettings{Max: 5}), "a.c", "b.cpp")
}

func TestDefaults(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil), "limit.c")

	require.Len(t, issues, 1)
	assert.Equal(t, Name, issues[0].FromLinter)
	assert.Equal(t, 6, issues[0].Pos.Column)
}

func TestComplexity(t *testing.T) {
	both := map[string]int{
		"":                                       0,
		"if (a) b();":                            1,
		"if (a) b(); else c();":                  2,
		"if (a) b(); else if (c) d(); else e();": 3,
		"if (a) { if (b) c(); }":                 3,
		"if (a) b(); else { if (c) d(); }":       4,
		"if (a) b(); else if (c) { if (d) e(); } else { if (g) h(); }": 7,
		"if (a) b(); else /* x */ if (c) d();":                         2,
		"for (;;) while (a) do b(); while (c);":                        6,
		"for (;;) { if (a) break; if (b) continue; }":                  5,
		"switch (a) { case 1: b(); break; case 2: default: c(); }":     1,
		"switch (a) { case 1: if (b) c(); }":                           3,
		"l: goto l;":                                                   1,
		"a = b ? c : d;":                                               1,
		"a = b ? c : d ? e : g;":                                       3,
		"a = (b ? c : d) ? e : g;":                                     2,
		"a = b && c && d;":                                             1,
		"a = b && c || d;":                                             2,
		"a = b || c && d || e;":                                        3,
		"a = b && (c && d);":                                           1,
		"a = b && !(c && d);":                                          2,
		"a = b && g(c && d);":                                          2,
		"a = (b & c) && d;":                                            1,
		"if (a && b) c();":                                             2,
		"a = b && (c ? d : e);":                                        2,
		"f(1); f(2);":                                                  1,
		"a.f(1); g(f);":                                                0,
		"{ { if (a) b(); } }":                                          1,
		"\n#if A && B\n if (a) b();\n#else\n c();\n#endif\n":           1,
	}

	for body, want := range both {
		assert.Equal(t, want, measure(t, ccsyntax.C, "void f(int p) {"+body+"}"), "C: %s", body)
		assert.Equal(t, want, measure(t, ccsyntax.CPP, "void f(int p) {"+body+"}"), "C++: %s", body)
	}

	for src, want := range map[string]int{
		"void f() { for (auto x : v) if (a) b(); }":                       3,
		"void f() { try { if (a) b(); } catch (int) { if (c) d(); } }":    4,
		"void f() { while (a) { try { b(); } catch (...) { } } }":         3,
		"void f() try { a(); } catch (...) { b(); }":                      1,
		"void f() { a([] { if (b) c(); }); }":                             2,
		"void f() { a([] { b(); }); }":                                    0,
		"void f() { a = b and c or d; }":                                  2,
		"S::S() : a(b ? 1 : 2) { }":                                       1,
		"S::S() { x = S(1); }":                                            0,
		"void A::f() { f(); }":                                            1,
		"void A::f() { B::f(); b->f(); }":                                 0,
		"void f() { struct L { void m() { if (a) f(); } }; }":             0,
		"void f() { if (int a = b && c; a) d(); }":                        2,
		"template <class T> void f() { if constexpr (A) a(); else b(); }": 2,
	} {
		assert.Equal(t, want, measure(t, ccsyntax.CPP, src), src)
	}
}

func measure(t *testing.T, lang ccsyntax.Language, src string) int {
	t.Helper()

	tree, err := ccsyntax.Parse(lang, []byte(src))
	require.NoError(t, err)

	defer tree.Close()

	funcs := cfunc.All(tree)
	require.NotEmpty(t, funcs, "%s: %s", src, tree)

	return complexity(funcs[0])
}
