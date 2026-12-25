package globalvars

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
	issues := analysistest.Run(t, "testdata", New(nil))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
	assert.Nil(t, issues[0].Fix)
}

// lint checks files of the same content with the parser options of a real run.
func lint(t *testing.T, s config.GlobalVarsSettings, src string, names ...string) ([]string, error) {
	t.Helper()

	dir := t.TempDir()

	var files []string

	for _, name := range names {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

		files = append(files, path)
	}

	issues, err := ccanalysis.NewLinter(New(&s)).Run(t.Context(), &linter.Context{
		Files: files, Syntax: ccsyntax.Options{SplitConditionals: true, GuessMacros: true},
	})

	var got []string
	for _, i := range issues {
		got = append(got, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, i.Text))
	}

	return got, err
}

func text(pos, name string) string { return pos + " global variable '" + name + "' is not const" }

func TestAllowStatic(t *testing.T) {
	src := "static int a;\nint b;\nnamespace {\nint c;\nnamespace n { int d; }\n}\nnamespace m { int e; }\n"

	got, err := lint(t, config.GlobalVarsSettings{AllowStatic: true}, src, "a.cpp")
	require.NoError(t, err)
	assert.Equal(t, []string{text("2:5", "b"), text("7:19", "e")}, got)
}

func TestIgnore(t *testing.T) {
	src := "int g_log, g_logs;\nint A::count = 1;\nint B::count = 1;\n"

	got, err := lint(t, config.GlobalVarsSettings{Ignore: []string{"^g_log$", "^A::"}}, src, "a.cpp")
	require.NoError(t, err)
	assert.Equal(t, []string{text("1:12", "g_logs"), text("3:5", "B::count")}, got)
}

func TestBadRegex(t *testing.T) {
	got, err := lint(t, config.GlobalVarsSettings{Ignore: []string{"(", "ok", "["}}, "int a;\n", "a.c", "b.c")
	require.ErrorContains(t, err, "ignore: error parsing regexp: missing closing ): `(`")
	require.ErrorContains(t, err, "missing closing ]: `[`")
	assert.Equal(t, 1, strings.Count(err.Error(), "missing closing )"), "not again for every file")
	assert.Empty(t, got)
}

func TestPrototypeMacros(t *testing.T) {
	for _, src := range []string{
		"extern int f OF((int a));\n",
		"static int f OF((\n    state *s));\n",
		"local void f OF((char *a, int b));\n",
		"int f PROTO ( (int a) );\n",
	} {
		got, err := lint(t, config.GlobalVarsSettings{}, src, "a.c")
		require.NoError(t, err)
		assert.Empty(t, got, "%q", src)
	}
}

// The grammar has no attributes after a name, so the linter is quiet about such a variable.
func TestAttributes(t *testing.T) {
	for src, want := range map[string][]string{
		"__attribute__((aligned(4))) int a;\n": {text("1:33", "a")},
		"int a __attribute__((aligned(4)));\n": nil,
		"int a __attribute__((unused)) = 1;\n": nil,
	} {
		for _, name := range []string{"a.c", "a.cpp"} {
			got, err := lint(t, config.GlobalVarsSettings{}, src, name)
			require.NoError(t, err)
			assert.Equal(t, want, got, "%s: %q", name, src)
		}
	}
}
