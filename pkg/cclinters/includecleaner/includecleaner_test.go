package includecleaner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	"github.com/HardDie/cci-lint/pkg/tools"
)

// project is a directory with sources, a database and a fake tool.
type project struct {
	dir string
	lc  *linter.Context
	log *bytes.Buffer

	cmds []toolrun.Cmd
	// db is what the tool finds in its -p directory.
	db *compdb.Database
}

// newProject creates files; calls maps a file to its compiler calls, and a file without gets the
// fallback. All files are linted. With a nil out the real process is started.
func newProject(
	t *testing.T, files map[string]string, calls map[string][][]string, out func(toolrun.Cmd) (*toolrun.Output, error),
) *project {
	t.Helper()

	p := &project{dir: t.TempDir(), log: &bytes.Buffer{}}

	var (
		paths   []string
		entries []compdb.Entry
	)

	for name, text := range files {
		path := p.path(name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))

		paths = append(paths, path)
	}

	slices.Sort(paths)

	for name, list := range calls {
		for _, args := range list {
			entries = append(entries, compdb.Entry{Directory: p.dir, File: name, Arguments: args})
		}
	}

	dbPath := p.path(compdb.FileName)
	require.NoError(t, compdb.Write(dbPath, entries))

	db, err := compdb.Load(dbPath)
	require.NoError(t, err)

	fallback, err := ccflags.NewFallback(config.Fallback{}, p.dir, ccsyntax.Languages{Base: p.dir})
	require.NoError(t, err)

	pool := toolrun.NewPool(0)
	if out != nil {
		pool = toolrun.NewPool(1) // one call at a time, in order
		pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
			p.cmds = append(p.cmds, cmd)

			var err error
			if p.db, err = compdb.Load(filepath.Join(cmd.Args[1], compdb.FileName)); err != nil {
				return nil, err
			}

			return out(cmd)
		}
	}

	p.lc = &linter.Context{
		Files: paths, Flags: ccflags.NewResolver(db, fallback), Pool: pool, BaseDir: p.dir,
		Tools: map[string]tools.Program{toolName: {Path: "the-tool"}},
		Log:   logutils.NewStderrLog(p.log, true),
	}

	return p
}

func (p *project) path(name string) string { return filepath.Join(p.dir, filepath.FromSlash(name)) }

func testdata(t *testing.T, name, dir string) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)

	return bytes.ReplaceAll(data, []byte("{DIR}"), []byte(dir))
}

// texts returns "line: text" of issues that must come from the linter itself.
func texts(t *testing.T, issues []result.Issue, file string) []string {
	t.Helper()

	var res []string

	for _, i := range issues {
		assert.Equal(t, linterName, i.FromLinter)
		assert.Equal(t, "warning", i.Severity)
		assert.Equal(t, file, i.Pos.Filename)
		assert.Zero(t, i.Pos.Column)

		res = append(res, fmt.Sprintf("%d: %s", i.Pos.Line, i.Text))
	}

	return res
}

func TestRun_Changes(t *testing.T) {
	for name, tt := range map[string]struct {
		settings *config.IncludeCleanerSettings
		calls    [][]string
		stdout   string
		args     []string
		want     []string
	}{
		"default": {
			stdout: "changes.txt",
			want: []string{
				`2: unused include "u.h"`, "4: unused include <sub/s.h>",
				`1: missing include "deep.h"`, "1: missing include <string.h>",
			},
		},
		"unused only": {
			settings: &config.IncludeCleanerSettings{Unused: true}, stdout: "changes.txt",
			want: []string{`2: unused include "u.h"`, "4: unused include <sub/s.h>"},
		},
		"missing only": {
			settings: &config.IncludeCleanerSettings{Missing: true, IgnoreHeaders: []string{`a/.*`, `b\.h`}},
			stdout:   "changes.txt", args: []string{"--disable-remove", `--ignore-headers=a/.*,b\.h`},
			want: []string{`1: missing include "deep.h"`, "1: missing include <string.h>"},
		},
		"internal headers": {
			stdout: "macos.txt",
			want:   []string{`2: unused include "u.h"`, "1: missing include <string.h>"},
		},
		"internal headers, unused only": {
			settings: &config.IncludeCleanerSettings{Unused: true}, stdout: "macos.txt",
			want: []string{`2: unused include "u.h"`},
		},
		"two entries": {
			stdout: "two_entries.txt", calls: [][]string{{"gcc", "a.c"}, {"gcc", "-DX", "a.c"}},
			want: []string{
				`2: unused include "u.h"`, `1: missing include "deep.h"`, "1: missing include <string.h>",
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			// CRLF as on Windows.
			stdout := bytes.ReplaceAll(testdata(t, tt.stdout, ""), []byte("\n"), []byte("\r\n"))
			p := newProject(t, map[string]string{"a.c": ""}, map[string][][]string{"a.c": tt.calls},
				func(toolrun.Cmd) (*toolrun.Output, error) { return &toolrun.Output{Stdout: stdout}, nil })

			issues, err := New(tt.settings).Run(t.Context(), p.lc)
			require.NoError(t, err)
			assert.Equal(t, tt.want, texts(t, issues, p.path("a.c")))

			require.Len(t, p.cmds, 1)
			assert.Equal(t, "the-tool", p.cmds[0].Path)
			assert.Equal(t, slices.Concat([]string{"--print=changes"}, tt.args, []string{p.path("a.c")}), p.cmds[0].Args[2:])
			assert.NoDirExists(t, p.cmds[0].Args[1], "the database is removed")
		})
	}
}

