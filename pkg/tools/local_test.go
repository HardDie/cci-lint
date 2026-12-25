package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	schemafiles "github.com/HardDie/cci-lint/jsonschema"
)

// Variables that turn the test binary into a fake tool.
const (
	envFakeOutput = "CCI_LINT_FAKE_TOOL_OUTPUT"
	envFakeMode   = "CCI_LINT_FAKE_TOOL_MODE" // "fail" or "hang"
)

// TestMain lets the test binary play a tool, so the tests need no real one.
func TestMain(m *testing.M) {
	if out, ok := os.LookupEnv(envFakeOutput); ok {
		os.Exit(fakeTool(out))
	}

	os.Exit(m.Run())
}

func fakeTool(out string) int {
	if !slices.Equal(os.Args[1:], []string{"--version"}) {
		return 2
	}

	switch os.Getenv(envFakeMode) {
	case "fail":
		fmt.Fprintln(os.Stderr, "missing library\nmore")
		return 1
	case "hang":
		time.Sleep(time.Minute)
	}

	fmt.Print(out)

	return 0
}

// installFake puts a tool that prints out into dir and returns its path.
func installFake(t *testing.T, dir, name, out string) string {
	t.Helper()
	t.Setenv(envFakeOutput, out)

	self, err := os.Executable()
	require.NoError(t, err)

	path := filepath.Join(dir, name)

	if runtime.GOOS != windows {
		require.NoError(t, os.Symlink(self, path))
		return path
	}

	// Symlinks need a privilege there.
	path += ".exe"

	src, err := os.Open(self)
	require.NoError(t, err)

	defer src.Close()

	dst, err := os.Create(path)
	require.NoError(t, err)

	_, err = io.Copy(dst, src)
	require.NoError(t, err)
	require.NoError(t, dst.Close())

	return path
}

func TestFindPath_Versions(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   string
	}{
		{"llvm", "clang-format version 23.1.8\n", "23.1.8"},
		{"build info", "clang-format version 21.1.8 (https://github.com/llvm/llvm-project 2078da43e25a4623cab2d0d60decddf709aaea28)\n", "21.1.8"},
		{"ubuntu", "Ubuntu clang-format version 18.1.3 (1ubuntu1)\n", "18.1.3"},
		{"homebrew", "Homebrew LLVM version 21.1.0\n  Optimized build.\n", "21.1.0"},
		{"multi-line", "LLVM (http://llvm.org/):\n  LLVM version 14.0.6\n  Optimized build.\n  Default target: x86_64-pc-linux-gnu\n", "14.0.6"},
		{"windows line ends", "LLVM (http://llvm.org/):\r\n  LLVM version 20.1.0\r\n  Optimized build.\r\n", "20.1.0"},
		{"apple", "Apple clang-format version 17.0.0 (clang-1700.0.13.3)\n", "17.0.0"},
		{"git", "clang-format version 22.0.0git\n", "22.0.0"},
		{"release candidate", "clang-format version 19.1.0-rc2\n", "19.1.0"},
		{"cppcheck", "Cppcheck 2.18.0\n", "2.18.0"},
		{"cppcheck dev", "Cppcheck 2.17 dev\n", "2.17"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := installFake(t, t.TempDir(), "tool", tt.output)

			got, err := FindPath(t.Context(), path, "")
			require.NoError(t, err)
			assert.Equal(t, Local{Path: path, Version: tt.want, Matches: true}, got)

			got, err = FindPath(t.Context(), path, "99")
			require.NoError(t, err)
			assert.Equal(t, Local{Path: path, Version: tt.want}, got)
		})
	}
}

func TestFindPath_Errors(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing")

	got, err := FindPath(t.Context(), missing, "")
	require.ErrorIs(t, err, ErrNotFound)
	assert.Equal(t, Local{Path: missing}, got)

	path := installFake(t, dir, "tool", "hello\nworld\n")

	got, err = FindPath(t.Context(), path, "")
	require.ErrorIs(t, err, ErrNoVersion)
	require.ErrorContains(t, err, `"hello"`)
	assert.Equal(t, Local{Path: path}, got)

	t.Setenv(envFakeMode, "fail")

	got, err = FindPath(t.Context(), path, "")
	require.ErrorIs(t, err, ErrCantRun)
	require.ErrorContains(t, err, "exit status 1: missing library")
	assert.Equal(t, Local{Path: path}, got)
}

func TestFindPath_NotExecutable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tool.exe")
	require.NoError(t, os.WriteFile(path, []byte("text"), 0o600))

	_, err := FindPath(t.Context(), path, "")
	require.ErrorIs(t, err, ErrCantRun)
}

func TestFindPath_Hang(t *testing.T) {
	path := installFake(t, t.TempDir(), "tool", "")
	t.Setenv(envFakeMode, "hang")

	old := versionTimeout
	versionTimeout = 100 * time.Millisecond

	t.Cleanup(func() { versionTimeout = old })

	_, err := FindPath(t.Context(), path, "")
	require.ErrorIs(t, err, ErrCantRun)
	require.ErrorContains(t, err, "no answer in 100ms")

	// The end of the whole run is not a fault of the tool.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = FindPath(ctx, path, "")
	require.ErrorIs(t, err, context.Canceled)
	require.NotErrorIs(t, err, ErrCantRun)
}

func TestFindSystem(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	t.Setenv("PATH", first+string(os.PathListSeparator)+second)

	_, err := FindSystem(t.Context(), "clang-tidy", "")
	require.ErrorIs(t, err, ErrNotFound)

	installFake(t, second, "clang-tidy", "LLVM version 18.1.3\n")
	path := installFake(t, first, "clang-tidy", "LLVM version 18.1.3\n")

	got, err := FindSystem(t.Context(), "clang-tidy", "18.1")
	require.NoError(t, err)
	assert.Equal(t, Local{Path: path, Version: "18.1.3", Matches: true}, got)
}

func TestFindSystem_CurrentDirectory(t *testing.T) {
	dir := t.TempDir()
	installFake(t, dir, "clang-tidy", "LLVM version 18.1.3\n")
	t.Chdir(dir)
	t.Setenv("PATH", ".")

	_, err := FindSystem(t.Context(), "clang-tidy", "")
	require.ErrorIs(t, err, ErrNotFound)
	require.ErrorIs(t, err, exec.ErrDot)
}

func TestMatchVersion(t *testing.T) {
	tests := []struct {
		version, want string
		match         bool
	}{
		{"23.1.8", "", true},
		{"23.1.8", "23", true},
		{"23.1.8", "23.1", true},
		{"23.1.8", "23.1.8", true},
		{"23.1.8", "2", false},
		{"23.10.0", "23.1", false},
		{"2.17", "2.17.0", false},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.match, MatchVersion(tt.version, tt.want), "%s for %q", tt.version, tt.want)
	}
}

func TestManifestMatchesSchema(t *testing.T) {
	m, err := LoadManifest()
	require.NoError(t, err)

	var doc struct {
		Properties struct {
			Tools struct {
				Properties map[string]any `json:"properties"`
			} `json:"tools"`
		} `json:"properties"`
	}
	require.NoError(t, json.Unmarshal(schemafiles.Schema, &doc))

	names := slices.Collect(maps.Keys(m.Tools))
	assert.ElementsMatch(t, append(names, "auto-install", "timeout"),
		slices.Collect(maps.Keys(doc.Properties.Tools.Properties)),
		"update properties.tools in jsonschema/cci-lint.jsonschema.json")
}
