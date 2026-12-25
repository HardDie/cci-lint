// Package declarationplace is the declaration-place linter: functions with a body in a header,
// functions that a source declares with extern, and main() in a file with another name.
//
// Functions in headers count if they stand at file or namespace scope, also methods that are
// defined outside of their class. Methods with a body in the class are fine in all modes. So are
// templates, constexpr and consteval functions, which have no other place; "template <>" is not a
// template but a function like any other. A static function without inline counts, as each source
// gets its own copy. Not looked at are .inl, .ipp and .tcc files, which are there for such bodies,
// and blocks such as "#ifdef FOO_IMPLEMENTATION" of libraries that are one header.
//
// Macros are not expanded, but a macro is known as inline by its name or by its #define in the
// same file.
//
// "static-inline" is for C, where a function that is only inline has no body for calls that are not
// inlined, and one that is extern inline has a body in each source. C++ has no such problem. It is
// quiet about macros such as ID_INLINE that the file does not define, as they may have static in
// them, and about gnu_inline, which has rules of its own.
//
// In sources, only a function with an extern of its own counts. extern "C" sets the linkage and is
// not one. "extern inline" and aliases make a definition, so they belong to a source.
package declarationplace

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
)

// Name is the linter name.
const Name = "declaration-place"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.DeclarationPlaceSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.DeclarationPlace
	}

	var (
		s        = *settings
		mainFile *regexp.Regexp
		err      error
		errOnce  sync.Once
	)

	if s.MainFile != "" {
		if mainFile, err = regexp.Compile(s.MainFile); err != nil {
			err = fmt.Errorf("main-file: %w", err)
		}
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks which functions and declarations stand in headers and which in sources.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			if isHeader(p.File) {
				checkBodies(p, s.HeaderBodies, s.StaticInline && p.Lang == ccsyntax.C)
			}

			if s.SourceExtern && !fsutils.IsHeader(p.File) {
				checkExtern(p)
			}

			if mainFile != nil && !mainFile.MatchString(filepath.Base(p.File)) {
				checkMain(p, s.MainFile)
			}

			var res error

			errOnce.Do(func() { res = err })

			return res
		},
	}
}

// isHeader leaves out the files that hold the bodies for a header.
func isHeader(file string) bool {
	switch strings.ToLower(filepath.Ext(file)) {
	case ".inl", ".ipp", ".tcc":
		return false
	default:
		return fsutils.IsHeader(file)
	}
}

func checkBodies(p *ccanalysis.Pass, mode string, staticInline bool) {
	if mode == config.HeaderBodiesAny && !staticInline {
		return
	}

	funcs := cfunc.All(p.Tree)
	if len(funcs) == 0 {
		return
	}

	var (
		w      = newWords(p)
		quiet  = append(implementations(p), w.classes()...)
		advice = "make it inline or move it to a source"
	)

	if mode == config.HeaderBodiesNever {
		advice = "move it to a source"
	}

	for _, f := range funcs {
		def := f.Body.Parent()

		// Without a type and a class it is a macro, such as "TEST(a, b) { }".
		if def.Field("type").IsZero() && !strings.Contains(f.Name, "::") {
			continue
		}

		if _, ok := scope(def); !ok || inside(quiet, f.Pos.Offset) || hasAutoParam(def) {
			continue
		}

		k := w.before(def.Pos().Offset, f.Pos.Offset)

		switch {
		case k.fixed:
		case mode == config.HeaderBodiesNever, mode != config.HeaderBodiesAny && !k.inline:
			p.Reportf(f.Pos, "function '%s' has a body in a header, %s", f.Name, advice)
		case staticInline && k.keyword && !k.static && !k.unsure:
			p.Reportf(f.Pos, "inline function '%s' in a header is not static, make it static inline", f.Name)
		}
	}
}

func checkExtern(p *ccanalysis.Pass) {
	var w *words

	p.Tree.Reliable(func(n ccsyntax.Node) {
		if !isExtern(n) {
			return
		}

		for _, d := range cdecl.All(n) {
			if !d.Is(cdecl.Function) {
				continue
			}

			if w == nil {
				w = newWords(p)
			}

			if w.before(n.Pos().Offset, d.Name.Pos().Offset).inline || isAlias(n) {
				return
			}

			p.Reportf(d.Name.Pos(), "function '%s' is declared with extern in a source, declare it in a header", d.Name.Text())
		}
	}, "declaration")
}

func checkMain(p *ccanalysis.Pass, pattern string) {
	for _, f := range cfunc.All(p.Tree) {
		if f.Name != "main" {
			continue
		}

		if namespace, ok := scope(f.Body.Parent()); ok && !namespace {
			p.Reportf(f.Pos, "main() should be in a file named like '%s'", pattern)
		}
	}
}

// scope reports whether n stands outside of functions and classes, and whether in a namespace.
// It is not ok in an ERROR either: that may be a class which the parser did not understand.
func scope(n ccsyntax.Node) (namespace, ok bool) {
	for n = n.Parent(); !n.IsZero(); n = n.Parent() {
		switch kind := n.Kind(); {
		case kind == "namespace_definition":
			namespace = true
		case kind == "translation_unit", kind == "declaration_list", kind == "linkage_specification",
			kind == "template_declaration", strings.HasPrefix(kind, "preproc_"):
		default:
			return false, false
		}
	}

	return namespace, true
}

// hasAutoParam reports whether def is a template because of a parameter such as "auto x".
func hasAutoParam(def ccsyntax.Node) bool {
	found := false

	def.Field("declarator").Inspect(func(n ccsyntax.Node) bool {
		found = found || n.Kind() == "placeholder_type_specifier"
		return !found && n.Kind() != "trailing_return_type"
	})

	return found
}

func isExtern(n ccsyntax.Node) bool {
	for c := range n.Children() {
		if c.Kind() == "storage_class_specifier" && c.Text() == "extern" {
			return true
		}
	}

	return false
}

// isAlias reports whether an attribute of n gives the function the body of another one.
func isAlias(n ccsyntax.Node) bool {
	found := false

	n.Inspect(func(c ccsyntax.Node) bool {
		if c.Kind() == "identifier" {
			switch strings.Trim(c.Text(), "_") {
			case "alias", "ifunc":
				found = true
			}
		}

		return !found
	})

	return found
}

// span is a range of offsets.
type span struct{ start, end int }

func inside(spans []span, offset int) bool {
	for _, s := range spans {
		if s.start < offset && offset < s.end {
			return true
		}
	}

	return false
}

// implementations returns the blocks that only one source turns on: "#ifdef FOO_IMPLEMENTATION".
// #ifndef is left out, as it may be an include guard.
func implementations(p *ccanalysis.Pass) []span {
	var (
		res  []span
		open []int // the starts of the blocks around, -1 for other ones
	)

	for _, d := range ccsyntax.Directives(p.Tokens(), p.Src) {
		switch d.Name {
		case "if", "ifdef", "ifndef":
			start := -1

			for _, a := range d.Args {
				name := a.Text(p.Src)
				if d.Name != "ifndef" && (strings.HasSuffix(name, "IMPLEMENTATION") || strings.HasSuffix(name, "_IMPL")) {
					start = d.Hash.Pos.Offset
				}
			}

			open = append(open, start)
		case "endif":
			if len(open) == 0 {
				continue
			}

			if start := open[len(open)-1]; start >= 0 {
				res = append(res, span{start, d.Hash.Pos.Offset})
			}

			open = open[:len(open)-1]
		}
	}

	return res
}
