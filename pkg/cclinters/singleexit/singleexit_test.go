package singleexit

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

func TestDefaults(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
	assert.Equal(t, 5, issues[0].Pos.Column)
}

func check(t *testing.T, file, src string, functions ...string) {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, file), []byte(src), 0o600))
	analysistest.Run(t, dir, New(&config.SingleExitSettings{Functions: functions}))
}

func TestFunctions(t *testing.T) {
	const src = "int f(int n) { %s\nchar *p = %s(n);\nif (n) return 1;\nreturn 0;\n}\n"

	check(t, "a.c", fmt.Sprintf(src, "", "malloc"))
	check(t, "a.c", fmt.Sprintf(src, "", "malloc"), "my_get")
	check(t, "a.c", fmt.Sprintf(src, "// want \"calls 'my_get'\"", "my_get"), "my_get")
	check(t, "a.cpp", fmt.Sprintf(src, "// want \"calls 'pool::get'\"", "pool::get"), "::pool::get")
	check(t, "a.cpp", fmt.Sprintf(src, "// want \"calls 'pool::get'\"", "::pool::get<char>"), "pool::get")
	check(t, "a.cpp", fmt.Sprintf(src, "", "other::get"), "get")
	check(t, "a.cpp", fmt.Sprintf(src, "", "pool.get"), "get")
}

// TestOutParameters has functions that store the resource through a pointer.
func TestOutParameters(t *testing.T) {
	check(t, "a.c", `
int f(const char *name) // want "calls 'load' and has 2 returns"
{
	char *data;
	int len = load(name, (void **)&data);

	if (len <= 0)
		return -1;
	if (len > 100) {
		unload(data);
		return -2;
	}

	unload(data);
	return 0;
}

int g(const char *name)
{
	char *data;

	if (load(name, &data) < 1)
		return -1;

	close_all(&data);
	return 0;
}

int h(struct file *f, int *len)
{
	if (load("a", &f->data) < 0)
		return -1;
	if (load("a", len) < 0)
		return -2;
	return 0;
}
`, "load")
}

func TestLineEnds(t *testing.T) {
	src := "int \\\nf(int n) // want \"has 2 returns\"\n{\n\tchar *p = \\\n\t\tmalloc(n);\n\tif (n)\n\t\treturn 1;\n\treturn 0;\n}\n"
	check(t, "a.c", strings.ReplaceAll(src, "\n", "\r\n"), "malloc")
}

// TestConditionals has cases with the options of the parser that real runs have, and without them.
func TestConditionals(t *testing.T) {
	const (
		before = "int f(int n) {\nchar *p = malloc(n);\n"
		after  = "return 0;\n}\n"
	)

	tests := []struct {
		name, src string
		want      int
	}{
		{"both return", before + "#ifdef A\nreturn 1;\n#else\nreturn 2;\n#endif\n}\n", 0},
		{"return instead of the last one", before + "#ifdef A\nreturn 1;\n#endif\n" + after, 0},
		{"one more return", before + "#ifdef A\nif (n) return 1;\n#endif\n" + after, 2},
		{"most returns", before + "#if A\nif (n) return 1;\n#elif B\nif (n) return 1;\nif (p) return 2;\n#else\nn++;\n#endif\n" + after, 3},
		{"more before the return", before + "#if A\nif (n) return 1;\nreturn 2;\n#endif\n" + after, 2},
		{"off", before + "#if 0\nif (n) return 1;\n#endif\n" + after, 0},
		{"off with else", before + "#if 0\nif (n) return 1;\nreturn 2;\n#else\nreturn 3;\n#endif\n}\n", 0},
		{"release in a branch", before + "#ifdef A\nfree(p);\n#else\ndrop(p);\n#endif\n" + after, 0},
		{"call in a branch", "int f(int n) {\nchar *p = 0;\n#ifdef A\np = malloc(n);\n#endif\nif (n) return 1;\n" + after, 2},
	}

	for _, tt := range tests {
		for _, opts := range []ccsyntax.Options{{}, {SplitConditionals: true, GuessMacros: true}} {
			t.Run(fmt.Sprint(tt.name, opts.SplitConditionals), func(t *testing.T) {
				assert.Equal(t, tt.want, returns(t, tt.src, opts))
			})
		}
	}

	split := before + "#ifdef A\nif (n) {\n#else\nif (!n) {\n#endif\nreturn 1;\n}\n" + after
	assert.Equal(t, 2, returns(t, split, ccsyntax.Options{SplitConditionals: true}))
}

// returns gives the number of returns in the issue, or 0 without one.
func returns(t *testing.T, src string, opts ccsyntax.Options) int {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(nil)).Run(t.Context(), &linter.Context{Files: []string{path}, Syntax: opts})
	require.NoError(t, err)

	if len(issues) == 0 {
		return 0
	}

	require.Len(t, issues, 1)

	var count int

	_, err = fmt.Sscanf(issues[0].Text, "function 'f' calls 'malloc' and has %d returns", &count)
	require.NoError(t, err)

	return count
}
