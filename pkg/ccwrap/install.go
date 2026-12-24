package ccwrap

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

// Names in the private directory of a build; see the package comment.
const (
	stateFile  = "shim.json"
	recordsDir = "records"
	failedDir  = "failed"

	kindCC   = "cc"
	kindCXX  = "cxx"
	kindPath = "path"
)

// envRoot tells a shim called by its bare name where its directory is.
const envRoot = "CCI_LINT_WRAP"

// state is what the shims need to know.
type state struct {
	// Commands are the real compilers, with arguments, of kindCC and kindCXX.
	Commands map[string][]string `json:"commands"`
	// Env has the original values of CC and CXX, if they have a shim.
	Env map[string]string `json:"env"`
}

// compilerVars are the variables that get a shim if the user has set them.
// Unset ones stay unset: a build that tests them ("${CC:-clang}") must choose as it does without wrap,
// and the shims in PATH see its choice.
var compilerVars = []struct{ name, kind string }{
	{name: "CC", kind: kindCC},
	{name: "CXX", kind: kindCXX},
}

// compilerName matches the compilers that get a shim in PATH, with the prefix of a cross compiler
// and a version: gcc, arm-none-eabi-gcc, clang++-18. A program that only looks like a compiler
// does no harm: its calls are passed through, and recorded only if they name a C or C++ source.
var compilerName = regexp.MustCompile(`^((.+-)?(cc|c\+\+|gcc|g\+\+|clang|clang\+\+)|cl|clang-cl|icx|icpx|` +
	`ccache|sccache|distcc|icecc)(-\d+(\.\d+)*)?$`)

// install creates the shims in root and returns the variables for the build.
func install(root string, log logutils.Log) ([]string, error) {
	link, err := linker(root)
	if err != nil {
		return nil, err
	}

	if strings.ContainsAny(root, " \t") {
		log.Warnf("the temp directory %s has a space in its path, which breaks many builds; set another one", root)
	}

	st := state{Commands: map[string][]string{}, Env: map[string]string{}}
	env := []string{envRoot + "=" + root}

	for _, v := range compilerVars {
		command, err := realCompiler(os.Getenv(v.name))
		if err != nil {
			return nil, err
		}

		if len(command) == 0 {
			continue
		}

		st.Env[v.name] = os.Getenv(v.name)
		st.Commands[v.kind] = command

		// Makefiles may look at the name of the compiler, so the shim keeps it.
		name := toolName(command[compilerIndex(command)])
		if strings.ContainsAny(name, " \t") {
			name = v.kind
		}

		p := filepath.Join(root, v.kind, name+exeSuffix())
		if err := link(p); err != nil {
			return nil, err
		}

		// Shells take a backslash for an escape; Windows programs accept slashes.
		env = append(env, v.name+"="+filepath.ToSlash(p))
	}

	for _, name := range compilersInPath() {
		if err := link(filepath.Join(root, kindPath, name+exeSuffix())); err != nil {
			return nil, err
		}
	}

	env = append(env, "PATH="+filepath.Join(root, kindPath)+string(os.PathListSeparator)+os.Getenv("PATH"))

	data, err := json.Marshal(st)
	if err != nil {
		return nil, err
	}

	return env, os.WriteFile(filepath.Join(root, stateFile), data, 0o600)
}

// realCompiler splits the value of CC or CXX; an empty one gives nil.
func realCompiler(value string) ([]string, error) {
	value = strings.TrimSpace(value)

	// A path with spaces, or a command with arguments.
	if _, err := exec.LookPath(value); err == nil {
		return []string{value}, nil
	}

	return compdb.SplitCommand(value, runtime.GOOS == windows)
}

// compilersInPath returns the names of the compilers in PATH, without ".exe".
func compilersInPath() []string {
	var res []string

	seen := map[string]bool{}

	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if !filepath.IsAbs(dir) {
			continue
		}

		items, _ := os.ReadDir(dir) // PATH often names missing directories

		for _, it := range items {
			name := toolName(it.Name())
			if seen[name] || !compilerName.MatchString(name) {
				continue
			}

			// Checks the extension on Windows and the permissions elsewhere.
			p, err := exec.LookPath(filepath.Join(dir, name+exeSuffix()))
			if err != nil || !isFile(p) {
				continue
			}

			seen[name] = true
			res = append(res, name)
		}
	}

	return res
}

// linker returns a function that creates a shim at a path.
func linker(root string) (func(path string) error, error) {
	bin, err := os.Executable()
	if err != nil {
		return nil, err
	}

	link := os.Symlink

	if runtime.GOOS == windows {
		// Symlinks need a privilege there. Hard links work, but not to the running binary:
		// it may be on another volume, and its links can't be deleted while it runs.
		src := filepath.Join(root, "cci-lint.exe")
		if err := copyFile(bin, src); err != nil {
			return nil, err
		}

		bin, link = src, func(src, dst string) error {
			if os.Link(src, dst) == nil {
				return nil
			}

			return copyFile(src, dst) // a file system without hard links
		}
	}

	return func(path string) error {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return err
		}

		return link(bin, path)
	}, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o700)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}

	return out.Close()
}

// toolName returns the name of a program without directory and ".exe".
func toolName(path string) string {
	name := filepath.Base(path)
	if ext := filepath.Ext(name); runtime.GOOS == windows && strings.EqualFold(ext, ".exe") {
		name = strings.ToLower(strings.TrimSuffix(name, ext))
	}

	return name
}

// compilerIndex returns the index of the compiler in a command: launchers such as ccache come first.
func compilerIndex(command []string) int {
	for i, c := range command[:len(command)-1] {
		switch toolName(c) {
		case "ccache", "sccache", "distcc", "icecc":
		default:
			return i
		}
	}

	return len(command) - 1
}
