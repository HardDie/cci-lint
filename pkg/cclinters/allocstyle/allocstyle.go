// Package allocstyle is the alloc-style linter: pointers that keep their old value after free, and
// casts of allocated memory.
//
// "null-after-free" is about statements that free a variable, a member or an element. Any
// assignment to the same expression is fine, if nothing on the way to it uses the old value. All
// paths from the call to the end of the function are followed, but conditions are not understood.
//
// Nobody can use a local variable after its scope, so it may keep the value. The same goes for a
// member or an element if the object around it is freed too or is local, for the members of a class
// in its destructor, and for everything when the program ends. The linter is quiet if the object
// is passed to a function, which may set the pointer, and about code in a lambda.
//
// "no-cast" is about C only, where void * becomes any other pointer by itself. A header that asks
// for __cplusplus is also C++. Not reported are casts to a typedef, which may be an integer, and
// casts whose type is used right away, as in "((char *)malloc(4))[0]". There is no fix: "malloc"
// may be a macro, and the functions in the settings may return something else.
package allocstyle

import (
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/noreturn"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "alloc-style"

const (
	kindCall   = "call_expression"
	kindCast   = "cast_expression"
	kindParens = "parenthesized_expression"
)

// New creates the linter; nil settings mean the defaults. noReturn are functions of the project
// that do not return.
func New(settings *config.AllocStyleSettings, noReturn ...string) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.AllocStyle
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports free without setting the pointer to NULL and casts of malloc.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s, noReturn)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, s config.AllocStyleSettings, noReturn []string) {
	if s.NullAfterFree {
		functions := map[ccsyntax.Node]bool{}
		for _, f := range cfunc.All(p.Tree) {
			functions[f.Body.Parent()] = true
		}

		ends := noreturn.New(p, noReturn)

		p.Tree.Reliable(func(n ccsyntax.Node) { checkFree(p, s.Free, ends, functions, n) }, kindCall)
	}

	if s.NoCast && p.Lang == ccsyntax.C && !isShared(p) {
		p.Tree.Reliable(func(n ccsyntax.Node) { checkCast(p, s.Alloc, n) }, kindCast)
	}
}

// isShared reports whether the file is also for C++, where the cast is needed.
func isShared(p *ccanalysis.Pass) bool {
	return slices.ContainsFunc(p.Tokens(), func(t ccsyntax.Token) bool { return t.Is(p.Src, "__cplusplus") })
}

func checkCast(p *ccanalysis.Pass, alloc []string, n ccsyntax.Node) {
	call := n.Field("value")
	for call.Kind() == kindParens {
		call = inner(call)
	}

	if call.Kind() != kindCall || !slices.Contains(alloc, callee(call)) || !isObjectPointer(n.Field("type")) || needsType(n) {
		return
	}

	p.Reportf(n.Pos(), "cast of '%s' is not needed in C", callee(call))
}

// isObjectPointer reports whether a type is written as a pointer, but not one to a function.
func isObjectPointer(typ ccsyntax.Node) bool {
	d, ok := cdecl.Parse(typ.Field("declarator"))

	return ok && d.Is(cdecl.Pointer) && !d.Has(cdecl.Function)
}

// needsType reports whether the code around the cast n would mean something else without it.
func needsType(n ccsyntax.Node) bool {
	parent := n.Parent()
	for parent.Kind() == kindParens {
		parent = parent.Parent()
	}

	switch parent.Kind() {
	case "init_declarator":
		typ := parent.Parent().Field("type").Text()
		return typ == "__auto_type" || typ == "auto" || typ == ""
	case "argument_list":
		return isMacroName(callee(parent.Parent()))
	case "assignment_expression", "return_statement", "conditional_expression", "comma_expression", "initializer_list", "initializer_pair":
		return false
	default:
		return true
	}
}

// callee returns the name of the called function. It is "" for methods and expressions.
func callee(call ccsyntax.Node) string {
	switch f := call.Field("function"); f.Kind() {
	case "identifier", "qualified_identifier":
		return strings.TrimPrefix(strings.TrimPrefix(f.Text(), "::"), "std::")
	default:
		return ""
	}
}

func isMacroName(name string) bool {
	return name != "" && strings.ToUpper(name) == name
}

// inner returns the first named child that is no comment.
func inner(n ccsyntax.Node) ccsyntax.Node {
	for c := range n.Children() {
		if c.IsNamed() && c.Kind() != "comment" {
			return c
		}
	}

	return ccsyntax.Node{}
}
