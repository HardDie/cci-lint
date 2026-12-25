package commentstyle

import (
	"bytes"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

var kernel = &config.CommentStyleSettings{Block: config.CommentBlockKernel}

func TestTestdata(t *testing.T) {
	a := New(kernel)
	assert.Equal(t, "comment-style", a.Name)
	analysistest.Run(t, "testdata", a, "kernel.c")
	analysistest.Run(t, "testdata", New(&config.CommentStyleSettings{Marks: config.CommentMarksLine}), "line.cpp")
	analysistest.Run(t, "testdata", New(&config.CommentStyleSettings{Marks: config.CommentMarksBlock}), "block.c")
	analysistest.Run(t, "testdata", New(&config.CommentStyleSettings{Scripts: []string{"Latin", "Greek"}}), "scripts.c")
}

// fix returns the file after one run with --fix, and the issues before it.
func fix(t *testing.T, s *config.CommentStyleSettings, src string) (string, []result.Issue) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(s)).Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	fixer := processors.NewFixer(logutils.NewStderrLog(&bytes.Buffer{}, false))
	_, err = processors.Run(slices.Clone(issues), processors.NewSortResults(), fixer)
	require.NoError(t, err)

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return string(data), issues
}

func TestAny(t *testing.T) {
	for _, s := range []*config.CommentStyleSettings{nil, {}, {Block: config.CommentBlockAny, Marks: config.CommentMarksAny}} {
		_, issues := fix(t, s, "/* a\n b */ // \u0436")
		assert.Empty(t, issues)
	}
}

func TestPosition(t *testing.T) {
	_, issues := fix(t, kernel, "int a;\n\t/*\n\t * a\n\t  b\n\t */\n")
	require.Len(t, issues, 1)
	assert.Equal(t, 4, issues[0].Pos.Line)
	assert.Equal(t, 4, issues[0].Pos.Column)
}

func TestFix(t *testing.T) {
	for src, want := range map[string]string{
		"/* a\n * b\n */\nint c;\n":        "/*\n * a\n * b\n */\nint c;\n",
		"\t/* a\n\t * b */\n":              "\t/*\n\t * a\n\t * b\n\t */\n",
		"/*\r\n * a\r\n * b */\r\n":        "/*\r\n * a\r\n * b\r\n */\r\n",
		"/*a\n *b*/ int c;":                "/*\n * a\n *b\n */ int c;",
		"/**\ta\n */":                      "/**\n *\ta\n */",
		"/*/ a\n */":                       "/*\n * / a\n */",
		"/* a\n *  b  \n * c **/":          "/*\n * a\n *  b  \n * c *\n */",
		"/* \xe9\n */":                     "/*\n * \xe9\n */",
		"/* a */ /* b\n         */ ;":      "/* a */ /* b\n         */ ;",
		"/* a\n b */":                      "/* a\n b */",
		"/* nolint:x\n * a\n */":           "/* nolint:x\n * a\n */",
		"/*\n * clang-format off\n * a */": "/*\n * clang-format off\n * a */",
	} {
		got, issues := fix(t, kernel, src)
		assert.Equal(t, want, got, "%q", src)

		if !strings.HasPrefix(src, "/* a */") {
			assert.Len(t, issues, 1, "%q", src)
		}
	}
}

// A fix changes only stars and white space of one comment, and leaves nothing to report.
func TestFix_Random(t *testing.T) {
	rnd := rand.New(rand.NewPCG(5, 6))
	parts := []string{"\n", "\n", "\n * ", "\n * ", "\n\t * ", "\r\n * ", "\n */", " */", "*", "/", "\\", " ", "\t", "a", "b", "\xff", "//", "\""}

	bare := func(s string) string {
		return strings.Map(func(r rune) rune {
			if strings.ContainsRune("* \t\r\n", r) {
				return -1
			}

			return r
		}, s)
	}

	fixes := 0

	for i := range 3000 {
		var b strings.Builder

		b.WriteString([]string{"/*", "\t/*", "/**", ";\n  /*"}[i%4])

		for range rnd.IntN(12) {
			b.WriteString(parts[rnd.IntN(len(parts))])
		}

		b.WriteString("*/ int x;\n")

		src := b.String()
		got, issues := fix(t, kernel, src)
		require.Equal(t, bare(src), bare(got), "%q", src)

		fixable := slices.ContainsFunc(issues, func(i result.Issue) bool { return i.Fix != nil })
		if !fixable {
			require.Equal(t, src, got)
			continue
		}

		fixes++

		require.Len(t, ccsyntax.Lex(ccsyntax.C, []byte(got)), len(ccsyntax.Lex(ccsyntax.C, []byte(src))), "%q", src)

		_, left := fix(t, kernel, got)
		require.Less(t, len(left), len(issues), "%q %q", src, got)
	}

	require.Greater(t, fixes, 100)
}

