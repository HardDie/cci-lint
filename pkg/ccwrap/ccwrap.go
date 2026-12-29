// Package ccwrap runs a build and records its compiler calls into a compilation database (ADR 003).
//
// The build gets compiler shims: links to the cci-lint binary, named like the compilers they stand
// for. A shim writes down its call, then runs the real compiler. They are found in two ways:
//   - CC and CXX, if the user has set them, name shims for their values;
//   - a directory at the front of PATH has a shim for every compiler found in PATH,
//     for builds that use the default compiler or set CC themselves.
//
// The layout of the private directory of one build:
//
//	shim.json   the state: what CC and CXX stand for
//	cc/<name>   the shim in CC
//	cxx/<name>  the shim in CXX
//	path/       shims in PATH
//	records/    one file per recorded call
//	failed/     one file per call that could not be recorded
package ccwrap

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

// Methods of recording.
const (
	MethodShim = "shim"
	MethodBear = "bear"
)

const windows = "windows"

// ErrNoRecords is returned by Run when the build compiled nothing that could be recorded.
var ErrNoRecords = errors.New("no compiler calls were recorded")

// Options describe a build to record.
type Options struct {
	// Method is MethodShim or MethodBear.
	Method string
	// Output is the database to update.
	Output string
	// Root is the project directory: paths below it are written relative. Empty keeps them absolute.
	Root string
	// Command is the build command and its arguments.
	Command []string

	Stdin          io.Reader
	Stdout, Stderr io.Writer
	Log            logutils.Log
}

// Result describes a build that ran.
type Result struct {
	// ExitCode is the exit code of the build; 128+n when signal n ended it.
	ExitCode int
	// Recorded is the number of entries this build added or updated.
	Recorded int
	// Total is the number of entries in the database.
	Total int
}

// Run runs the build and merges its compiler calls into the output, also when the build fails.
//
// A nil Result means that the build did not run.
// An error next to a Result means that the output was not touched.
func Run(opts Options) (*Result, error) {
	// Find out before a long build, not after it.
	if err := checkOutput(opts.Output); err != nil {
		return nil, err
	}

	signals := make(chan os.Signal, 1)
	notify(signals)

	defer signal.Stop(signals)

	root, err := tempDir()
	if err != nil {
		return nil, fmt.Errorf("can't create a temp directory: %w", err)
	}

	defer func() {
		if err := os.RemoveAll(root); err != nil {
			opts.Log.Warnf("can't remove the temp directory: %v", err)
		}
	}()

	for _, d := range []string{recordsDir, failedDir} {
		if err := os.Mkdir(filepath.Join(root, d), 0o700); err != nil {
			return nil, err
		}
	}

	var cmd *exec.Cmd

	switch opts.Method {
	case MethodShim:
		cmd, err = shimCommand(root, opts)
	case MethodBear:
		cmd, err = bearCommand(root, opts.Command)
	default:
		err = fmt.Errorf("unknown method %q, use %s or %s", opts.Method, MethodShim, MethodBear)
	}

	if err != nil {
		return nil, err
	}

	cmd.Stdin, cmd.Stdout, cmd.Stderr = opts.Stdin, opts.Stdout, opts.Stderr

	code, err := runBuild(cmd, signals)
	if err != nil {
		return nil, fmt.Errorf("can't run the build: %w", err)
	}

	warnFailed(root, opts.Log)

	res := &Result{ExitCode: code}
	res.Recorded, res.Total, err = save(root, opts.Output, opts.Root)

	return res, err
}

// checkOutput reports whether the records can be merged into the database at path.
func checkOutput(path string) error {
	if fi, err := os.Stat(filepath.Dir(path)); err != nil {
		return fmt.Errorf("can't write compilation database: %w", err)
	} else if !fi.IsDir() {
		return fmt.Errorf("can't write compilation database: %s is not a directory", filepath.Dir(path))
	}

	_, err := readOld(path)

	return err
}

