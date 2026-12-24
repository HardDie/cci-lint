//go:build e2e && !windows

package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Windows is left out: a process can't send Ctrl-C to another one there.
func TestCompdbWrap_Interrupt(t *testing.T) {
	needTools(t, "make", "cc", "sh")

	// The build sends SIGINT to its process group, like a terminal does on Ctrl-C.
	dir, tmp := makeProject(t, ""), t.TempDir()
	mk := "all: a.o\n\tkill -INT 0; sleep 30\n%.o: %.c\n\t$(CC) -c $< -o $@\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Makefile"), []byte(mk), 0o600))
	t.Setenv("TMPDIR", tmp)

	// Its own group, or the signal would also end the test and the shell that runs it.
	cmd := exec.Command(binary, "compdb", "wrap", "--", "make")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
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
