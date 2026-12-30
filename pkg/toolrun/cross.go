package toolrun

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

// Cross gives clang tools the target and the system headers of gcc cross compilers (see ADR 003).
//
// Clang tools read the calls of the build, but do not know where another compiler has its headers.
// They would take those of the host. So the compiler itself is asked, once for all files that are
// built alike. A nil Cross changes nothing.
type Cross struct {
	// Exec starts the compiler; tests replace it.
	Exec func(ctx context.Context, cmd Cmd) (*Output, error)

	log logutils.Log

	mu      sync.Mutex
	answers map[string]*answer
	warned  map[string]bool
}

// NewCross returns a Cross for one run.
func NewCross(log logutils.Log) *Cross {
	return &Cross{Exec: execute, log: log, answers: map[string]*answer{}, warned: map[string]bool{}}
}

// answer is kept when it is an error too: each question may take until the time limit.
type answer struct {
	headers *systemHeaders
	err     error
}

// systemHeaders is what a compiler tells about itself.
type systemHeaders struct {
	target string
	// before and after are the directories around the headers of the compiler itself, such as
	// stddef.h. Clang must use its own ones in their place.
	before, after []string
}

// crossName matches gcc with a target in its name, such as "aarch64-linux-gnu-gcc-13". Only
// architectures that clang knows are listed: with another one, clang would refuse the call.
var crossName = regexp.MustCompile(`^(aarch64|arm|thumb|x86_64|i[3-7]86|riscv(32|64)|mips|powerpc|ppc|s390x|sparc|loongarch|avr|msp430)` +
	`\w*(-[\w.]+)+-(gcc|g\+\+|cc|c\+\+)(-[\d.]+)?$`)

// ForClang returns the call e for a clang tool. If the compiler can't be asked, that is e itself.
func (c *Cross) ForClang(ctx context.Context, e *compdb.Entry) compdb.Entry {
	if c == nil || e.IsCL() || len(e.Arguments) == 0 {
		return *e
	}

	index := compilerAt(e.Arguments)
	if !crossName.MatchString(programName(e.Arguments[index])) {
		return *e
	}

	own, tail := e.Arguments[index+1:], []string(nil)
	if i := slices.Index(own, "--"); i >= 0 {
		own, tail = own[:i], own[i:]
	}

	if slices.ContainsFunc(own, func(a string) bool { return strings.HasPrefix(a, "--target=") || a == "-target" }) {
		return *e
	}

	headers, err := c.ask(ctx, e, e.Arguments[index], own)
	if err != nil {
		c.warn(ctx, e.Arguments[index], err)
		return *e
	}

	added := []string{"--target=" + headers.target}
	if !slices.Contains(own, "-nostdinc") { // with it, clang warns that the other flag is unused
		added = append(added, "-nostdlibinc")
	}

	for _, dir := range headers.after {
		added = append(added, "-idirafter", dir)
	}

	var last []string // after those of the build, as in gcc
	for _, dir := range headers.before {
		last = append(last, "-isystem", dir)
	}

	res := *e
	res.Arguments = slices.Concat(e.Arguments[:index+1], added, own, last, tail)

	return res
}

func (c *Cross) warn(ctx context.Context, compiler string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ctx.Err() == nil && !c.warned[compiler] {
		c.warned[compiler] = true
		c.log.Warnf("can't ask %s for its system headers, clang tools may use those of this machine: %v", compiler, err)
	}
}

// ask returns what the compiler says for the flags args of e.
func (c *Cross) ask(ctx context.Context, e *compdb.Entry, compiler string, args []string) (*systemHeaders, error) {
	// It may hide a -nostdinc.
	if i := slices.IndexFunc(args, func(a string) bool { return strings.HasPrefix(a, "@") }); i >= 0 {
		return nil, fmt.Errorf("%s has flags in the response file %s", e.File, args[i])
	}

	path, err := findProgram(compiler, e.Directory)
	if err != nil {
		return nil, err
	}

	flags, hasPath := headerFlags(args)
	cmd := Cmd{Path: path, Args: slices.Concat([]string{"-E", "-v", "-x", headerLanguage(e, compiler, args)}, flags, []string{"-"})}

	if hasPath { // it may be relative
		cmd.Dir = e.Directory
	}

	key := strings.Join(append([]string{cmd.Path, cmd.Dir}, cmd.Args...), "\x00")

	c.mu.Lock()
	defer c.mu.Unlock()

	res := c.answers[key]
	if res == nil {
		res = &answer{}
		res.headers, res.err = c.run(ctx, cmd)
		c.answers[key] = res
	}

	return res.headers, res.err
}