// readOld reads the database at path; a missing one has no entries.
func readOld(path string) ([]compdb.Entry, error) {
	entries, err := compdb.ReadFragments(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	return entries, err
}

// shimCommand prepares the shims in root and returns the build that uses them.
func shimCommand(root string, opts Options) (*exec.Cmd, error) {
	env, err := install(root, opts.Log)
	if err != nil {
		return nil, fmt.Errorf("can't prepare the compiler recorder: %w", err)
	}

	name := opts.Command[0]

	// The build may be a single compiler call: look in the new PATH first.
	if filepath.Base(name) == name {
		if p := filepath.Join(root, kindPath, toolName(name)+exeSuffix()); isFile(p) {
			name = p
		}
	}

	cmd := exec.Command(name, opts.Command[1:]...)
	cmd.Env = append(os.Environ(), env...) // the last value of a variable wins

	return cmd, nil
}

// bearCommand returns the build run by Bear, which writes its database into the records.
func bearCommand(root string, command []string) (*exec.Cmd, error) {
	bear, err := exec.LookPath("bear")
	if err != nil {
		return nil, errors.New("bear is not installed or not in PATH, see https://github.com/rizsotto/Bear")
	}

	version, err := exec.Command(bear, "--version").Output()
	if err != nil {
		return nil, fmt.Errorf("can't run %s --version: %w", bear, err)
	}

	out := filepath.Join(root, recordsDir, "bear.json")

	args := []string{"--output", out, "--"}
	if strings.HasPrefix(string(version), "bear 2.") { // no "--" there
		args = []string{"--cdb", out}
	}

	return exec.Command(bear, append(args, command...)...), nil
}

// runBuild runs cmd to its end and returns its exit code.
func runBuild(cmd *exec.Cmd, signals <-chan os.Signal) (int, error) {
	if err := cmd.Start(); err != nil {
		return 0, err
	}

	done := make(chan struct{})
	defer close(done)

	go func() {
		for {
			select {
			case s := <-signals:
				forward(cmd.Process, s)
			case <-done:
				return
			}
		}
	}()

	err := cmd.Wait()

	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		return 0, err
	}

	return exitCode(cmd.ProcessState), nil
}

// warnFailed tells about calls that could not be recorded.
func warnFailed(root string, log logutils.Log) {
	dir := filepath.Join(root, failedDir)

	files, err := os.ReadDir(dir)
	if err != nil || len(files) == 0 {
		return
	}

	msg, _ := os.ReadFile(filepath.Join(dir, files[0].Name()))
	log.Warnf("%d compiler calls could not be recorded, the first one: %s", len(files), msg)
}

// save merges the records in root into the database at output, of the given project.
// It leaves out entries whose source file is gone: removed files, and tests of configure scripts.
func save(root, output, project string) (recorded, total int, err error) {
	dir := filepath.Join(root, recordsDir)

	files, err := os.ReadDir(dir) // sorted by name, so by time
	if err != nil {
		return 0, 0, err
	}

	var records []compdb.Entry

	for _, f := range files {
		if filepath.Ext(f.Name()) != ".json" {
			continue // the temp file of a killed shim
		}

		entries, err := compdb.ReadFragments(filepath.Join(dir, f.Name()))
		if err != nil {
			return 0, 0, err
		}

		records = append(records, existing(entries)...)
	}

	if len(records) == 0 {
		return 0, 0, ErrNoRecords
	}

	old, err := readOld(output)
	if err != nil {
		return 0, 0, err
	}

	// Merge also counts: a file compiled twice in this build is one entry.
	fresh, all := filepath.Join(root, "new.json"), filepath.Join(root, "old.json")
	if err := compdb.Write(fresh, records); err != nil {
		return 0, 0, err
	}

	if recorded, err = compdb.Merge(fresh, []string{fresh}, ""); err != nil {
		return 0, 0, err
	}

	if err := compdb.Write(all, existing(old)); err != nil {
		return 0, 0, err
	}

	total, err = compdb.Merge(output, []string{all, fresh}, project)

	return recorded, total, err
}

// existing returns the entries whose source file exists.
func existing(entries []compdb.Entry) []compdb.Entry {
	var res []compdb.Entry

	for _, e := range entries {
		if isFile(e.Path()) {
			res = append(res, e)
		}
	}

	return res
}

func isFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().IsRegular()
}

func exeSuffix() string {
	if runtime.GOOS == windows {
		return ".exe"
	}

	return ""
}
