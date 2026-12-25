// Package recursivesuffix is the recursive-suffix linter: a function that calls itself has a name
// with a suffix, "R_WalkTree_r".
//
// Only direct recursion counts, and only if the call surely means the function itself. In C a name
// is enough. In C++ the call may be for an overload, a base class or another object, so the scope,
// the number of arguments and the types that can be seen must fit too.
package recursivesuffix

import (
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/signature"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "recursive-suffix"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.RecursiveSuffixSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.RecursiveSuffix
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks that the names of recursive functions have a suffix.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p, settings.Suffix)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, suffix string) {
	var file *declarations // only C++ needs it

	for _, f := range cfunc.All(p.Tree) {
		name := f.BaseName
		if name == "" || name == "main" || strings.HasSuffix(name, suffix) {
			continue
		}

		calls := callsByName(f, name)
		if len(calls) == 0 || isHidden(p, f, name) {
			continue
		}

		recursive := false

		if p.Lang == ccsyntax.C {
			for _, c := range calls {
				recursive = recursive || c.fn.Kind() == "identifier"
			}
		} else {
			if file == nil {
				file = newDeclarations(p.Tree)
			}

			recursive = file.isRecursive(f, calls)
		}

		if recursive {
			p.Reportf(f.Pos, "function '%s' calls itself, its name should end in '%s'", f.Name, suffix)
		}
	}
}

// call is a call with the name of the function around it.
type call struct {
	fn   cfunc.Node // the name, maybe with a scope
	args []cfunc.Node
	// this is set for "this->f()".
	this bool
}

// callsByName returns the calls in f of something with that name. Calls through other objects are
// left out: their type is not known. So are calls in a lambda, which may run after f has returned.
func callsByName(f *cfunc.Func, name string) []call {
	var (
		calls []call
		walk  func(n cfunc.Node)
	)

	walk = func(n cfunc.Node) {
		switch n.Kind() {
		case "lambda_expression", "sizeof_expression", "decltype", "noexcept", "alignof_expression":
			return // the last ones are not evaluated
		case "call_expression":
			c := call{fn: n.Field("function")}
			if c.fn.Kind() == "field_expression" && isThis(c.fn.Field("argument")) {
				c.fn, c.this = c.fn.Field("field"), true
			}

			if unqualified(c.fn) == name {
				for a := range f.Children(n.Field("arguments")) {
					c.args = append(c.args, a)
				}

				calls = append(calls, c)
			}
		}

		for c := range f.Children(n) {
			walk(c)
		}
	}

	for _, n := range f.Code() {
		walk(n)
	}

	return calls
}

// isThis reports whether n is "this" or "(*this)".
func isThis(n cfunc.Node) bool {
	text := strings.Join(strings.Fields(n.Text()), "")
	return text == "this" || text == "(*this)"
}

// unqualified returns the name without scope. It is "" for "f<int>", which may be another
// instance of the template.
func unqualified(n cfunc.Node) string {
	for n.Kind() == "qualified_identifier" {
		n = n.Field("name")
	}

	switch n.Kind() {
	case "identifier", "field_identifier":
		return n.Text()
	default:
		return ""
	}
}

// isHidden reports whether the name means something else in f: a parameter, a variable, an inner
// function or a macro of the file.
func isHidden(p *ccanalysis.Pass, f *cfunc.Func, name string) bool {
	for _, d := range ccsyntax.Directives(p.Tokens(), p.Src) {
		if d.Name == "define" && len(d.Args) > 0 && d.Args[0].Is(p.Src, name) {
			return true
		}
	}

	for _, inner := range f.Inner {
		if inner.BaseName == name {
			return true
		}
	}

	hidden := false

	f.Body.Parent().Inspect(func(n cfunc.Node) bool {
		if n.Kind() == "identifier" && n.Text() == name && n.Pos() != f.Pos {
			hidden = hidden || declares(n.Parent(), n, p.Lang)
		}

		return !hidden
	})

	return hidden
}

// declares reports whether n, a child of parent, is the name of a new variable.
func declares(parent, n cfunc.Node, lang ccsyntax.Language) bool {
	switch kind := parent.Kind(); kind {
	case "function_declarator":
		// In C it is a prototype in a function. In C++ it may be a variable: "vec f( a );".
		// The declarator of f itself also gets here if its name has a scope.
		return lang == ccsyntax.CPP && parent.Parent().Kind() == "declaration"
	case "init_declarator":
		return parent.Field("declarator") == n
	case "declaration", "parameter_declaration", "optional_parameter_declaration", "for_range_loop",
		"lambda_capture_initializer":
		return true
	case "qualified_identifier":
		return false
	default:
		return strings.HasSuffix(kind, "declarator")
	}
}

