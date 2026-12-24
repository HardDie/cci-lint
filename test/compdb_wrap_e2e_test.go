//go:build e2e

package test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// needTools skips the test if a program is missing.
func needTools(t *testing.T, names ...string) {
	t.Helper()

	for _, n := range names {
		if _, err := exec.LookPath(n); err != nil {
			t.Skip(n + " is not installed")
		}
	}
}

// makeProject creates a project with four C files and one C++ file, built by a Makefile
// that starts with the given lines.
func makeProject(t *testing.T, header string) string {
	t.Helper()

	dir := t.TempDir()

	files := map[string]string{
		"main.cpp": "int main() { return 0; }\n",
		"Makefile": header + `
OBJ = a.o b.o c.o d.o main.o
all: $(OBJ)
	$(CXX) -o app $(OBJ)
%.o: %.c
	$(CC) $(X) -c $< -o $@
%.o: %.cpp
	$(CXX) -c $< -o $@
clean:
	rm -f $(OBJ) app
`,
	}
	for _, n := range []string{"a", "b", "c", "d"} {
		files[n+".c"] = "int " + n + ";\n"
	}

	for name, content := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}

	return dir
}

// readCompDB returns the arguments of each file.
func readCompDB(t *testing.T, dir string) map[string][]string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, "compile_commands.json"))
	require.NoError(t, err)

	var entries []struct {
		File      string
		Arguments []string
	}
	require.NoError(t, json.Unmarshal(data, &entries))

	res := map[string][]string{}
	for _, e := range entries {
		res[e.File] = e.Arguments
	}

	return res
}

func TestCompdbWrap_Make(t *testing.T) {
	needTools(t, "make", "cc", "c++")

	dir := makeProject(t, "")
	t.Setenv("CC", "cc -DFROM_ENV")
	t.Setenv("CXX", "c++")

	r := cciLint(t, dir, "compdb", "wrap", "--", "make", "-j8")
	require.Equal(t, 0, r.code, r.stderr)
	assert.Contains(t, r.stdout, "compile_commands.json: 5 entries, 5 from this build\n")

	db := readCompDB(t, dir)
	assert.Len(t, db, 5)
	assert.Equal(t, []string{"cc", "-DFROM_ENV", "-c", "a.c", "-o", "a.o"}, db["a.c"])
	assert.Equal(t, []string{"c++", "-c", "main.cpp", "-o", "main.o"}, db["main.cpp"])

	// Everything is up to date.
	r = cciLint(t, dir, "compdb", "wrap", "--", "make")
	assert.Equal(t, 3, r.code)
	assert.Contains(t, r.stderr, "make clean")
	assert.Contains(t, r.stderr, "--method=bear")
	assert.Len(t, readCompDB(t, dir), 5)

	// A failed build of one file; the others keep their entries.
	require.NoError(t, os.Remove(filepath.Join(dir, "a.o")))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.c"), []byte("int\n"), 0o600))

	r = cciLint(t, dir, "compdb", "wrap", "--", "make", "X=-DAGAIN")
	assert.Equal(t, 2, r.code)
	assert.Contains(t, r.stderr, "a.c:")
	assert.Contains(t, r.stderr, "the build failed with exit code 2")
	assert.Contains(t, r.stdout, "5 entries, 1 from this build")
	assert.Contains(t, readCompDB(t, dir)["a.c"], "-DAGAIN")

	r = cciLint(t, dir, "run", "-v")
	assert.Contains(t, r.stderr, "compile_commands.json (5 entries)")
}

// A Makefile that sets CC overrides the environment, so the shims in PATH have to work.
func TestCompdbWrap_MakefileSetsCC(t *testing.T) {
	needTools(t, "make", "gcc", "g++")

	dir := makeProject(t, "CC = gcc\nCXX = g++")

	r := cciLint(t, dir, "compdb", "wrap", "-o", "compile_commands.json", "make", "-j8")
	require.Equal(t, 0, r.code, r.stderr)

	db := readCompDB(t, dir)
	assert.Len(t, db, 5)
	assert.Equal(t, []string{"gcc", "-c", "a.c", "-o", "a.o"}, db["a.c"])
}