func TestMarks_Fix(t *testing.T) {
	const same = "" // an issue without a fix

	for _, tt := range []struct{ marks, src, want string }{
		{config.CommentMarksLine, "/* a */", "// a"},
		{config.CommentMarksLine, "int a; /*a  */ \t\r\nint b;\r\n", "int a; // a \t\r\nint b;\r\n"},
		{config.CommentMarksLine, "#define A 1 /*\ta // b */\n", "#define A 1 //\ta // b\n"},
		{config.CommentMarksLine, "/* \xe9 */\n", "// \xe9\n"},
		{config.CommentMarksLine, "/* a\n */\n", same},
		{config.CommentMarksLine, "/** a */\n", same},
		{config.CommentMarksLine, "/*! a */\n", same},
		{config.CommentMarksLine, "/*/ a */\n", same},
		{config.CommentMarksLine, "/* a /* b */\n", same},
		{config.CommentMarksLine, "/**/\n", same},
		{config.CommentMarksLine, "/* a \\ */\nint b;\n", same},
		{config.CommentMarksLine, "/* a??/ */\nint b;\n", same},
		{config.CommentMarksLine, "/* nolint:a b */\n", same},

		{config.CommentMarksBlock, "// a", "/* a */"},
		{config.CommentMarksBlock, "int a; //a  \r\nint b;\r\n", "int a; /* a */\r\nint b;\r\n"},
		{config.CommentMarksBlock, "#define A 1 // a\n", "#define A 1 /* a */\n"},
		{config.CommentMarksBlock, "// a *\n", "/* a * */\n"},
		{config.CommentMarksBlock, "// \xe9\n", "/* \xe9 */\n"},
		{config.CommentMarksBlock, "// a\r\n// b\r\n", same},
		{config.CommentMarksBlock, "//\n", same},
		{config.CommentMarksBlock, "/// a\n", same},
		{config.CommentMarksBlock, "//! a\n", same},
		{config.CommentMarksBlock, "//* a\n", same},
		{config.CommentMarksBlock, "// a */ b\n", same},
		{config.CommentMarksBlock, "// a /* b\n", same},
		{config.CommentMarksBlock, "// a \\\r\n b\r\n", same},
		{config.CommentMarksBlock, "// a \\", same},
		{config.CommentMarksBlock, "// NOLINT(a)\n", same},
		{config.CommentMarksBlock, "//lint -e1\n", same},
	} {
		got, issues := fix(t, &config.CommentStyleSettings{Marks: tt.marks}, tt.src)
		assert.Len(t, issues, 1, "%q", tt.src)

		if tt.want == same {
			assert.Equal(t, tt.src, got)
			continue
		}

		assert.Equal(t, tt.want, got)

		_, issues = fix(t, &config.CommentStyleSettings{Marks: tt.marks}, got)
		assert.Empty(t, issues, "%q", got)
	}
}

func TestMarks_ByLength(t *testing.T) {
	s := &config.CommentStyleSettings{Marks: config.CommentMarksByLength}
	analysistest.Run(t, "testdata", New(s), "bylength.c")

	for src, want := range map[string]string{
		"/* a */\nint b;\n":          "// a\nint b;\n",
		"int a; /* a */\n// b\n":     "int a; // a\n// b\n",
		"/* a */\n/* b */\n":         "/* a */\n/* b */\n",
		"// a\n/* b */\n":            "// a\n/* b */\n",
		"// a\r\n// b\r\n":           "// a\r\n// b\r\n",
		"/* a\n */\n/* b */\nint c;": "/* a\n */\n/* b */\nint c;",
	} {
		got, issues := fix(t, s, src)
		assert.Equal(t, want, got)
		assert.NotEmpty(t, issues, "%q", src)
	}
}

func TestMarks_WithKernel(t *testing.T) {
	_, issues := fix(t, &config.CommentStyleSettings{Block: config.CommentBlockKernel, Marks: config.CommentMarksLine}, "/* a\n * b\n */\n")
	require.Len(t, issues, 2)
	assert.Contains(t, issues[0].Text, "multi-line comment")
	assert.Equal(t, "use // instead of /* */", issues[1].Text)
}

func TestScripts(t *testing.T) {
	latin := &config.CommentStyleSettings{Scripts: []string{"Latin"}}

	for _, tt := range []struct {
		src          string
		line, column int // 0: no issue
	}{
		{"int a; // \u00e9 \u0436", 1, 14},
		{"\t/* a\r\n\t \u0436 */", 2, 3},
		{"// a \\\n\u0436", 2, 1},
		{"// a\n  // \u0436", 2, 6},
		{"// \u00b5 \u0301 \u0661 1", 0, 0},
		{"// \xcf\xf0\xe8\xe2\xe5\xf2 \xd9\xb8", 0, 0}, // cp1251; the last two bytes are also an Arabic letter
		{"int \u0436;", 0, 0},
	} {
		_, issues := fix(t, latin, tt.src)

		if tt.line == 0 {
			assert.Empty(t, issues, "%q", tt.src)
			continue
		}

		require.Len(t, issues, 1, "%q", tt.src)
		assert.Equal(t, tt.line, issues[0].Pos.Line, "%q", tt.src)
		assert.Equal(t, tt.column, issues[0].Pos.Column, "%q", tt.src)
	}

	_, issues := fix(t, &config.CommentStyleSettings{Scripts: []string{"Cyrillic"}}, "// \u0436 a")
	require.Len(t, issues, 1)
	assert.Equal(t, "comment has Latin letters, only Cyrillic ones are allowed", issues[0].Text)
}

func TestScripts_Unknown(t *testing.T) {
	a := New(&config.CommentStyleSettings{Scripts: []string{"latin", "Latin", "Klingon"}})
	pass := &ccanalysis.Pass{}

	err := a.Run(pass)
	require.ErrorContains(t, err, `scripts: unknown Unicode script "latin"`)
	require.ErrorContains(t, err, `scripts: unknown Unicode script "Klingon"`)
	require.NoError(t, a.Run(pass), "the error is reported once")
}
