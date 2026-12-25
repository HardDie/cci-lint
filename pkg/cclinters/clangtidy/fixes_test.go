package clangtidy

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/result/processors"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

func applyFixes(t *testing.T, issues []result.Issue) []result.Issue {
	t.Helper()

	left, err := processors.NewFixer(logutils.NewStderrLog(&bytes.Buffer{}, false)).Process(issues)
	require.NoError(t, err)

	return left
}

func read(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return string(data)
}

// diag is a diagnostic with fixes, {file, offset, length, text} each. Files are relative.
type diag struct {
	file   string
	offset int
	check  string
	fixes  [][4]any
}

func export(diags ...diag) string {
	var b strings.Builder

	b.WriteString("---\nMainSourceFile: x\nDiagnostics:\n")

	for _, d := range diags {
		fmt.Fprintf(&b, "  - DiagnosticName: %s\n    DiagnosticMessage:\n      Message: 'it''s bad'\n", d.check)
		fmt.Fprintf(&b, "      FilePath: '%s'\n      FileOffset: %d\n      Replacements:\n", d.file, d.offset)

		for _, f := range d.fixes {
			fmt.Fprintf(&b, "        - FilePath: '%s'\n          Offset: %d\n          Length: %d\n          ReplacementText: %q\n",
				f[0], f[1], f[2], f[3])
		}

		b.WriteString("    Notes:\n      - Message: other\n        FilePath: 'a.c'\n        FileOffset: 0\n        Replacements:\n" +
			"          - {FilePath: 'a.c', Offset: 0, Length: 1, ReplacementText: 'NOTE'}\n    Level: Warning\n    BuildDirectory: '/x'\n")
	}

	return b.String() + "...\n"
}

func TestRun_Fix(t *testing.T) {
	const src = "int a = NULL;\nint b = NULL;\n"

	line := func(file string, line, col int, check string) string {
		return fmt.Sprintf("%s:%d:%d: warning: it's bad [%s]\n", file, line, col, check)
	}
	first := line("a.c", 1, 9, "x-null")
	null := diag{"a.c", 8, "x-null", [][4]any{{"a.c", 8, 4, "nullptr"}}}

	tests := []struct {
		name, src, stdout, yaml string
		want                    string // "" for no change
	}{
		{name: "one", stdout: first, yaml: export(null), want: "int a = nullptr;\nint b = NULL;\n"},
		{name: "aliases", stdout: line("a.c", 1, 9, "b-other,x-null,-warnings-as-errors"), yaml: export(null), want: "int a = nullptr;\nint b = NULL;\n"},
		{name: "twice", stdout: first, yaml: export(null, null), want: "int a = nullptr;\nint b = NULL;\n"},
		{name: "line breaks", src: "int a;\r\nint b;\r\n", stdout: line("a.c", 2, 1, "x-a"), yaml: export(diag{"a.c", 8, "x-a", [][4]any{{"a.c", 8, 0, "{\n"}}}), want: "int a;\r\n{\r\nint b;\r\n"},
		{name: "old Mac line breaks", src: "a;\rb;\r", stdout: line("a.c", 2, 1, "x-a"), yaml: export(diag{"a.c", 3, "x-a", [][4]any{{"a.c", 3, 1, "c"}}}), want: "a;\rc;\r"},
		{
			name: "include for a later run", src: "a;\nb;\n", stdout: line("a.c", 2, 1, "x-a"),
			yaml: export(
				diag{"a.c", 0, "x-a", [][4]any{{"a.c", 0, 0, "#include <m>\n"}, {"a.c", 0, 1, "A"}}},
				diag{"a.c", 3, "x-a", [][4]any{{"a.c", 3, 1, "B"}}}),
			want: "#include <m>\na;\nB;\n",
		},
		{name: "no file"},
		{name: "not yaml", stdout: first, yaml: "\t{"},
		{
			name: "rename", stdout: line("a.c", 1, 9, "readability-identifier-naming"),
			yaml: export(diag{"a.c", 8, "readability-identifier-naming", [][4]any{{"a.c", 8, 4, "nullptr"}}}),
		},
		{name: "other check", stdout: line("a.c", 1, 9, "y-null"), yaml: export(null)},
		{name: "other place", stdout: line("a.c", 2, 9, "x-null"), yaml: export(null)},
		{name: "not agreeing", stdout: first, yaml: export(null, diag{"a.c", 8, "x-null", [][4]any{{"a.c", 8, 4, "0"}}})},
		{name: "errors in the code", stdout: first + "a.c:2:1: error: nope [clang-diagnostic-error]\n", yaml: export(null)},
		{name: "wrong flags", stdout: first + "error: invalid value 'c++99x' in '-std=c++99x' [clang-diagnostic-error]\n", yaml: export(null)},
		{name: "gcc flags", stdout: first + "error: unknown argument: '-fx' [clang-diagnostic-error]\n", yaml: export(null), want: "int a = nullptr;\nint b = NULL;\n"},
		{name: "another file too", stdout: first, yaml: export(diag{"a.c", 8, "x-null", [][4]any{{"a.c", 8, 4, "0"}, {"h.h", 0, 0, "x"}}})},
		{name: "outside", stdout: first, yaml: export(diag{"a.c", 8, "x-null", [][4]any{{"a.c", 8, 400, "0"}}}, diag{"a.c", 999, "x", [][4]any{{"a.c", 0, 1, ""}}})},
		{name: "lost bytes", stdout: first, yaml: export(diag{"a.c", 8, "x-null", [][4]any{{"a.c", 8, 4, "\ufffd"}}})},
		{name: "separator", src: "A() : a(), b() {}\n", stdout: line("a.c", 1, 7, "x-a"), yaml: export(diag{"a.c", 6, "x-a", [][4]any{{"a.c", 6, 3, ""}}})},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.src == "" {
				tt.src = src
			}

			dir := t.TempDir()
			file := write(t, filepath.Join(dir, "a.c"), tt.src)
			header := write(t, filepath.Join(dir, "h.h"), "int h;\n")

			lc := newContext(t, dir, []string{file, header}, compdb.Entry{Directory: dir, File: "a.c", Arguments: []string{"cc", "a.c"}})
			lc.Fix = true

			var exportPath string

			lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
				exportPath = option(cmd.Args, "--export-fixes")
				if tt.yaml != "" {
					write(t, exportPath, tt.yaml)
				}

				return &toolrun.Output{Stdout: []byte(tt.stdout)}, nil
			}

			issues, err := New(nil).Run(t.Context(), lc)
			require.NoError(t, err)
			assert.NoDirExists(t, filepath.Dir(exportPath))

			applyFixes(t, issues)

			if tt.want == "" {
				tt.want = tt.src
			}

			assert.Equal(t, tt.want, read(t, file))
			assert.Equal(t, "int h;\n", read(t, header))
		})
	}
}

