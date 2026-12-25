package enumvalues

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
)

func TestFiles(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New())

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
	assert.Equal(t, 2, issues[0].Pos.Line)
	assert.Equal(t, 2, issues[0].Pos.Column)
	assert.Nil(t, issues[0].Fix)
}

func TestLineEnds(t *testing.T) {
	dir := t.TempDir()
	src := "enum \\\r\n\te {\r\n\t// text\r\n\tA, // want \"^first element 'A' of enum 'e' has no explicit value$\"\r\n\tB\r\n};\r\n"

	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.c"), []byte(src), 0o600))
	analysistest.Run(t, dir, New())
}
