//go:build e2e

package test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCustom builds a cci-lint with the module plugin of testdata/plugins/nogoto and runs it.
func TestCustom(t *testing.T) {
	root := mustAbs(t, "..")

	dir := t.TempDir()
	write := func(name, content string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}

	write(".custom-cci.yml", fmt.Sprintf(`
path: %q
name: team-lint
destination: out/bin
plugins:
  - module: example.com/nogoto
    path: %q
`, filepath.ToSlash(root), filepath.ToSlash(filepath.Join(root, "test", "testdata", "plugins", "nogoto"))))
	write(".cci-lint.yml", `
version: "1"
linters:
  default: none
  enable: [no-goto]
  custom:
    no-goto:
      type: module
      settings:
        allowed-labels: [cleanup]
`)
	write("a.c", `void f(int a) {
    if (a) goto cleanup;
    goto again;
again:
cleanup:
    return;
}
`)

	stock := cciLint(t, dir, "run")
	assert.Equal(t, 3, stock.code)
	assert.Contains(t, stock.stderr, `linters.custom.no-goto`)
	assert.Contains(t, stock.stderr, `"cci-lint custom"`)

	// Settings of the user's own project must not matter.
	t.Setenv("GOFLAGS", "-mod=vendor")
	t.Setenv("CGO_ENABLED", "0")

	built := cciLint(t, dir, "custom")
	require.Equal(t, 0, built.code, built.stderr)

	program := filepath.Join(dir, "out", "bin", "team-lint")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}

	require.FileExists(t, program)
	assert.Contains(t, built.stdout, "out/bin/team-lint")

	original := binary
	binary = program

	t.Cleanup(func() { binary = original })

	r := cciLint(t, dir, "run")
	assert.Equal(t, 1, r.code, r.stderr)
	assert.Equal(t, "a.c:3:5: goto again (no-goto)\n", r.stdout)

	r = cciLint(t, dir, "linters")
	assert.Equal(t, 0, r.code, r.stderr)
	assert.Contains(t, r.stdout, "no-goto: Reports goto statements.\n")

	r = cciLint(t, dir, "version")
	assert.Contains(t, r.stdout, "cci-lint has version dev-custom-team-lint built with go")

	// A typo in the settings of the plugin is found.
	write("typo.yml", `
version: "1"
linters:
  custom:
    no-goto: {type: module, settings: {labels: [x]}}
`)

	r = cciLint(t, dir, "run", "-c", "typo.yml")
	assert.Equal(t, 3, r.code)
	assert.Contains(t, r.stderr, "labels")
}

func TestCustom_Errors(t *testing.T) {
	dir := t.TempDir()

	r := cciLint(t, dir, "custom")
	assert.Equal(t, 6, r.code)
	assert.Contains(t, r.stderr, ".custom-cci.yml")

	config := "plugins: [{module: example.com/broken, path: broken}]\npath: '" + filepath.ToSlash(mustAbs(t, "..")) + "'\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".custom-cci.yml"), []byte(config), 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "broken"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "broken", "go.mod"), []byte("module example.com/broken\n\ngo 1.27\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "broken", "a.go"), []byte("package broken\n\nvar x int = true\n"), 0o600))

	r = cciLint(t, dir, "custom")
	assert.Equal(t, 3, r.code)
	assert.Contains(t, r.stderr, "a.go:3:13")

	r = cciLint(t, dir, "custom", "--version", "latest")
	assert.Equal(t, 3, r.code)
	assert.Contains(t, r.stderr, `"latest" is not a full version`)
}

func mustAbs(t *testing.T, path string) string {
	t.Helper()

	abs, err := filepath.Abs(path)
	require.NoError(t, err)

	return abs
}
