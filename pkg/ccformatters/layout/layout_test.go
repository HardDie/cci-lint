package layout

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/toolrun"
	"github.com/HardDie/cci-lint/pkg/tools"
)

func ptr[T any](v T) *T { return &v }

func full() *config.LayoutSettings {
	return &config.LayoutSettings{
		Base: "gnu", MaxLineLength: ptr(100), Indent: ptr(4), Tabs: "never", Braces: "linux",
		InsertBraces: ptr(true), IndentCase: ptr(false), LabelIndent: ptr(1), ShortForms: &[]string{},
		Qualifiers: "right", Pointers: "left", SortIncludes: ptr(true),
		IncludeGroups: []config.IncludeGroup{{Match: `^<a\.h>`, Group: 2}}, MaxEmptyLines: ptr(1),
		ClangFormat: map[string]any{"ReflowComments": "Never", "AccessModifierOffset": -4},
	}
}

func TestInline(t *testing.T) {
	got, err := inline(&config.LayoutSettings{})
	require.NoError(t, err)
	assert.JSONEq(t, `{"BasedOnStyle": "LLVM"}`, got)

	got, err = inline(full())
	require.NoError(t, err)
	assert.JSONEq(t, `{"BasedOnStyle": "GNU", "ColumnLimit": 100, "IndentWidth": 4, "ContinuationIndentWidth": 4, `+
		`"TabWidth": 4, "UseTab": "Never", "BreakBeforeBraces": "Linux", "InsertBraces": true, "IndentCaseLabels": false, `+
		`"IndentGotoLabels": false, "AllowShortFunctionsOnASingleLine": "None", "AllowShortIfStatementsOnASingleLine": "Never", `+
		`"AllowShortLoopsOnASingleLine": false, "AllowShortBlocksOnASingleLine": "Never", "AllowShortEnumsOnASingleLine": false, `+
		`"AllowShortCaseLabelsOnASingleLine": false, "QualifierAlignment": "Right", "DerivePointerAlignment": false, `+
		`"PointerAlignment": "Left", "SortIncludes": "CaseSensitive", "IncludeBlocks": "Regroup", `+
		`"IncludeCategories": [{"Priority":2,"Regex":"^<a\\.h>"}], "MaxEmptyLinesToKeep": 1, `+
		`"AccessModifierOffset": -4, "ReflowComments": "Never"}`, got)
}

// An option that is not in the table could be given twice, which clang-format rejects.
func TestOptionsHaveKeys(t *testing.T) {
	s := full()
	s.ClangFormat = nil

	seen := map[string]bool{}

	for _, o := range options(s) {
		assert.Contains(t, config.LayoutOptions, o.name)
		seen[o.name] = true
	}

	assert.Len(t, seen, len(config.LayoutOptions))
}

func TestStyleFile(t *testing.T) {
	data, err := StyleFile(full())
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(data), marker))
	assert.Contains(t, string(data), "label-indent: 1")
	assert.Contains(t, string(data), "\nBasedOnStyle: GNU\nColumnLimit: 100\n")
	assert.Contains(t, string(data), "\nAccessModifierOffset: -4\n")

	path := filepath.Join(t.TempDir(), ".clang-format")
	require.NoError(t, os.WriteFile(path, data, 0o600))
	assert.True(t, isOurs(path))
	assert.False(t, isOurs(filepath.Join(t.TempDir(), "missing")))
}

func TestFormat_ClangFormatFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.c")

	var style string

	lc := &linter.Context{Pool: toolrun.NewPool(1), Tools: map[string]tools.Program{"clang-format": {Path: "/bin/cf"}}}
	lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		style = cmd.Args[1]
		return &toolrun.Output{Stdout: []byte("void f()\n{\nout:\n    g();\n}\n")}, nil
	}

	format := func(prefer bool) string {
		out, err := New(&config.LayoutSettings{LabelIndent: ptr(1), PreferClangFormatFile: prefer}).
			Format(t.Context(), lc, file, []byte("x"))
		require.NoError(t, err)

		return string(out)
	}

	write := func(content string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".clang-format"), []byte(content), 0o600))
	}

	write("IndentWidth: 3\n")
	assert.Contains(t, format(false), "\n out:")
	assert.Contains(t, style, "BasedOnStyle")

	assert.Contains(t, format(true), "\nout:", "the file decides about labels too")
	assert.Equal(t, "--style=file", style)

	write(marker + "\nIndentWidth: 3\n")
	assert.Contains(t, format(true), "\n out:")
	assert.Contains(t, style, "BasedOnStyle")
}

func TestIndentLabels(t *testing.T) {
	tests := []struct{ name, file, src, want string }{
		{"nested", "a.c", "void f(void)\n{\n\tif (a) {\nin:\n\t\tg();\n\t}\nout:\n\th();\n}\n",
			"void f(void)\n{\n\tif (a) {\n  in:\n\t\tg();\n\t}\n  out:\n\th();\n}\n"},
		{"CRLF", "a.c", "void f(void)\r\n{\r\nout:\r\n\th();\r\n}\r\n", "void f(void)\r\n{\r\n  out:\r\n\th();\r\n}\r\n"},
		{"not first", "a.c", "void f(void)\n{ out:\n\th();\n}\n", "void f(void)\n{ out:\n\th();\n}\n"},
		{"cases", "a.c", "void f(void)\n{\n\tswitch (a) {\ncase A:\ndefault:\n\t\tg();\n\t}\n}\n",
			"void f(void)\n{\n\tswitch (a) {\ncase A:\ndefault:\n\t\tg();\n\t}\n}\n"},
		{"off", "a.c", "void f(void)\n{\n// clang-format off\na:\n\tg();\n/* clang-format on */\nb:\n\th();\n}\n",
			"void f(void)\n{\n// clang-format off\na:\n\tg();\n/* clang-format on */\n  b:\n\th();\n}\n"},
		{"class", "a.cpp", "class A {\npublic:\n\tint a;\nsignals:\n\tvoid b();\npublic slots:\n\tvoid c();\n};\n",
			"class A {\npublic:\n\tint a;\nsignals:\n\tvoid b();\npublic slots:\n\tvoid c();\n};\n"},
		{"C++ read as C", "a.h", "void f()\n{\nidLib::Warning(\"a\");\n\tidLib::Warning(\"a\");\nout:\n\tg(idMath::Ftob(f));\n}\n",
			"void f()\n{\nidLib::Warning(\"a\");\n\tidLib::Warning(\"a\");\n  out:\n\tg(idMath::Ftob(f));\n}\n"},
		{"comments", "a.c", "void f(void)\n{\n// far\n\n// a\n/* b\n\n   c */\nout:\n\th();\n}\n",
			"void f(void)\n{\n// far\n\n  // a\n  /* b\n\n     c */\n  out:\n\th();\n}\n"},
		{"partly understood", "a.c", "void f(void)\n{\n\tg(1 2 3);\nout:\n\th();\n}\n",
			"void f(void)\n{\n\tg(1 2 3);\n  out:\n\th();\n}\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := indentLabels(&linter.Context{}, tt.file, []byte(tt.src), 2)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))
		})
	}
}

func TestFormatter(t *testing.T) {
	f := New(nil)
	assert.Equal(t, "layout", f.Name())
	assert.NotEmpty(t, f.Desc())
	assert.Equal(t, []string{"clang-format"}, f.Tools())

	res, err := f.Format(t.Context(), nil, "/a.c", nil)
	require.NoError(t, err)
	assert.Empty(t, res)
}
