package checkpatch

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// project is a directory with a script and a fake perl process.
type project struct {
	dir string
	lc  *linter.Context
	log *bytes.Buffer

	mu   sync.Mutex
	cmds []toolrun.Cmd
}

// newProject writes files with one line. The PATH has only a perl, which is never run.
func newProject(t *testing.T, files []string, out func(cmd toolrun.Cmd, name string) *toolrun.Output) *project {
	t.Helper()

	p := &project{dir: t.TempDir(), log: &bytes.Buffer{}}
	bin := t.TempDir()
	program(t, bin, "perl")
	t.Setenv("PATH", bin)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CHECKPATCH_CONFIG_DIR", "")

	p.lc = &linter.Context{
		BaseDir: p.dir, Languages: ccsyntax.Languages{Base: p.dir}, Pool: toolrun.NewPool(1),
		Log: logutils.NewStderrLog(p.log, true),
	}

	for _, f := range files {
		p.lc.Files = append(p.lc.Files, write(t, p.dir, f, "int a;\n"))
	}

	p.lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		p.mu.Lock()
		p.cmds = append(p.cmds, cmd)
		p.mu.Unlock()

		if out == nil {
			return &toolrun.Output{}, nil
		}

		return out(cmd, cmd.Args[len(cmd.Args)-1]), nil
	}

	return p
}

func write(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, filepath.FromSlash(name))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}

func program(t *testing.T, dir, name string) string {
	t.Helper()

	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	path := write(t, dir, name, "")
	require.NoError(t, os.Chmod(path, 0o700)) //nolint:gosec // it must be executable

	return path
}

func (p *project) run(t *testing.T, settings *config.CheckpatchSettings) ([]result.Issue, error) {
	t.Helper()

	return New(settings).Run(t.Context(), p.lc)
}

func TestRun(t *testing.T) {
	p := newProject(t, []string{"a.c", "b.cpp", "drivers/net/c.h"}, func(_ toolrun.Cmd, name string) *toolrun.Output {
		if name != "a.c" {
			return &toolrun.Output{}
		}

		return &toolrun.Output{ExitCode: 1, Stderr: []byte("No typos will be found\n"), Stdout: []byte(
			"a.c:1: WARNING:SPDX_LICENSE_TAG: Missing or malformed SPDX-License-Identifier tag in line 1\n" +
				"a.c:3: ERROR:TRAILING_WHITESPACE: trailing whitespace\r\n" +
				"a.c:3: ERROR:TRAILING_WHITESPACE: trailing whitespace\n" +
				"a.c:4: CHECK:CAMELCASE: Avoid CamelCase: <aB>\n" +
				"other text\n")}
	})
	script := write(t, p.dir, "scripts/checkpatch.pl", "")

	issues, err := p.run(t, &config.CheckpatchSettings{
		Strict: true, MaxLineLength: 80, Types: []string{"A", "B"}, Ignore: []string{"C"},
	})
	require.NoError(t, err)

	issue := func(line int, severity, text string) result.Issue {
		return result.Issue{
			FromLinter: linterName, Severity: severity, Text: text,
			Pos: result.Position{Filename: p.lc.Files[0], Line: line},
		}
	}
	assert.Equal(t, []result.Issue{
		issue(1, "warning", "Missing or malformed SPDX-License-Identifier tag in line 1 (SPDX_LICENSE_TAG)"),
		issue(3, "error", "trailing whitespace (TRAILING_WHITESPACE)"),
		issue(4, "info", "Avoid CamelCase: <aB> (CAMELCASE)"),
	}, issues)
	assert.Contains(t, p.log.String(), "No typos will be found")

	require.Len(t, p.cmds, 2, "no C++")

	names := []string{}
	for _, cmd := range p.cmds {
		assert.Equal(t, p.dir, cmd.Dir)
		assert.Equal(t, script, cmd.Args[0])
		assert.Subset(t, cmd.Args, []string{"--strict", "--max-line-length=80", "--types=A,B", "--ignore=C", "--no-fix-inplace"})
		names = append(names, cmd.Args[len(cmd.Args)-1])
	}

	assert.ElementsMatch(t, []string{"a.c", "drivers/net/c.h"}, names)
}

