package ccwrap

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/HardDie/cci-lint/pkg/compdb"
)

// RunShim acts as a compiler if this process was started through a shim.
// It returns false if it was not; otherwise the process must exit with the code.
//
// Where possible it does not return at all: the real compiler replaces the process.
func RunShim() (code int, isShim bool) {
	s, ok := findShim(os.Args[0])
	if !ok {
		return 0, false
	}

	argv, err := s.prepare(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "cci-lint: broken compiler recorder:", err)
		return 1, true
	}

	if err := record(s.root, argv[compilerIndex(argv):]); err != nil {
		reportFailure(s.root, err)
	}

	code, err = execute(argv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cci-lint: can't run the compiler:", err)
		return 127, true // like a shell
	}

	return code, true
}

// shim is one of the links made by install.
type shim struct {
	root, kind, name string
}

// findShim finds the shim that was called as arg0.
func findShim(arg0 string) (shim, bool) {
	bare := filepath.Base(arg0) == arg0
	if !bare {
		return shimAt(arg0)
	}

	if p, err := exec.LookPath(arg0); err == nil {
		if s, ok := shimAt(p); ok {
			return s, true
		}
	}

	// The caller may have searched another PATH than the one it passed on.
	if root := os.Getenv(envRoot); root != "" {
		return shimAt(filepath.Join(root, kindPath, toolName(arg0)+exeSuffix()))
	}

	return shim{}, false
}

// shimAt returns the shim at path, if there is one.
func shimAt(path string) (shim, bool) {
	path, err := filepath.Abs(path)
	if err != nil {
		return shim{}, false
	}

	dir := filepath.Dir(path)
	s := shim{root: filepath.Dir(dir), kind: filepath.Base(dir), name: toolName(path)}

	return s, slices.Contains([]string{kindCC, kindCXX, kindPath}, s.kind) &&
		isFile(filepath.Join(s.root, stateFile)) && isFile(path)
}

// prepare returns the real command for a call of the shim with args.
// It removes the shims from the environment, so that the command can't end up here again.
func (s shim) prepare(args []string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(s.root, stateFile))
	if err != nil {
		return nil, err
	}

	var st state
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, err
	}

	if err := s.cleanEnv(st); err != nil {
		return nil, err
	}

	argv := slices.Concat(s.command(st), args)

	// "CC := ccache $(CC)" in a Makefile: the launcher gets a shim as its compiler.
	i := compilerIndex(argv)
	if inner, ok := shimAt(argv[i]); ok && i > 0 && sameDir(inner.root, s.root) {
		argv = slices.Concat(argv[:i], inner.command(st), argv[i+1:])
	}

	return argv, nil
}

// command returns the real compiler, with its first arguments.
func (s shim) command(st state) []string {
	if c := st.Commands[s.kind]; len(c) > 0 {
		return c
	}

	return []string{s.name} // found in PATH, now without the shims
}

func (s shim) cleanEnv(st state) error {
	if err := os.Unsetenv(envRoot); err != nil {
		return err
	}

	path := filepath.SplitList(os.Getenv("PATH"))
	path = slices.DeleteFunc(path, func(d string) bool {
		return filepath.Base(d) == kindPath && sameDir(filepath.Dir(d), s.root)
	})

	if err := os.Setenv("PATH", strings.Join(path, string(os.PathListSeparator))); err != nil {
		return err
	}

	// The real compiler may be a script that calls $CC.
	for _, v := range compilerVars {
		if cur, ok := shimAt(os.Getenv(v.name)); !ok || !sameDir(cur.root, s.root) {
			continue
		}

		if err := os.Setenv(v.name, st.Env[v.name]); err != nil {
			return err
		}
	}

	return nil
}

// sameDir compares directories, not names: tools rewrite paths, above all on Windows.
func sameDir(a, b string) bool {
	x, errX := os.Stat(a)
	y, errY := os.Stat(b)

	return errX == nil && errY == nil && os.SameFile(x, y)
}

// record writes the entries of a compiler call into a new file. Names sort by time,
// so that a later call wins in compdb.Merge; the process ID tells parallel calls apart.
func record(root string, argv []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	// Getwd may return a symlink from $PWD. Lookups try the real path, but not the other way round.
	if p, err := filepath.EvalSymlinks(dir); err == nil {
		dir = p
	}

	entries := parseCall(dir, argv)
	if len(entries) == 0 {
		return nil
	}

	return compdb.Write(filepath.Join(root, recordsDir, callID()+".json"), entries)
}

func callID() string {
	return fmt.Sprintf("%020d-%d", time.Now().UnixNano(), os.Getpid())
}

// reportFailure leaves a note for Run. The build must not see the problem,
// except when even the note can't be written.
func reportFailure(root string, cause error) {
	p := filepath.Join(root, failedDir, callID()+".txt")
	if err := os.WriteFile(p, []byte(cause.Error()), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, "cci-lint: this compiler call is not recorded:", cause)
	}
}
