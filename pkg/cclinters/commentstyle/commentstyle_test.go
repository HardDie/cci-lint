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
	analysistest.Run(t, "testdata", a)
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
	for _, s := range []*config.CommentStyleSettings{nil, {}, {Block: config.CommentBlockAny}} {
		_, issues := fix(t, s, "/* a\n b */")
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
