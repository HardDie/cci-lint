//go:build e2e

package test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// toolsMirror redirects all downloads to handler and returns the new empty cache.
func toolsMirror(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	cache := filepath.Join(t.TempDir(), "tools")
	t.Setenv("CCI_LINT_TOOLS_DIR", cache)
	t.Setenv("CCI_LINT_TOOLS_MIRROR", srv.URL)

	return cache
}

func TestDoctor(t *testing.T) {
	cache := toolsMirror(t, func(http.ResponseWriter, *http.Request) { t.Error("plain doctor must not download") })

	r := cciLint(t, t.TempDir(), "doctor")
	assert.Equal(t, 0, r.code, r.stderr)
	assert.Contains(t, r.stdout, "Cache: "+normalize(cache)+"\n")
	assert.Regexp(t, `(?m)^clang-tidy +managed +\d+\.\d+\.\d+ +- +missing +-$`, r.stdout)
	assert.NoDirExists(t, cache)
}

func TestDoctor_Mismatch(t *testing.T) {
	cache := toolsMirror(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("not a tool")) })

	r := cciLint(t, t.TempDir(), "doctor", "--install", "clang-tidy", "clang-format")
	assert.Equal(t, 3, r.code)
	assert.Contains(t, r.stderr, "Downloading clang-tidy ")
	assert.Contains(t, r.stderr, "Error: can't use clang-format, clang-tidy\n")
	assert.Contains(t, r.stdout, "checksum mismatch")
	assert.NoDirExists(t, filepath.Join(cache, "clang-tidy"))
}

func TestDoctor_Path(t *testing.T) {
	toolsMirror(t, func(http.ResponseWriter, *http.Request) { t.Error("nothing to download") })
	t.Setenv(envFakeTool, "Cppcheck 2.18.0\n")

	self, err := os.Executable()
	require.NoError(t, err)

	dir := t.TempDir()
	config := "version: \"1\"\ntools:\n  cppcheck: {source: path, path: '" + self + "', version: \"2.17\"}\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cci-lint.yml"), []byte(config), 0o600))

	r := cciLint(t, dir, "doctor", "cppcheck")
	assert.Equal(t, 0, r.code, r.stderr)
	assert.Regexp(t, `(?m)^cppcheck +path +2\.17 +2\.18\.0 +warning +`, r.stdout)
	assert.Contains(t, r.stdout, "cppcheck: found version 2.18.0, want 2.17\n")
}

func TestDoctor_Interrupt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("can't send Ctrl-C to one process")
	}

	started := make(chan struct{})

	var once sync.Once

	cache := toolsMirror(t, func(_ http.ResponseWriter, r *http.Request) {
		once.Do(func() { close(started) })
		<-r.Context().Done()
	})

	cmd := exec.Command(binary, "doctor", "--install")
	cmd.Dir = t.TempDir()

	var errOut bytes.Buffer

	cmd.Stderr = &errOut
	require.NoError(t, cmd.Start())

	select {
	case <-started:
	case <-time.After(30 * time.Second):
		_ = cmd.Process.Kill()
		t.Error("no download was started")
	}

	_ = cmd.Process.Signal(os.Interrupt)

	var exitErr *exec.ExitError
	require.ErrorAs(t, cmd.Wait(), &exitErr)
	assert.Equal(t, 3, exitErr.ExitCode())
	assert.Contains(t, errOut.String(), "Error: interrupted\n")

	left, err := os.ReadDir(filepath.Join(cache, ".tmp"))
	require.NoError(t, err)
	assert.Empty(t, left)
}

// Without a linter that needs a tool, "run" doesn't even look at them.
func TestRun_NoTools(t *testing.T) {
	cache := toolsMirror(t, func(http.ResponseWriter, *http.Request) { t.Error("nothing to download") })

	r := cciLint(t, copyProject(t, "basic"), "run")
	assert.Equal(t, 1, r.code, r.stderr)
	assert.Empty(t, r.stderr)
	assert.NoDirExists(t, cache)
}
