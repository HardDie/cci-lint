//go:build e2e

package test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCompdbMerge_Clang merges what the installed clang writes, then uses the database.
func TestCompdbMerge_Clang(t *testing.T) {
	clang, err := exec.LookPath("clang")
	if err != nil {
		t.Skip("clang is not installed")
	}

	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "obj"), 0o750))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "main.c"), []byte("int a;\n"), 0o600))

	compile := func(output, define string) {
		cmd := exec.Command(clang, "-MJ", output+".json", define, "-c", "src/main.c", "-o", output)
		cmd.Dir = dir
		msg, err := cmd.CombinedOutput()
		require.NoError(t, err, string(msg))
	}

	compile("obj/debug.o", `-DNAME="a <b>"`)
	compile("obj/release.o", "-DRELEASE")

	r := cciLint(t, dir, "compdb", "merge", "obj")
	require.Equal(t, 0, r.code, r.stderr)
	assert.Equal(t, "compile_commands.json: 2 entries\n", r.stdout)

	// A rebuild, merged over the old database, replaces its entry.
	compile("obj/debug.o", "-DREBUILT")

	r = cciLint(t, dir, "compdb", "merge", "compile_commands.json", "obj")
	require.Equal(t, 0, r.code, r.stderr)

	data, err := os.ReadFile(filepath.Join(dir, "compile_commands.json"))
	require.NoError(t, err)

	var entries []struct {
		File      string
		Output    string
		Arguments []string
	}
	require.NoError(t, json.Unmarshal(data, &entries))
	require.Len(t, entries, 2)
	assert.Equal(t, "src/main.c", entries[0].File)
	assert.Equal(t, "obj/debug.o", entries[0].Output)
	assert.Contains(t, strings.Join(entries[0].Arguments, " "), "REBUILT")
	assert.Contains(t, strings.Join(entries[1].Arguments, " "), "RELEASE")

	r = cciLint(t, dir, "run", "-v", "--default=none", "-E", "line-length")
	assert.Equal(t, 0, r.code, r.stderr)
	assert.Contains(t, r.stderr, "compile_commands.json (2 entries)")
}

func TestCompdbMerge_Malformed(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "compile_commands.json")
	require.NoError(t, os.WriteFile(db, []byte("[]"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.json"), []byte(`{"directory":`), 0o600))

	r := cciLint(t, dir, "compdb", "merge", "a.json")
	assert.Equal(t, 3, r.code)
	assert.Contains(t, r.stderr, "a.json")

	data, err := os.ReadFile(db)
	require.NoError(t, err)
	assert.Equal(t, "[]", string(data))
}
