//go:build e2e

package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/compdb"
)

// TestCompdbSynth_Clang writes a database, uses it, and runs its commands with the installed clang.
func TestCompdbSynth_Clang(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "with space")

	for name, content := range map[string]string{
		".cci-lint.yml": `version: "1"
run:
  fallback:
    c-std: c99
    cxx-std: c++17
    include-dirs: [inc]
    defines: ['NAME="a <b>"']
    overrides:
      - path: ^tools/
        defines: [TOOLS=1]
`,
		"inc/a.h":     "#pragma once\nextern const char *name;\n",
		"src/a.c":     "#include \"a.h\"\nconst char *name = NAME;\nint f(int *restrict p) { return *p; }\n",
		"tools/b.cpp": "#include <a.h>\nnamespace a::b { constexpr int v = TOOLS; }\n",
	} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
	}

	r := cciLint(t, dir, "compdb", "synth")
	require.Equal(t, 0, r.code, r.stderr)
	assert.Equal(t, "compile_commands.json: 2 entries\n", r.stdout)
	assert.Empty(t, r.stderr)

	r = cciLint(t, dir, "run", "-v", "--default=none", "-E", "line-length")
	assert.Equal(t, 0, r.code, r.stderr)
	assert.Contains(t, r.stderr, "compile_commands.json (2 entries)")

	db, err := compdb.Load(filepath.Join(dir, compdb.FileName))
	require.NoError(t, err)

	clang, err := exec.LookPath("clang")
	if err != nil {
		t.Skip("clang is not installed")
	}

	for _, e := range db.Entries {
		// Next to -fsyntax-only, clang warns that -c is unused.
		args := append(slices.Clone(e.Arguments[1:]), "-Werror")
		args[slices.Index(args, "-c")] = "-fsyntax-only"

		cmd := exec.Command(clang, args...)
		cmd.Dir = e.Directory
		msg, err := cmd.CombinedOutput()
		assert.NoError(t, err, "%s\n%s", cmd, msg)
	}
}
