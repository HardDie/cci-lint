package classheader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
)

func TestClassHeader(t *testing.T) {
	for _, i := range analysistest.Run(t, "testdata", New()) {
		assert.Equal(t, Name, i.FromLinter)
	}
}

func TestCRLF(t *testing.T) {
	src, err := os.ReadFile("testdata/a.cpp")
	require.NoError(t, err)

	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.cpp"), []byte(strings.ReplaceAll(text, "\n", "\r\n")), 0o600))

	assert.NotEmpty(t, analysistest.Run(t, dir, New()))
}
