//go:build e2e

package test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompdbDetect(t *testing.T) {
	dir := t.TempDir()

	r := cciLint(t, dir, "compdb", "detect")
	assert.Equal(t, 3, r.code)
	assert.Empty(t, r.stdout)
	assert.Contains(t, r.stderr, "cci-lint compdb synth")

	for _, f := range []string{"CMakeLists.txt", "Makefile"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, f), nil, 0o600))
	}

	r = cciLint(t, dir, "compdb", "detect")
	assert.Equal(t, 0, r.code, r.stderr)
	assert.Contains(t, r.stdout, "CMake (found CMakeLists.txt)\n")
	assert.Contains(t, r.stdout, " -DCMAKE_EXPORT_COMPILE_COMMANDS=ON\n")
	assert.Contains(t, r.stdout, "    cci-lint compdb wrap -- make\n")
}
