package cppcheck

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/toolrun"
)

func TestParseMacros(t *testing.T) {
	dir := t.TempDir()
	out := strings.Join([]string{
		`# 1 "<built-in>" 1`, `#define __GNUC__ 4`,
		`# 1 "a.c"`, `#define OWN 1`,
		`# 1 "/usr/include/regex.h" 1 3 4`, `#define REG_STARTEND 00004`, `#define EMPTY`, `#define CALL(x) x`,
		`#define GONE 1`, `#undef GONE`, `#define LATER 1`, `#pragma x "y"`,
		`# 5 "a.c" 2`, `#define LATER 2`, `int x;`,
		`# 1 "sub/b.h" 1`, `# 6 "a.c" 2`,
		`# 1 "lib/stdlib.h" 1 3`, `#define OWN_STDLIB_H`, `# 7 "a.c" 2`,
	}, "\n")

	defined, files := parseMacros([]byte(out), dir, []string{filepath.Join(dir, "lib")})
	assert.Equal(t, map[string]string{"__GNUC__": "4", "REG_STARTEND": "00004", "EMPTY": ""}, defined)
	assert.Equal(t, []string{filepath.Join(dir, "a.c"), filepath.Join(dir, "sub", "b.h"), filepath.Join(dir, "lib", "stdlib.h")}, files)
}

func TestPreprocessArgs(t *testing.T) {
	p := newProject(t, map[string]string{"p.h.gch": ""})

	assert.Equal(t, []string{"-DA", "-include", "q.h", "a.c", "-E", "-dD"},
		preprocessArgs([]string{"-DA", "-include", "p.h", "-include", "q.h", "a.c"}, p.dir))
	assert.Equal(t, []string{"-E", "-dD", "--", "a.c"}, preprocessArgs([]string{"--", "a.c"}, p.dir))
}

// After an #error, cppcheck gets the macros of system headers that the project asks for.
func TestRun_SystemMacros(t *testing.T) {
	entry := cc("a.c")
	entry.Arguments[0] = filepath.Join(t.TempDir(), "cc") // absolute: it is not looked up

	p := newProject(t, map[string]string{"a.c": "#include <regex.h>\n#ifndef REG_STARTEND\n#error no\n#endif\n", "inc/s.h": ""}, entry)
	p.answer(t, func(args []string) string {
		if slices.Contains(args, "-DREG_STARTEND=FOUR") && slices.Contains(args, "-DFOUR=4") {
			return "findings.xml"
		}

		return "directive.xml"
	})

	var (
		cppcheck = p.lc.Pool.Exec
		compiler []string
	)

	p.lc.Pool.Exec = func(ctx context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		if cmd.Path != entry.Arguments[0] {
			return cppcheck(ctx, cmd)
		}

		compiler = cmd.Args

		return &toolrun.Output{Stdout: []byte("# 1 \"/usr/include/regex.h\" 1 3\n#define REG_STARTEND FOUR\n#define FOUR 4\n" +
			"#define OTHER 1\n# 2 \"a.c\" 2\n")}, nil
	}

	issues, err := New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Len(t, issues, 4)
	assert.Equal(t, []string{"a.c", "-E", "-dD"}, compiler)
	require.Len(t, p.calls, 2)
	assert.NotContains(t, p.calls[1], "-DOTHER=1")
}
