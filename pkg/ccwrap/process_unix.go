//go:build !windows

package ccwrap

import (
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
)

// execute replaces this process with argv, so the build deals with the real compiler:
// its streams, signals and exit status. It returns only on error.
func execute(argv []string) (int, error) {
	p, err := exec.LookPath(argv[0])
	if err != nil {
		return 0, err
	}

	return 0, &os.PathError{Op: "exec", Path: p, Err: syscall.Exec(p, argv, os.Environ())}
}

// tempDir creates a directory without spaces in its path if it can:
// Makefiles use $(CC) without quotes.
func tempDir() (string, error) {
	base, err := filepath.Abs(os.TempDir())
	if err != nil {
		return "", err
	}

	if strings.ContainsAny(base, " \t") {
		base = "/tmp"
	}

	return os.MkdirTemp(base, "cci-lint-wrap-")
}

// notify sends the signals that end a build to ch, except those that cci-lint was told to ignore.
func notify(ch chan<- os.Signal) {
	for _, s := range []os.Signal{syscall.SIGINT, syscall.SIGQUIT, syscall.SIGHUP, syscall.SIGTERM} {
		if !signal.Ignored(s) {
			signal.Notify(ch, s)
		}
	}
}

// forward passes a signal on to the build.
//
// A terminal sends its signals to the build as well. A second SIGINT would kill make
// before it has removed unfinished targets, so with a terminal only SIGTERM is passed on.
func forward(p *os.Process, s os.Signal) {
	if s != syscall.SIGTERM {
		if tty, err := os.Open("/dev/tty"); err == nil {
			_ = tty.Close()
			return
		}
	}

	_ = p.Signal(s) // the build may have ended
}

// exitCode returns the exit code as a shell shows it.
func exitCode(ps *os.ProcessState) int {
	if ws, ok := ps.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return 128 + int(ws.Signal())
	}

	return ps.ExitCode()
}
