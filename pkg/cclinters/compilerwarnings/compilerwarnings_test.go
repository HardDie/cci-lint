package compilerwarnings

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccflags"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// project is a directory with sources, a database and a fake compiler process.
type project struct {
	dir string
	lc  *linter.Context
	log *bytes.Buffer

	mu   sync.Mutex
	cmds []toolrun.Cmd
}

// newProject creates files; db maps a file to its calls, and a file without calls gets the fallback.
func newProject(t *testing.T, files []string, db map[string][]string, out func(toolrun.Cmd) (*toolrun.Output, error)) *project {
	t.Helper()

	p := &project{dir: t.TempDir(), log: &bytes.Buffer{}}

	var (
		paths   []string
		entries []compdb.Entry
	)

	for _, f := range files {
		path := filepath.Join(p.dir, f)
		require.NoError(t, os.WriteFile(path, nil, 0o600))
		paths = append(paths, path)

		for _, call := range db[f] {
			entries = append(entries, compdb.Entry{Directory: p.dir, File: f, Arguments: strings.Fields(call)})
		}
	}

	data, err := json.Marshal(append([]compdb.Entry{}, entries...))
	require.NoError(t, err)

	dbPath := filepath.Join(p.dir, compdb.FileName)
	require.NoError(t, os.WriteFile(dbPath, data, 0o600))

	loaded, err := compdb.Load(dbPath)
	require.NoError(t, err)

	fallback, err := ccflags.NewFallback(config.Fallback{}, p.dir, ccsyntax.Languages{Base: p.dir})
	require.NoError(t, err)

	pool := toolrun.NewPool(1) // calls in order
	pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		p.mu.Lock()
		p.cmds = append(p.cmds, cmd)
		p.mu.Unlock()

		if out == nil {
			return &toolrun.Output{}, nil
		}

		return out(cmd)
	}

	p.lc = &linter.Context{
		Files: paths, Flags: ccflags.NewResolver(loaded, fallback), Pool: pool, BaseDir: p.dir,
		Log: logutils.NewStderrLog(p.log, true),
	}

	return p
}

func (p *project) calls() []string {
	var res []string

	for _, c := range p.cmds {
		args := append([]string{programName(c.Path)}, c.Args...)
		res = append(res, strings.ReplaceAll(strings.Join(args, " "), p.dir+string(filepath.Separator), ""))
	}

	return res
}

// programs fills a directory with programs that can be found but do nothing.
func programs(t *testing.T, dir string, names ...string) string {
	t.Helper()
	require.NoError(t, os.MkdirAll(dir, 0o750))

	for _, n := range names {
		if runtime.GOOS == "windows" {
			n += ".exe"
		}

		require.NoError(t, os.WriteFile(filepath.Join(dir, n), nil, 0o700)) //nolint:gosec // must be executable
	}

	return dir
}

