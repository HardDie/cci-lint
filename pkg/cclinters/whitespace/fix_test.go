package whitespace

import (
	"bytes"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/result/processors"
)

// fix returns the file after one run with --fix, and the issues that are left.
func fix(t *testing.T, s *config.WhitespaceSettings, src string) (string, []result.Issue) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.cpp")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(s)).Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	fixer := processors.NewFixer(logutils.NewStderrLog(&bytes.Buffer{}, false))
	issues, err = processors.Run(issues, processors.NewSortResults(), fixer)
	require.NoError(t, err)

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return string(data), issues
}

func TestFix(t *testing.T) {
	all := &config.WhitespaceSettings{Trailing: true, FinalNewline: true, BlockEdges: true, MaxBlankLines: 1}

	tests := []struct {
		src, want string
		left      int
	}{
		{src: "int a; \t\nint b;\t", want: "int a;\nint b;\n"},
		{src: "int a; \r\n// \xe9 \r\nint b;", want: "int a;\r\n// \xe9\r\nint b;\r\n"},
		{src: "int a;", want: "int a;\n"},
		{src: "int a;\n  ", want: "int a;\n"},
		{src: "\n \n", want: ""},
		{src: "int a;\r\n\r\n \r\n", want: "int a;\r\n"},
		{src: "void f() {\n\n \n\tg();\n\n}\n", want: "void f() {\n\tg();\n}\n"},
		{src: "void f() {\n\n}\n", want: "void f() {\n}\n"},
		{src: "int a;\n \n\t\n\nint b;\n", want: "int a;\n\nint b;\n"},
		{src: "/* a \n b */\n", want: "/* a\n b */\n"},
		{src: "s = R\"( \n)\";\n", want: "s = R\"( \n)\";\n"},
		{src: "s = R\"( ", want: "s = R\"( \n"},
		// What a line continuation would change.
		{src: "#define A \\ \n 1\n", want: "#define A \\ \n 1\n", left: 1},
		{src: "/* \\ \n*/\n", want: "/* \\ \n*/\n", left: 1},
		{src: "// a ?" + "?/ \nint b;\n", want: "// a ?" + "?/ \nint b;\n", left: 1},
		{src: "void f() {\n\tg(); // \\\n\n}\n", want: "void f() {\n\tg(); // \\\n\n}\n", left: 1},
		{src: "#define A \\\n\n", want: "#define A \\\n\n", left: 1},
		{src: "#define A \\", want: "#define A \\", left: 1},
		{src: "#define A \\\n\n\n\nint a;\n", want: "#define A \\\n\nint a;\n"},
	}

	for _, tt := range tests {
		got, left := fix(t, all, tt.src)
		assert.Equal(t, tt.want, got, "%q", tt.src)
		assert.Len(t, left, tt.left, "%q", tt.src)

		again, rest := fix(t, all, got)
		assert.Equal(t, got, again, "%q", tt.src)
		assert.Len(t, rest, tt.left, "%q", tt.src)
	}

	got, _ := fix(t, &config.WhitespaceSettings{FinalNewline: true}, "int a; ")
	assert.Equal(t, "int a; \n", got)

	got, _ = fix(t, &config.WhitespaceSettings{Trailing: true}, "int a; ")
	assert.Equal(t, "int a;", got)

	got, _ = fix(t, &config.WhitespaceSettings{MaxBlankLines: 1}, "int a;\n\n\n ")
	assert.Equal(t, "int a;\n\n", got)
}

func TestFix_Random(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 4))
	parts := []string{"\n", "\n", "\r\n", " ", "\t", "{", "}", "a;", "// b", "/*", "*/", "\\", "\"", "#if 1", "\f", "\xff"}
	noSpace := func(s string) string { return strings.Join(strings.Fields(s), "") }

	for i := range 500 {
		var b strings.Builder
		for range rnd.IntN(40) {
			b.WriteString(parts[rnd.IntN(len(parts))])
		}

		s := &config.WhitespaceSettings{Trailing: i%2 == 0, FinalNewline: i%3 != 0, BlockEdges: i%5 != 0, MaxBlankLines: i % 4}

		got, left := fix(t, s, b.String())
		require.Equal(t, noSpace(b.String()), noSpace(got))

		// Without the blank lines that were in between, other lines may be at the edge of a block.
		for range 5 {
			got, left = fix(t, s, got)
		}

		again, rest := fix(t, s, got)
		require.Equal(t, got, again, "%q", b.String())
		require.Len(t, rest, len(left), "%q", b.String())
	}
}
