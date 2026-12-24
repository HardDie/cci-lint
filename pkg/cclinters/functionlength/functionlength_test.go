package functionlength

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

func TestLimits(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(&config.FunctionLengthSettings{
		Lines: 4, Statements: 3, IgnoreComments: true,
	}))

	for _, i := range issues {
		assert.Equal(t, Name, i.FromLinter)
	}
}

func check(t *testing.T, name, src string, settings *config.FunctionLengthSettings) []string {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600))

	var texts []string
	for _, i := range analysistest.Run(t, dir, New(settings)) {
		texts = append(texts, i.Text)
	}

	return texts
}

func TestDefaults(t *testing.T) {
	ok := "void f(void)\n{\n" + strings.Repeat("\n", 80) + "}\n"
	long := "void f(void) /* want \"has 81 lines, max is 80\" */\n{\n" + strings.Repeat("\n", 81) + "}\n"
	many := "void f(void) { " + strings.Repeat("a(); ", 51) + "} // want \"has 51 statements, max is 50\"\n"

	assert.Empty(t, check(t, "a.c", ok, nil))
	assert.Len(t, check(t, "a.c", long, nil), 1)
	assert.Len(t, check(t, "a.c", many, nil), 1)
}

func TestSettings(t *testing.T) {
	const src = "void f(void) {/* 1 */\n" + // want comments do not fit: the lines are the subject
		"  // 2\n  a(); // 3\n\n  /* 5\n\n  7 */\n  b(); /* 8\n  9 */ c();\n}\n"

	for _, src := range []string{src, strings.ReplaceAll(src, "\n", "\r\n")} {
		tree, err := ccsyntax.Parse(ccsyntax.C, []byte(src))
		require.NoError(t, err)

		f := cfunc.All(tree)[0]
		assert.Equal(t, 8, lines(f, nil))
		assert.Equal(t, 3, statements(f))
		tree.Close()

		assert.Empty(t, check(t, "a.c", src, &config.FunctionLengthSettings{}), "0 is off")
		// Without the four lines that have only a comment.
		assert.Empty(t, check(t, "a.c", src, &config.FunctionLengthSettings{Lines: 4, IgnoreComments: true}))
	}
}

func TestStatements(t *testing.T) {
	tests := []struct {
		body string
		want int
	}{
		{"", 0},
		{"; ; {} { ; }", 0},
		{"int a, b = 1; extern int c; f();", 3},
		{"if (a) b();", 2},
		{"if (a) { b(); } else if (c) { d(); } else { e(); }", 5},
		{"for (int i = 0; i < 3; i++) a();", 2},
		{"for (i = 0; ; ) ;", 1},
		{"while (a) { b(); continue; }", 3},
		{"do a++; while (b);", 2},
		{"switch (a) { case 1: case 2: b(); break; case 3: { c(); } default: ; }", 4},
		{"l: goto l;", 1},
		{"l: ;", 0},
		{"typedef int T; struct S { int a; }; enum { A }; return;", 1},
		{"struct S { int a; } s;", 1},
		{"\n#if A\n a();\n#else\n b();\n#endif\n#define X c();\n", 2},
	}

	for _, tt := range tests {
		for _, lang := range []ccsyntax.Language{ccsyntax.C, ccsyntax.CPP} {
			assert.Equal(t, tt.want, count(t, lang, tt.body), "%v: %s", lang, tt.body)
		}
	}

	for body, want := range map[string]int{
		"for (auto x : v) a();":                                  2,
		"for (int i = 0; auto x : v) a();":                       2,
		"if (int x = f()) a();":                                  2,
		"if (int x = f(); x) a();":                               2,
		"if (x = f(); x) a();":                                   2,
		"try { a(); } catch (int) { b(); } catch (...) { c(); }": 4,
		"throw 1;":                                               1,
		"co_yield 1; co_await x; co_return 1;":                   3,
		"[[fallthrough]]; if (a) [[likely]] b();":                2,
		"using T = int; using namespace std; static_assert(1);":  0,
		"auto l = [] { a(); return 1; };":                        3,
		"struct L { void m() { a(); b(); } int x = 1; }; c();":   1,
		"foreach (a, b) { c(); }":                                1,
		"for (int i = [] { a(); return 0; }(); i < 3; i++) b();": 4,
	} {
		assert.Equal(t, want, count(t, ccsyntax.CPP, body), body)
	}
}

func count(t *testing.T, lang ccsyntax.Language, body string) int {
	t.Helper()

	tree, err := ccsyntax.Parse(lang, []byte("void f(int p) {"+body+"}"))
	require.NoError(t, err)

	defer tree.Close()

	funcs := cfunc.All(tree)
	require.NotEmpty(t, funcs, "%s: %s", body, tree)

	return statements(funcs[0])
}