func (c *Cross) run(ctx context.Context, cmd Cmd) (*systemHeaders, error) {
	ctx, cancel := context.WithTimeout(ctx, askTime)
	defer cancel()

	out, err := c.Exec(ctx, cmd)
	if err != nil {
		return nil, err
	}

	if out.ExitCode != 0 {
		return nil, out.Failure(cmd.Path)
	}

	return parseSystemHeaders(string(out.Stderr), cmd.Dir)
}

// headerFlags returns the flags that change where gcc looks for system headers. The directories
// of the project are left out: clang tools get them from the call itself.
func headerFlags(args []string) (res []string, hasPath bool) {
	for i := 0; i < len(args); i++ {
		a := args[i]

		switch {
		case a == "--sysroot", a == "-isysroot", a == "-B":
			if i+1 < len(args) {
				res = append(res, a, args[i+1])
				hasPath = true
			}

			i++
		case slices.Contains([]string{"-I", "-D", "-U", "-include", "-imacros", "-isystem", "-iquote", "-idirafter", "-x"}, a):
			i++
		case strings.HasPrefix(a, "--sysroot="), strings.HasPrefix(a, "-isysroot"), strings.HasPrefix(a, "-B"),
			strings.HasPrefix(a, "-specs="), strings.HasPrefix(a, "--specs="):
			res = append(res, a)
			hasPath = true
		case strings.HasPrefix(a, "-m"), a == "-nostdinc", a == "-nostdinc++":
			res = append(res, a)
		}
	}

	return res, hasPath
}

// headerLanguage returns "c" or "c++", which have different system headers.
func headerLanguage(e *compdb.Entry, compiler string, args []string) string {
	cxx := strings.Contains(programName(compiler), "++") ||
		slices.Contains([]string{".cc", ".cp", ".cpp", ".cxx", ".c++", ".C", ".CPP", ".hh", ".hpp", ".hxx"}, filepath.Ext(e.File))

	for i, a := range args {
		lang, ok := strings.CutPrefix(a, "-x")
		if !ok {
			continue
		}

		if lang == "" && i+1 < len(args) {
			lang = args[i+1]
		}

		cxx = strings.HasPrefix(lang, "c++")
	}

	if cxx {
		return "c++"
	}

	return "c"
}

// compilerHeaders matches the directory with the headers of gcc itself: lib/gcc/<target>/<version>/include.
var compilerHeaders = regexp.MustCompile(`/gcc[^/]*/[^/]+/\d[^/]*/include(-fixed)?$`)

// parseSystemHeaders reads what "gcc -E -v" prints; relative directories are relative to dir.
func parseSystemHeaders(text, dir string) (*systemHeaders, error) {
	var (
		res           = &systemHeaders{}
		gcc, own      bool
		inList, ended bool
	)

	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")

		if target, ok := strings.CutPrefix(line, "Target: "); ok {
			res.target = strings.TrimSpace(target)
		}

		gcc = gcc || strings.HasPrefix(line, "gcc version ")

		switch {
		case strings.HasPrefix(line, "#include <...> search starts here"):
			inList = true
		case strings.HasPrefix(line, "End of search list"):
			inList, ended = false, true
		case inList:
			path := cleanDir(dir, strings.TrimSpace(line))

			switch {
			case compilerHeaders.MatchString(filepath.ToSlash(path)):
				own = true
			case own:
				res.after = append(res.after, path)
			default:
				res.before = append(res.before, path)
			}
		}
	}

	if !gcc || !ended || res.target == "" {
		return nil, errors.New("it does not answer like gcc")
	}

	return res, nil
}

// cleanDir makes path absolute and drops the ".." in it, unless a link makes that another directory.
func cleanDir(dir, path string) string {
	path = filepath.FromSlash(path)
	if !filepath.IsAbs(path) {
		path = dir + string(filepath.Separator) + path
	}

	clean := filepath.Clean(path)

	want, err := os.Stat(path)
	if err != nil {
		return clean
	}

	if got, err := os.Stat(clean); err == nil && os.SameFile(want, got) {
		return clean
	}

	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}

	return clean
}

// findProgram returns the absolute path of a compiler: a bare name is searched in PATH, a path is
// relative to dir.
func findProgram(name, dir string) (string, error) {
	if strings.ContainsRune(name, '/') || strings.ContainsRune(name, filepath.Separator) {
		if name = filepath.FromSlash(name); !filepath.IsAbs(name) {
			name = filepath.Join(dir, name)
		}
	}

	return exec.LookPath(name)
}

// compilerAt returns the index of the compiler, after launchers such as ccache.
func compilerAt(args []string) int {
	i := 0
	for i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") &&
		slices.Contains([]string{"ccache", "sccache", "distcc", "icecc"}, programName(args[i])) {
		i++
	}

	return i
}

// programName is the name without the directory and ".exe", for a path of any OS.
func programName(path string) string {
	return strings.TrimSuffix(strings.ToLower(path[strings.LastIndexAny(path, `/\`)+1:]), ".exe")
}
