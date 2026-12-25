package typedefstyle

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
)

func TestDefaults(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
	assert.Equal(t, 31, issues[0].Pos.Column)
}

func TestForbid(t *testing.T) {
	const (
		aStruct  = "typedef struct s { int a; } s_t;"
		aUnion   = "typedef union u { int a; } u_t;"
		anEnum   = "typedef enum e { A } e_t;"
		aPointer = "typedef struct s *s_p;"
	)

	sources := map[string]string{
		config.TypedefStruct: aStruct, config.TypedefUnion: aUnion,
		config.TypedefEnum: anEnum, config.TypedefPointer: aPointer,
	}

	for forbid := range sources {
		src := ""

		for kind, line := range sources {
			src += line
			if kind == forbid {
				src += ` // want "hides"`
			}

			src += "\n"
		}

		checkFile(t, src, forbid)
	}

	checkFile(t, aStruct+aUnion+anEnum+aPointer+"\n")
}

func checkFile(t *testing.T, src string, forbid ...string) {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.c"), []byte(src), 0o600))
	analysistest.Run(t, dir, New(&config.TypedefStyleSettings{Forbid: forbid}))
}
