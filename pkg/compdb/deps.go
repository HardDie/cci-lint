package compdb

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// Deps are the files that a compiler call reads, as far as a text scan can tell.
//
// Rather too much than too little: headers in inactive #if branches count, and so do all of the
// candidates in system directories, because #include_next goes from one to the next.
type Deps struct {
	// Files are absolute, the main file first, each once.
	Files []string
	// Missing are the names that no searched directory has, sorted. They may be the compiler's own.
	Missing []string
	// Unknown says why the call may read files that are not here. It is "" if there is no reason.
	Unknown string
	// Size is the size of Files, a guess of how long a tool works on the call.
	Size int64
}

// DepScanner finds the Deps of calls. It reads each file once, so it must not outlive a run.
// It is safe for concurrent use.
type DepScanner struct {
	system []string

	mu    sync.Mutex
	deps  map[string]*scanResult
	files map[string]*scannedFile
	isDir map[string]bool
}

type scanResult struct {
	once sync.Once
	deps Deps
}

// scannedFile is what matters in a file for the scan.
type scannedFile struct {
	once     sync.Once
	exists   bool
	size     int64
	includes []include
	// computed is an #include with a macro, or one in a form that the scan does not know.
	computed string
}

// NewDepScanner returns a scanner. System directories are searched after those of the call.
func NewDepScanner(system []string) *DepScanner {
	return &DepScanner{
		system: system, deps: map[string]*scanResult{}, files: map[string]*scannedFile{}, isDir: map[string]bool{},
	}
}

// Scan returns the files that e reads. The result is shared and must not be changed.
func (s *DepScanner) Scan(e *Entry) *Deps {
	call := dependencyCall(e)
	if call.unknown != "" {
		return &Deps{Files: []string{e.Path()}, Unknown: call.unknown}
	}

	key := strings.Join([]string{
		e.Path(), e.Directory, call.key(), strings.Join(call.forced, "\n"), strings.Join(call.sysroots, "\n"),
	}, "\x00")

	s.mu.Lock()

	res := s.deps[key]
	if res == nil {
		res = &scanResult{}
		s.deps[key] = res
	}

	s.mu.Unlock()

	res.once.Do(func() { res.deps = s.scan(e, &call) })

	return &res.deps
}

func (s *DepScanner) scan(e *Entry, call *depCall) Deps {
	var (
		res     Deps
		seen    = map[string]bool{}
		missing = map[string]bool{}
		todo    []string
		system  = slices.Clone(s.system)
	)

	for _, root := range call.sysroots {
		system = append(system, filepath.Join(root, "usr", "include"), filepath.Join(root, "usr", "include", "c++", "v1"),
			filepath.Join(root, "include"))
	}

	visit := func(path string) {
		if k := pathKey(path); !seen[k] {
			seen[k] = true
			todo = append(todo, path)
		}
	}

	follow := func(inc include, dir string) {
		found := s.resolve(inc, dir, call.searchPath, system)
		for _, path := range found {
			visit(path)
		}

		if len(found) == 0 {
			missing[inc.String()] = true
		}
	}

	visit(e.Path())

	for _, name := range call.forced {
		follow(include{name: name, quoted: true}, e.Directory)

		for _, ext := range []string{".gch", ".pch"} {
			path := absPath(e.Directory, filepath.FromSlash(name)) + ext

			fi, err := os.Stat(path)
			if err == nil && fi.IsDir() {
				res.Unknown = "precompiled headers in " + path
			} else if err == nil {
				res.Files = append(res.Files, path)
			}
		}
	}

	for len(todo) > 0 {
		path := todo[len(todo)-1]
		todo = todo[:len(todo)-1]

		f := s.file(path)
		if !f.exists {
			continue
		}

		res.Files = append(res.Files, path)
		res.Size += f.size

		if f.computed != "" && res.Unknown == "" && !below(path, system) {
			res.Unknown = path + " has " + f.computed
		}

		for _, inc := range f.includes {
			follow(inc, filepath.Dir(path))
		}
	}

	for name := range missing {
		res.Missing = append(res.Missing, name)
	}

	slices.Sort(res.Missing)

	return res
}

func below(path string, dirs []string) bool {
	return slices.ContainsFunc(dirs, func(d string) bool {
		return strings.HasPrefix(pathKey(path), pathKey(d)+string(filepath.Separator))
	})
}

// resolve returns the first match in the directories of the call and all in the system ones.
func (s *DepScanner) resolve(inc include, dir string, sp searchPath, system []string) []string {
	dirs := sp.angle
	if inc.quoted {
		dirs = slices.Concat([]string{dir}, sp.quote, sp.angle)
	}

	var res []string

	for _, d := range dirs {
		if path := absPath(d, inc.name); s.isFile(path) {
			res = append(res, path)

			if !inc.next {
				break
			}
		}
	}

	if len(res) > 0 && !inc.next && !below(res[0], system) {
		return res
	}

	for _, d := range system {
		if path := absPath(d, inc.name); !slices.Contains(res, path) && s.isFile(path) {
			res = append(res, path)
		}
	}

	return res
}

