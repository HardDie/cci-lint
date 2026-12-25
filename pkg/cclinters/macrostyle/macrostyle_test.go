package macrostyle

import (
	"math/rand/v2"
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
	"github.com/HardDie/cci-lint/pkg/result"
)

func TestTestdata(t *testing.T) {
	a := New(nil)
	assert.Equal(t, "macro-style", a.Name)
	analysistest.Run(t, "testdata", a)
}

func lint(t *testing.T, s *config.MacroStyleSettings, src string) []result.Issue {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.cpp")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(s)).Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	return issues
}

func TestSettings(t *testing.T) {
	const src = "#  define A(x) x = 1; y = 2\n"

	assert.Empty(t, lint(t, &config.MacroStyleSettings{}, src))

	issues := lint(t, &config.MacroStyleSettings{DoWhile: true}, src)
	require.Len(t, issues, 1)
	assert.Equal(t, 1, issues[0].Pos.Line)
	assert.Equal(t, 11, issues[0].Pos.Column)
	assert.Nil(t, issues[0].Fix)
}

// Nothing that somebody types may break the parser, and a wrapped macro is always fine.
func TestRandom(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	all := New(&config.MacroStyleSettings{Parentheses: true, Arguments: true, UnknownNames: true, Constants: true, Functions: true})
	path := filepath.Join(t.TempDir(), "a.cpp")
	parts := []string{
		"(", ")", "{", "}", "[", "]", ";", ";", "if", "else", "for", "while", "do", "switch", "case", ":", "x", "foo",
		"=", "0", "_Pragma", "__extension__", "asm", "struct", "return", "break", "try", "catch", "##", "::", ".", "->",
		"*", "++", "operator", "int", ",", "default",
	}

	var file strings.Builder

	for range 20000 {
		var words []string
		for range rnd.IntN(14) {
			words = append(words, parts[rnd.IntN(len(parts))])
		}

		body := strings.Join(words, " ")
		file.WriteString("#define A(x) " + body + "\n")

		for _, format := range []string{"BODY", "do { BODY } while (0)"} {
			src := []byte("#define A(x) " + strings.Replace(format, "BODY", body, 1))
			p := bodyOf(t, src)

			if format != "BODY" && balanced(words) {
				require.Equal(t, bodyOther, p, "%s", src)
			}
		}
	}

	require.NoError(t, os.WriteFile(path, []byte(file.String()+"int y = A("), 0o600))

	_, err := ccanalysis.NewLinter(all).Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)
}

func bodyOf(t *testing.T, src []byte) bodyKind {
	t.Helper()

	d := ccsyntax.Directives(ccsyntax.Lex(ccsyntax.CPP, src), src)
	require.Len(t, d, 1)

	return parseBody(src, parseDefine(src, d[0]), nil)
}

// balanced reports whether no brace in words closes one that is before them.
func balanced(words []string) bool {
	depth := 0

	for _, w := range words {
		switch w {
		case "{":
			depth++
		case "}":
			if depth--; depth < 0 {
				return false
			}
		}
	}

	return depth == 0
}
