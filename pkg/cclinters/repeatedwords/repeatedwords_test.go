package repeatedwords

import (
	"bytes"
	"fmt"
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
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/result/processors"
)

func TestTestdata(t *testing.T) {
	a := New(nil)
	assert.Equal(t, Name, a.Name)
	analysistest.Run(t, "testdata", a)
}

// fix returns the file after one run with --fix, and the issues before it.
func fix(t *testing.T, s *config.RepeatedWordsSettings, src string) (string, []result.Issue) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.cpp")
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

func TestPositions(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{name: "same line", src: "int a; // of of", want: []string{"1:14 of"}},
		{name: "crlf", src: "/* a\r\n * of the\r\n * the b */", want: []string{"3:4 the"}},
		{name: "invalid UTF-8", src: "// \xe9 the the", want: []string{"1:10 the"}},
		{name: "raw string", src: "auto s = R\"(\n the the)\";", want: []string{"2:6 the"}},
		{name: "continued string", src: "x(\"a \\\nthe the\");", want: []string{"2:5 the"}},
		{name: "break inside of a pair", src: "x(\"the \\\nthe\");"},
		{name: "after an escape", src: `x("\n the the");`, want: []string{"1:11 the"}},
		{name: "letter as an escape", src: `x("the the\351 \u00e9the the");`},
		{name: "unterminated", src: "/* the the", want: []string{"1:8 the"}},
		{name: "three over two lines", src: "/* the the\n * the */"},
		{name: "three after a bracket", src: "// (the the the)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, issues := fix(t, nil, tt.src)

			var got []string
			for _, i := range issues {
				got = append(got, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, strings.Split(i.Text, "'")[1]))
			}

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSettings(t *testing.T) {
	s := &config.RepeatedWordsSettings{IgnoreWords: []string{"Knock"}}

	_, issues := fix(t, s, "// knock knock\n// Knock knock\n// had had\n// the the")
	require.Len(t, issues, 1)
	assert.Equal(t, 4, issues[0].Pos.Line)
}

func TestFix(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{name: "same line", src: "// of the the list", want: "// of the list"},
		{name: "capital", src: "// The the list", want: "// The list"},
		{name: "end", src: "/* (the the). */", want: "/* (the). */"},
		{name: "two pairs", src: "// to to the the", want: "// to the"},
		{name: "next line", src: "/*\r\n * of the\r\n * the list\r\n */", want: "/*\r\n * of the\r\n * list\r\n */"},
		{name: "next line comment", src: "// of the\n// the list", want: "// of the\n// list"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, issues := fix(t, nil, tt.src)
			assert.NotEmpty(t, issues)
			assert.Equal(t, tt.want, got)

			_, issues = fix(t, nil, got)
			assert.Empty(t, issues)
		})
	}
}

func TestNoFix(t *testing.T) {
	for _, src := range []string{
		`x("the the");`,
		"#define A \"the the\"",
		"// in state state, go on",
		"// what it is is not clear",
		"// of the\n// the",          // the line would be empty
		"// of the\n// the, list",    // a comma would be left
		"// of the\n// the  list",    // the spaces may be there for a reason
		"/* of the\n * the\n * b */", // the line would be empty
	} {
		got, issues := fix(t, nil, src)
		assert.Equal(t, src, got)
		require.Len(t, issues, 1, "%q", src)
		assert.Nil(t, issues[0].Fix, "%q", src)
	}
}

// Each fix deletes one lower-case word that stands before it too, and one space, in a comment.
func TestFix_Random(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	parts := []string{
		"the", "the", "the ", "the ", "the ", "The ", "of ", "a ", "a", "\n", "\r\n", "\n * ", "\n// ", "\t", " ", " ", " ", " ", " ",
		"// ", "/* ", " */", "\"", "\\", "(", ".", ",", "@", "\xe9", "x",
	}

	fixes := 0

	for range 3000 {
		var b strings.Builder

		b.WriteString([]string{"// ", "/* ", ""}[rnd.IntN(3)])

		for range 4 + rnd.IntN(25) {
			b.WriteString(parts[rnd.IntN(len(parts))])
		}

		src := b.String()

		_, issues := fix(t, nil, src)
		for _, i := range issues {
			if i.Fix == nil {
				continue
			}

			fixes++

			require.Len(t, i.Fix.Edits, 1)

			e := i.Fix.Edits[0]
			require.Empty(t, e.NewText)

			gone := src[e.Start:e.End]
			word := strings.Trim(gone, " ")
			require.Regexp(t, "^[a-z]+$", word, "%q", src)
			require.Len(t, gone, len(word)+1, "%q", src)
			require.True(t, strings.HasSuffix(strings.ToLower(strings.TrimRight(src[:e.Start], " \t\r\n*/")), word), "%q", src)
		}
	}

	assert.Greater(t, fixes, 100)
}
