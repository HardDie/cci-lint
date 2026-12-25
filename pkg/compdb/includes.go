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

// Includer returns the first entry, in database order, whose main file includes file,
// directly or through other headers. File is an absolute path.
//
// A header has no entry of its own, so it is compiled with the flags of such an entry.
// The entry is returned as is: its File and Arguments still name the including file.
//
// Includes are found by a text scan, not by a preprocessor:
//   - includes in inactive #if branches and in block comments count;
//   - includes through a macro are not seen;
//   - only directories named in the arguments are searched, not the compiler's own.
//
// Files are read on the first call that needs them, and only until file is found.
func (db *Database) Includer(file string) (Entry, bool) {
	if db == nil {
		return Entry{}, false
	}

	x := db.includes

	x.mu.Lock()
	defer x.mu.Unlock()

	i, ok := x.find(db.Entries, file)
	if !ok {
		return Entry{}, false
	}

	return db.Entries[i], true
}

// includeIndex remembers what find has scanned. Its maps are keyed by pathKey.
type includeIndex struct {
	mu sync.Mutex
	// next is the first entry that is not scanned yet.
	next int
	// includer is the first entry that includes a file.
	includer map[string]int
	// seen are the scanned files per search path.
	// Below one search path a file always leads to the same headers,
	// so entries that share it scan a common header once.
	seen map[string]map[string]bool
	// directives caches the includes of a file.
	directives map[string][]include
	// exists caches file checks.
	exists map[string]bool
}

func newIncludeIndex() *includeIndex {
	return &includeIndex{
		includer:   map[string]int{},
		seen:       map[string]map[string]bool{},
		directives: map[string][]include{},
		exists:     map[string]bool{},
	}
}

// find returns the first of entries that includes file. All calls must get the same entries.
func (x *includeIndex) find(entries []Entry, file string) (int, bool) {
	keys := lookupKeys(file)

	for {
		for _, k := range keys {
			if i, ok := x.includer[k]; ok {
				return i, true
			}
		}

		if x.next == len(entries) {
			return 0, false
		}

		x.scan(x.next, &entries[x.next])
		x.next++
	}
}

// include is one #include directive.
type include struct {
	name   string
	quoted bool // "name", not <name>
	next   bool // all matches count, not only the first one; see DepScanner
}

// scan records entry i as the includer of every file it reaches that has none yet.
func (x *includeIndex) scan(i int, e *Entry) {
	sp := newSearchPath(e)

	seen := x.seen[sp.key()]
	if seen == nil {
		seen = map[string]bool{}
		x.seen[sp.key()] = seen
	}

	var todo []string

	visit := func(path string) {
		if k := pathKey(path); !seen[k] {
			seen[k] = true
			todo = append(todo, path)
		}
	}

	follow := func(inc include, dir string) {
		path := x.resolve(inc, dir, sp)
		if path == "" {
			return
		}

		if k := pathKey(path); !x.has(k) {
			x.includer[k] = i
		}

		visit(path)
	}

	visit(e.Path())

	for _, name := range sp.forced {
		follow(include{name: name, quoted: true}, e.Directory)
	}

	for len(todo) > 0 {
		path := todo[len(todo)-1]
		todo = todo[:len(todo)-1]

		for _, inc := range x.includesOf(path) {
			follow(inc, filepath.Dir(path))
		}
	}
}

func (x *includeIndex) has(key string) bool {
	_, ok := x.includer[key]
	return ok
}

// resolve returns the file that inc names in a file in dir, or "".
func (x *includeIndex) resolve(inc include, dir string, sp searchPath) string {
	dirs := sp.angle
	if inc.quoted {
		dirs = slices.Concat([]string{dir}, sp.quote, sp.angle)
	}

	for _, d := range dirs {
		path := absPath(d, inc.name)

		k := pathKey(path)

		ok, known := x.exists[k]
		if !known {
			ok = isFile(path)
			x.exists[k] = ok
		}

		if ok {
			return path
		}
	}

	return ""
}

// includesOf returns the includes of a file; a file that can't be read has none.
func (x *includeIndex) includesOf(path string) []include {
	k := pathKey(path)

	res, ok := x.directives[k]
	if !ok {
		if src, err := os.ReadFile(path); err == nil {
			res = parseIncludes(src)
		}

		x.directives[k] = res
	}

	return res
}

var includeLine = regexp.MustCompile(`^#[ \t]*(?:include|import)[ \t]*(?:"([^"]+)"|<([^>]+)>)`)

func parseIncludes(src []byte) []include {
	var res []include

	for line := range bytes.Lines(src) {
		line = bytes.TrimLeft(line, " \t")
		if len(line) == 0 || line[0] != '#' {
			continue
		}

		if m := includeLine.FindSubmatch(line); m != nil {
			res = append(res, include{name: string(m[1]) + string(m[2]), quoted: len(m[1]) > 0})
		}
	}

	return res
}

// searchPath is where a compiler call looks for headers.
type searchPath struct {
	// quote directories are searched only for "name".
	quote []string
	// angle directories are searched for both forms.
	angle []string
	// forced are headers included from the command line.
	forced []string
}

// key identifies the directories.
func (sp searchPath) key() string {
	return strings.Join(sp.quote, "\n") + "\x00" + strings.Join(sp.angle, "\n")
}

// newSearchPath reads the include flags of gcc, clang and, for cl and clang-cl, MSVC.
func newSearchPath(e *Entry) searchPath {
	var (
		sp                  searchPath
		user, system, after []string
	)

	// -Xclang stands before each half of a "flag value" pair.
	args := slices.DeleteFunc(slices.Clone(e.Arguments), func(a string) bool { return a == "-Xclang" })

	flags := []struct {
		name string
		dst  *[]string
	}{
		{"-iquote", &sp.quote},
		{"-isystem", &system},
		{"-idirafter", &after},
		{"-I", &user},
	}

	cl := isCL(args)
	if cl {
		// cl accepts "-" in place of "/".
		for i, a := range args {
			if strings.HasPrefix(a, "/") {
				args[i] = "-" + a[1:]
			}
		}

		flags = append(flags, []struct {
			name string
			dst  *[]string
		}{
			{"-external:I", &system},
			{"-imsvc", &system},
			{"-FI", &sp.forced},
		}...)
	}

	for i := 1; i < len(args); i++ {
		if args[i] == "-include" && i+1 < len(args) {
			i++
			sp.forced = append(sp.forced, args[i])

			continue
		}

		for _, f := range flags {
			value, ok := strings.CutPrefix(args[i], f.name)
			if !ok {
				continue
			}

			if value == "" && i+1 < len(args) {
				i++
				value = args[i]
			}

			if f.dst != &sp.forced {
				value = absPath(e.Directory, value)
			}

			*f.dst = append(*f.dst, value)

			break
		}
	}

	sp.angle = slices.Concat(user, system, after)

	return sp
}

// clName is cl, clang-cl or clang-cl-18.
var clName = regexp.MustCompile(`^(cl|clang-cl(-[0-9.]+)?)$`)

// isCL reports whether the compiler takes MSVC flags.
// It may stand behind a launcher such as ccache.
func isCL(args []string) bool {
	for _, a := range args[:min(2, len(args))] {
		name := strings.ToLower(a[strings.LastIndexAny(a, `/\`)+1:])
		if name = strings.TrimSuffix(name, ".exe"); clName.MatchString(name) {
			return true
		}
	}

	return false
}
