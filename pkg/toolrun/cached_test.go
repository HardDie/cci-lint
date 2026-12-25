package toolrun

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/cache"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

// project is a source with a header, and a fake tool that prints the path of its temp file.
type project struct {
	t     *testing.T
	dir   string
	runs  int
	code  int
	after func() // while the tool runs
}

func newProject(t *testing.T) *project {
	t.Helper()
	t.Setenv(cache.EnvDir, filepath.Join(t.TempDir(), "results"))

	p := &project{t: t, dir: t.TempDir()}
	p.write("src/a.c", "#include \"a.h\"\n")
	p.write("src/a.h", "int a;\n")
	p.write(".config", "x")

	return p
}

func (p *project) write(name, text string) {
	path := filepath.Join(p.dir, filepath.FromSlash(name))
	require.NoError(p.t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(p.t, os.WriteFile(path, []byte(text), 0o600))
}

// call is one run of cci-lint: a new Cache each time.
func (p *project) call(change func(*Call)) (*Output, *Call) {
	p.t.Helper()

	log := logutils.NewStderrLog(&bytes.Buffer{}, true)
	store, err := cache.Open(log)
	require.NoError(p.t, err)

	var (
		c    = NewCache(store, "v1", log)
		temp = filepath.Join(p.t.TempDir(), "temp")
		pool = NewPool(1)
	)

	call := &Call{
		Cmd: Cmd{Path: "tool", Args: []string{"-p", temp}, Dir: p.dir}, Version: "1",
		Entries:     []compdb.Entry{{Directory: p.dir, File: "src/a.c", Arguments: []string{"cc", "-c", "src/a.c"}}},
		ConfigNames: []string{".config"}, Temp: []string{temp}, Written: temp + ".out",
		Usable: func(out *Output) bool { return out.ExitCode < 2 },
	}
	if change != nil {
		change(call)
	}

	pool.Exec = func(_ context.Context, cmd Cmd) (*Output, error) {
		p.runs++

		if p.after != nil {
			p.after()
		}

		require.NoError(p.t, os.WriteFile(call.Written, []byte("fix "+temp), 0o600))

		return &Output{Stdout: []byte("see " + temp), Stderr: []byte("e"), ExitCode: p.code}, nil
	}

	out, err := c.Run(p.t.Context(), pool, call)
	require.NoError(p.t, err)
	c.Report()

	assert.Equal(p.t, "see "+temp, string(out.Stdout))

	data, err := os.ReadFile(call.Written)
	require.NoError(p.t, err)
	assert.Equal(p.t, "fix "+temp, string(data))

	return out, call
}

func TestCache_Reuses(t *testing.T) {
	p := newProject(t)
	p.code = 1

	p.call(nil)
	out, _ := p.call(nil)
	assert.Equal(t, 1, p.runs)
	assert.Equal(t, 1, out.ExitCode)
	assert.Equal(t, "e", string(out.Stderr))
}

func TestCache_Invalidates(t *testing.T) {
	for name, change := range map[string]func(p *project, c *Call){
		"source":     func(p *project, _ *Call) { p.write("src/a.c", "#include \"a.h\"\n\n") },
		"header":     func(p *project, _ *Call) { p.write("src/a.h", "int b;\n") },
		"config":     func(p *project, _ *Call) { p.write(".config", "y") },
		"new config": func(p *project, _ *Call) { p.write("src/.config", "") },
		"flags":      func(_ *project, c *Call) { c.Entries[0].Arguments = []string{"cc", "-DX", "-c", "src/a.c"} },
		"argument":   func(_ *project, c *Call) { c.Args = append(c.Args, "-x") },
		"version":    func(_ *project, c *Call) { c.Version = "2" },
		"stdin":      func(_ *project, c *Call) { c.Stdin = []byte("x") },
		"env":        func(_ *project, c *Call) { c.Env = []string{"A=1"} },
		"content":    func(_ *project, c *Call) { c.Content = []string{"x"} },
		"input":      func(p *project, c *Call) { c.Inputs = []string{filepath.Join(p.dir, "src/a.h.txt")} },
		"cpath":      func(p *project, _ *Call) { p.t.Setenv("CPATH", "/x") },
	} {
		t.Run(name, func(t *testing.T) {
			p := newProject(t)
			p.call(nil)
			p.call(func(c *Call) { change(p, c) })
			assert.Equal(t, 2, p.runs)
		})
	}
}

func TestCache_NotKept(t *testing.T) {
	for name, tt := range map[string]struct {
		code   int
		after  func(p *project)
		change func(*Call)
	}{
		"failure":          {code: 2},
		"changed meantime": {after: func(p *project) { p.write("src/a.h", "int changed;\n") }},
		"unknown inputs":   {change: func(c *Call) { c.Entries[0].Arguments = []string{"cc", "@args"} }},
		"no program":       {change: func(c *Call) { c.Version, c.Path = "", "cci-lint-no-such-tool" }},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProject(t)
			p.code = tt.code

			if tt.after != nil {
				p.after = func() { tt.after(p) }
			}

			p.call(tt.change)
			p.write("src/a.h", "int a;\n")
			p.call(tt.change)
			assert.Equal(t, 2, p.runs)
		})
	}
}

