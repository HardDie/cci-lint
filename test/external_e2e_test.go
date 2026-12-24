//go:build e2e && integration

package test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The real pinned tools; missing ones are downloaded. The sources include no system headers,
// so the result is the same on every OS.
func TestExternal(t *testing.T) {
	dir := copyProject(t, "external")

	// The wording of compilers differs, so compiler-warnings is not in the golden file.
	r := runBinary(t, dir, userEnv, "run", "-D", "compiler-warnings")
	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "external.text", r.stdout)

	r = runBinary(t, dir, userEnv, "run", "--default=none", "-E", "compiler-warnings", "src/area.c", "src/broken.c")
	assert.Equal(t, 1, r.code, r.stderr)
	assert.Contains(t, r.stdout, "src/area.c:7:7: unused variable")
	assert.Contains(t, r.stdout, "(-Wunused-variable) (compiler-warnings)")
	assert.Regexp(t, `src/broken\.c:1:\d+: .*missing.* \(typecheck\)`, r.stdout)
}

func TestExternal_Fmt(t *testing.T) {
	dir := copyProject(t, "external")
	style := filepath.Join(dir, "src", "style.c")

	r := runBinary(t, dir, userEnv, "fmt", "--diff")
	assert.Equal(t, 1, r.code, r.stderr)
	assert.Contains(t, r.stdout, "-int   twice(int x);\n+int twice(int x);\n")

	r = runBinary(t, dir, userEnv, "fmt")
	assert.Equal(t, 0, r.code, r.stderr)

	got, err := os.ReadFile(style)
	require.NoError(t, err)
	assert.Equal(t, "int twice(int x);\n\nint twice(int x) { return 2 * x; }\n", normalize(string(got)))

	r = runBinary(t, dir, userEnv, "fmt", "--diff")
	assert.Equal(t, 0, r.code, r.stderr)
	assert.Empty(t, r.stdout)
}
