package memberorder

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
	analysistest.Run(t, "testdata", New(nil), "order.cpp", "conditional.cpp", "macros.cpp", "plain.h")
}

func TestVariablesLast(t *testing.T) {
	analysistest.Run(t, "testdata", New(&config.MemberOrderSettings{
		Access: []string{"private", "public"}, Variables: config.VariablesLast,
	}), "last.cpp")
}

func TestAny(t *testing.T) {
	dir := t.TempDir()
	src := "class A {\n\tvoid F();\n\tint a;\n\tfriend class B;\npublic:\n\tint b;\n};\r\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.cpp"), []byte(src), 0o600))

	assert.Empty(t, analysistest.Run(t, dir, New(&config.MemberOrderSettings{Variables: config.VariablesAny})))
}
