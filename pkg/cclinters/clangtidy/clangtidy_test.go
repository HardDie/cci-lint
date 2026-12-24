package clangtidy

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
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
	"github.com/HardDie/cci-lint/pkg/tools"
)

func write(t *testing.T, path, text string) string {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))

	return path
}

// newContext has a database if there are entries, else only the fallback flags.
func newContext(t *testing.T, dir string, files []string, entries ...compdb.Entry) *linter.Context {
	t.Helper()

	var db *compdb.Database

	if len(entries) > 0 {
		path := filepath.Join(t.TempDir(), compdb.FileName)
		require.NoError(t, compdb.Write(path, entries))

		var err error
		db, err = compdb.Load(path)
		require.NoError(t, err)
	}

	fallback, err := ccflags.NewFallback(config.Fallback{}, dir, ccsyntax.Languages{})
	require.NoError(t, err)

	return &linter.Context{
		Files: files, Flags: ccflags.NewResolver(db, fallback), Pool: toolrun.NewPool(4), BaseDir: dir,
		Tools: map[string]tools.Program{toolName: {Name: toolName, Path: "clang-tidy"}},
		Log:   logutils.NewStderrLog(&bytes.Buffer{}, false),
	}
}

func testdata(t *testing.T, name string) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)

	return data
}

func option(args []string, name string) string {
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, name+"="); ok {
			return v
		}
	}

	return ""
}

func TestParse(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.c")
	want := []result.Issue{
		{
			FromLinter: "clang-tidy", Severity: "warning",
			Text: "an assignment within an 'if' condition is bug-prone (bugprone-assignment-in-if-condition)",
			Pos:  result.Position{Filename: filepath.Join(dir, "h.h"), Line: 2, Column: 38},
		},
		{
			FromLinter: "clang-tidy", Severity: "warning",
			Text: "declaration uses identifier '_Bad', which is a reserved identifier " +
				"(bugprone-reserved-identifier,cert-dcl37-c,cert-dcl51-cpp)",
			Pos: result.Position{Filename: a, Line: 2, Column: 19},
		},
		{
			FromLinter: "clang-tidy", Severity: "warning",
			Text: "unmatched 'NOLINTBEGIN' comment without a subsequent 'NOLINTEND' comment (clang-tidy-nolint)",
			Pos:  result.Position{Filename: a, Line: 3, Column: 3},
		},
		{
			FromLinter: "clang-tidy", Severity: "warning",
			Text: "Dereference of null pointer (loaded from variable 'p') (clang-analyzer-core.NullDereference)",
			Pos:  result.Position{Filename: a, Line: 4, Column: 67},
		},
		{
			FromLinter: "typecheck", Severity: "error",
			Text: "use of undeclared identifier 'nope'",
			Pos:  result.Position{Filename: a, Line: 5, Column: 22},
		},
		{
			FromLinter: "typecheck", Severity: "error",
			Text: "call to undeclared function 'f'; ISO C99 and later do not support implicit function declarations " +
				"(-Wimplicit-function-declaration)",
			Pos: result.Position{Filename: a, Line: 6, Column: 22},
		},
		{
			FromLinter: "clang-tidy", Severity: "warning",
			Text: "unused variable 'unused' (clang-diagnostic-unused-variable)",
			Pos:  result.Position{Filename: a, Line: 7, Column: 20},
		},
	}

	lf := testdata(t, "findings.txt")
	lf = bytes.ReplaceAll(lf, []byte("\r\n"), []byte("\n")) // git may have changed it on Windows

	for name, stdout := range map[string][]byte{
		"lf": lf, "crlf": bytes.ReplaceAll(lf, []byte("\n"), []byte("\r\n")),
	} {
		t.Run(name, func(t *testing.T) {
			r, err := parse(&toolrun.Output{Stdout: stdout, ExitCode: 1}, dir)
			require.NoError(t, err)
			assert.Equal(t, want, r.issues)
			assert.Equal(t, []string{
				"unknown argument: '-fbogus'", "unsupported argument 'bogus' to option '-march='",
			}, r.ignoredFlags)
		})
	}
}

