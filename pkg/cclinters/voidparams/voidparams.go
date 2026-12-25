// Package voidparams is the void-params linter: functions without parameters that are declared as
// "f()" and not as "f(void)".
//
// It looks at definitions and declarations of functions, methods, constructors, destructors and
// operators. Left out are types, pointers to functions, parameters, lambdas, everything declared
// inside of a function body, where "T x();" is often a mistake for a variable, and what may be the
// call of a macro.
package voidparams

import (
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// Name is the linter name.
const Name = "void-params"

const (
	kindFunction  = "function_definition"
	kindQualified = "qualified_identifier"
)

// New creates the linter.
func New() *ccanalysis.Analyzer {
	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports empty parameter lists that are not written (void).",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass) {
	fix := canFix(p)

	p.Tree.Reliable(func(n ccsyntax.Node) {
		name, params := parts(n)
		if name.IsZero() || params.IsZero() {
			return
		}

		decl := declaration(n)
		if !isFunction(p.Lang, decl, name) {
			return
		}

		start, end := params.Pos().Offset, params.End().Offset

		empty, comment := isEmpty(params)
		if !empty {
			return
		}

		const format = "function '%s' has an empty parameter list, write (void)"

		text := string(p.Src[name.Pos().Offset:min(name.End().Offset, start)])
		text = strings.Join(strings.Fields(text), " ")

		switch {
		case fix && !comment:
			p.ReportFix(name.Pos(), start, end, "(void)", format, text)
		case p.Lang != ccsyntax.CPP && decl.Kind() != kindFunction:
			// "double sqrt();" is valid C.
			p.Reportf(name.Pos(), format+" or the parameters", text)
		default:
			p.Reportf(name.Pos(), format, text)
		}
	}, "function_declarator", "operator_cast")
}

// canFix reports whether "()" and "(void)" are the same. They are in C++. In C before C23, "()"
// says nothing about the parameters: calls with arguments compile, and "(void)" would break them.
// So nothing is fixed in C, nor in files that are made for both languages.
func canFix(p *ccanalysis.Pass) bool {
	if p.Lang != ccsyntax.CPP {
		return false
	}

	for _, t := range p.Tokens() {
		if t.Kind == ccsyntax.TokenIdent && t.Is(p.Src, "__cplusplus") {
			return false
		}
	}

	return true
}

// parts returns the name and the parameter list of a declarator. The name is zero if the
// declarator is not directly one of a function, as in "int (*f)()".
func parts(n ccsyntax.Node) (name, params ccsyntax.Node) {
	if n.Kind() == "operator_cast" {
		// "operator const char *()": the list is below the "*".
		d := n.Field("declarator")
		for d.Kind() == "abstract_pointer_declarator" || d.Kind() == "abstract_reference_declarator" {
			d = lastNamed(d)
		}

		if d.Kind() != "abstract_function_declarator" || !d.Field("declarator").IsZero() {
			return ccsyntax.Node{}, ccsyntax.Node{}
		}

		return outermost(n), d.Field("parameters")
	}

	name = n.Field("declarator")
	for name.Kind() == "parenthesized_declarator" || name.Kind() == "attributed_declarator" {
		var inner ccsyntax.Node

		for c := range name.Children() {
			if c.IsNamed() && c.Kind() != "comment" {
				inner = c
				break
			}
		}

		name = inner
	}

	switch unqualified(name).Kind() {
	case "identifier", "field_identifier", "destructor_name", "operator_name", "template_function", "template_method":
		return name, n.Field("parameters")
	default:
		return ccsyntax.Node{}, ccsyntax.Node{}
	}
}

func lastNamed(n ccsyntax.Node) ccsyntax.Node {
	var last ccsyntax.Node

	for c := range n.Children() {
		if c.IsNamed() && c.Kind() != "comment" {
			last = c
		}
	}

	return last
}

// outermost returns the A::B::c that n is the last part of.
func outermost(n ccsyntax.Node) ccsyntax.Node {
	for n.Parent().Kind() == kindQualified {
		n = n.Parent()
	}

	return n
}

func unqualified(n ccsyntax.Node) ccsyntax.Node {
	for n.Kind() == kindQualified {
		n = n.Field("name")
	}

	return n
}

// isEmpty reports whether there is nothing between the parentheses, or only a comment.
func isEmpty(params ccsyntax.Node) (empty, comment bool) {
	for c := range params.Children() {
		switch c.Kind() {
		case "(", ")":
		case "comment":
			comment = true
		default:
			return false, false
		}
	}

	if comment {
		// A macro next to the comment may be blanked in the tree.
		for _, t := range ccsyntax.Lex(ccsyntax.CPP, []byte(params.Text())) {
			if t.Kind == ccsyntax.TokenIdent {
				return false, false
			}
		}

		return true, true
	}

	return strings.Join(strings.Fields(params.Text()), "") == "()", false
}

// keywords stand where the type or the name is if a statement was taken for a declaration, for
// example after a confusing #ifdef.
var keywords = map[string]bool{
	"if": true, "else": true, "for": true, "while": true, "do": true, "switch": true, "case": true,
	"return": true, "goto": true, "catch": true, "sizeof": true, "new": true, "delete": true,
	"throw": true, "default": true, "using": true, "typedef": true,
}

// declaration returns what the declarator n is a part of.
func declaration(n ccsyntax.Node) ccsyntax.Node {
	n = n.Parent()

	// What is around the declarator belongs to the return type.
	for isDeclaratorKind(n.Kind()) {
		n = n.Parent()
	}

	return n
}

// isFunction reports whether decl surely declares the function name.
func isFunction(lang ccsyntax.Language, decl, name ccsyntax.Node) bool {
	switch decl.Kind() {
	case "declaration", "field_declaration", kindFunction:
	default:
		return false // a type, a parameter, an expression
	}

	if decl.HasProblem() {
		return false
	}

	class, inBody := scope(decl)
	if inBody {
		return false
	}

	last := unqualified(name)
	typ := decl.Field("type")

	if keywords[last.Text()] || keywords[typ.Text()] {
		return false
	}

	switch last.Kind() {
	case "destructor_name", "operator_name", "operator_cast":
		return true
	}

	if !typ.IsZero() {
		// "BEGIN_DECLS" on the line before "DECLARE_MODULE();" looks like a type.
		return typ.Kind() != "type_identifier" || typ.Pos().Line == last.Pos().Line ||
			!isMacroName(typ.Text()) || !isMacroName(last.Text())
	}

	if lang != ccsyntax.CPP {
		return false // an old function without a type, or a macro
	}

	// Without a type it must be a constructor.
	if name.Kind() == kindQualified {
		return decl.Kind() == kindFunction && last.Text() == baseName(lastScope(name))
	}

	return !class.IsZero() && last.Text() == baseName(class.Field("name"))
}

func isDeclaratorKind(kind string) bool {
	switch kind {
	case "function_declarator", "pointer_declarator", "reference_declarator", "parenthesized_declarator",
		"attributed_declarator", "array_declarator", "pointer_type_declarator", kindQualified:
		return true
	default:
		return false
	}
}

// scope returns the class that decl is a member of, if any, and whether decl is a statement.
func scope(decl ccsyntax.Node) (class ccsyntax.Node, inBody bool) {
	for p := decl.Parent(); !p.IsZero(); p = p.Parent() {
		switch p.Kind() {
		case "field_declaration_list":
			return p.Parent(), false
		case "compound_statement", kindFunction:
			return ccsyntax.Node{}, true
		}
	}

	return ccsyntax.Node{}, false
}

// lastScope returns the B of A::B::c.
func lastScope(n ccsyntax.Node) ccsyntax.Node {
	var res ccsyntax.Node

	for ; n.Kind() == kindQualified; n = n.Field("name") {
		res = n.Field("scope")
	}

	return res
}

// baseName returns the name of a class without scope and template arguments.
func baseName(n ccsyntax.Node) string {
	n = unqualified(n)
	if n.Kind() == "template_type" {
		n = n.Field("name")
	}

	return n.Text()
}

func isMacroName(s string) bool {
	return len(s) > 1 && s == strings.ToUpper(s)
}
