package lint

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

type funcLinter struct {
	name string
	run  func(ctx context.Context, lc *linter.Context) ([]result.Issue, error)
}

func (f funcLinter) Name() string { return f.name }
func (funcLinter) Desc() string   { return "test" }
func (f funcLinter) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	return f.run(ctx, lc)
}

func reporting(name string) *linter.Config {
	return linter.NewConfig(funcLinter{name: name, run: func(_ context.Context, lc *linter.Context) ([]result.Issue, error) {
		return []result.Issue{{FromLinter: name, Pos: result.Position{Filename: lc.Files[0]}}}, nil
	}})
}

func newTestRunner() *Runner {
	return NewRunner(logutils.NewStderrLog(&bytes.Buffer{}, true))
}

func TestRunner_CollectsIssues(t *testing.T) {
	issues, err := newTestRunner().Run(context.Background(),
		[]*linter.Config{reporting("a"), reporting("b")},
		&linter.Context{Files: []string{"x.c"}})
	require.NoError(t, err)

	var got []string
	for _, i := range issues {
		got = append(got, i.FromLinter)
	}

	assert.ElementsMatch(t, []string{"a", "b"}, got)
}

func TestRunner_ErrorAndPanicDoNotStopOthers(t *testing.T) {
	failing := linter.NewConfig(funcLinter{name: "failing", run: func(context.Context, *linter.Context) ([]result.Issue, error) {
		return []result.Issue{{FromLinter: "failing"}}, errors.New("boom")
	}})
	panicking := linter.NewConfig(funcLinter{name: "panicking", run: func(context.Context, *linter.Context) ([]result.Issue, error) {
		panic("oops")
	}})

	issues, err := newTestRunner().Run(context.Background(),
		[]*linter.Config{failing, panicking, reporting("ok")},
		&linter.Context{Files: []string{"x.c"}})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "linter failing: boom")
	assert.Contains(t, err.Error(), "linter panicking: panic: oops")
	assert.Len(t, issues, 2, "issues of the failing linter and of ok are kept")
}

// Work in the pool is limited, not the number of linters.
func TestRunner_StartsAllLinters(t *testing.T) {
	var started sync.WaitGroup

	started.Add(4)

	waiting := func(name string) *linter.Config {
		return linter.NewConfig(funcLinter{name: name, run: func(context.Context, *linter.Context) ([]result.Issue, error) {
			started.Done()
			started.Wait()

			return nil, nil
		}})
	}

	_, err := newTestRunner().Run(t.Context(),
		[]*linter.Config{waiting("a"), waiting("b"), waiting("c"), waiting("d")}, &linter.Context{Pool: toolrun.NewPool(1)})
	require.NoError(t, err)
}

func TestRunner_ChildLogger(t *testing.T) {
	var buf bytes.Buffer

	l := linter.NewConfig(funcLinter{name: "named", run: func(_ context.Context, lc *linter.Context) ([]result.Issue, error) {
		lc.Log.Warnf("hello")
		return nil, nil
	}})

	_, err := NewRunner(logutils.NewStderrLog(&buf, false)).Run(context.Background(),
		[]*linter.Config{l}, &linter.Context{Log: logutils.NewStderrLog(&buf, false)})
	require.NoError(t, err)
	assert.Equal(t, "WARN [named] hello\n", buf.String())
}

func TestRunner_Timing(t *testing.T) {
	calling := linter.NewConfig(funcLinter{name: "calling", run: func(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
		_, err := lc.Pool.Run(ctx, toolrun.Cmd{})
		return nil, err
	}})
	lctx := &linter.Context{Files: []string{"x.c"}, Pool: toolrun.NewPool(1), Timing: &linter.Timing{}}
	lctx.Pool.Exec = func(context.Context, toolrun.Cmd) (*toolrun.Output, error) { return &toolrun.Output{}, nil }

	_, err := newTestRunner().Run(context.Background(), []*linter.Config{calling, reporting("a")}, lctx)
	require.NoError(t, err)
	assert.Contains(t, lctx.Timing.All(), "calling")
	assert.NotContains(t, lctx.Timing.All(), "a", "native linters measure themselves")
}
