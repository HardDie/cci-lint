package repeatedliterals

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func TestTestdata(t *testing.T) {
	a := New(nil)
	assert.Equal(t, "repeated-literals", a.Name)
	analysistest.Run(t, "testdata", a, "a.c", "a.cpp")
}

func TestTestdata_Numbers(t *testing.T) {
	s := config.NewDefault().Linters.Settings.RepeatedLiterals
	s.Numbers = true
	analysistest.Run(t, "testdata", New(&s), "numbers.cc")
}

func lint(t *testing.T, a *ccanalysis.Analyzer, src string) ([]string, error) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.cpp")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}})

	var got []string
	for _, i := range issues {
		got = append(got, i.Text)
	}

	return got, err
}

func TestSettings(t *testing.T) {
	const src = `void f() { g("ab", "ab", "http://x", "http://x", "\n\x41z", "\n\x41z", 42, 42); }`

	const (
		ab  = `string "ab" has 2 occurrences, make it a constant`
		url = `string "http://x" has 2 occurrences, make it a constant`
		esc = `string "\n\x41z" has 2 occurrences, make it a constant`
		num = `number 42 has 2 occurrences, make it a constant`
	)

	for _, tt := range []struct {
		settings config.RepeatedLiteralsSettings
		want     []string
	}{
		{config.RepeatedLiteralsSettings{MinLength: 1, MinOccurrences: 3}, nil},
		{config.RepeatedLiteralsSettings{MinLength: 2, MinOccurrences: 2}, []string{ab, url, esc}},
		{config.RepeatedLiteralsSettings{MinLength: 3, MinOccurrences: 2}, []string{url, esc}},
		{config.RepeatedLiteralsSettings{MinLength: 4, MinOccurrences: 2, Numbers: true}, []string{url, num}},
		{config.RepeatedLiteralsSettings{MinLength: 1, MinOccurrences: 2, Numbers: true, Ignore: []string{"^http:", "^42$", "z"}}, []string{ab}},
	} {
		got, err := lint(t, New(&tt.settings), src)
		require.NoError(t, err)
		assert.Equal(t, tt.want, got, "%+v", tt.settings)
	}
}

func TestBadSettings(t *testing.T) {
	a := New(&config.RepeatedLiteralsSettings{Ignore: []string{"ok", "(", "["}})

	_, err := lint(t, a, "int a;")
	require.ErrorContains(t, err, "ignore: error parsing regexp: missing closing ): `(`")
	require.ErrorContains(t, err, "`[`")

	got, err := lint(t, a, "int a;")
	require.NoError(t, err, "only the first file has the error")
	assert.Empty(t, got)
}

// Braces and brackets that do not match must not hide the rest of the file.
func TestUnbalanced(t *testing.T) {
	const uses = ` void f() { g("abc"); g("abc"); g("abc"); }`

	for _, src := range []string{
		"}}}" + uses,
		"int a[] = { 1, 2;" + uses,
		"asm(" + "\"x\";" + uses,
		"[[;" + uses,
		"void h() { if (a) { \n#if X\n if (b) { \n#endif\n }" + uses,
	} {
		got, err := lint(t, New(nil), src)
		require.NoError(t, err)
		assert.Len(t, got, 1, src)
	}

	for _, src := range []string{"", "=", `= "a"`, `] = "abc";`, "asm", "asm(", "[[", "{", `"`, `R"(`, "#define", "#define A", "#define A ("} {
		got, err := lint(t, New(nil), src)
		require.NoError(t, err)
		assert.Empty(t, got, src)
	}
}