func TestIdentify(t *testing.T) {
	cmd := self(t, "0")
	t.Setenv(envPlayTool, "0")

	assert.Contains(t, identify(t.Context(), cmd.Path), "out --version")
	assert.Empty(t, identify(t.Context(), "cci-lint-no-such-tool"))
}

func TestCache_Nil(t *testing.T) {
	var c *Cache

	pool := NewPool(1)
	pool.Exec = func(context.Context, Cmd) (*Output, error) { return &Output{ExitCode: 3}, nil }

	out, err := c.Run(t.Context(), pool, &Call{})
	require.NoError(t, err)
	assert.Equal(t, 3, out.ExitCode)

	c.Report()
	c.Trim()

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte("123"), 0o600))
	assert.Equal(t, int64(3), c.Cost(&compdb.Entry{File: path}))
	assert.Zero(t, c.Cost(&compdb.Entry{File: path + "x"}))
}

func TestPool_Limits(t *testing.T) {
	pool := NewPool(1)
	cmd := self(t, "hang")

	pool.Limits.Default = 100 * time.Millisecond
	_, err := pool.Observe(func(time.Duration) {}).Run(t.Context(), cmd)
	require.ErrorIs(t, err, ErrTimeout)
	require.ErrorContains(t, err, "killed after the time limit of 100ms")

	// The end of the run is something else.
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	_, err = pool.Run(ctx, cmd)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.NotErrorIs(t, err, ErrTimeout)

	limits := Limits{Default: 1, ByPath: map[string]time.Duration{"a": 2, "b": 0}}
	for want, cmd := range map[time.Duration]Cmd{1: {Path: "x"}, 2: {Path: "a"}, 3: {Path: "a", Timeout: 3}} {
		assert.Equal(t, want, limits.of(&cmd))
	}

	assert.Zero(t, limits.of(&Cmd{Path: "b"}))
	assert.Zero(t, limits.of(&Cmd{Path: "a", Timeout: NoTimeout}))
}

func TestPool_Do(t *testing.T) {
	var (
		none   *Pool
		called int
	)

	require.NoError(t, none.Do(t.Context(), func() { called++ }))

	pool := NewPool(1)
	require.NoError(t, pool.Do(t.Context(), func() {
		called++

		ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
		defer cancel()

		require.ErrorIs(t, pool.Do(ctx, func() { called++ }), context.DeadlineExceeded, "the slot is taken")
	}))
	assert.Equal(t, 2, called)
}

func TestForEachBy(t *testing.T) {
	var started []string

	issues, err := ForEachBy(t.Context(), NewPool(1), []string{"a", "ccc", "bb", "ddd"},
		func(s string) int64 { return int64(len(s)) },
		func(_ context.Context, s string) ([]result.Issue, error) {
			started = append(started, s)
			return []result.Issue{{Text: s}}, nil
		})
	require.NoError(t, err)
	assert.Equal(t, []string{"ccc", "ddd", "bb", "a"}, started)
	assert.Equal(t, []result.Issue{{Text: "a"}, {Text: "ccc"}, {Text: "bb"}, {Text: "ddd"}}, issues)
}
