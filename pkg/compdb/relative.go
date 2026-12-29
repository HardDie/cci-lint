package compdb

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Relative returns entries for a database at path that also work when the project is
// somewhere else, such as in a container. Root is the project directory; entries is not modified.
//
// Paths below root become relative: the directory to the database, as Load reads it, and all
// others to the directory, as compilers read them. Paths outside root stay absolute.
// Without a root, or with a database outside of it, the entries are returned as they are.
//
// Macro values stay: a path in "-DCONFIG=..." may be used by an #include, which does not
// look in the directory of the call.
func Relative(entries []Entry, path, root string) []Entry {
	if root == "" {
		return entries
	}

	r, ok := newRelativizer(path, root)
	if !ok {
		return entries
	}

	res := make([]Entry, 0, len(entries))
	for i := range entries {
		res = append(res, r.entry(entries[i]))
	}

	return res
}

// relativizer rewrites paths. Inside it, a "place" is a path relative to the project.
type relativizer struct {
	// roots are the project directory as given and with symlinks resolved:
	// a build may record either.
	roots []string
	// db is the place of the directory of the database.
	db string
	// straight caches isStraight.
	straight map[string]bool
}

func newRelativizer(path, root string) (*relativizer, bool) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, false
	}

	if root, err = filepath.Abs(root); err != nil {
		return nil, false
	}

	dir := databaseDir(path)

	// "-o ../compile_commands.json" in a build directory: the project is around both.
	if above := (&relativizer{roots: rootsOf(dir)}); above.contains(root) {
		root = dir
	}

	r := &relativizer{roots: rootsOf(root), straight: map[string]bool{}}

	var ok bool
	r.db, ok = r.place(dir)

	return r, ok
}

func rootsOf(dir string) []string {
	res := []string{dir}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil && resolved != dir {
		res = append(res, resolved)
	}

	return res
}

// place returns the place of an absolute path, or false if it is outside the project.
func (r *relativizer) place(path string) (string, bool) {
	if !filepath.IsAbs(path) {
		return "", false
	}

	for _, root := range r.roots {
		if rel, err := filepath.Rel(root, path); err == nil && filepath.IsLocal(rel) {
			return rel, true
		}
	}

	return "", false
}

func (r *relativizer) contains(path string) bool {
	_, ok := r.place(path)
	return ok
}

func (r *relativizer) entry(e Entry) Entry {
	dir, ok := r.place(e.Directory)
	if !ok {
		return e
	}

	// The rules to split a command depend on the directory, which no longer tells the OS.
	if len(e.Arguments) == 0 {
		args, err := splitCommand(e.Command, isWindowsPath(e.Directory))
		if err != nil {
			return e
		}

		e.Arguments = args
	}

	e.Command = ""
	e.Directory = between(r.db, dir)
	e.File = r.path(dir, e.File)
	e.Output = r.path(dir, e.Output)
	e.Arguments = slices.Clone(e.Arguments)

	for i, a := range e.Arguments {
		e.Arguments[i] = r.argument(dir, a)
	}

	return e
}

// path returns path relative to the place dir, or as it is when that is not possible.
func (r *relativizer) path(dir, path string) string {
	p, ok := r.place(path)
	if !ok {
		return path
	}

	rel := between(dir, p)
	if strings.HasPrefix(rel, "..") && !r.isStraight(dir) {
		return path
	}

	return rel
}

// isStraight reports whether ".." in the place dir leads to its parent in the project.
// It does not in a build directory that is a symlink to another disk.
func (r *relativizer) isStraight(dir string) bool {
	res, ok := r.straight[dir]
	if !ok {
		resolved, err := filepath.EvalSymlinks(filepath.Join(r.roots[0], dir))
		res = err != nil || pathKey(resolved) == pathKey(filepath.Join(r.roots[len(r.roots)-1], dir))
		r.straight[dir] = res
	}

	return res
}

var (
	// pathFlags are flags with a path attached to them.
	pathFlags = []string{
		"-I", "-isystem", "-iquote", "-idirafter", "-include", "-imacros", "-isysroot", "-iprefix", "-iframework",
		"-F", "-L", "-B", "-o", "-MF", "-MT", "-MQ", "@",
		"/I", "/FI", "/Fo", "/Fd", "/Fp", "/Fe", "/Fa", "/Tc", "/Tp", "/external:I",
		"-FI", "-Fo", "-Fd", "-Fp", "-Fe", "-Fa", "-Tc", "-Tp", "-external:I", "-imsvc", "/imsvc",
	}
	// valueFlag is --sysroot=path and the like.
	valueFlag = regexp.MustCompile(`^--?[A-Za-z][-\w]*=`)
)

// argument makes the path in a compiler argument relative to the place dir.
func (r *relativizer) argument(dir, arg string) string {
	if r.contains(arg) {
		return r.path(dir, arg)
	}

	for _, flag := range pathFlags {
		if value, ok := strings.CutPrefix(arg, flag); ok && r.contains(value) {
			return flag + r.path(dir, value)
		}
	}

	flag := valueFlag.FindString(arg)

	switch {
	case flag == "", strings.HasPrefix(flag, "-D"):
		return arg
	case strings.HasSuffix(flag, "-prefix-map="): // old=new, compared as text
		return arg
	default:
		return flag + r.path(dir, arg[len(flag):])
	}
}

// between returns the path from one place to another, with "/", which works on every OS.
// It starts with "." so that it never looks like a flag or like a program in PATH.
func between(from, to string) string {
	rel, err := filepath.Rel(from, to)
	if err != nil { // not possible: both are relative and without ".."
		return to
	}

	rel = filepath.ToSlash(rel)
	if rel == "." || rel == ".." || strings.HasPrefix(rel, "../") {
		return rel
	}

	return "./" + rel
}

// databaseDir returns the directory that relative directories of the database at path start from.
// Path is absolute. For a link to a database in a build directory it is the build directory.
func databaseDir(path string) string {
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		if target, err := filepath.EvalSymlinks(path); err == nil {
			return filepath.Dir(target)
		}
	}

	return filepath.Dir(path)
}