// declarations are the functions of a C++ file.
type declarations struct {
	tree   *ccsyntax.Tree
	byPos  map[int]*signature.Func
	byName map[string][]*signature.Func
	// classes are the scopes with a class body in this file: all of its methods are known.
	classes map[string]cfunc.Node
	// types are the names that the file uses as types.
	types map[string]bool
}

func newDeclarations(tree *ccsyntax.Tree) *declarations {
	d := &declarations{
		tree: tree, byPos: map[int]*signature.Func{}, byName: map[string][]*signature.Func{},
		classes: map[string]cfunc.Node{}, types: map[string]bool{},
	}

	bodies := map[int]cfunc.Node{}

	tree.Reliable(func(n cfunc.Node) {
		if n.Kind() == "type_identifier" {
			d.types[n.Text()] = true
		} else {
			bodies[n.Pos().Offset] = n
		}
	}, "field_declaration_list", "type_identifier")

	for _, f := range signature.All(tree) {
		d.byPos[f.Pos.Offset] = f
		d.byName[f.Name] = append(d.byName[f.Name], f)

		if body, ok := bodies[f.Body]; ok && !f.Broken {
			d.classes[f.Scope] = body
		}
	}

	return d
}

func (d *declarations) isRecursive(f *cfunc.Func, calls []call) bool {
	self := d.byPos[f.Pos.Offset]
	if self == nil || self.Specialization {
		return false
	}

	required := len(self.Params)
	for i, p := range self.Params {
		if p.Pack {
			return false // the pack gets shorter, and in the end another overload is called
		}

		if p.Default {
			required = min(required, i)
		}
	}

	var others []*signature.Func

	for _, o := range d.byName[self.Name] {
		if o.Scope != self.Scope {
			continue
		}

		if o.Key() != self.Key() {
			others = append(others, o)
			continue
		}

		for i, p := range o.Params { // only one of the declarations has the defaults
			if p.Default {
				required = min(required, i)
			}
		}
	}

	allKnown := d.knowsOverloads(self)

	var vars map[string]string

	for _, c := range calls {
		if !inScope(c, self) || !fits(len(c.args), required, self) {
			continue
		}

		if anyFits(len(c.args), others) {
			continue
		}

		if !allKnown {
			if vars == nil {
				vars = variables(f, self)
			}

			if d.otherTypes(self, c.args, vars) {
				continue
			}
		}

		return true
	}

	return false
}

// knowsOverloads reports whether all functions with this name in the scope are in the file.
func (d *declarations) knowsOverloads(f *signature.Func) bool {
	body, ok := d.classes[f.Scope]
	if !ok {
		return false
	}

	for c := range body.Children() {
		if c.Kind() == "using_declaration" && strings.HasSuffix(strings.TrimRight(c.Text(), "; \t\r\n"), "::"+f.Name) {
			return false // also those of the base class
		}
	}

	return true
}

// inScope reports whether the scope written in the call, if any, is that of f.
func inScope(c call, f *signature.Func) bool {
	if c.fn.Kind() != "qualified_identifier" {
		return true
	}

	text := strings.Join(strings.Fields(c.fn.Text()), "")
	scope := strings.TrimSuffix(strings.TrimSuffix(text, f.Name), "::")

	if scope == "" { // ::f()
		return f.Scope == ""
	}

	if global, ok := strings.CutPrefix(scope, "::"); ok {
		return global == f.Scope
	}

	// A<n - 1>::f() is another class than A<n>.
	return scope == f.Qualifier || scope == f.Scope || strings.HasSuffix(f.Scope, "::"+scope)
}

func fits(args, required int, f *signature.Func) bool {
	return args >= required && (args <= len(f.Params) || f.Variadic)
}

func anyFits(args int, funcs []*signature.Func) bool {
	for _, f := range funcs {
		required := len(f.Params)
		variadic := f.Variadic

		for i, p := range f.Params {
			if p.Default || p.Pack {
				required = min(required, i)
			}

			variadic = variadic || p.Pack
		}

		if args >= required && (args <= len(f.Params) || variadic) {
			return true
		}
	}

	return false
}
