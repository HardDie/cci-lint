package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
)

func TestCompdbMerge(t *testing.T) {
	project(t, map[string]string{
		"obj/a.o.json": `{ "directory": "/p", "file": "a.c", "output": "a.o", "arguments": ["clang", "a.c"]},`,
		"obj/b.o.json": `{ "directory": "/p", "file": "b.c", "output": "b.o", "arguments": ["clang", "b.c"]},`,
	})

	code, out, errOut := run("compdb", "merge", "obj")
	require.Equal(t, exitcodes.Success, code, errOut)
	assert.Equal(t, "compile_commands.json: 2 entries\n", out)
	assert.FileExists(t, "compile_commands.json")

	code, out, errOut = run("compdb", "merge", "-o", "obj/db.json", "obj/b.o.json")
	require.Equal(t, exitcodes.Success, code, errOut)
	assert.Equal(t, "obj/db.json: 1 entries\n", out)
	assert.FileExists(t, "obj/db.json")
}

func TestCompdbMerge_Errors(t *testing.T) {
	project(t, map[string]string{
		"compile_commands.json": "old",
		"bad/x.json":            `{"directory": "/p",`,
		"empty/readme.txt":      "",
	})

	tests := []struct {
		args    []string
		wantErr string
	}{
		{args: nil, wantErr: "requires at least 1 arg"},
		{args: []string{"bad"}, wantErr: "x.json"},
		{args: []string{"empty"}, wantErr: "no compilation database entries found"},
		{args: []string{"missing"}, wantErr: "missing"},
	}

	for _, tt := range tests {
		code, out, errOut := run(append([]string{"compdb", "merge"}, tt.args...)...)
		assert.Equal(t, exitcodes.Failure, code, tt.args)
		assert.Contains(t, errOut, tt.wantErr)
		assert.Empty(t, out)
	}

	data, err := os.ReadFile("compile_commands.json")
	require.NoError(t, err)
	assert.Equal(t, "old", string(data))
}

func TestCompdbMerge_Relative(t *testing.T) {
	project(t, map[string]string{".cci-lint.yml": "version: \"1\"\n", "src/a.c": "", "build/x": ""})

	wd, err := os.Getwd()
	require.NoError(t, err)

	src := filepath.Join(wd, "src", "a.c")
	cmake := filepath.Join(wd, "build", compdb.FileName)
	entry := compdb.Entry{Directory: filepath.Join(wd, "build"), File: src, Arguments: []string{"cc", "-c", src}}
	require.NoError(t, compdb.Write(cmake, []compdb.Entry{entry}))

	read := func(path string) string {
		data, err := os.ReadFile(path)
		require.NoError(t, err)

		return string(data)
	}

	code, _, errOut := run("compdb", "merge", cmake)
	require.Equal(t, exitcodes.Success, code, errOut)
	assert.JSONEq(t, `[{"directory": "./build", "file": "../src/a.c", "arguments": ["cc", "-c", "../src/a.c"]}]`, read(compdb.FileName))

	code, _, errOut = run("compdb", "merge", "--absolute", cmake)
	require.Equal(t, exitcodes.Success, code, errOut)
	assert.Equal(t, read(cmake), read(compdb.FileName))

	// Below the config, the project is still the directory of the config.
	t.Chdir(filepath.Join(wd, "build"))

	code, _, errOut = run("compdb", "merge", "-o", "db.json", cmake)
	require.Equal(t, exitcodes.Success, code, errOut)
	assert.JSONEq(t, `[{"directory": ".", "file": "../src/a.c", "arguments": ["cc", "-c", "../src/a.c"]}]`, read("db.json"))
}