func TestRun_Calls(t *testing.T) {
	const added = " -fsyntax-only -Wno-error -Wall -Wextra"

	for name, tt := range map[string]struct {
		file     string
		calls    []string
		compiler string
		flags    []string
		want     []string
	}{
		"database": {
			file: "a.c", calls: []string{"gcc -O2 -Werror -c a.c -o a.o"},
			want: []string{"gcc -O2 a.c" + added},
		},
		"launcher": {
			file: "a.c", calls: []string{"/usr/bin/ccache gcc -c a.c"},
			want: []string{"gcc a.c" + added},
		},
		"separator": {
			file: "a.c", calls: []string{"gcc -c -- a.c"},
			want: []string{"gcc" + added + " -- a.c"},
		},
		"two builds, one repeated": {
			file: "a.c", calls: []string{"gcc -c a.c -o 1.o", "gcc -c a.c -o 2.o", "gcc -DX -c a.c"},
			want: []string{"gcc a.c" + added, "gcc -DX a.c" + added},
		},
		"display flags": {
			file:  "a.c",
			calls: []string{"clang -fcolor-diagnostics -Xclang -fdiagnostics-show-category=name -Xclang -foo -fdiagnostics-format=msvc --serialize-diagnostics a.dia a.c"},
			want:  []string{"clang -Xclang -foo a.c" + added},
		},
		"disabled warnings stay disabled": {
			file: "a.c", calls: []string{"gcc -Wno-unused -Wno-shadow -Wno-format -Wformat -Wno-error=x a.c"},
			flags: []string{"-Wall", "-Wshadow", "-Werror"},
			want: []string{"gcc -Wno-unused -Wno-shadow -Wno-format -Wformat -Wno-error=x a.c" +
				" -fsyntax-only -Wno-error -Wall -Wshadow -Wno-unused"},
		},
		"fallback c": {
			file: "a.c", want: []string{"clang -x c a.c" + added},
		},
		"fallback c++": {
			file: "a.cpp", want: []string{"g++ -x c++ a.cpp" + added},
		},
		"replaced": {
			file: "a.c", calls: []string{"sccache nope -c a.c"}, compiler: "gcc",
			want: []string{"gcc a.c" + added},
		},
		"replaced by path": {
			file: "a.c", calls: []string{"nope -c a.c"}, compiler: "bin/mycc",
			want: []string{"mycc a.c" + added},
		},
		"c compiler for g++ with .c": {
			file: "a.c", calls: []string{"g++ -c a.c"}, compiler: "gcc",
			want: []string{"gcc -x c++ a.c" + added},
		},
		"c compiler for g++ with .h": {
			file: "a.h", calls: []string{"g++ -c a.h"}, compiler: "gcc",
			want: []string{"gcc -x c++-header a.h" + added},
		},
		"c compiler for g++ with .cpp": {
			file: "a.cpp", calls: []string{"g++ -c a.cpp"}, compiler: "gcc",
			want: []string{"gcc a.cpp" + added},
		},
		"c++ compiler for gcc": {
			file: "a.c", calls: []string{"gcc -c a.c"}, compiler: "g++",
			want: []string{"g++ -x c a.c" + added},
		},
		"clang-cl": {
			file: "a.c", calls: []string{"clang-cl /nologo /diagnostics:caret /WX /W3 -Wno-unused /c /Foa.obj -- a.c"},
			want: []string{"clang-cl /nologo /W3 -Wno-unused /Zs /clang:-Wno-error /clang:-Wall /clang:-Wextra" +
				" /clang:-Wno-unused /clang:-fdiagnostics-format=clang -- a.c"},
		},
		"clang-cl for cl": {
			file: "a.c", calls: []string{"cl /c a.c"}, compiler: "clang-cl", flags: []string{"-Wall"},
			want: []string{"clang-cl a.c /Zs /clang:-Wno-error /clang:-Wall /clang:-fdiagnostics-format=clang"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			db := map[string][]string{}
			if tt.calls != nil {
				db[tt.file] = tt.calls
			}

			p := newProject(t, []string{tt.file}, db, nil)
			programs(t, filepath.Join(p.dir, "bin"), "mycc")
			// No clang++, so that the fallback goes on to g++.
			t.Setenv("PATH", programs(t, t.TempDir(), "gcc", "g++", "clang", "clang-cl", "cl"))

			flags := tt.flags
			if flags == nil {
				flags = []string{"-Wall", "-Wextra"}
			}

			issues, err := New(&config.CompilerWarningsSettings{Compiler: tt.compiler, Flags: flags}).Run(t.Context(), p.lc)
			require.NoError(t, err)
			assert.Empty(t, issues)
			assert.Equal(t, tt.want, p.calls())
			assert.Equal(t, p.dir, p.cmds[0].Dir)
			assert.NotContains(t, p.log.String(), "WARN")
		})
	}
}

func TestRun_RelativeCompiler(t *testing.T) {
	p := newProject(t, []string{"a.c"}, map[string][]string{"a.c": {"./tools/mycc -c a.c"}}, nil)
	programs(t, filepath.Join(p.dir, "tools"), "mycc")
	t.Setenv("PATH", t.TempDir())

	_, err := New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)
	require.Len(t, p.cmds, 1)
	assert.Equal(t, filepath.Join(p.dir, "tools"), filepath.Dir(p.cmds[0].Path))
}

