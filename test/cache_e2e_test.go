//go:build e2e && integration

package test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

// With the real tools, a run from the cache must say the same as the first one, and see changes.
func TestExternal_Cache(t *testing.T) {
	dir := copyProject(t, "external")
	env := append(slices.Clone(userEnv), "CCI_LINT_CACHE_DIR="+filepath.Join(t.TempDir(), "results"))
	args := []string{"run", "-E", "include-cleaner", "-v"}

	first := runBinary(t, dir, env, args...)
	assert.Equal(t, 1, first.code, first.stderr)
	assert.Contains(t, first.stderr, "cache: 0 results reused")

	second := runBinary(t, dir, env, args...)
	assert.Equal(t, first.stdout, second.stdout)
	assert.Equal(t, first.code, second.code)
	assert.Regexp(t, `cache: [1-9]\d* results reused, 0 new, 0 calls can't be cached`, second.stderr)

	// The header is not on the command line of any tool.
	writeFile(t, filepath.Join(dir, "include", "shape.h"), "#error changed\n")

	third := runBinary(t, dir, env, args...)
	assert.Contains(t, third.stdout, "changed")
	assert.NotEqual(t, first.stdout, third.stdout)

	uncached := runBinary(t, dir, env, append(args, "--no-cache")...)
	assert.Equal(t, uncached.stdout, third.stdout)
}