// A build that checks whether CC is set must choose as it does without wrap.
func TestCompdbWrap_UnsetCC(t *testing.T) {
	needTools(t, "make", "gcc", "c++")

	for _, name := range []string{"CC", "CXX"} {
		t.Setenv(name, "") // restores the value after the test
		require.NoError(t, os.Unsetenv(name))
	}

	dir := makeProject(t, "ifeq ($(origin CC),default)\nCC = gcc\nendif")

	r := cciLint(t, dir, "compdb", "wrap", "--", "make", "-j8")
	require.Equal(t, 0, r.code, r.stderr)

	db := readCompDB(t, dir)
	assert.Len(t, db, 5)
	assert.Equal(t, "gcc", db["a.c"][0])
}

func TestCompdbWrap_CompilerScript(t *testing.T) {
	needTools(t, "make", "gcc", "sh")

	if runtime.GOOS == "windows" {
		t.Skip("shell scripts can't be compilers there")
	}

	// The script calls gcc through PATH and has a space in its path; ccache gets $(CC).
	bin := filepath.Join(t.TempDir(), "my tools")
	require.NoError(t, os.Mkdir(bin, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(bin, "mycc"), []byte("#!/bin/sh\nexec gcc \"$@\"\n"), 0o700)) //nolint:gosec // executable
	require.NoError(t, os.WriteFile(filepath.Join(bin, "ccache"), []byte("#!/bin/sh\nexec \"$@\"\n"), 0o700))   //nolint:gosec // executable

	t.Setenv("CC", filepath.Join(bin, "mycc"))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	dir := makeProject(t, "CC := ccache $(CC)")

	r := cciLint(t, dir, "compdb", "wrap", "--", "make", "a.o")
	require.Equal(t, 0, r.code, r.stderr)
	assert.Equal(t, map[string][]string{
		"a.c": {filepath.Join(bin, "mycc"), "-c", "a.c", "-o", "a.o"},
	}, readCompDB(t, dir))
}

func TestCompdbWrap_CMake(t *testing.T) {
	needTools(t, "cmake", "make", "cc")

	if runtime.GOOS == "windows" {
		t.Skip("cmake prefers other generators there")
	}

	dir := makeProject(t, "")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "CMakeLists.txt"),
		[]byte("cmake_minimum_required(VERSION 3.10)\nproject(p C)\nadd_library(p a.c b.c)\n"), 0o600))

	// Configuring inside works for this one build.
	r := cciLint(t, dir, "compdb", "wrap", "--", "sh", "-c",
		"cmake -G 'Unix Makefiles' -B build . && cmake --build build")
	require.Equal(t, 0, r.code, r.stdout+r.stderr)

	data, err := os.ReadFile(filepath.Join(dir, "compile_commands.json"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "a.c.o")
	assert.NotContains(t, string(data), "cci-lint-wrap-")
}

func TestCompdbWrap_Interrupt(t *testing.T) {
	needTools(t, "make", "cc", "sh")

	if runtime.GOOS == "windows" {
		t.Skip("a process can't send Ctrl-C to another one there")
	}

	// The build sends SIGINT to its process group, like a terminal does on Ctrl-C.
	dir, tmp := makeProject(t, ""), t.TempDir()
	mk := "all: a.o\n\tkill -INT 0; sleep 30\n%.o: %.c\n\t$(CC) -c $< -o $@\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Makefile"), []byte(mk), 0o600))
	t.Setenv("TMPDIR", tmp)

	// Job control (-m) gives the job its own process group, so that the test survives.
	cmd := exec.Command("sh", "-c", `set -m; "$0" compdb wrap -- make & wait $!`, binary)
	cmd.Dir = dir

	start := time.Now()
	out, err := cmd.CombinedOutput()

	require.Error(t, err)
	assert.Less(t, time.Since(start), 20*time.Second)
	assert.NotEqual(t, 0, cmd.ProcessState.ExitCode())
	assert.Contains(t, string(out), "the build failed with exit code")
	assert.Contains(t, readCompDB(t, dir), "a.c")

	left, err := filepath.Glob(filepath.Join(tmp, "cci-lint-wrap-*"))
	require.NoError(t, err)
	assert.Empty(t, left)
}
