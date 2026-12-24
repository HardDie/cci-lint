package whitespace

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
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func check(t *testing.T, s *config.WhitespaceSettings, src string) []string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.cpp")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(s)).Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	var res []string
	for _, i := range issues {
		res = append(res, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, i.Text))
	}

	return res
}

func TestBlockEdges(t *testing.T) {
	a := New(nil)
	assert.Equal(t, "whitespace", a.Name)
	analysistest.Run(t, "testdata", a)
}

func TestTrailing(t *testing.T) {
	const backslash = `trailing whitespace after '\' may break the line continuation`

	for src, want := range map[string][]string{
		"":                            nil,
		"int a;\n\tint b;\n":          nil,
		"int a; \nint b;\t \t\n":      {"1:7 trailing whitespace", "2:7 trailing whitespace"},
		"int a;\n\t\nint b;\n":        {"2:1 trailing whitespace"},
		"// a \n/* b \n c\t\n*/\n":    {"1:5 trailing whitespace", "2:5 trailing whitespace", "3:3 trailing whitespace"},
		"a = R\"( \n\t\n)\"; \n":      {"3:4 trailing whitespace"},
		"#define A \\ \n 1\n":         {"1:12 " + backslash},
		"/* \\ \n*/\n":                {"1:5 trailing whitespace"},
		"#define A \\\n 1\n":          nil,
		"int a;\n\f\nint b;\n":        nil,
		"int a;\r\nint b;\r\n":        nil,
		"int a; \r\n\r\nint b;\r\r\n": {"1:7 trailing whitespace"},
		"int a;\rint b;\r":            nil,
		"int a;\n  ":                  {"2:1 trailing whitespace"},
	} {
		assert.Equal(t, want, check(t, nil, src), "%q", src)
	}
}

func TestFinalNewline(t *testing.T) {
	only := &config.WhitespaceSettings{FinalNewline: true}

	for src, want := range map[string][]string{
		"":                    nil,
		"int a;\n":            nil,
		"int a;":              {"1:7 no line break at the end of the file"},
		"int a;\nint b;":      {"2:7 no line break at the end of the file"},
		"int a;\n\n":          {"2:1 blank line at the end of the file"},
		"int a;\r\n\r\n \r\n": {"2:1 2 blank lines at the end of the file"},
		"int a;\n ":           {"2:1 blank line at the end of the file"},
		"\n":                  {"1:1 blank line at the end of the file"},
		"/* a\n\n":            nil,
		"int f() {\n\n":       {"2:1 blank line at the end of the file"},
	} {
		assert.Equal(t, want, check(t, only, src), "%q", src)
	}
}

func TestMaxBlankLines(t *testing.T) {
	limit := &config.WhitespaceSettings{MaxBlankLines: 1}

	for src, want := range map[string][]string{
		"int a;\n\nint b;\n":                 nil,
		"int a;\n\n\n\nint b;\n\n\nint c;\n": {"2:1 3 blank lines in a row, max is 1", "6:1 2 blank lines in a row, max is 1"},
		"int a;\n\f\n\nint b;\n":             nil,
		"/*\n\n\n*/\nR\"(\n\n\n)\";\n":       nil,
		"int a;\n\n\n":                       {"2:1 2 blank lines in a row, max is 1"},
		"void f() {\n\n\n}\n":                {"2:1 2 blank lines in a row, max is 1"},
	} {
		assert.Equal(t, want, check(t, limit, src), "%q", src)
	}

	// One issue per run.
	limit.BlockEdges = true
	assert.Equal(t, []string{"2:1 2 blank lines after '{'"}, check(t, limit, "void f() {\n\n\n\tg();  \n}\n"))
	assert.Equal(t, []string{"2:1 2 blank lines in a row, max is 1"}, check(t, limit, "int a[] = {\n\n\n};\n"))
	assert.Equal(t, []string{"2:1 blank line before '}'"}, check(t, limit, "void f() { g();\n\n}  \n"))
	assert.Nil(t, check(t, limit, "void f() {\n\f\n\n\tg();\n}\n\n}\n#else\n#endif\n#"))
	assert.Nil(t, check(t, &config.WhitespaceSettings{}, "void f() { \n\n\n\n}\n\n"))
}

func TestDeepAndLong(t *testing.T) {
	src := strings.Repeat("{\n", 20000) + strings.Repeat("}\n", 20000)
	assert.Empty(t, check(t, nil, src))
}