// A fix in a header must be the same for all sources that include it.
func TestRun_FixInHeader(t *testing.T) {
	for name, tt := range map[string]struct{ other, want string }{
		"same":      {"xy", "xy a;\n"},
		"different": {"z", "int a;\n"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			a, b := write(t, filepath.Join(dir, "a.c"), ""), write(t, filepath.Join(dir, "b.c"), "")
			header := write(t, filepath.Join(dir, "h.h"), "int a;\n")

			lc := newContext(t, dir, []string{a, b, header})
			lc.Fix = true
			lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
				text := "xy"
				if cmd.Args[len(cmd.Args)-1] == b {
					text = tt.other
				}

				write(t, option(cmd.Args, "--export-fixes"), export(diag{header, 0, "x-a", [][4]any{{header, 0, 3, text}}}))

				return &toolrun.Output{Stdout: []byte(header + ":1:1: warning: it's bad [x-a]\n")}, nil
			}

			issues, err := New(nil).Run(t.Context(), lc)
			require.NoError(t, err)
			require.Len(t, issues, 1)

			applyFixes(t, issues)
			assert.Equal(t, tt.want, read(t, header))
		})
	}
}

func TestLeavesSeparator(t *testing.T) {
	for text, want := range map[string]bool{
		"A() : [a()], b() {}":     true,
		"A() : a(), [b()], c()":   true,
		"A() : a(), [b()] {}":     true,
		"A() : [a()] {}":          true,
		"A() : [a()] = default":   true,
		"f(a, [b])":               true,
		"f([a], b)":               true,
		"A()[ : a()] {}":          false,
		"f(a[, b])":               false,
		"[const] int a;":          false,
		"int a[];":                false,
		"int a = [b]":             false,
		"[int a;]\n\nint b, c, d": false,
	} {
		start, end := strings.Index(text, "["), strings.Index(text, "]")
		src := &source{text: []byte(text[:start] + text[start+1:end] + text[end+1:])}
		assert.Equal(t, want, src.leavesSeparator(start, end-1, " "), text)
		assert.False(t, src.leavesSeparator(start, end-1, "x"), text)
	}
}