func TestRun_Defaults(t *testing.T) {
	p := newProject(t, []string{"a.c"}, nil)
	write(t, p.dir, "scripts/checkpatch.pl", "")

	issues, err := p.run(t, nil)
	require.NoError(t, err)
	assert.Empty(t, issues)

	args := strings.Join(p.cmds[0].Args, " ")
	for _, option := range []string{"--strict", "--max-line-length", "--types", "--ignore"} {
		assert.NotContains(t, args, option)
	}
}

// The script has no lines from "diff" for these.
func TestRun_NoText(t *testing.T) {
	p := newProject(t, nil, nil)
	write(t, p.dir, "scripts/checkpatch.pl", "")
	p.lc.Files = []string{write(t, p.dir, "empty.c", ""), write(t, p.dir, "utf16.c", "i\x00n\x00t\x00")}

	issues, err := p.run(t, nil)
	require.NoError(t, err)
	assert.Empty(t, issues)
	assert.Empty(t, p.cmds)
	assert.Contains(t, p.log.String(), "utf16.c: it is not a text file")
}

func TestRun_Failure(t *testing.T) {
	p := newProject(t, []string{"a.c", "b.c", "c.c"}, func(_ toolrun.Cmd, name string) *toolrun.Output {
		if name == "c.c" {
			return &toolrun.Output{ExitCode: 1, Stdout: []byte("c.c:1: ERROR:SPACING: bad\n")}
		}

		return &toolrun.Output{ExitCode: 1, Stdout: []byte("Usage: ...\n"), Stderr: []byte("Unknown option: show-types\n")}
	})
	write(t, p.dir, "scripts/checkpatch.pl", "")

	issues, err := p.run(t, nil)
	assert.Len(t, issues, 1)
	require.EqualError(t, err, "can't check "+p.lc.Files[0]+
		": checkpatch.pl failed with exit code 1: Unknown option: show-types (and 1 more files)")
}

func TestRun_Missing(t *testing.T) {
	p := newProject(t, []string{"a.c"}, nil)

	_, err := p.run(t, nil)
	require.ErrorContains(t, err, "no checkpatch.pl in the scripts directory of the project or in PATH")
	require.ErrorContains(t, err, "linters.settings.checkpatch.path")

	_, err = p.run(t, &config.CheckpatchSettings{Path: "none.pl"})
	require.ErrorIs(t, err, os.ErrNotExist)
	require.ErrorContains(t, err, "can't find the script of linters.settings.checkpatch.path")

	_, err = p.run(t, &config.CheckpatchSettings{Path: "."})
	require.ErrorContains(t, err, "is not a file")

	write(t, p.dir, "scripts/checkpatch.pl", "")
	t.Setenv("PATH", t.TempDir())

	_, err = p.run(t, nil)
	require.ErrorContains(t, err, "checkpatch.pl needs perl")

	// Nothing to check, nothing needed.
	p.lc.Files = nil
	_, err = p.run(t, nil)
	require.NoError(t, err)
	assert.Empty(t, p.cmds)
}

// Programs of the current directory are not run, also with "." in PATH.
func TestFind_CurrentDirectory(t *testing.T) {
	p := newProject(t, nil, nil)
	write(t, p.dir, "scripts/checkpatch.pl", "")
	program(t, p.dir, "perl")
	t.Chdir(p.dir)
	t.Setenv("PATH", ".")

	_, err := New(nil).find(p.dir)
	require.ErrorIs(t, err, exec.ErrDot)

	if runtime.GOOS != "windows" { // it is no program there
		require.NoError(t, os.RemoveAll(filepath.Join(p.dir, "scripts")))
		program(t, p.dir, "checkpatch.pl")

		_, err = New(nil).find(p.dir)
		require.ErrorIs(t, err, exec.ErrDot)
	}
}

