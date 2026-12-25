// Package doxygen is the doxygen linter: which functions have a Doxygen comment and where it stands.
//
// A Doxygen comment is /** */, /*! */, /// or //!, and lines of the last two that follow each other
// are one comment. Banners such as /*****/ and /////, and comments without words, are none.
// The forms with "<" describe what is before them.
//
// The comment of a function is above it, as for Doxygen: only macros, other comments and #if lines
// may be between, and blank lines do not count. It may also stand behind the declaration with "<",
// or anywhere in the file with \fn. A comment about a file, a group or a type is none.
//
// One comment is enough for all functions of that name in one scope of a file, so for overloads
// and for a prototype and its definition. Quiet are functions between \cond and \endcond, and in
// a group \{ ... \} that has a description.
//
// Constructors, destructors, operators, specializations, friends, deleted functions and overrides
// need no comment. Functions in an anonymous namespace are the same as static ones. The linter
// sees one file at a time: it does not know if a header declares a function of a source.
package doxygen

import (
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/signature"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
)

// Name is the linter name.
const Name = "doxygen"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.DoxygenSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.Doxygen
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks which functions have a Doxygen comment and where it stands.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, s config.DoxygenSettings) {
	c := findComments(p)

	if s.Functions != config.DoxygenNone {
		checkFunctions(p, s, c)
	}

	if s.Bodies {
		checkBodies(p, c)
	}
}

// entry points are called by the system: no header of the project declares them.
var entry = map[string]bool{
	"main": true, "wmain": true, "_tmain": true, "WinMain": true, "wWinMain": true, "_tWinMain": true, "DllMain": true,
}

// function is a declaration or a definition.
type function struct {
	*signature.Func
	above

	text string
	// pure is set for "= 0".
	pure bool
	// template is set in a template: its definitions are in headers too.
	template bool
	same     *symbol
}

// symbol is what is known of all functions with one name in one scope.
type symbol struct {
	documented, internal, override bool
	declared, defined              bool
	reported                       bool
}

func checkFunctions(p *ccanalysis.Pass, s config.DoxygenSettings, c *comments) {
	header := fsutils.IsHeader(p.File)

	for _, f := range functions(p, c) {
		if f.Broken || f.Friend || f.Deleted || f.Specialization {
			continue
		}

		if f.needsComment(s, header) && !f.same.documented && !f.same.override && !f.same.reported {
			f.same.reported = true
			p.Reportf(f.Pos, "function '%s' has no Doxygen comment", f.text)
		}

		if !f.sure || f.same.internal || f.inline || f.template {
			continue
		}

		switch {
		case s.Place == config.DoxygenHeader && !header:
			if f.Definition && f.Class == "" && !f.same.declared && !entry[f.Name] {
				p.Reportf(f.comment.pos, "Doxygen comment of '%s' belongs to its declaration in the header", f.text)
			}
		case s.Place == config.DoxygenSource && header:
			if !f.Definition && !f.same.defined && !f.pure {
				p.Reportf(f.comment.pos, "Doxygen comment of '%s' belongs to its definition in the source", f.text)
			}
		}
	}
}

// needsComment reports whether the comment is needed here, if there is none elsewhere.
func (f *function) needsComment(s config.DoxygenSettings, header bool) bool {
	switch {
	case f.same.internal:
		return s.Functions == config.DoxygenAll && f.Definition
	case s.Place == config.DoxygenSource:
		return f.Definition
	default:
		// "inline void A::f() {}" has its declaration in the class.
		return header && (!f.Definition || f.Qualifier == "")
	}
}

func functions(p *ccanalysis.Pass, c *comments) []*function {
	var (
		funcs   []*function
		symbols = map[string]*symbol{}
		nodes   []ccsyntax.Node
	)

	p.Tree.Reliable(func(n ccsyntax.Node) {
		nodes = append(nodes, n)
	}, "function_definition", "declaration", "field_declaration")

	next := 0

	for _, sig := range signature.All(p.Tree) {
		for next < len(nodes) && nodes[next].Pos().Offset <= sig.Pos.Offset {
			next++
		}

		// The last one that starts before the name may be a member of a struct in the return type.
		i := next - 1
		for nodes[i].End().Offset <= sig.Pos.Offset {
			i--
		}

		f := &function{Func: sig, text: sig.Name}
		if sig.Qualifier != "" {
			f.text = sig.Qualifier + "::" + sig.Name
		}

		f.pure = !nodes[i].Field("default_value").IsZero()
		start := f.around(nodes[i])
		f.above = c.above(start, sig.Pos.Offset)

		key := sig.Scope + "::" + sig.Name
		if symbols[key] == nil {
			symbols[key] = &symbol{documented: c.named[sig.Name]}
		}

		f.same = symbols[key]
		f.same.documented = f.same.documented || f.comment != nil || c.behind(nodes[i].End().Offset) || c.quiet(start)
		f.same.internal = f.same.internal || f.static && sig.Class == "" || strings.Contains(sig.Scope, "(anonymous)")
		f.same.override = f.same.override || sig.Override
		f.same.defined = f.same.defined || sig.Definition
		f.same.declared = f.same.declared || !sig.Definition

		funcs = append(funcs, f)
	}

	return funcs
}

// around returns the offset where the declaration n starts, "template <...>" and extern "C" included.
func (f *function) around(n ccsyntax.Node) int {
	start, direct := n.Pos().Offset, true

	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		kind := p.Kind()
		f.template = f.template || kind == "template_declaration"

		if direct = direct && (kind == "template_declaration" || kind == "linkage_specification"); direct {
			start = p.Pos().Offset
		}
	}

	return start
}

// checkBodies reports the comments in function bodies, but not those on members of local types.
func checkBodies(p *ccanalysis.Pass, c *comments) {
	owner := map[*comment]string{}

	// An inner function comes after the one around it, so its name stays.
	for _, f := range cfunc.All(p.Tree) {
		c.each(f.Body, func(d *comment) { owner[d] = f.Name })

		f.Body.Inspect(func(n ccsyntax.Node) bool {
			switch n.Kind() {
			case "field_declaration_list", "enumerator_list":
				c.each(n, func(d *comment) { delete(owner, d) })
				return false
			}

			return true
		})
	}

	for _, d := range c.list {
		if name, ok := owner[d]; ok && !marker.MatchString(d.text) && !c.insideStatement(d) {
			p.Reportf(d.pos, "Doxygen comment in the body of function '%s'", name)
		}
	}
}
