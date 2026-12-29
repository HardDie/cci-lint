//go:build e2e && integration

package test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestExternal_MovedDatabase uses a database after its project got another path, as in a container.
func TestExternal_MovedDatabase(t *testing.T) {
	tmp := t.TempDir()
	dir, moved := filepath.Join(tmp, "host"), filepath.Join(tmp, "container", "src")
	file := func(name string) string { return filepath.Join(dir, filepath.FromSlash(name)) }

	// As CMake writes it: all paths are absolute. The code needs both flags.
	db, err := json.Marshal([]map[string]any{{
		"directory": file("build"),
		"file":      file("src/a.c"),
		"arguments": []string{"cc", "-DZERO=0", "-I" + file("inc"), "-Wall", "-o", "a.o", "-c", file("src/a.c")},
	}})
	require.NoError(t, err)

	for name, content := range map[string]string{
		"build/compile_commands.json": string(db),
		"inc/a.h":                     "#ifndef A_H\n#define A_H\nint f(void);\n#endif\n",
		"src/a.c":                     "#include \"a.h\"\n\nint f(void)\n{\n\tint unused;\n\tdouble half = 7 / 2;\n\tint *p = ZERO;\n\treturn *p + (half > 3);\n}\n",
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(file(name)), 0o750))
		require.NoError(t, os.WriteFile(file(name), []byte(content), 0o600))
	}

	r := cciLint(t, dir, "compdb", "merge", "build/compile_commands.json")
	require.Equal(t, 0, r.code, r.stderr)

	// Without its own database the old path must not be needed.
	require.NoError(t, os.Remove(file("build/compile_commands.json")))

	written, err := os.ReadFile(file("compile_commands.json"))
	require.NoError(t, err)
	assert.NotContains(t, string(written), "host")

	args := []string{"run", "--default=none", "-E", "clang-tidy,cppcheck,compiler-warnings"}
	before := runBinary(t, dir, userEnv, args...)
	assert.Equal(t, 1, before.code, before.stderr)

	for _, linter := range []string{"(clang-tidy", "(cppcheck", "(compiler-warnings"} {
		assert.Contains(t, before.stdout, linter)
	}

	require.NoError(t, os.MkdirAll(filepath.Dir(moved), 0o750))
	require.NoError(t, os.Rename(dir, moved))

	after := runBinary(t, moved, userEnv, args...)
	assert.Equal(t, 1, after.code, after.stderr)
	assert.Equal(t, before.stdout, after.stdout)
	assert.NotContains(t, after.stdout, "a.h' file not found")

	kept, err := os.ReadFile(filepath.Join(moved, "compile_commands.json"))
	require.NoError(t, err)
	assert.Equal(t, string(written), string(kept), "a run does not change the database")
}
