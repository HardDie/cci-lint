// Package overloads is the overloads linter: one name should mean one function.
//
// Functions of one class body, or of one namespace of a file, are compared by the text of their
// parameter types. Allowed are const twins: "T &Get( int )" and "const T &Get( int ) const".
// Left out are constructors, operators, deleted functions, template specializations, extern "C"
// and methods that are defined outside of their class. An "override" is not reported either: the
// base class has chosen its name.
package overloads

import (
	"strconv"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/signature"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// Name is the linter name.
const Name = "overloads"

// New creates the linter.
func New() *ccanalysis.Analyzer {
	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports overloaded functions, except for const twins.",
		Load: ccanalysis.LoadSyntax,
		Run:  run,
	}
}

// declared is a function together with the conditions of the #if around it.
type declared struct {
	*signature.Func
	key   string
	facts facts
}

func run(p *ccanalysis.Pass) error {
	if p.Lang != ccsyntax.CPP {
		return nil
	}

	var (
		funcs   = signature.All(p.Tree)
		conds   = newConditions(p.Src, p.Tokens())
		defined = macros(p.Src, p.Tokens())
		seen    = map[string][]declared{}
	)

	for _, f := range funcs {
		if f.Qualifier != "" || f.Friend || f.Linkage || f.Broken || f.Deleted || f.Specialization ||
			f.Name == f.Class || isMacro(f, defined) {
			continue
		}

		d := declared{Func: f, key: f.Key(), facts: conds.at(f.Pos.Offset)}
		if d.facts.dead() {
			continue
		}

		scope := strconv.Itoa(f.Body) + " " + f.Scope + " " + f.Name
		if first := overloaded(d, seen[scope]); first != nil && !f.Override {
			p.Reportf(f.Pos, "'%s' is overloaded, first declared at line %d", f.Name, first.Pos.Line)
		}

		seen[scope] = append(seen[scope], d)
	}

	return nil
}

// overloaded returns the first declaration that d overloads, or nil. d is not new if the same
// function was declared before.
func overloaded(d declared, before []declared) *signature.Func {
	var first *signature.Func

	for _, b := range before {
		switch {
		case !d.facts.together(b.facts):
		case b.key == d.key || isDefinition(d.Func, b.Func):
			return nil
		case first == nil:
			first = b.Func
		}
	}

	return first
}

// isMacro finds macro calls that look like a function: "static int TEST( name ) { }".
func isMacro(f *signature.Func, defined map[string]bool) bool {
	if defined[f.Name] {
		return true
	}

	if strings.ToUpper(f.Name) != f.Name || len(f.Params) == 0 {
		return false
	}

	for _, param := range f.Params {
		if param.Name != "" {
			return false
		}
	}

	return true
}

// isDefinition reports whether def may define decl although a type is written in another way:
// "void f( byte *p );" and "void f( unsigned char *p ) { }". In a class this can't be.
func isDefinition(def, decl *signature.Func) bool {
	if !def.Definition || decl.Definition || def.Body >= 0 || len(def.Params) != len(decl.Params) ||
		def.Variadic != decl.Variadic || def.Template != decl.Template {
		return false
	}

	for i, a := range def.Params {
		if b := decl.Params[i]; a.Type != b.Type && !isAlias(a, b) && !isAlias(b, a) {
			return false
		}
	}

	return true
}

// isAlias reports whether a may be written with a typedef for a type in b.
func isAlias(a, b signature.Param) bool {
	if signature.IsNumber(a.Base) || strings.HasPrefix(a.Base, "$") {
		return false
	}

	if a.Type == a.Base && b.Type != b.Base { // LPCSTR for "const char *"
		return true
	}

	return signature.IsNumber(b.Base) && strings.Replace(a.Type, a.Base, b.Base, 1) == b.Type
}
