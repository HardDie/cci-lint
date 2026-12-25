package asciinames

import (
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
)

func TestTestdata(t *testing.T) {
	analysistest.Run(t, "testdata", New(nil), "names.c")
	analysistest.Run(t, "testdata", New(&config.ASCIINamesSettings{Strings: true}), "strings.cpp")
}

func lint(t *testing.T, s *config.ASCIINamesSettings, src string) []string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.cpp")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(s)).Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	var got []string

	for _, i := range issues {
		assert.Equal(t, Name, i.FromLinter)
		assert.Nil(t, i.Fix)

		got = append(got, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, i.Text))
	}

	return got
}

func TestRun(t *testing.T) {
	tests := []struct {
		name    string
		strings bool
		src     string
		want    []string
	}{
		{name: "empty"},
		{
			name: "looks like ASCII", src: "int admin,\r\n\t\u0430dmin;",
			want: []string{"2:2 name '\u0430dmin' has the non-ASCII character U+0430 (Cyrillic)"},
		},
		{
			name: "first use only", src: "int \u0436;\nint x = \u0436 + \u0436;",
			want: []string{"1:5 name '\u0436' has the non-ASCII character U+0436 (Cyrillic)"},
		},
		{
			name: "invalid UTF-8", src: "int a\xe9;",
			want: []string{`1:5 name 'a\xe9' has the non-ASCII character 0xE9, which is not UTF-8`},
		},
		{
			name: "can't be seen", src: "int a\u200bb\u202e;",
			want: []string{`1:5 name 'a\u200bb\u202e' has the non-ASCII character U+200B`},
		},
		{
			name: "after a line break in the string", strings: true, src: "x(\"a\\\n b\u00e9\u00e8\");",
			want: []string{"2:3 string has the non-ASCII character U+00E9 (Latin)"},
		},
		{
			name: "raw string with crlf", strings: true, src: "x(R\"(a\r\n\u00e9)\");",
			want: []string{"2:1 string has the non-ASCII character U+00E9 (Latin)"},
		},
		{
			name: "string in Latin-1", strings: true, src: "x(\"\xe9\");",
			want: []string{"1:4 string has the non-ASCII character 0xE9, which is not UTF-8"},
		},
		{name: "text of a directive goes on", src: "#error a \\\n \u00e9\nint b;"},
		{
			name: "code after a directive", src: "#pragma \u00e9\nint \u00e9;",
			want: []string{"2:5 name '\u00e9' has the non-ASCII character U+00E9 (Latin)"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, lint(t, &config.ASCIINamesSettings{Strings: tt.strings}, tt.src))
		})
	}
}
