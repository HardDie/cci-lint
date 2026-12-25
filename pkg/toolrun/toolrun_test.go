package toolrun

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/result"
)

const envPlayTool = "CCI_LINT_TOOLRUN_TEST_EXIT"

// The test binary plays the tool.
func TestMain(m *testing.M) {
	if v, ok := os.LookupEnv(envPlayTool); ok {
		if v == "hang" {
			time.Sleep(time.Minute)
		}

		_, _ = os.Stdout.WriteString("out " + strings.Join(os.Args[1:], " ") + " " + os.Getenv("LC_ALL"))
		_, _ = os.Stderr.WriteString("err")
		code, _ := strconv.Atoi(v)
		os.Exit(code)
	}

	os.Exit(m.Run())
}

func self(t *testing.T, mode string) Cmd {
	t.Helper()

	exe, err := os.Executable()
	require.NoError(t, err)

	return Cmd{Path: exe, Args: []string{"a", "b"}, Env: []string{envPlayTool + "=" + mode}}
}

func TestPool_Run(t *testing.T) {
	for _, p := range []*Pool{nil, NewPool(1)} {
		out, err := p.Run(context.Background(), self(t, "3"))
		require.NoError(t, err)
		assert.Equal(t, 3, out.ExitCode)
		assert.Equal(t, "out a b C", string(out.Stdout))
		assert.Equal(t, "err", string(out.Stderr))
		require.EqualError(t, out.Failure("tool"), "tool failed with exit code 3: err")
	}
}

func TestPool_RunErrors(t *testing.T) {
	_, err := NewPool(1).Run(context.Background(), Cmd{Path: filepath.Join(t.TempDir(), "missing")})
	require.Error(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	_, err = NewPool(1).Run(ctx, self(t, "hang"))
	require.ErrorIs(t, err, context.DeadlineExceeded)

	_, err = NewPool(1).Run(ctx, self(t, "0"))
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestPool_Limit(t *testing.T) {
	var running, peak atomic.Int32

	p := NewPool(2)
	p.Exec = func(context.Context, Cmd) (*Output, error) {
		n := running.Add(1)
		for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
		}

		time.Sleep(5 * time.Millisecond)
		running.Add(-1)

		return &Output{}, nil
	}

	// Two linters share one pool.
	done := make(chan error, 2)

	for range 2 {
		go func() {
			_, err := ForEach(context.Background(), p, make([]int, 10), func(ctx context.Context, _ int) ([]result.Issue, error) {
				_, err := p.Run(ctx, Cmd{})
				return nil, err
			})
			done <- err
		}()
	}

	require.NoError(t, <-done)
	require.NoError(t, <-done)
	assert.Equal(t, int32(2), peak.Load())
}

func TestPool_Observe(t *testing.T) {
	var none *Pool

	assert.Nil(t, none.Observe(nil))

	pool := NewPool(1)
	pool.Exec = func(context.Context, Cmd) (*Output, error) {
		time.Sleep(time.Millisecond)
		return &Output{ExitCode: 3}, nil
	}

	var times []time.Duration

	observed := pool.Observe(func(d time.Duration) { times = append(times, d) })
	assert.Equal(t, pool.size(), observed.size())

	out, err := observed.Run(t.Context(), Cmd{})
	require.NoError(t, err)
	assert.Equal(t, 3, out.ExitCode)
	require.Len(t, times, 1)
	assert.Positive(t, times[0])
}

func TestForEach(t *testing.T) {
	errOdd := errors.New("odd")

	issues, err := ForEach(context.Background(), NewPool(4), []int{1, 2, 3, 4}, func(_ context.Context, i int) ([]result.Issue, error) {
		if i == 3 {
			return nil, errOdd
		}

		return []result.Issue{{Text: strconv.Itoa(i)}}, nil
	})
	require.ErrorIs(t, err, errOdd)
	assert.Equal(t, []result.Issue{{Text: "1"}, {Text: "2"}, {Text: "4"}}, issues)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = ForEach(ctx, nil, []int{1, 2}, func(context.Context, int) ([]result.Issue, error) {
		t.Error("must not be called")
		return nil, nil
	})
	require.Equal(t, context.Canceled, err)

	issues, err = ForEach(context.Background(), nil, nil, func(context.Context, int) ([]result.Issue, error) { return nil, nil })
	require.NoError(t, err)
	assert.Empty(t, issues)
}

func TestOutput_Failure(t *testing.T) {
	out := Output{Stdout: []byte("1\n2\n3\n4\n5\n6\n"), Stderr: []byte(" \n"), ExitCode: 1}
	require.EqualError(t, out.Failure("x"), "x failed with exit code 1: 1\n2\n3\n4\n5\n...")
	assert.EqualError(t, (&Output{ExitCode: 2}).Failure("x"), "x failed with exit code 2")
}

func TestParseDiagnostics(t *testing.T) {
	dir := t.TempDir()
	abs := filepath.Join(dir, "sub", "b.h")

	got := ParseDiagnostics([]byte("In file included from a.c:1:\n"+
		"a.c:4:5: warning: unused variable 'x' [-Wunused-variable]\n"+
		"    4 |     int x;\n"+
		abs+":1:2: fatal error: 'q.h' file not found\r\n"+
		"a.c:7: error: no column [3]\n"+
		"a.c:8:1: warning: zero [clang-analyzer-core.DivideZero,cert-x]\n"+
		"a.c:8:2: note: see here\n"+
		"a.c:9:1: warning: bad format [-Wformat=]\n"+
		"clang: error: no input files\n"), dir)

	a := filepath.Join(dir, "a.c")
	assert.Equal(t, []Diagnostic{
		{File: a, Line: 4, Column: 5, Severity: SeverityWarning, Message: "unused variable 'x'", Flag: "-Wunused-variable"},
		{File: abs, Line: 1, Column: 2, Severity: SeverityError, Message: "'q.h' file not found"},
		{File: a, Line: 7, Severity: SeverityError, Message: "no column [3]"},
		{File: a, Line: 8, Column: 1, Severity: SeverityWarning, Message: "zero", Flag: "clang-analyzer-core.DivideZero,cert-x"},
		{File: a, Line: 8, Column: 2, Severity: SeverityNote, Message: "see here"},
		{File: a, Line: 9, Column: 1, Severity: SeverityWarning, Message: "bad format", Flag: "-Wformat="},
	}, got)
}

func TestTempDatabase(t *testing.T) {
	dir, remove, err := TempDatabase([]compdb.Entry{{Directory: t.TempDir(), File: "a.c", Arguments: []string{"cc", "a.c"}}})
	require.NoError(t, err)

	db, err := compdb.Load(filepath.Join(dir, compdb.FileName))
	require.NoError(t, err)
	assert.Len(t, db.Entries, 1)

	remove()
	assert.NoDirExists(t, dir)
}

func TestClangEnv_UserSDK(t *testing.T) {
	t.Setenv("SDKROOT", "/sdk")
	assert.Empty(t, ClangEnv())
}