func TestFind(t *testing.T) {
	p := newProject(t, nil, nil)
	above := write(t, p.dir, "scripts/checkpatch.pl", "")
	sub := filepath.Join(p.dir, "drivers", "net")
	require.NoError(t, os.MkdirAll(sub, 0o750))

	_, err := New(nil).find(sub)
	require.ErrorContains(t, err, "no checkpatch.pl", "it may belong to somebody else")

	require.NoError(t, os.Mkdir(filepath.Join(p.dir, ".git"), 0o750))

	s, err := New(nil).find(sub)
	require.NoError(t, err)
	assert.Equal(t, above, s.path)
	assert.Equal(t, p.dir, s.root)

	s, err = New(&config.CheckpatchSettings{Path: "../../scripts/checkpatch.pl"}).find(sub)
	require.NoError(t, err)
	assert.Equal(t, above, s.path)
	assert.Equal(t, sub, s.root)

	if runtime.GOOS == "windows" {
		return
	}

	require.NoError(t, os.Remove(above))

	bin := t.TempDir()
	inPath := program(t, bin, "checkpatch.pl")
	t.Setenv("PATH", os.Getenv("PATH")+string(filepath.ListSeparator)+bin)

	s, err = New(nil).find(sub)
	require.NoError(t, err)
	assert.Equal(t, inPath, s.path)
	assert.Equal(t, sub, s.root)
}

func TestFind_Inputs(t *testing.T) {
	p := newProject(t, nil, nil)

	var err error

	p.dir, err = filepath.EvalSymlinks(p.dir) // of a link the target counts
	require.NoError(t, err)

	want := []string{
		write(t, p.dir, "scripts/checkpatch.pl", ""),
		write(t, p.dir, "scripts/spelling.txt", ""),
		write(t, p.dir, "scripts/const_structs.checkpatch", ""),
	}

	inputs := func() []string {
		s, err := New(nil).find(p.dir)
		require.NoError(t, err)

		var res []string

		for _, f := range s.inputs {
			if !strings.HasPrefix(f, "/usr/") {
				res = append(res, f)
			}
		}

		return res
	}
	assert.Equal(t, want, inputs())

	home := write(t, os.Getenv("HOME"), ".checkpatch.conf", "--strict\n")
	assert.Equal(t, append(want[:3:3], home), inputs())

	types := write(t, p.dir, "types.txt", "")
	conf := write(t, p.dir, ".checkpatch.conf", "# comment\n--typedefsfile=types.txt --strict\n")
	assert.Equal(t, append(want[:3:3], conf, types), inputs(), "the first one wins")
}

// The script puts the name into a shell command.
func TestScriptArg(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root")

	for name, want := range map[string]string{
		"a.c":             "a.c",
		"src/a-b_1.c":     "src/a-b_1.c",
		"-a.c":            "./-a.c",
		"a b.c":           "'a b.c'",
		"$(touch x).c":    "'$(touch x).c'",
		"it's;reboot.c":   `'it'\''s;reboot.c'`,
		"a.c\nreboot":     "'a.c\nreboot'",
		"-`reboot`.c":     "'./-`reboot`.c'",
		"src/ü.c":         "'src/ü.c'",
		"src/a.c|b&c>d.c": "'src/a.c|b&c>d.c'",
	} {
		assert.Equal(t, want, scriptArg(root, filepath.Join(root, name)), name)
	}

	outside := filepath.Join(filepath.Dir(root), "a.c")
	assert.Contains(t, scriptArg(root, outside), filepath.ToSlash(outside))
}

func TestFailures(t *testing.T) {
	f := &failures{}
	require.NoError(t, f.err())

	f.add("b.c", errors.New("x"))
	f.add("a.c", errors.New("y"))
	assert.EqualError(t, f.err(), "can't check a.c: y\ncan't check b.c: x")
}
