package ccwrap

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

// TestMain lets the test binary play every program of a build, so the tests need no compiler:
// the shim, the real compiler ("fake-cc") and the build ("fake-build").
func TestMain(m *testing.M) {
	if code, ok := RunShim(); ok {
		os.Exit(code)
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "fake-cc":
			os.Exit(fakeCC(os.Args[2:]))
		case "fake-build":
			os.Exit(fakeBuild(os.Args[2:]))
		}
	}

	os.Exit(m.Run())
}

// fakeCC prints its arguments and what is left of the shims in its environment, and copies stdin.
// -DEXIT=n sets the exit code.
func fakeCC(args []string) int {
	fmt.Printf("args=%q CC=%s root=%s\n", args, os.Getenv("CC"), os.Getenv(envRoot))
	fmt.Fprint(os.Stderr, "stderr\n")
	_, _ = io.Copy(os.Stdout, os.Stdin)

	for _, a := range args {
		if n, ok := strings.CutPrefix(a, "-DEXIT="); ok {
			code, _ := strconv.Atoi(n)
			return code
		}
	}

	return 0
}

// fakeBuild calls $CC once per argument, all at once, and returns the highest exit code.
// "rm x" removes a file afterwards; "break" makes recording impossible.
func fakeBuild(steps []string) int {
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		code int
	)

	for _, s := range steps {
		if s == "break" {
			_ = os.RemoveAll(filepath.Join(os.Getenv(envRoot), recordsDir))
			continue
		}

		if strings.HasPrefix(s, "rm ") {
			continue
		}

		wg.Go(func() {
			cmd := exec.Command(os.Getenv("CC"), strings.Fields(s)...)
			cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
			_ = cmd.Run()

			mu.Lock()
			defer mu.Unlock()

			code = max(code, cmd.ProcessState.ExitCode())
		})
	}

	wg.Wait()

	for _, s := range steps {
		if name, ok := strings.CutPrefix(s, "rm "); ok {
			_ = os.Remove(name)
		}
	}

	return code
}

// project creates empty files in a new working directory, and a CC that is the fake compiler.
func project(t *testing.T, files ...string) {
	t.Helper()

	self, err := os.Executable()
	require.NoError(t, err)
	t.Setenv("CC", `"`+self+`" fake-cc -DFROM_CC`)

	// Leftovers would show up here.
	tmp := t.TempDir()
	for _, v := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(v, tmp)
	}

	t.Cleanup(func() {
		left, err := os.ReadDir(tmp)
		require.NoError(t, err)
		assert.Empty(t, left)
	})

	t.Chdir(t.TempDir())

	for _, f := range files {
		require.NoError(t, os.WriteFile(f, nil, 0o600))
	}
}

type output struct {
	*Result
	stdout, stderr string
}

func build(t *testing.T, steps ...string) (output, error) {
	t.Helper()

	self, err := os.Executable()
	require.NoError(t, err)

	var stdout, stderr bytes.Buffer

	res, err := Run(Options{
		Method:  MethodShim,
		Output:  compdb.FileName,
		Command: append([]string{self, "fake-build"}, steps...),
		Stdin:   strings.NewReader("input"),
		Stdout:  &stdout,
		Stderr:  &stderr,
		Log:     logutils.NewStderrLog(&stderr, false),
	})

	return output{Result: res, stdout: stdout.String(), stderr: stderr.String()}, err
}

// recorded returns the database as "file: last argument".
func recorded(t *testing.T) []string {
	t.Helper()

	db, err := compdb.Load(compdb.FileName)
	require.NoError(t, err)

	var res []string
	for _, e := range db.Entries {
		res = append(res, e.File+": "+e.Arguments[len(e.Arguments)-1])
	}

	return res
}

func TestRun(t *testing.T) {
	project(t, "a.c")

	cc := os.Getenv("CC")

	res, err := build(t, "-c a.c -DEXIT=0")
	require.NoError(t, err)
	assert.Equal(t, &Result{Recorded: 1, Total: 1}, res.Result)

	// The compiler gets everything as if there were no shim.
	assert.Equal(t, `args=["-DFROM_CC" "-c" "a.c" "-DEXIT=0"] CC=`+cc+" root=\ninput", res.stdout)
	assert.Equal(t, "stderr\n", res.stderr)

	self, err := os.Executable()
	require.NoError(t, err)

	wd, err := os.Getwd()
	require.NoError(t, err)
	wd, err = filepath.EvalSymlinks(wd)
	require.NoError(t, err)

	entries, err := compdb.ReadFragments(compdb.FileName)
	require.NoError(t, err)
	assert.Equal(t, []compdb.Entry{{
		Directory: wd,
		File:      "a.c",
		Output:    "a.o",
		Arguments: []string{self, "fake-cc", "-DFROM_CC", "-c", "a.c", "-DEXIT=0"},
	}}, entries)
}

