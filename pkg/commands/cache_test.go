package commands

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/HardDie/cci-lint/pkg/cache"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
	"github.com/HardDie/cci-lint/pkg/tools"
)

func TestCache(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "results")
	t.Setenv(cache.EnvDir, dir)
	project(t, map[string]string{"a.c": "/*" + strings.Repeat("a", 200) + "*/\n"})

	code, out, errOut := run("cache", "status")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.Equal(t, "Dir: "+dir+"\nResults: 0\nSize: 0.0 MB\n", out)

	args := []string{"run", "--default=none", "-E", "line-length", "-v"}

	_, first, errOut := run(append(args, "--no-cache")...)
	assert.NotContains(t, errOut, "results reused")
	assert.NoDirExists(t, dir)

	_, again, errOut := run(args...)
	assert.Contains(t, errOut, "cache: 0 results reused, 1 new")
	assert.Equal(t, first, again)

	code, again, errOut = run(args...)
	assert.Equal(t, exitcodes.IssuesFound, code)
	assert.Contains(t, errOut, "cache: 1 results reused, 0 new")
	assert.Equal(t, first, again)

	_, out, _ = run("cache", "status")
	assert.Contains(t, out, "Results: 1\n")

	code, _, errOut = run("cache", "clean")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.NoDirExists(t, dir)
}

func TestCache_BadDirectory(t *testing.T) {
	t.Setenv(cache.EnvDir, "relative")
	project(t, map[string]string{"a.c": "int a;\n"})

	for _, name := range []string{"status", "clean"} {
		code, _, errOut := run("cache", name)
		assert.Equal(t, exitcodes.Failure, code)
		assert.Contains(t, errOut, "CCI_LINT_CACHE_DIR must be an absolute path")
	}

	code, _, errOut := run("run", "--default=none", "-E", "line-length")
	assert.Equal(t, exitcodes.Success, code, "linting works without a cache")
	assert.Contains(t, errOut, "results are not cached")
}

// limitLinter fails as a tool that takes too long.
type limitLinter struct{ toolLinter }

func (l *limitLinter) Run(_ context.Context, lc *linter.Context) ([]result.Issue, error) {
	return []result.Issue{{FromLinter: l.name, Text: "found", Pos: result.Position{Filename: lc.Files[0], Line: 1}}}, toolrun.ErrTimeout
}

func TestRun_ToolTimeout(t *testing.T) {
	e := newToolsEnv(t)
	e.linters = fakeBuilder{linter.NewConfig(&limitLinter{toolLinter{name: "slow"}}).WithGroups(config.GroupStandard)}
	project(t, map[string]string{"a.c": "int a;\n"})

	code, out, errOut := e.run("run")
	assert.Equal(t, exitcodes.Timeout, code)
	assert.Contains(t, out, "found", "other results are reported")
	assert.Contains(t, errOut, "see tools.timeout")
}

func TestNewPool(t *testing.T) {
	cfg := config.NewDefault()
	cfg.Tools.Timeout = time.Minute
	other := time.Hour
	cfg.Tools.ByName = map[string]config.Tool{"b": {Timeout: &other}}

	pool := newPool(cfg, map[string]tools.Program{"a": {Path: "/a"}, "b": {Path: "/b"}})
	assert.Equal(t, toolrun.Limits{Default: time.Minute, ByPath: map[string]time.Duration{"/a": time.Minute, "/b": time.Hour}}, pool.Limits)
}
