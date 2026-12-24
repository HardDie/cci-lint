package ccwrap

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

// execute runs argv with the streams of this process and returns its exit code.
func execute(argv []string) (int, error) {
	// Ctrl-C reaches every process of the console; the compiler decides what it means.
	signal.Ignore(os.Interrupt)

	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	err := cmd.Run()

	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		return 0, err
	}

	return cmd.ProcessState.ExitCode(), nil
}

// tempDir creates a directory, without spaces in its path if it can:
// Makefiles use $(CC) without quotes, and the user name is part of the path.
func tempDir() (string, error) {
	dir, err := os.MkdirTemp("", "cci-lint-wrap-")
	if err != nil || !strings.ContainsAny(dir, " \t") {
		return dir, err
	}

	long, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return dir, nil //nolint:nilerr // the long path is the fallback
	}

	buf := make([]uint16, syscall.MAX_LONG_PATH)

	n, err := syscall.GetShortPathName(long, &buf[0], uint32(len(buf)))
	if err != nil || n == 0 || int(n) > len(buf) {
		return dir, nil //nolint:nilerr // see above
	}

	return syscall.UTF16ToString(buf[:n]), nil
}

// notify keeps Ctrl-C from ending this process before the build.
func notify(ch chan<- os.Signal) {
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
}

// forward does nothing: the build is in the same console and gets the event itself.
func forward(*os.Process, os.Signal) {}

func exitCode(ps *os.ProcessState) int {
	return ps.ExitCode()
}
