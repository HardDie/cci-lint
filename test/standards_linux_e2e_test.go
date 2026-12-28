//go:build e2e

package test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_PresetLinux(t *testing.T) {
	dir := copyProject(t, "linux-kernel")

	// The parts of the preset that run tools are in TestExternal_PresetLinux.
	config, err := os.ReadFile(filepath.Join(dir, ".cci-lint.yml"))
	require.NoError(t, err)

	config = append(config, "  disable: [clang-tidy, identifier-naming]\nformatters:\n  disable: [clang-format]\n"...)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cci-lint.yml"), config, 0o600))

	r := cciLint(t, dir, "run", "drivers/kernel.h", "drivers/ring.h", "drivers/ring.c")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	r = cciLint(t, dir, "run", "--uniq-by-line=false")
	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "linux-kernel.text", r.stdout)
}
