package cppcheck

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// cppcheck does not read system headers, and gives up at "#ifndef REG_STARTEND / #error", which
// is about a macro from one. So for files where that happens, the compiler of the build tells
// what the system headers define, and cppcheck gets the macros that the project asks for in its
// conditionals. All macros would be too many, and the include guards among them do harm.

// macroTests has the names in the conditionals of project files. Many sources share headers.
type macroTests struct {
	mu     sync.Mutex
	byFile map[string][]string
}

func (m *macroTests) names(path string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()

	if names, ok := m.byFile[path]; ok {
		return names
	}

	var names []string

	if src, err := os.ReadFile(path); err == nil {
		for _, d := range ccsyntax.Directives(ccsyntax.Lex(ccsyntax.C, src), src) {
			if !strings.HasPrefix(d.Name, "if") && !strings.HasPrefix(d.Name, "elif") {
				continue
			}

			for _, a := range d.Args {
				if a.Kind == ccsyntax.TokenIdent {
					names = append(names, a.Text(src))
				}
			}
		}
	}

	if m.byFile == nil {
		m.byFile = map[string][]string{}
	}

	m.byFile[path] = names

	return names
}

// systemMacros returns "-DNAME=value" for the macros of system headers that c depends on.
// It is empty if the compiler can't tell.
func (m *macroTests) systemMacros(ctx context.Context, lc *linter.Context, e *compdb.Entry, c *call) []string {
	if e.IsCL() || len(e.Arguments) == 0 {
		return nil
	}

	program := e.Arguments[0]
	if strings.ContainsAny(program, `/\`) {
		program = resolve(e.Directory, program)
	} else if found, err := exec.LookPath(program); err == nil {
		program = found
	} else {
		return nil
	}

	check := e.ForCheck()

	out, err := lc.Cache.Run(ctx, lc.Pool, &toolrun.Call{
		Cmd:     toolrun.Cmd{Path: program, Args: preprocessArgs(check.Arguments[1:], e.Directory), Dir: e.Directory},
		Entries: []compdb.Entry{check},
		Usable:  func(out *toolrun.Output) bool { return out.ExitCode == 0 && len(out.Stdout) > 0 },
	})
	if err != nil || len(out.Stdout) == 0 {
		return nil
	}

	defined, files := parseMacros(out.Stdout, e.Directory, c.includeDirs)

	// Code behind it is for clang only; see target.macros.
	delete(defined, "__clang__")

	var (
		res  []string
		done = map[string]bool{}
		add  func(name string)
	)

	for _, own := range slices.Concat(c.defines, c.undefines, c.predefined) {
		done[macroName(own)] = true
	}

	add = func(name string) {
		value, ok := defined[name]
		if !ok || done[name] {
			return
		}

		done[name] = true
		res = append(res, "-D"+name+"="+value)

		// The value may have more of them.
		for _, t := range ccsyntax.Lex(ccsyntax.C, []byte(value)) {
			if t.Kind == ccsyntax.TokenIdent {
				add(t.Text([]byte(value)))
			}
		}
	}

	for _, file := range files {
		for _, name := range m.names(file) {
			add(name)
		}
	}

	return res
}

// preprocessArgs makes the compiler print the code with all "#define" lines in it.
//
// An "-include" with a precompiled header next to it is left out: its macros would not be printed.
func preprocessArgs(args []string, dir string) []string {
	var res []string

	for i := 0; i < len(args); i++ {
		if args[i] == "--" {
			return slices.Concat(res, []string{"-E", "-dD"}, args[i:])
		}

		if args[i] == "-include" && i+1 < len(args) && compdb.HasPrecompiled(dir, args[i+1]) {
			i++
			continue
		}

		res = append(res, args[i])
	}

	return append(res, "-E", "-dD")
}

// parseMacros reads the output of "-E -dD": the macros without parameters that system headers
// leave defined, and the other files. "# 1 "/usr/include/a.h" 1 3" starts a part of a file, and
// 3 is for system headers. A header in one of includeDirs may say that too, with a #pragma, but
// cppcheck reads it like the others.
func parseMacros(out []byte, dir string, includeDirs []string) (defined map[string]string, files []string) {
	var (
		system bool
		seen   = map[string]bool{}
		lines  = bufio.NewScanner(bytes.NewReader(out))
	)

	const longest = 16 << 20

	defined = map[string]string{}

	lines.Buffer(nil, longest)

	for lines.Scan() {
		line := lines.Text()
		if !strings.HasPrefix(line, "#") {
			continue
		}

		if name, ok := strings.CutPrefix(line, "#undef "); ok {
			delete(defined, strings.TrimSpace(name))
			continue
		}

		if def, ok := strings.CutPrefix(line, "#define "); ok {
			name, value, _ := strings.Cut(def, " ")

			delete(defined, name)

			if system && !strings.Contains(name, "(") {
				defined[name] = strings.TrimSpace(value)
			}

			continue
		}

		start, end := strings.Index(line, `"`), strings.LastIndex(line, `"`)
		if start < 0 || end <= start || !strings.HasPrefix(line, "# ") {
			continue // such as #pragma
		}

		name := strings.ReplaceAll(line[start+1:end], `\\`, `\`)
		path := filepath.Clean(resolve(dir, filepath.FromSlash(name)))
		system = strings.HasPrefix(name, "<") || slices.Contains(strings.Fields(line[end+1:]), "3") &&
			!slices.ContainsFunc(includeDirs, func(d string) bool {
				return strings.HasPrefix(path, filepath.Clean(d)+string(filepath.Separator))
			})

		if !system && !seen[path] {
			seen[path] = true
			files = append(files, path)
		}
	}

	return defined, files
}
