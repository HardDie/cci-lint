package includecleaner

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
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

func TestFindInclude(t *testing.T) {
	tests := []struct {
		src  string
		line int
		want string // what is left; the source itself if there is no fix
	}{
		{"#include \"a.h\"\nint a;\n", 1, "int a;\n"},
		{"int a;\r\n #\tinclude  \"a.h\" \t\r\nint b;\r\n", 2, "int a;\r\nint b;\r\n"},
		{"int a;\n#include \"a.h\"", 2, "int a;\n"},
		{"#include\"a.h\" // \xe9\n", 1, ""},
		{"#import \"a.h\" /* a * b **/ \n", 1, ""},
		{"#include \"a.h\" /* a */ // b\n", 1, "#include \"a.h\" /* a */ // b\n"},
		{"#include \"a.h\" /* a\n*/\n", 1, "#include \"a.h\" /* a\n*/\n"},
		{"#include \"a.h\" // a \\\n b\n", 1, "#include \"a.h\" // a \\\n b\n"},
		{"/* a */ #include \"a.h\"\n", 1, "/* a */ #include \"a.h\"\n"},
		{"// \\\n#include \"a.h\"\n", 2, "// \\\n#include \"a.h\"\n"},
		{"#include \"b.h\"\n", 1, "#include \"b.h\"\n"},
		{"#include A_H\n", 1, "#include A_H\n"},
		{"#include \"a.h\"\n", 7, "#include \"a.h\"\n"},
	}

	for _, tt := range tests {
		got := tt.src
		if start, end, ok := findInclude([]byte(tt.src), tt.line, `"a.h"`); ok {
			got = tt.src[:start] + tt.src[end:]
		}

		assert.Equal(t, tt.want, got, "%q", tt.src)
	}
}

func TestRun_Fix(t *testing.T) {
	const (
		src    = "#include \"a.h\"\n#include <b.h>\nint a;\n"
		unused = "- \"a.h\" @Line:1\n- <b.h> @Line:2\n"
	)

	tests := []struct {
		name, file, out string
		ignore          []string
		noFix           bool
		want            string
	}{
		{name: "unused", file: "a.c", out: unused, want: "int a;\n"},
		{name: "missing too", file: "a.c", out: unused + "+ <c.h>\n", want: src},
		{name: "ignored headers", file: "a.c", out: unused, ignore: []string{"x"}, want: src},
		{name: "header", file: "a.h", out: unused, want: src},
		{name: "without --fix", file: "a.c", out: unused, noFix: true, want: src},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newProject(t, map[string]string{tt.file: src}, nil, func(toolrun.Cmd) (*toolrun.Output, error) {
				return &toolrun.Output{Stdout: []byte(tt.out)}, nil
			})
			p.lc.Fix = !tt.noFix

			issues, err := New(&config.IncludeCleanerSettings{Unused: true, IgnoreHeaders: tt.ignore}).Run(t.Context(), p.lc)
			require.NoError(t, err)
			require.Len(t, issues, 2)

			applyFixes(t, issues)

			got, err := os.ReadFile(filepath.Join(p.dir, tt.file))
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))
		})
	}
}

func TestAddFixes_NoFile(t *testing.T) {
	issues := []result.Issue{issue("gone.c", 1, unusedText+"<a.h>")}
	New(nil).addFixes(&job{file: filepath.Join(t.TempDir(), "gone.c")}, issues)
	assert.Nil(t, issues[0].Fix)
}
