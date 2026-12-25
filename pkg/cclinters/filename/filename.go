// Package filename is the file-name linter: a file is named after the class in it, or matches a pattern.
//
// The class check stays quiet unless the file is about one class. In a header that is the only class
// at the top level; in a source it is the only class with methods. It must also be most of the code.
// Structs are helpers: they do not make a file theirs, but a file may be named after one.
//
// The pattern is off by default. It is for the names of all linted files, with the extension, in C
// too; names of directories do not count. A file that does not match it gets no issue about a class.
package filename

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "file-name"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.FileNameSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.FileName
	}

	var once sync.Once

	pattern, err := regexp.Compile(settings.Pattern)

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks that files are named after the class in them, or match a pattern.",
		// Tokens show all classes, also those that the parser does not understand because of a macro.
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			if err != nil {
				var first error

				// The same for all files, so say it once.
				once.Do(func() { first = fmt.Errorf("pattern: %w", err) })

				return first
			}

			// An empty pattern matches all names.
			if base := filepath.Base(p.File); !pattern.MatchString(base) {
				p.Reportf(ccsyntax.Position{Line: 1, Column: 1}, "file name '%s' does not match '%s'", base, pattern)
				return nil
			}

			run(p, settings)

			return nil
		},
	}
}

func run(p *ccanalysis.Pass, settings *config.FileNameSettings) {
	if p.Lang != ccsyntax.CPP {
		return
	}

	base := filepath.Base(p.File)
	ext := filepath.Ext(base)
	n := &namer{settings: settings, stem: strings.TrimSuffix(base, ext)}

	// The internals of a subsystem, which is seldom named like one of its classes.
	if s := strings.ToLower(n.stem); strings.HasSuffix(s, "_local") {
		return
	}

	switch strings.ToLower(ext) {
	case ".h", ".hh", ".hpp", ".hxx", ".h++":
		f := scan(p.Src, p.Tokens())
		if class := mainClass(f); class != nil && !n.matchesAny(f) {
			p.Reportf(class.pos, "file '%s' defines class '%s', expected name '%s'",
				base, class.name, n.fileName(class.name)+ext)
		}
	case ".cc", ".cpp", ".cxx", ".c++":
		f := scan(p.Src, p.Tokens())
		if class := mainOwner(f, n); class != nil && !n.matchesAny(f) {
			want := n.fileName(class.name)
			p.Reportf(class.pos, "file '%s' has the methods of class '%s', expected name '%s' or '%s'",
				base, class.name, want+ext, want+"_<part>"+ext)
		}
	}
}

// mainClass returns the only class of a header, or nil.
func mainClass(f *file) *class {
	if !f.complete || len(f.classes) != 1 {
		return nil
	}

	c := f.classes[0]
	if strings.Contains(c.name, "::") || !f.isMostly(c.name) {
		return nil
	}

	return c
}

// mainOwner returns the class that all methods of a source belong to, or nil.
func mainOwner(f *file, n *namer) *class {
	if !f.complete || f.hasMain || len(f.owners) != 1 {
		return nil
	}

	owner := f.owners[0]

	switch {
	case strings.Contains(owner.name, "::"):
		return nil // the outer name may be a class or a namespace
	case slices.Contains(f.others, owner.name):
		return nil // a helper struct or a namespace
	case f.functions >= owner.methods || !f.isMostly(owner.name):
		return nil // the file is about its functions or tables
	case !owner.proven && !n.hasPrefix(owner.name) && f.class(owner.name) == nil:
		return nil // "a::f() {}" may also be a function of namespace a
	}

	return owner
}

// isMostly reports whether at least half of the code is the class with that name and its methods.
// Without this, a small helper in a header of declarations would look like the main thing.
func (f *file) isMostly(name string) bool {
	size := 0

	for _, c := range []*class{f.class(name), f.owner(name)} {
		if c != nil {
			size += c.size
		}
	}

	return 2*size >= f.size
}

// namer compares names with the name of the file.
type namer struct {
	settings *config.FileNameSettings
	stem     string
}

// hasPrefix reports whether class starts with the prefix: "idWinding", but not "identity".
func (n *namer) hasPrefix(class string) bool {
	prefix := n.settings.ClassPrefix

	rest, ok := strings.CutPrefix(class, prefix)
	if !ok || prefix == "" || rest == "" {
		return false
	}

	last, _ := utf8.DecodeLastRuneInString(prefix)
	next, _ := utf8.DecodeRuneInString(rest)

	return !unicode.IsLetter(last) || !unicode.IsLower(next)
}

// fileName returns the expected name for class, without extension.
func (n *namer) fileName(class string) string {
	if n.hasPrefix(class) {
		return strings.TrimPrefix(class, n.settings.ClassPrefix)
	}

	return class
}

// matchesAny reports whether the file is named after anything in it.
func (n *namer) matchesAny(f *file) bool {
	for _, c := range slices.Concat(f.classes, f.owners) {
		for part := range strings.SplitSeq(c.name, "::") {
			// FooLocal and FooImpl implement the interface Foo.
			name := n.fileName(part)
			if n.matches(name) || n.matches(strings.TrimSuffix(name, "Local")) || n.matches(strings.TrimSuffix(name, "Impl")) {
				return true
			}
		}
	}

	for _, name := range f.others {
		// typedef struct winding_s { } winding_t;
		if n.matches(n.fileName(name)) || n.matches(strings.TrimSuffix(strings.TrimSuffix(name, "_t"), "_s")) {
			return true
		}
	}

	return false
}

// matches accepts "Winding" and "Winding_<part>".
func (n *namer) matches(want string) bool {
	if want == "" || len(n.stem) > len(want) && n.stem[len(want)] != '_' || len(n.stem) < len(want) {
		return false
	}

	got := n.stem[:len(want)]

	return got == want || n.settings.IgnoreCase && strings.EqualFold(got, want)
}