func TestRun_Incremental(t *testing.T) {
	project(t, "a.c", "b.c", "gone.c", "conftest.c")

	_, err := build(t, "-c a.c -D1")
	require.NoError(t, err)
	_, err = build(t, "-c b.c -D1")
	require.NoError(t, err)
	_, err = build(t, "-c gone.c -D1")
	require.NoError(t, err)
	assert.Equal(t, []string{"a.c: -D1", "b.c: -D1", "gone.c: -D1"}, recorded(t))

	require.NoError(t, os.Remove("gone.c"))

	// A failed build updates the database as well.
	res, err := build(t, "-c a.c -DEXIT=2", "-c conftest.c", "rm conftest.c")
	require.NoError(t, err)
	assert.Equal(t, &Result{ExitCode: 2, Recorded: 1, Total: 2}, res.Result)
	assert.Equal(t, []string{"a.c: -DEXIT=2", "b.c: -D1"}, recorded(t))
}

func TestRun_Parallel(t *testing.T) {
	const n = 40

	var files, steps []string
	for i := range n {
		files = append(files, fmt.Sprintf("f%d.c", i))
		steps = append(steps, "-c "+files[i])
	}

	project(t, files...)

	res, err := build(t, steps...)
	require.NoError(t, err)
	assert.Equal(t, &Result{Recorded: n, Total: n}, res.Result)
}

func TestRun_NoRecords(t *testing.T) {
	project(t)

	res, err := build(t, "--version", "a.o -o app -DEXIT=4")
	require.ErrorIs(t, err, ErrNoRecords)
	assert.Equal(t, &Result{ExitCode: 4}, res.Result)
	assert.NoFileExists(t, compdb.FileName)
}

func TestRun_RecordingFails(t *testing.T) {
	project(t, "a.c")

	res, err := build(t, "break", "-c a.c")
	require.Error(t, err)
	assert.Equal(t, 0, res.ExitCode)
	assert.Contains(t, res.stdout, `"a.c"`)
	assert.Contains(t, res.stderr, "1 compiler calls could not be recorded")
}

func TestRun_MissingCompiler(t *testing.T) {
	project(t, "a.c")
	t.Setenv("CC", "no-such-compiler -m32")

	res, err := build(t, "-c a.c")
	require.NoError(t, err)
	assert.Equal(t, 127, res.ExitCode)
	assert.Contains(t, res.stderr, "no-such-compiler")
}

func TestRun_Launcher(t *testing.T) {
	project(t, "a.c")

	// The test binary is not a real launcher, but only the name counts here.
	self, err := os.Executable()
	require.NoError(t, err)

	ccache := filepath.Join(t.TempDir(), "ccache"+exeSuffix())
	require.NoError(t, copyFile(self, ccache))
	t.Setenv("CC", ccache+" fake-cc -m32")

	res, err := build(t, "-c a.c")
	require.NoError(t, err)
	assert.Contains(t, res.stdout, `args=["-m32" "-c" "a.c"]`)

	entries, err := compdb.ReadFragments(compdb.FileName)
	require.NoError(t, err)
	assert.Equal(t, []string{"fake-cc", "-m32", "-c", "a.c"}, entries[0].Arguments)
}

func TestRun_Errors(t *testing.T) {
	project(t)

	opts := Options{Method: MethodShim, Output: compdb.FileName, Command: []string{"no-such-command"}, Log: logutils.NewStderrLog(io.Discard, false)}

	tests := []struct {
		name    string
		change  func(*Options)
		wantErr string
	}{
		{name: "command", change: func(*Options) {}, wantErr: "no-such-command"},
		{name: "method", change: func(o *Options) { o.Method = "magic" }, wantErr: `unknown method "magic"`},
		{name: "output directory", change: func(o *Options) { o.Output = filepath.Join("none", "x.json") }, wantErr: "none"},
		{name: "malformed output", change: func(o *Options) { o.Output = "bad.json" }, wantErr: "bad.json"},
	}

	require.NoError(t, os.WriteFile("bad.json", []byte("{"), 0o600))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := opts
			tt.change(&o)

			res, err := Run(o)
			require.ErrorContains(t, err, tt.wantErr)
			assert.Nil(t, res)
		})
	}

	t.Run("bear", func(t *testing.T) {
		if _, err := exec.LookPath("bear"); !errors.Is(err, exec.ErrNotFound) {
			t.Skip("bear is installed")
		}

		o := opts
		o.Method = MethodBear

		_, err := Run(o)
		require.ErrorContains(t, err, "bear is not installed")
	})
}

// Builds try flags with "cc -x c /dev/null".
func TestExisting(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.c"), nil, 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "dir.c"), 0o750))

	entries := []compdb.Entry{{Directory: dir, File: "a.c"}, {Directory: dir, File: "gone.c"}, {Directory: dir, File: "dir.c"}, {Directory: dir, File: os.DevNull}}
	assert.Equal(t, entries[:1], existing(entries))
}
