//nolint:misspell // misspelled words are the test data
package misspell

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result/processors"
)

func TestTestdata(t *testing.T) {
	analysistest.Run(t, "testdata", New(nil))
}

func lint(t *testing.T, a *ccanalysis.Analyzer, name, src string) ([]string, error) {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}})

	var got []string
	for _, i := range issues {
		got = append(got, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, i.Text))
	}

	return got, err
}

func TestRun_Positions(t *testing.T) {
	const teh = " `teh` is a misspelling of `the`"

	tests := []struct {
		name string
		src  string
		want []string
	}{
		{name: "line comment", src: "int a; // teh a teh", want: []string{"1:11" + teh, "1:17" + teh}},
		{name: "block with crlf", src: " /* teh\r\n * é teh\r\n\tteh*/", want: []string{"1:5" + teh, "2:7" + teh, "3:2" + teh}},
		{name: "after escapes", src: `x("\nteh\tteh \"teh\" \\ teh \x1f \101 \u00e9 \U0001F600 teh");`, want: []string{"1:6" + teh, "1:11" + teh, "1:17" + teh, "1:26" + teh, "1:58" + teh}},
		{name: "next to an escape that may be a letter", src: `x("\x1fteh teh\351 \u00e9teh");`},
		{name: "continued string", src: "x(\"a \\\r\nteh \\\n teh\");", want: []string{"2:1" + teh, "3:2" + teh}},
		{name: "word over two lines", src: "x(\"teh\\\nre\");"},
		{name: "unterminated", src: "x(\"teh\nx(\"teh\\", want: []string{"1:4" + teh, "2:4" + teh}},
		{name: "unterminated comment", src: "/* teh", want: []string{"1:4" + teh}},
		{name: "raw string", src: "auto s = R\"(\nteh)\";", want: []string{"2:1" + teh}},
		{name: "unterminated raw string", src: "auto s = R\"(teh", want: []string{"1:13" + teh}},
		{name: "end of a sentence", src: "// teh. teh.. ...teh", want: []string{"1:4" + teh, "1:9" + teh, "1:18" + teh}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := lint(t, New(nil), "a.cpp", tt.src)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestRun_Settings(t *testing.T) {
	a := New(&config.MisspellSettings{
		IgnoreWords: []string{"TEH", "foo"},
		ExtraWords: []config.MisspellWord{
			{Typo: "Github", Correction: "GitHub"},
			{Typo: "vertexes", Correction: "vertices"},
			{Typo: "foo", Correction: "bar"},
			{Typo: "etat", Correction: "état"},
		},
	})

	got, err := lint(t, a, "a.c", "// teh Teh foo\n// github Github GitHub GITHUB\n// Vertexes recieve Etat\n")
	require.NoError(t, err)
	assert.Equal(t, []string{
		"2:4 `github` is a misspelling of `GitHub`",
		"2:11 `Github` is a misspelling of `GitHub`",
		"3:4 `Vertexes` is a misspelling of `Vertices`",
		"3:13 `recieve` is a misspelling of `receive`",
		"3:21 `Etat` is a misspelling of `État`",
	}, got)
}

func TestRun_BadSettings(t *testing.T) {
	tests := []struct {
		word config.MisspellWord
		want string
	}{
		{word: config.MisspellWord{Typo: "a"}, want: "must not be empty"},
		{word: config.MisspellWord{Correction: "a"}, want: "must not be empty"},
		{word: config.MisspellWord{Typo: "a b", Correction: "ab"}, want: `typo "a b" must have only the letters a-z`},
	}

	for _, tt := range tests {
		a := New(&config.MisspellSettings{ExtraWords: []config.MisspellWord{tt.word}})

		_, err := lint(t, a, "a.c", "int a;")
		require.ErrorContains(t, err, tt.want)

		got, err := lint(t, a, "a.c", "// teh")
		require.NoError(t, err, "only the first file has the error")
		assert.Empty(t, got)
	}
}

func TestFix(t *testing.T) {
	a := New(&config.MisspellSettings{ExtraWords: []config.MisspellWord{{Typo: "ab", Correction: "a*/b"}}})

	fix := func(src string) (string, int) {
		path := filepath.Join(t.TempDir(), "a.c")
		require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

		issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}})
		require.NoError(t, err)

		issues, err = processors.NewFixer(logutils.NewStderrLog(&bytes.Buffer{}, false)).Process(issues)
		require.NoError(t, err)

		data, err := os.ReadFile(path)
		require.NoError(t, err)

		return string(data), len(issues)
	}

	tests := []struct {
		src, want string
		left      int
	}{
		{src: "// teh Teh TEH, teh's\n", want: "// the The THE, the's\n"},
		{src: "/* \xe9 teh\r\n * recieve teh*/ int a; // teh\r\n", want: "/* \xe9 the\r\n * receive the*/ int a; // the\r\n"},
		{src: "f(\"teh\"); // teh\n", want: "f(\"teh\"); // the\n", left: 1},
		{src: "void recieve(int); // recieve teh\n", want: "void recieve(int); // recieve the\n", left: 1},
		{src: "/* ab */\n", want: "/* ab */\n", left: 1},
	}

	for _, tt := range tests {
		got, left := fix(tt.src)
		assert.Equal(t, tt.want, got)
		assert.Equal(t, tt.left, left)

		again, left := fix(got)
		assert.Equal(t, got, again)
		assert.Equal(t, tt.left, left)
	}
}

// A correction with a space or a list of words would be wrong as a fix.
func TestMainWords(t *testing.T) {
	for typo, correction := range mainWords() {
		require.NotRegexp(t, `[,|/*\\]|^$`, correction, typo)
	}
}

func TestMainWords_Corrections(t *testing.T) {
	for typo, want := range map[string]string{
		"specificaiton": "specification", // the list has the plural
		"alwasy":        "always",        // "alway" is no word
		"contigious":    "contiguous",
		"teh":           "the",
		"hardlinked":    "",
		"rela":          "",
	} {
		assert.Equal(t, want, mainWords()[typo], typo)
	}
}