func TestRun_Database(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": "", "b.c": ""}, map[string][][]string{
		"a.c": {
			{"gcc", "-c", "a.c", "-o", "1.o"},
			{"gcc", "-c", "a.c", "-o", "2.o"},
			{"gcc", "-arch", "arm64", "-arch", "x86_64", "-Werror", "--", "a.c"},
		},
		"b.c": {{"clang-cl", "/c", "b.c"}},
	}, func(toolrun.Cmd) (*toolrun.Output, error) { return &toolrun.Output{}, nil })

	issues, err := New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Empty(t, issues)
	assert.Len(t, p.cmds, 2)

	added := []string{"-fdiagnostics-absolute-paths", "-fdiagnostics-format=clang", "-fno-color-diagnostics"}

	a := p.db.Lookup(p.path("a.c"))
	require.Len(t, a, 2, "the same check is done once")
	assert.Equal(t, slices.Concat([]string{"gcc", "a.c"}, added), a[0].Arguments)
	assert.Equal(t, slices.Concat([]string{"gcc", "-arch", "arm64"}, added, []string{"--", "a.c"}), a[1].Arguments)

	b := p.db.Lookup(p.path("b.c"))
	require.Len(t, b, 1)
	assert.Equal(t, []string{"clang-cl", "b.c", "/clang:" + added[0], "/clang:" + added[1], "/clang:" + added[2]}, b[0].Arguments)
}

func TestRun_CompileErrors(t *testing.T) {
	for name, tt := range map[string]struct {
		stderr string
		files  map[string]string
		want   result.Issue
	}{
		"in a linted header": {
			stderr: "broken.txt", files: map[string]string{"a.c": "", "inc dir/x.h": ""},
			want: result.Issue{Text: "Q", Pos: result.Position{Filename: "inc dir/x.h", Line: 2, Column: 2}},
		},
		"without a file": {
			stderr: "builtin.txt", files: map[string]string{"a.c": ""},
			want: result.Issue{
				Text: "error in <built-in>:1: 'zz.h' file not found", Pos: result.Position{Filename: "a.c", Line: 1},
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			var p *project

			p = newProject(t, tt.files, nil, func(toolrun.Cmd) (*toolrun.Output, error) {
				// With the suggestions of an entry that does compile.
				return &toolrun.Output{
					Stdout: testdata(t, "changes.txt", ""), Stderr: testdata(t, tt.stderr, p.dir), ExitCode: 1,
				}, nil
			})

			issues, err := New(nil).Run(t.Context(), p.lc)
			require.NoError(t, err)

			tt.want.FromLinter, tt.want.Severity = linter.Typecheck, "error"
			tt.want.Pos.Filename = p.path(tt.want.Pos.Filename)
			assert.Equal(t, []result.Issue{tt.want}, issues)
		})
	}
}

