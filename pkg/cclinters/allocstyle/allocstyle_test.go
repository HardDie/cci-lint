package allocstyle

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

	for _, issue := range issues {
		assert.Nil(t, issue.Fix)
	}
}

func run1(t *testing.T, name, src string, s *config.AllocStyleSettings) []string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(s)).Run(t.Context(), &linter.Context{
		Files: []string{path}, Syntax: ccsyntax.Options{SplitConditionals: true, GuessMacros: true},
	})
	require.NoError(t, err)

	var got []string
	for _, issue := range issues {
		got = append(got, fmt.Sprintf("%d:%d: %s", issue.Pos.Line, issue.Pos.Column, issue.Text))
	}

	return got
}

func TestSettings(t *testing.T) {
	const src = "void f(void) {\n\tg = (int *)malloc(4);\n\th = (int *)my_alloc(4);\n\tfree(g);\n\tmy_free(h);\n}\n"

	const (
		malloc  = "2:6: cast of 'malloc' is not needed in C"
		myAlloc = "3:6: cast of 'my_alloc' is not needed in C"
		free    = "4:2: 'g' is not set to NULL after free"
		myFree  = "5:2: 'h' is not set to NULL after free"
	)

	std := []string{"malloc"}
	own := []string{"my_alloc"}

	tests := []struct {
		name     string
		settings config.AllocStyleSettings
		want     []string
	}{
		{"off", config.AllocStyleSettings{Alloc: std, Free: []string{"free"}}, nil},
		{"free", config.AllocStyleSettings{NullAfterFree: true, Alloc: std, Free: []string{"free"}}, []string{free}},
		{"cast", config.AllocStyleSettings{NoCast: true, Alloc: std, Free: []string{"free"}}, []string{malloc}},
		{"own names", config.AllocStyleSettings{NullAfterFree: true, NoCast: true, Alloc: own, Free: []string{"my_free"}}, []string{myAlloc, myFree}},
		{"no names", config.AllocStyleSettings{NullAfterFree: true, NoCast: true}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ElementsMatch(t, tt.want, run1(t, "a.c", src, &tt.settings))
			assert.ElementsMatch(t, tt.want, run1(t, "a.c", strings.ReplaceAll(src, "\n", "\r\n"), &tt.settings))
		})
	}
}

// TestParserHelp has code that the parser reads only with the options of a real run.
func TestParserHelp(t *testing.T) {
	tests := []struct {
		name, src string
		want      []string
	}{
		{
			"split statement",
			"void f(char *p, int a) {\nfree(p);\n#ifdef A\nif (a) {\n#else\nif (!a) {\n#endif\nuse(p);\n}\n}\n",
			[]string{"2:1: 'p' is not set to NULL after free"},
		},
		{
			"split statement, set",
			"void f(char *p, int a) {\nfree(p);\n#ifdef A\nif (a) {\n#else\nif (!a) {\n#endif\ng();\n}\np = NULL;\nuse(p);\n}\n",
			nil,
		},
		{
			"free in a split part",
			"void f(int a) {\n#ifdef A\nif (a) {\nfree(q);\n#else\nif (!a) {\n#endif\nq = NULL;\n}\n}\n",
			nil,
		},
		{
			"type that looks like a macro",
			"void f(void) {\nPMY_INFO_BLOCK buffer = NULL;\nPMY_INFO_BLOCK ptr = NULL;\nif (g(buffer)) buffer = (PMY_INFO_BLOCK)h(4);\nwhile (n + sizeof(MY_INFO_BLOCK) <= m) n++;\nLPFN_X MY_CALL x y;\nfree(buffer);\n}\n",
			nil,
		},
		{
			"assignment after a comment and else",
			"void f(int a) {\n#if A\n#endif\nq = h(); // the text\nif (a) g(); else q = 0;\nfree(q);\n}\n",
			[]string{"6:1: 'q' is not set to NULL after free"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, run1(t, "a.c", tt.src, nil))
		})
	}
}

func TestNoReturn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte("void f(char *p) {\n\tfree(p);\n\tdie(\"a\");\n}\nvoid g(struct s *p) {\n\tfree(p->a);\n\tdie(\"a\");\n}\n"), 0o600))

	for _, tt := range []struct {
		analyzer *ccanalysis.Analyzer
		empty    bool
	}{{New(nil), false}, {New(nil, "die"), true}} {
		issues, err := ccanalysis.NewLinter(tt.analyzer).Run(t.Context(), &linter.Context{Files: []string{path}})
		require.NoError(t, err)
		assert.Equal(t, tt.empty, len(issues) == 0)
	}
}
