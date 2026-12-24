//go:build integration

package compilerwarnings

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

const (
	unused = "int f(void) {\n  int unused_name;\n  return 0;\n}\n"
	broken = "int g(void) { return missing_name; }\n"
)

func write(t *testing.T, p *project, files map[string]string) {
	t.Helper()

	for name, text := range files {
		require.NoError(t, os.WriteFile(filepath.Join(p.dir, name), []byte(text), 0o600))
	}
}

// find returns the linters of the issues of a file that contain text.
func find(issues []result.Issue, file, text string) []string {
	var res []string

	for _, i := range issues {
		if filepath.Base(i.Pos.Filename) == file && strings.Contains(i.Text, text) {
			res = append(res, i.FromLinter)
		}
	}

	return res
}

func TestIntegration(t *testing.T) {
	for _, name := range []string{"clang", "gcc"} {
		t.Run(name, func(t *testing.T) {
			if _, err := exec.LookPath(name); err != nil {
				t.Skipf("no %s", name)
			}

			files := []string{"a.c", "b.cpp", "bad.c", "cxx.c", "fallback.c", "h.h", "off.c", "rsp.c"}
			p := newProject(t, files, map[string][]string{
				"a.c":   {name + " -Werror -fdiagnostics-color=always -MD -c a.c -o a.o"},
				"b.cpp": {name + "++ -c b.cpp -o b.o"},
				"bad.c": {name + " -c bad.c"},
				"cxx.c": {name + "++ -c cxx.c"},
				"off.c": {name + " -Wno-unused-variable -c off.c"},
				"rsp.c": {name + " @flags.rsp rsp.c"},
			}, nil)
			p.lc.Pool = toolrun.NewPool(0)

			write(t, p, map[string]string{
				"a.c": "#include \"h.h\"\n" + unused, "b.cpp": unused, "bad.c": broken, "off.c": unused, "rsp.c": unused,
				"cxx.c": "namespace n { int v; }\n" + unused, "fallback.c": unused, "h.h": "static inline int h(void) { int in_header; return 0; }\n",
				"flags.rsp": "-Werror -c",
			})

			issues, err := New(&config.CompilerWarningsSettings{Compiler: name, Flags: []string{"-Wall"}}).Run(t.Context(), p.lc)
			require.NoError(t, err)

			for _, f := range []string{"a.c", "b.cpp", "cxx.c", "fallback.c", "rsp.c"} {
				assert.Equal(t, []string{linterName}, find(issues, f, "(-Wunused-variable)"), f)
			}

			assert.Equal(t, []string{linterName}, find(issues, "h.h", "in_header"))
			assert.Equal(t, []string{linter.Typecheck}, find(issues, "bad.c", "missing_name"))
			assert.Empty(t, find(issues, "off.c", ""))
			assert.Empty(t, find(issues, "cxx.c", "namespace"))

			left, err := filepath.Glob(filepath.Join(p.dir, "*.[od]"))
			require.NoError(t, err)
			assert.Empty(t, left, "nothing is written")
		})
	}
}

func TestIntegration_ClangCL(t *testing.T) {
	path, err := exec.LookPath("clang-cl")
	if err != nil && runtime.GOOS == "darwin" {
		// The name of the program selects the kind of flags.
		var out []byte
		if out, err = exec.Command("xcrun", "-f", "clang").Output(); err == nil {
			path = filepath.Join(t.TempDir(), "clang-cl")
			err = os.Symlink(strings.TrimSpace(string(out)), path)
		}
	}

	if err != nil {
		t.Skip("no clang-cl")
	}

	p := newProject(t, []string{"a.c", "bad.c"}, map[string][]string{
		"a.c": {"cl /nologo /WX /diagnostics:classic /c a.c /Foa.obj"}, "bad.c": {"clang-cl /c -- bad.c"},
	}, nil)
	p.lc.Pool = toolrun.NewPool(0)

	write(t, p, map[string]string{"a.c": unused, "bad.c": broken})

	issues, err := New(&config.CompilerWarningsSettings{Compiler: path, Flags: []string{"-Wall"}}).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Equal(t, []string{linterName}, find(issues, "a.c", "unused variable 'unused_name' (-Wunused-variable)"))
	assert.Equal(t, []string{linter.Typecheck}, find(issues, "bad.c", "missing_name"))
	assert.Len(t, issues, 2, "-Wall is not -Weverything")
	assert.NoFileExists(t, filepath.Join(p.dir, "a.obj"))
}
