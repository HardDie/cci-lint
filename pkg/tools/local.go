package tools

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Reasons why a local tool can't be used.
var (
	ErrNotFound  = errors.New("not found")
	ErrCantRun   = errors.New("can't run")
	ErrNoVersion = errors.New("no version recognized")
)

// versionTimeout is generous: the first start of a big binary may wait for a virus scanner.
var versionTimeout = 10 * time.Second

// versionRe matches the output of LLVM tools, whatever the vendor puts before "version",
// and of cppcheck. Suffixes such as "git", "-rc1" and " dev" are left out.
var versionRe = regexp.MustCompile(`(?m)(?:\bversion|^Cppcheck) (\d+(?:\.\d+)*)`)

// Local is a tool that cci-lint does not manage.
type Local struct {
	// Path is absolute.
	Path string
	// Version is what the tool reports, such as "18.1.3".
	Version string
	// Matches tells whether Version is the wanted one, see MatchVersion.
	Matches bool
}

// FindSystem returns the first tool with the given name on PATH.
//
// The error is ErrNotFound, ErrCantRun, ErrNoVersion or the one of ctx.
// Path is set in the result as soon as it is known, also with an error.
func FindSystem(ctx context.Context, name, want string) (Local, error) {
	// A match in the current directory is an error (exec.ErrDot): the project
	// that is linted must not choose the program.
	path, err := exec.LookPath(name)
	if err != nil {
		return Local{}, fmt.Errorf("%w: %w", ErrNotFound, err)
	}

	return inspect(ctx, path, want)
}

// FindPath returns the tool at the given path; Windows may omit ".exe". Errors are as in FindSystem.
func FindPath(ctx context.Context, path, want string) (Local, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return Local{}, err
	}

	found, err := exec.LookPath(path)

	switch {
	case err == nil:
		return inspect(ctx, found, want)
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, exec.ErrNotFound):
		return Local{Path: path}, fmt.Errorf("%w: %w", ErrNotFound, err)
	default:
		return Local{Path: path}, fmt.Errorf("%w: %w", ErrCantRun, err)
	}
}

// MatchVersion tells whether version is what the user asked for: the same version,
// a longer one that starts with want ("23" matches "23.1.8"), or any if want is "".
func MatchVersion(version, want string) bool {
	return want == "" || version == want || strings.HasPrefix(version, want+".")
}

func inspect(ctx context.Context, path, want string) (Local, error) {
	res := Local{Path: path}

	out, err := versionOutput(ctx, path)
	if err != nil {
		return res, err
	}

	m := versionRe.FindSubmatch(out)
	if m == nil {
		return res, fmt.Errorf("%w in the output of %s --version: %q", ErrNoVersion, path, firstLine(out))
	}

	res.Version = string(m[1])
	res.Matches = MatchVersion(res.Version, want)

	return res, nil
}

func versionOutput(ctx context.Context, path string) ([]byte, error) {
	runCtx, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, path, "--version")
	cmd.WaitDelay = time.Second // a wrapper script may leave a child that holds the output

	out, err := cmd.Output()

	switch {
	case err == nil:
		return out, nil
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case runCtx.Err() != nil:
		return nil, fmt.Errorf("%w: %s --version gave no answer in %s", ErrCantRun, path, versionTimeout)
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
		return nil, fmt.Errorf("%w: %s --version: %w: %s", ErrCantRun, path, err, firstLine(exitErr.Stderr))
	}

	return nil, fmt.Errorf("%w: %s --version: %w", ErrCantRun, path, err)
}

func firstLine(out []byte) string {
	line, _, _ := bytes.Cut(bytes.TrimSpace(out), []byte("\n"))
	return string(bytes.TrimSpace(line))
}
