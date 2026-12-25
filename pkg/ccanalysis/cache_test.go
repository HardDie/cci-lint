package ccanalysis

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/cache"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

func TestLinter_Cache(t *testing.T) {
	t.Setenv(cache.EnvDir, t.TempDir())

	dir := t.TempDir()
	path := filepath.Join(dir, "a.c")
	require.NoError(t, os.WriteFile(path, []byte("int h(void) { return 1 2; }\n"), 0o600))

	var (
		calls int
		fails error
	)

	a := analyzer("a", LoadSyntax, func(p *Pass) error {
		calls++

		p.ReportFix(ccsyntax.Position{Line: 1, Column: 1}, 0, 3, "long", "text")

		return fails
	})
	a.Inputs = []string{"template"}

	// run is one run of cci-lint and returns what it logged.
	run := func(settings string) string {
		var log bytes.Buffer

		logger := logutils.NewStderrLog(&log, false)
		store, err := cache.Open(logger)
		require.NoError(t, err)

		c := toolrun.NewCache(store, "v1", logger)
		c.Settings = settings

		issues, err := NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}, BaseDir: dir, Log: logger, Cache: c})
		require.ErrorIs(t, err, fails)
		require.Len(t, issues, 1)
		assert.Equal(t, "text", issues[0].Text)
		require.NotNil(t, issues[0].Fix)
		assert.Equal(t, "long", issues[0].Fix.Edits[0].NewText)

		return log.String()
	}

	fails = errors.New("boom")
	run("x")
	run("x")
	assert.Equal(t, 2, calls, "failures are not kept")

	fails = nil
	calls = 0
	first := run("x")
	assert.Contains(t, first, "1 of 1 functions were not checked")
	assert.Equal(t, first, run("x"), "the warning is there again")
	assert.Equal(t, 1, calls)

	run("y")
	assert.Equal(t, 2, calls, "other settings")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "template"), []byte("x"), 0o600))
	run("y")
	assert.Equal(t, 3, calls, "another input")

	require.NoError(t, os.WriteFile(path, []byte("int h(void) { return 1 3; }\n"), 0o600))
	run("y")
	assert.Equal(t, 4, calls, "another content")
}