func TestParse_Failures(t *testing.T) {
	const flag = "error: unknown argument: '-fbogus' [clang-diagnostic-error]\n"

	for name, tt := range map[string]struct {
		out  toolrun.Output
		want string // "" means no error
	}{
		"clean":        {toolrun.Output{}, ""},
		"unknown flag": {toolrun.Output{Stdout: []byte(flag), ExitCode: 1}, ""},
		"no output": {
			toolrun.Output{Stderr: []byte("boom"), ExitCode: 1}, "clang-tidy failed with exit code 1: boom",
		},
		"only warnings": {
			toolrun.Output{Stdout: []byte("a.c:1:1: warning: x [bugprone-x]\n"), Stderr: []byte("boom"), ExitCode: 3},
			"clang-tidy failed with exit code 3: boom",
		},
		"too many errors": {toolrun.Output{Stdout: []byte("a.c:1:1: error: x [clang-diagnostic-error]\n" +
			"error: too many errors emitted, stopping now [clang-diagnostic-error]\n"), ExitCode: 1}, ""},
		"no input": {
			toolrun.Output{Stdout: testdata(t, "no-input.txt"), ExitCode: 1},
			"clang-tidy can't check the file: no input files; no such file or directory: '/src/none.c'",
		},
		"bad config, exit code 0": {
			toolrun.Output{Stderr: testdata(t, "bad-config.txt")},
			"bad clang-tidy config: /src/.clang-tidy:1:1: error: unknown key 'Bogus'",
		},
		"bad config, no message": {
			toolrun.Output{Stderr: []byte("Error parsing x: y"), ExitCode: 1},
			"clang-tidy failed with exit code 1: Error parsing x: y",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parse(&tt.out, t.TempDir())
			if tt.want == "" {
				require.NoError(t, err)
			} else {
				require.EqualError(t, err, tt.want)
			}
		})
	}
}

