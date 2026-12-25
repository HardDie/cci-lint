//go:build e2e

package test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_Names(t *testing.T) {
	dir := copyProject(t, "names")

	// Not in the fixture: tools and reviewers warn about files with such characters.
	hidden := "int admin; /* \u202e } \u2066 if (admin) \u2069 */\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "hidden.c"), []byte(hidden), 0o600))

	r := cciLint(t, dir, "run", "src/clean.c")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	r = cciLint(t, dir, "run")
	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "names.text", r.stdout)
}

func TestRun_FixRepeatedWords(t *testing.T) {
	dir := copyProject(t, "names")

	r := cciLint(t, dir, "run", "--fix", "src/names.c")
	assert.Equal(t, 1, r.code, r.stderr)
	assert.NotContains(t, r.stdout, "repeated-words")

	src, err := os.ReadFile(filepath.Join(dir, "src", "names.c"))
	require.NoError(t, err)
	assert.Contains(t, string(src), "/* Sends the packet to\n * the server. */\n")
}
