package bidichars

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func lint(t *testing.T, src string) []string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.cpp")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New()).Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	var got []string

	for _, i := range issues {
		assert.Equal(t, Name, i.FromLinter)
		assert.Nil(t, i.Fix)

		got = append(got, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, i.Text))
	}

	return got
}

func text(char, name string) string {
	return " hidden character " + char + " (" + name + ") changes the direction of the text after it"
}

func TestRun(t *testing.T) {
	override := text("U+202E", "RIGHT-TO-LEFT OVERRIDE")
	isolate := text("U+2066", "LEFT-TO-RIGHT ISOLATE")

	tests := []struct {
		name string
		src  string
		want []string
	}{
		{name: "empty"},
		{name: "plain", src: "int a; // text\n"},
		{name: "comment", src: "/* \u202e } \u2066if (admin)\u2069 */", want: []string{
			"1:4" + override, "1:10" + isolate, "1:23" + text("U+2069", "POP DIRECTIONAL ISOLATE"),
		}},
		{name: "string", src: "x(\"\u202e\");", want: []string{"1:4" + override}},
		{name: "name", src: "int a\u202e;", want: []string{"1:6" + override}},
		{name: "between tokens", src: "int a;\n \u202e \nint b;", want: []string{"2:2" + override}},
		{name: "directive", src: "#error \u202e", want: []string{"1:8" + override}},
		{name: "columns count bytes", src: "// \u00e9\u202e", want: []string{"1:6" + override}},
		{name: "crlf", src: "int a;\r\n\r\n\t\u202e\r\n\u202e", want: []string{"3:2" + override, "4:1" + override}},
		{name: "after invalid UTF-8", src: "// \xe9\xe2\x80\u202e", want: []string{"1:7" + override}},
		{name: "cut off", src: "// \xe2\x80"},
		{name: "same first bytes", src: "// \u2019 \u2014 \u2044"},
		{name: "marks for the direction", src: "// \u200e \u200f \u061c"},
		{name: "escape sequence", src: `x("\u202e");`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, lint(t, tt.src)) })
	}
}

func TestAll(t *testing.T) {
	require.Len(t, names, 9)

	for r, name := range names {
		assert.Equal(t, []string{"2:3" + text(fmt.Sprintf("U+%04X", r), name)}, lint(t, "\n//"+string(r)))
	}
}