func TestRun_Skipped(t *testing.T) {
	for name, tt := range map[string]struct {
		call, compiler, want string
	}{
		"cl":           {"cl /c", "", "skipped 2 file(s) built with cl,"},
		"gcc for cl":   {"cl /c", "gcc", "skipped 2 file(s): gcc does not take"},
		"clang-cl gcc": {"gcc -c", "clang-cl", "skipped 2 file(s): clang-cl does not take"},
		"cl for cl":    {"cl /c", "cl.exe", "skipped 2 file(s): cl is not supported"},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProject(t, []string{"a.c", "b.c"}, map[string][]string{
				"a.c": {tt.call + " a.c", tt.call + " /DX a.c"}, "b.c": {tt.call + " b.c"},
			}, nil)
			t.Setenv("PATH", t.TempDir()) // skipped files need no compiler

			issues, err := New(&config.CompilerWarningsSettings{Compiler: tt.compiler}).Run(t.Context(), p.lc)
			require.NoError(t, err)
			assert.Empty(t, issues)
			assert.Empty(t, p.cmds)
			assert.Equal(t, 1, strings.Count(p.log.String(), "WARN"))
			assert.Contains(t, p.log.String(), tt.want)
		})
	}
}

func TestRun_NoCompiler(t *testing.T) {
	files := []string{"a.c", "b.c", "c.cpp", "d.c", "e.c"}
	db := map[string][]string{"d.c": {"arm-gcc -c d.c"}, "e.c": {"arm-gcc -c e.c", "gcc -c e.c"}}
	p := newProject(t, files, db, nil)
	t.Setenv("PATH", programs(t, t.TempDir(), "g++"))

	_, err := New(nil).Run(t.Context(), p.lc)
	require.ErrorContains(t, err, "no compiler for 4 file(s): none of clang, gcc, cc is in PATH; ")
	require.ErrorContains(t, err, "linters.settings.compiler-warnings.compiler")
	assert.Equal(t, 1, strings.Count(err.Error(), "arm-gcc"))
	assert.Len(t, p.cmds, 1, "the other files are checked")
}

func TestRun_CurrentDirectory(t *testing.T) {
	p := newProject(t, []string{"a.c"}, map[string][]string{"a.c": {"gcc -c a.c"}}, nil)
	programs(t, p.dir, "gcc")
	t.Chdir(p.dir)
	t.Setenv("PATH", ".")

	_, err := New(nil).Run(t.Context(), p.lc)
	require.ErrorContains(t, err, "no compiler for 1 file(s)")
	assert.Empty(t, p.cmds)
}

func output(t *testing.T, name string, code int) func(toolrun.Cmd) (*toolrun.Output, error) {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)

	return func(toolrun.Cmd) (*toolrun.Output, error) { return &toolrun.Output{Stderr: data, ExitCode: code}, nil }
}

func TestRun_Output(t *testing.T) {
	type want struct {
		from, text, file string
		line, column     int
	}

	for name, tt := range map[string]struct {
		want  []want
		debug string
	}{
		"clang.txt": {
			want: []want{
				{linterName, "unused variable 'q' (-Wunused-variable)", "h.h", 1, 27},
				{linterName, "unused variable 'u' (-Wunused-variable)", "a.c", 3, 18},
				{linter.Typecheck, "call to undeclared function 'nope'; ISO C99 and later do not support " +
					"implicit function declarations (-Wimplicit-function-declaration)", "a.c", 4, 21},
			},
			debug: "'linker' input unused",
		},
		"gcc_handwritten.txt": {
			want: []want{
				{linterName, "unused variable 'q' (-Wunused-variable)", "h.h", 1, 27},
				{linterName, "unused variable 'u' (-Wunused-variable)", "a.c", 3, 18},
				{linterName, "format '%d' expects argument of type 'int' (-Wformat=)", "a.c", 4, 5},
				{linter.Typecheck, "expected ';' before '}' token", "a.c", 5, 1},
				{linterName, "something without a flag", "a.c", 6, 1},
			},
			debug: "unrecognized command-line option",
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProject(t, []string{"a.c", "h.h"}, nil, output(t, name, 1))
			t.Setenv("PATH", programs(t, t.TempDir(), "cc"))

			issues, err := New(nil).Run(t.Context(), p.lc)
			require.NoError(t, err)

			var expected []result.Issue

			for _, w := range tt.want {
				severity := "warning"
				if w.from == linter.Typecheck {
					severity = "error"
				}

				expected = append(expected, result.Issue{
					FromLinter: w.from, Text: w.text, Severity: severity,
					Pos: result.Position{Filename: filepath.Join(p.dir, w.file), Line: w.line, Column: w.column},
				})
			}

			assert.Equal(t, expected, issues)
			assert.Contains(t, p.log.String(), "DEBUG "+filepath.Join(p.dir, "a.c")+": ")
			assert.Contains(t, p.log.String(), tt.debug)
			assert.NotContains(t, p.log.String(), "unused variable")
		})
	}
}