// isFile asks for the directory first: most includes are not in most directories.
func (s *DepScanner) isFile(path string) bool {
	dir := filepath.Dir(path)

	s.mu.Lock()

	ok, known := s.isDir[dir]
	if !known {
		fi, err := os.Stat(dir)
		ok = err == nil && fi.IsDir()
		s.isDir[dir] = ok
	}

	s.mu.Unlock()

	return ok && s.file(path).exists
}

func (s *DepScanner) file(path string) *scannedFile {
	k := pathKey(path)

	s.mu.Lock()

	f := s.files[k]
	if f == nil {
		f = &scannedFile{}
		s.files[k] = f
	}

	s.mu.Unlock()

	f.once.Do(func() {
		if !isFile(path) {
			return
		}

		f.exists = true

		if src, err := os.ReadFile(path); err == nil {
			f.size = int64(len(src))
			f.includes, f.computed = scanIncludes(src)
		} else {
			f.computed = "no permission to read it"
		}
	})

	return f
}

func (inc include) String() string {
	if inc.quoted {
		return `"` + inc.name + `"`
	}

	return "<" + inc.name + ">"
}

var (
	depLine = regexp.MustCompile(`(?:#|%:)[ \t]*(?:/\*.*?\*/[ \t]*)*(include_next|include|import|embed)\b[ \t]*(?:/\*.*?\*/[ \t]*)*(.*)`)
	depName = regexp.MustCompile(`^(?:"([^"]+)"|<([^>]+)>)`)
	hasName = regexp.MustCompile(`__has_(?:include|include_next|embed)[ \t]*\([ \t]*(?:"([^"]+)"|<([^>]+)>)`)
)

// scanIncludes returns what src may include or asks for. It takes lines in comments for code: an
// include too many does no harm.
func scanIncludes(src []byte) (res []include, computed string) {
	add := func(quoted, angle []byte, next bool) {
		inc := include{name: string(quoted) + string(angle), quoted: len(quoted) > 0, next: next}
		if !slices.Contains(res, inc) {
			res = append(res, inc)
		}
	}

	for line := range bytes.Lines(src) {
		if bytes.Contains(line, []byte("__has_")) {
			for _, m := range hasName.FindAllSubmatch(line, -1) {
				add(m[1], m[2], true)
			}
		}

		if bytes.IndexByte(line, '#') < 0 && !bytes.Contains(line, []byte("%:")) {
			continue
		}

		m := depLine.FindSubmatchIndex(line)
		if m == nil {
			continue
		}

		if name := depName.FindSubmatch(line[m[4]:m[5]]); name != nil {
			add(name[1], name[2], string(line[m[2]:m[3]]) == "include_next")
			continue
		}

		// Not for prose, such as "// needs an #include of", or "#include's protect" in limits.h of glibc.
		before := bytes.TrimSpace(line[:m[0]])
		if bytes.HasPrefix(line[m[4]:m[5]], []byte("'")) {
			continue
		}

		if len(before) == 0 || bytes.HasSuffix(before, []byte("*/")) {
			computed = string(bytes.TrimSpace(line[m[0]:m[1]]))
		}
	}

	return res, computed
}

// depCall is a searchPath with what else matters for the files that a call reads.
type depCall struct {
	searchPath

	sysroots []string
	unknown  string
}

// unknownFlags name files, or directories of a kind, that the scan does not follow.
var unknownFlags = regexp.MustCompile(`^(@.` +
	`|-(imacros|include-pch|ivfsoverlay|iframework|iprefix|iwithprefix|cxx-isystem|stdlib\+\+-isystem|F|B|specs|fplugin|wrapper)` +
	`|--?(config|gcc-toolchain|gcc-install-dir)\b` +
	`|-f(modules|module-|prebuilt-module|pass-plugin|profile-(use|instr-use|sample-use)|sanitize-(ignorelist|blacklist)|pch-)` +
	`|-Wp,-(I|i)` +
	`|[-/](Yu|Fp|FU|AI|reference|headerUnit|external:env|ifcSearchDir))`)

func dependencyCall(e *Entry) depCall {
	plain := *e
	plain.Arguments = make([]string, 0, len(e.Arguments))

	for _, a := range e.Arguments {
		if a != "-Xclang" && a != "-Xpreprocessor" {
			plain.Arguments = append(plain.Arguments, strings.TrimPrefix(a, "/clang:"))
		}
	}

	res := depCall{searchPath: newSearchPath(&plain)}

	for i, a := range plain.Arguments {
		if i == 0 {
			continue
		}

		if a == "--" {
			break
		}

		if unknownFlags.MatchString(a) {
			res.unknown = "the flag " + a
			return res
		}

		for _, flag := range []string{"--sysroot=", "--sysroot", "-isysroot"} {
			value, ok := strings.CutPrefix(a, flag)
			if !ok {
				continue
			}

			if value == "" && i+1 < len(plain.Arguments) {
				value = plain.Arguments[i+1]
			}

			res.sysroots = append(res.sysroots, absPath(e.Directory, value))

			break
		}
	}

	return res
}