func TestChecksFor(t *testing.T) {
	const noCompiler = "-clang-diagnostic-*"

	defaults := "-*," + strings.Join(DefaultChecks, ",")

	for name, tt := range map[string]struct {
		root, sub string // .clang-tidy files, "" means none
		settings  []string
		want      string
	}{
		"no file":               {want: defaults + "," + noCompiler},
		"no file, settings":     {settings: []string{"-*", "misc-*"}, want: defaults + ",-*,misc-*," + noCompiler},
		"file":                  {root: "Checks: '-*,misc-*'\n", settings: []string{"cert-*"}, want: "cert-*," + noCompiler},
		"file in parent":        {root: "---\r\nChecks:\r\n  - misc-*\r\n", want: noCompiler},
		"flow style":            {root: `{FormatStyle: none, "Checks": "*"}`, want: noCompiler},
		"empty file is skipped": {root: "Checks: '*'", sub: "\x00empty", want: noCompiler},
		"no Checks key":         {sub: "# Checks: x\nCheckOptions: {}\n", root: "Checks: '*'", want: defaults + "," + noCompiler},
		"inherits Checks":       {sub: "InheritParentConfig: true\n", root: "Checks: '*'", want: noCompiler},
		"inherits nothing":      {sub: "InheritParentConfig: true\n", want: defaults + "," + noCompiler},
		"compiler warnings named": {
			root: "Checks: '*'", settings: []string{"clang-diagnostic-shadow"}, want: "clang-diagnostic-shadow",
		},
		"compiler warnings disabled": {
			root: "Checks: '*'", settings: []string{"-clang-diagnostic-shadow"}, want: "-clang-diagnostic-shadow," + noCompiler,
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for path, text := range map[string]string{configName: tt.root, "sub/" + configName: tt.sub} {
				if text != "" {
					write(t, filepath.Join(dir, path), strings.TrimPrefix(text, "\x00empty"))
				}
			}

			got, err := New(&config.ClangTidySettings{Checks: tt.settings}).checksFor(filepath.Join(dir, "sub", "a.c"), "")
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestRun_ConfigFile(t *testing.T) {
	dir := t.TempDir()
	file := write(t, filepath.Join(dir, "a.c"), "")
	path := write(t, filepath.Join(dir, "conf", "tidy.yml"), "Checks: '*'\n")

	lc := newContext(t, dir, []string{file})
	lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		assert.Equal(t, path, option(cmd.Args, "--config-file"))
		assert.Equal(t, "-clang-diagnostic-*", option(cmd.Args, "--checks"))

		return &toolrun.Output{}, nil
	}

	for _, name := range []string{"conf/tidy.yml", path} {
		_, err := New(&config.ClangTidySettings{ConfigFile: name}).Run(t.Context(), lc)
		require.NoError(t, err)
	}

	lc.Pool.Exec = nil // must not be called

	_, err := New(&config.ClangTidySettings{ConfigFile: "none.yml"}).Run(t.Context(), lc)
	require.ErrorContains(t, err, "linters.settings.clang-tidy.config-file: ")
	require.ErrorIs(t, err, os.ErrNotExist)

	_, err = New(&config.ClangTidySettings{ConfigFile: "conf"}).Run(t.Context(), lc)
	require.ErrorContains(t, err, "is a directory")
}

func TestRun_Databases(t *testing.T) {
	dir := t.TempDir()
	one, two := write(t, filepath.Join(dir, "one.c"), ""), write(t, filepath.Join(dir, "two.c"), "")
	header := write(t, filepath.Join(dir, "h.h"), "")
	b1, b2 := filepath.Join(dir, "b1"), filepath.Join(dir, "b2")

	lc := newContext(t, dir, []string{header, one, two},
		compdb.Entry{Directory: b1, File: "../one.c", Arguments: []string{"gcc", "-DA", "-Werror", "-c", "../one.c", "-o", "a.o"}},
		compdb.Entry{Directory: b1, File: "../one.c", Arguments: []string{"gcc", "-DB", "-c", "../one.c"}},
		compdb.Entry{Directory: b2, File: "../one.c", Arguments: []string{"gcc", "-DC", "-c", "../one.c"}},
		compdb.Entry{Directory: b2, File: "../two.c", Arguments: []string{"gcc", "-c", "../two.c"}},
	)

	var (
		mu   sync.Mutex
		got  []string
		dirs []string
	)

	lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		mu.Lock()
		defer mu.Unlock()

		file, dbDir := cmd.Args[len(cmd.Args)-1], cmd.Args[1]
		dirs = append(dirs, dbDir)

		db, err := compdb.Load(filepath.Join(dbDir, compdb.FileName))
		if err != nil {
			return nil, err
		}

		call := filepath.Base(file)
		for _, e := range db.Lookup(file) {
			call += " [" + filepath.Base(e.Directory) + " " + strings.Join(e.Arguments, " ") + "]"
		}

		got = append(got, call)

		return &toolrun.Output{Stdout: []byte("../h.h:1:1: warning: x [bugprone-x]\n")}, nil
	}

	issues, err := New(nil).Run(t.Context(), lc)
	require.NoError(t, err)

	slices.Sort(got)
	assert.Equal(t, []string{
		"one.c [b1 gcc -DA ../one.c] [b1 gcc -DB ../one.c]",
		"one.c [b2 gcc -DC ../one.c]",
		"two.c [b2 gcc ../two.c]",
	}, got)
	assert.Equal(t, []result.Issue{{
		FromLinter: "clang-tidy", Text: "x (bugprone-x)", Severity: "warning",
		Pos: result.Position{Filename: header, Line: 1, Column: 1},
	}}, issues, "once, with the path of lc.Files")

	for _, d := range dirs {
		assert.NoDirExists(t, d)
	}
}

func TestRun_Errors(t *testing.T) {
	dir := t.TempDir()

	var files []string
	for _, name := range []string{"badconf1.c", "badconf2.c", "crash.c", "flags.c", "foreign.c", "ok.c"} {
		files = append(files, write(t, filepath.Join(dir, name), ""))
	}

	var log bytes.Buffer

	lc := newContext(t, dir, files)
	lc.Log = logutils.NewStderrLog(&log, true)

	errCrash := errors.New("signal: segmentation fault")
	sys := filepath.Join(dir, "sys.h")
	lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		switch filepath.Base(cmd.Args[len(cmd.Args)-1]) {
		case "crash.c":
			return nil, errCrash
		case "flags.c":
			return &toolrun.Output{ExitCode: 1, Stdout: []byte(
				"error: unknown argument: '-fx' [clang-diagnostic-error]\nerror: invalid value 'y' in '-std=y' [clang-diagnostic-error]\n")}, nil
		case "foreign.c":
			return &toolrun.Output{ExitCode: 1, Stdout: []byte(
				sys + ":3:1: error: broken [clang-diagnostic-error]\n" + sys + ":4:1: error: more [clang-diagnostic-error]\n")}, nil
		case "ok.c":
			return &toolrun.Output{ExitCode: 1, Stdout: []byte(
				sys + ":3:1: error: broken [clang-diagnostic-error]\nok.c:2:1: error: own [clang-diagnostic-error]\n")}, nil
		default:
			return &toolrun.Output{Stderr: testdata(t, "bad-config.txt")}, nil
		}
	}

	issues, err := New(nil).Run(t.Context(), lc)
	require.ErrorIs(t, err, errCrash)
	require.EqualError(t, err, files[0]+" (and 1 more): bad clang-tidy config: /src/.clang-tidy:1:1: error: unknown key 'Bogus'\n"+
		files[2]+": signal: segmentation fault")

	assert.Equal(t, []result.Issue{
		{FromLinter: "typecheck", Text: "own", Severity: "error", Pos: result.Position{Filename: files[5], Line: 2, Column: 1}},
		{FromLinter: "typecheck", Text: "error in sys.h:3: broken", Severity: "error", Pos: result.Position{Filename: files[4], Line: 1}},
	}, issues)

	assert.Contains(t, log.String(), "INFO")
	assert.Contains(t, log.String(), "ignores a compiler flag: unknown argument: '-fx'")
	assert.Contains(t, log.String(), "WARN")
	assert.Contains(t, log.String(), "ignores a compiler flag: invalid value 'y' in '-std=y'")
}

func TestRun_NoFilesAndCanceled(t *testing.T) {
	dir := t.TempDir()

	issues, err := New(nil).Run(t.Context(), newContext(t, dir, nil))
	require.NoError(t, err)
	assert.Empty(t, issues)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = New(nil).Run(ctx, newContext(t, dir, []string{filepath.Join(dir, "a.c")}))
	require.Equal(t, context.Canceled, err)
}

func TestNew(t *testing.T) {
	assert.Equal(t, "clang-tidy", New(nil).Name())
	assert.NotEmpty(t, New(nil).Desc())
}