func TestRun_HeaderAlone(t *testing.T) {
	p := newProject(t, []string{"a.h"}, nil, func(toolrun.Cmd) (*toolrun.Output, error) {
		return &toolrun.Output{Stderr: []byte("a.h:1:9: warning: #pragma once in main file\r\na.h:2:1: warning: x [-Wy]\r\n")}, nil
	})
	t.Setenv("PATH", programs(t, t.TempDir(), "gcc"))

	issues, err := New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)
	require.Len(t, issues, 1)
	assert.Equal(t, "x (-Wy)", issues[0].Text)
}

func TestRun_ErrorOutsideOfFiles(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "sys.h")

	p := newProject(t, []string{"a.c", "b.c"}, nil, func(cmd toolrun.Cmd) (*toolrun.Output, error) {
		text := "gen/x.h:7:2: fatal error: 'y.h' file not found\n"
		if strings.HasSuffix(strings.Join(cmd.Args, " "), "b.c") || strings.Contains(strings.Join(cmd.Args, " "), "b.c ") {
			text = outside + ":3:1: error: no\ngen/x.h:9:9: warning: hidden\n"
		}

		return &toolrun.Output{Stderr: []byte(text), ExitCode: 1}, nil
	})
	t.Setenv("PATH", programs(t, t.TempDir(), "gcc"))

	issues, err := New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Equal(t, []result.Issue{
		{
			FromLinter: linter.Typecheck, Severity: "error", Text: "error in gen/x.h:7: 'y.h' file not found",
			Pos: result.Position{Filename: p.lc.Files[0], Line: 1},
		},
		{
			FromLinter: linter.Typecheck, Severity: "error", Text: "error in " + filepath.ToSlash(outside) + ":3: no",
			Pos: result.Position{Filename: p.lc.Files[1], Line: 1},
		},
	}, issues)
}

func TestRun_Failures(t *testing.T) {
	p := newProject(t, []string{"a.c", "b.c", "c.c", "d.c"}, nil, func(cmd toolrun.Cmd) (*toolrun.Output, error) {
		switch args := strings.Join(cmd.Args, " "); {
		case strings.Contains(args, "c.c"):
			return nil, errors.New("killed")
		case strings.Contains(args, "d.c"):
			return &toolrun.Output{Stderr: []byte("d.c:1:1: warning: w\n")}, nil
		default:
			return &toolrun.Output{Stderr: []byte("clang: error: unknown argument: '-fx'\n"), ExitCode: 1}, nil
		}
	})
	t.Setenv("PATH", programs(t, t.TempDir(), "clang"))

	issues, err := New(nil).Run(t.Context(), p.lc)
	assert.Len(t, issues, 1, "issues come along with the error")
	require.ErrorContains(t, err, "a.c (and 1 more calls): ")
	require.ErrorContains(t, err, "c.c: killed")
	assert.Equal(t, 1, strings.Count(err.Error(), "unknown argument"))
}

func TestRun_Canceled(t *testing.T) {
	p := newProject(t, []string{"a.c"}, nil, nil)
	t.Setenv("PATH", programs(t, t.TempDir(), "clang"))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := New(nil).Run(ctx, p.lc)
	require.Equal(t, context.Canceled, err)
}

func TestNew(t *testing.T) {
	l := New(nil)
	assert.Equal(t, []string{"-Wall", "-Wextra"}, l.flags)
	assert.Equal(t, "compiler-warnings", l.Name())
	assert.NotEmpty(t, l.Desc())
	assert.Empty(t, New(&config.CompilerWarningsSettings{}).flags)
}
