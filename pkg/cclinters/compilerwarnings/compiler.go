package compilerwarnings

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccflags"
	"github.com/HardDie/cci-lint/pkg/compdb"
)

// compiler is the program for one entry.
type compiler struct {
	// name is as in the settings or the entry.
	name string
	// index is the place of the compiler in the arguments of the entry, after a launcher.
	index int
}

func (l *Linter) compilerOf(entry *compdb.Entry) compiler {
	index := compilerIndex(entry.Arguments)
	if l.compiler != "" {
		return compiler{name: l.compiler, index: index}
	}

	return compiler{name: entry.Arguments[index], index: index}
}

// finder looks for programs and remembers the answers.
type finder struct {
	found        map[string]string
	missing      []string // reasons
	missingFiles int
}

// path returns the path of c for entry, or "" if there is no such program.
func (l *Linter) path(find *finder, c compiler, entry *compdb.Entry, origin ccflags.Origin, baseDir string) string {
	switch {
	case l.compiler != "":
		return find.look(c.name, baseDir)
	case origin != ccflags.FromFallback:
		return find.look(c.name, entry.Directory)
	case isCXX(c.name):
		return find.first("clang++", "g++", "c++")
	default:
		return find.first("clang", "gcc", "cc")
	}
}

// look returns the path of a program: a bare name is searched in PATH, a path is relative to dir.
func (f *finder) look(name, dir string) string {
	if strings.ContainsRune(name, '/') || strings.ContainsRune(name, filepath.Separator) {
		name = filepath.FromSlash(name)
		if !filepath.IsAbs(name) {
			name = filepath.Join(dir, name)
		}
	}

	path, ok := f.found[name]
	if !ok {
		var err error

		// With an error the path is not used: LookPath gives one for a program in the current directory.
		if path, err = exec.LookPath(name); err != nil {
			path = ""

			f.missing = append(f.missing, err.Error())
		}

		f.found[name] = path
	}

	return path
}

// first returns the path of the first of names that is in PATH.
func (f *finder) first(names ...string) string {
	key := strings.Join(names, ", ")

	if path, ok := f.found[key]; ok {
		return path
	}

	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			f.found[key] = path
			return path
		}
	}

	f.found[key] = ""
	f.missing = append(f.missing, "none of "+key+" is in PATH")

	return ""
}

func (f *finder) err() error {
	if f.missingFiles == 0 {
		return nil
	}

	return fmt.Errorf("no compiler for %d file(s): %s; install it, set linters.settings.%s.compiler, or disable %s",
		f.missingFiles, strings.Join(f.missing, "; "), linterName, linterName)
}

// compilerIndex skips a launcher such as ccache: it is of no use for a check that writes nothing.
func compilerIndex(args []string) int {
	launchers := []string{"ccache", "sccache", "distcc", "icecc"}
	if len(args) > 1 && !strings.HasPrefix(args[1], "-") && slices.Contains(launchers, programName(args[0])) {
		return 1
	}

	return 0
}

type flagStyle int

const (
	styleGNU flagStyle = iota
	styleCL
	styleClangCL
)

// style tells which flags a compiler takes.
func style(compiler string) flagStyle {
	switch name := programName(compiler); {
	case name == "cl":
		return styleCL
	case strings.HasPrefix(name, "clang-cl"):
		return styleClangCL
	default:
		return styleGNU
	}
}

func isCXX(compiler string) bool {
	return strings.Contains(programName(compiler), "++")
}

// programName is the name without the directory and ".exe", for a path of any OS.
func programName(path string) string {
	name := strings.ToLower(path[strings.LastIndexAny(path, `/\`)+1:])
	return strings.TrimSuffix(name, ".exe")
}