func TestRun_IgnoredFlags(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": "", "b.c": ""}, nil, func(toolrun.Cmd) (*toolrun.Output, error) {
		return &toolrun.Output{Stderr: testdata(t, "flags.txt", "")}, nil
	})

	issues, err := New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Empty(t, issues)

	log := p.log.String()
	assert.Equal(t, 1, strings.Count(log, "ignores a compiler flag: unknown argument: '-fno-tree-foo'"))
	assert.Equal(t, 1, strings.Count(log, "ignores a compiler flag: invalid value 'c99999'"))
	assert.Equal(t, 1, strings.Count(log, "WARN"))
}

func TestRun_SameFailure(t *testing.T) {
	var p *project

	p = newProject(t, map[string]string{"a.c": "", "b.c": ""}, nil, func(toolrun.Cmd) (*toolrun.Output, error) {
		return &toolrun.Output{Stdout: testdata(t, "changes.txt", ""), Stderr: testdata(t, "cpu.txt", p.dir), ExitCode: 1}, nil
	})

	issues, err := New(nil).Run(t.Context(), p.lc)
	require.EqualError(t, err, "can't check "+p.path("a.c")+" (and 1 more): clang-include-cleaner failed: "+
		"unsupported argument 'zzz' to option '-mcpu='; unknown target CPU 'zzz'")
	assert.Empty(t, issues)
}

func TestRun_OneFailure(t *testing.T) {
	errStart := errors.New("no start")
	p := newProject(t, map[string]string{"a.c": "", "b.c": "", "c.c": ""}, nil, func(cmd toolrun.Cmd) (*toolrun.Output, error) {
		switch filepath.Base(cmd.Args[len(cmd.Args)-1]) {
		case "a.c":
			return nil, errStart
		case "b.c":
			return &toolrun.Output{Stdout: []byte("+ <string.h>\n")}, nil
		default:
			return &toolrun.Output{Stderr: []byte("crash\n"), ExitCode: 3}, nil
		}
	})

	issues, err := New(nil).Run(t.Context(), p.lc)
	require.ErrorIs(t, err, errStart)
	require.ErrorContains(t, err, "clang-include-cleaner failed with exit code 3: crash")
	assert.Equal(t, []string{"1: missing include <string.h>"}, texts(t, issues, p.path("b.c")))
}

func TestRun_NoProcess(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": ""}, nil, func(toolrun.Cmd) (*toolrun.Output, error) {
		t.Error("must not be called")
		return &toolrun.Output{}, nil
	})

	issues, err := New(&config.IncludeCleanerSettings{}).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Empty(t, issues)

	_, err = New(&config.IncludeCleanerSettings{Unused: true, IgnoreHeaders: []string{"x{1,2}"}}).Run(t.Context(), p.lc)
	require.ErrorContains(t, err, `"x{1,2}" must not have a comma`)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = New(nil).Run(ctx, p.lc)
	require.ErrorIs(t, err, context.Canceled)

	p.lc.Files = nil
	issues, err = New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Empty(t, issues)
}

func TestIsInternal(t *testing.T) {
	for header, want := range map[string]bool{
		"<_time.h>": true, "<sys/_types/_mode_t.h>": true, "<bits/types/sigset_t.h>": true,
		"<asm-generic/ioctls.h>": true, "<corecrt_io.h>": true, "<sys/errno.h>": true,
		"<errno.h>": false, "<sys/types.h>": false, "<my_lib/x_y.h>": false, "<linux/limits.h>": false,
		"<string>": false, `"_private.h"`: false, `"bits/x.h"`: false,
	} {
		assert.Equal(t, want, isInternal(header), header)
	}
}

func TestUnresolve(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)

	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Skip("no symlinks:", err)
	}

	outside := filepath.Join(filepath.Dir(dir), "x.h")

	assert.Equal(t, filepath.Join(link, "x.h"), unresolve(filepath.Join(dir, "x.h"), link))
	assert.Equal(t, outside, unresolve(outside, link))
	assert.Equal(t, "<built-in>", unresolve("<built-in>", link))
	assert.Equal(t, outside, unresolve(outside, filepath.Join(dir, "missing")))
}

func TestShorten(t *testing.T) {
	assert.Equal(t, "short", shorten("short"))
	assert.Equal(t, strings.Repeat("x", 199)+"...", shorten(strings.Repeat("x", 199)+"éé"))
}

func TestNameAndDesc(t *testing.T) {
	assert.Equal(t, "include-cleaner", New(nil).Name())
	assert.NotEmpty(t, New(nil).Desc())
}
