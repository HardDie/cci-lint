package fileheader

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
	analysistest.Run(t, "testdata", New(&config.FileHeaderSettings{TemplatePath: "header.txt"}), "block.c")

	for _, name := range []string{"lines.cpp", "plain.c", "differs.c", "missing.hpp"} {
		analysistest.Run(t, "testdata", New(&config.FileHeaderSettings{TemplatePath: "header.txt"}), name)
	}
}

func write(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}

func run(t *testing.T, a *ccanalysis.Analyzer, dir string, files ...string) ([]string, error) {
	t.Helper()

	issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: files, BaseDir: dir})

	var got []string
	for _, i := range issues {
		got = append(got, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, i.Text))
	}

	return got, err
}

func TestRun(t *testing.T) {
	const missing = "1:1 missing file header"

	tests := []struct {
		name     string
		template string
		src      string
		want     []string
	}{
		{name: "bom, blank lines and crlf", template: "A\r\nB\r\n", src: "\xef\xbb\xbf\r\n\r\n/*\r\n * A  \r\n * B\r\n */\r\n"},
		{name: "empty file", template: "A", src: "", want: []string{missing}},
		{name: "code first", template: "A", src: "int a; // A\n", want: []string{missing}},
		{name: "other text", template: "A", src: "\n  // B\n", want: []string{"2:6 file header differs: expected `A`, got `B`"}},
		{name: "other text in a block", template: "A\nB", src: "/*\n *  A\n *  C\n */", want: []string{"3:5 file header differs: expected `B`, got `C`"}},
		{name: "ends too early", template: "A\nB", src: "// A\nint a;\n", want: []string{"1:3 file header differs: expected `B`, got the end of the comment"}},
		{name: "block ends too early", template: "A\nB", src: "/* A\n */", want: []string{"2:1 file header differs: expected `B`, got an empty line"}},
		{name: "run of lines ends at a blank line", template: "A\nB", src: "// A\n\n// B\n", want: []string{"1:3 file header differs: expected `B`, got the end of the comment"}},
		{name: "run of lines ends at code", template: "A\nB", src: "// A\nint b; // B\n", want: []string{"1:3 file header differs: expected `B`, got the end of the comment"}},
		{name: "empty line comments", template: "A\n\nB", src: "//\n// A\n//\n// B\n"},
		{name: "missing blank line", template: "A\n\nB", src: "// A\n// B\n", want: []string{"2:4 file header differs: expected an empty line, got `B`"}},
		{name: "empty comment", template: "A", src: "/**/", want: []string{"1:3 file header differs: expected `A`, got the end of the comment"}},
		{name: "rules between lines", template: "A\nB", src: "/*****\n * A\n * ---\n *****\n * B\n *****/"},
		{name: "box", template: "A b\nC", src: "/*********\n * A b   *\n * C     *\n *********/"},
		{name: "doxygen marks", template: "A", src: "//! A\n"},
		{name: "continued line comment", template: "A \\\nB\nC", src: "// A \\\n B\n// C\n"},
		{name: "decorated template", template: "=====\n * A\n=====", src: "// A\n"},
		{name: "regex characters", template: "A (c) [x].*", src: "// A (c) [x]yy\n", want: []string{"1:4 file header differs: expected `A (c) [x].*`, got `A (c) [x]yy`"}},
		{name: "case matters", template: "A", src: "// a", want: []string{"1:4 file header differs: expected `A`, got `a`"}},
		{name: "any in the middle", template: "by {{ANY}} at {{ YEAR }}.", src: "// by me, you at 2001-2003,2005 , 2007.\n"},
		{name: "year is 4 digits", template: "{{YEAR}} x", src: "// 20245 x\n", want: []string{"1:4 file header differs: expected `{{YEAR}} x`, got `20245 x`"}},
		{name: "not utf-8", template: "A{{ANY}}\nB", src: "// A\xe9\n// \xe9", want: []string{"2:4 file header differs: expected `B`, got `?`"}},
		{name: "no template", src: "int a;"},
		{name: "blank template", template: " \n---\n", src: "int a;"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			got, err := run(t, New(&config.FileHeaderSettings{Template: tt.template}), dir, write(t, dir, "a.c", tt.src))
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestRun_NilSettings(t *testing.T) {
	dir := t.TempDir()

	got, err := run(t, New(nil), dir, write(t, dir, "a.c", "int a;"))
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestRun_AbsoluteTemplatePath(t *testing.T) {
	dir := t.TempDir()
	tmpl := write(t, dir, "header.txt", "\ufeffA\n")

	got, err := run(t, New(&config.FileHeaderSettings{TemplatePath: tmpl}), "/nowhere", write(t, dir, "a.c", "// A"))
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestRun_BadSettings(t *testing.T) {
	tests := []struct {
		name     string
		settings config.FileHeaderSettings
		want     string
	}{
		{name: "both", settings: config.FileHeaderSettings{Template: "A", TemplatePath: "b"}, want: "template and template-path are both set"},
		{name: "no file", settings: config.FileHeaderSettings{TemplatePath: "gone.txt"}, want: "can't read the template: "},
		{name: "placeholder", settings: config.FileHeaderSettings{Template: "A {{AUTHOR}}"}, want: "unknown placeholder {{AUTHOR}}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			a := New(&tt.settings)
			file := write(t, dir, "a.c", "int a;")

			got, err := run(t, a, dir, file)
			require.ErrorContains(t, err, tt.want)
			assert.Empty(t, got)

			got, err = run(t, a, dir, file, file)
			require.NoError(t, err, "only the first file has the error")
			assert.Empty(t, got)
		})
	}
}
