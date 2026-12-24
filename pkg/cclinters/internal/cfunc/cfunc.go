// Package cfunc finds the functions of a file for the linters that measure them.
//
// A function is a definition with a body: also a method, a constructor, a function of a local
// class and a nested function of GNU C. Each is measured by itself, so code is never counted twice.
// A lambda is not a function of its own; it belongs to the function around it.
package cfunc

import (
	"iter"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

const kindFunction = "function_definition"

// Func is a function definition.
type Func struct {
	// Name is as written, with its scope and without parameters: "f", "A::~A".
	Name string
	// Pos is the position of the name.
	Pos ccsyntax.Position
	// BaseName is the plain name without scope and template arguments.
	// It is "" for constructors, destructors and operators, which are not called by name.
	BaseName string
	// Body is a compound_statement, or a try_statement for a function try block.
	Body ccsyntax.Node
	// Inner are the functions directly inside of this one.
	Inner []*Func

	init Node
	// inner has the offsets of all inner functions of the file.
	inner map[int]bool
}

// Node is a node of the syntax tree.
type Node = ccsyntax.Node

// All returns the functions of the tree in source order. Those that the parser did not fully
// understand are left out.
func All(tree *ccsyntax.Tree) []*Func {
	var (
		funcs []*Func
		open  []*Func // the functions around the current one
		inner = map[int]bool{}
	)

	tree.Reliable(func(n Node) {
		f := newFunc(n)
		if f == nil {
			return
		}

		start := n.Pos().Offset
		for len(open) > 0 && open[len(open)-1].Body.End().Offset <= start {
			open = open[:len(open)-1]
		}

		if len(open) > 0 {
			outer := open[len(open)-1]
			outer.Inner = append(outer.Inner, f)
			inner[start] = true
		}

		f.inner = inner
		open = append(open, f)
		funcs = append(funcs, f)
	}, kindFunction)

	return funcs
}

// Code returns the parts with code: the initializers of a constructor and the body.
func (f *Func) Code() []Node {
	if f.init.IsZero() {
		return []Node{f.Body}
	}

	return []Node{f.init, f.Body}
}

// Children returns the named children of n, a node in f, that are code of f. Left out are
// comments, inner functions and the conditions of #if.
func (f *Func) Children(n Node) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		condition := -1

		switch n.Kind() {
		case "preproc_if", "preproc_elif":
			condition = n.Field("condition").Pos().Offset
		case "identifier", "field_identifier", "type_identifier", "primitive_type", "number_literal",
			"string_literal", "char_literal":
			return // no code inside; most nodes are these, and a look costs a cgo call
		}

		for c := range n.Children() {
			if !c.IsNamed() || condition >= 0 && c.Pos().Offset == condition {
				continue
			}

			switch c.Kind() {
			case "comment":
				continue
			case kindFunction:
				if f.inner[c.Pos().Offset] {
					continue
				}
			}

			if !yield(c) {
				return
			}
		}
	}
}

// LogicalOp returns "&&" or "||" if n is such an expression, also for "and" and "or", or "".
func LogicalOp(n Node) string {
	if n.Kind() != "binary_expression" {
		return ""
	}

	switch n.Field("operator").Kind() {
	case "&&", "and":
		return "&&"
	case "||", "or":
		return "||"
	default:
		return ""
	}
}

// ElseIf returns the if_statement of "else if", or the zero Node if n is not such an else_clause.
func (f *Func) ElseIf(n Node) Node {
	if n.Kind() == "else_clause" {
		for c := range f.Children(n) {
			if c.Kind() == "if_statement" {
				return c
			}

			break
		}
	}

	return Node{}
}

// newFunc returns nil if n has no body or is something else that looks like a function.
func newFunc(n Node) *Func {
	f := &Func{Body: n.Field("body")}

	for c := range n.Children() {
		switch c.Kind() {
		case "field_initializer_list":
			f.init = c
		case "try_statement": // has no field name in a constructor
			f.Body = c
		}
	}

	name := declName(n.Field("declarator"), false)
	if f.Body.IsZero() || name.IsZero() {
		return nil
	}

	f.Pos = name.Pos()
	f.Name, f.BaseName = nameText(name)

	if isMisparse(n, name, f.Name) {
		return nil
	}

	if n.Field("type").IsZero() {
		f.BaseName = ""
	}

	return f
}

// keywords stand where the type or the name is if a statement was taken for a function,
// for example "else if (x) {}" after a confusing #ifdef.
var keywords = map[string]bool{
	"if": true, "else": true, "for": true, "while": true, "do": true, "switch": true,
	"case": true, "return": true, "goto": true, "catch": true, "sizeof": true,
}

// isMisparse finds statements that look like a function. In C++ that is also a macro with a
// block in a function: "foreach (a, b) { }" looks like a constructor.
func isMisparse(n, name Node, text string) bool {
	typ := n.Field("type")
	if keywords[text] || keywords[typ.Text()] {
		return true
	}

	if !typ.IsZero() || name.Kind() != "identifier" {
		return false
	}

	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		switch p.Kind() {
		case kindFunction, "compound_statement":
			return true
		case "field_declaration_list":
			return false
		}
	}

	return false
}

// declName returns the node of the declared name with its scope. It is zero if the declarator is
// not one of a function; inFunction tells that this is already known.
func declName(n Node, inFunction bool) Node {
	switch n.Kind() {
	case "operator_cast":
		return n
	case "identifier", "field_identifier", "type_identifier", "destructor_name", "operator_name", "template_function":
		if inFunction {
			return n
		}
	case "qualified_identifier":
		switch last := unqualified(n); last.Kind() {
		case "pointer_type_declarator": // int A::*f()
			return declName(last, inFunction)
		case "operator_cast":
			return n
		}

		if inFunction {
			return n
		}
	case "function_declarator":
		return declName(n.Field("declarator"), true)
	case "pointer_declarator", "pointer_type_declarator":
		return declName(n.Field("declarator"), inFunction)
	case "reference_declarator", "parenthesized_declarator", "attributed_declarator":
		for c := range n.Children() {
			if name := declName(c, inFunction); !name.IsZero() {
				return name
			}
		}
	}

	return Node{}
}

// unqualified returns the last part of A::B::c.
func unqualified(n Node) Node {
	for n.Kind() == "qualified_identifier" {
		n = n.Field("name")
	}

	return n
}

func nameText(name Node) (full, base string) {
	full = name.Text()

	last := unqualified(name)
	switch last.Kind() {
	case "operator_cast": // the parameters are inside
		last.Field("declarator").Inspect(func(n Node) bool {
			if n.Kind() != "parameter_list" {
				return true
			}

			if end := n.Pos().Offset - name.Pos().Offset; end < len(full) {
				full = full[:end]
			}

			return false
		})
	case "template_function":
		base = last.Field("name").Text()
	case "identifier", "field_identifier", "type_identifier":
		base = last.Text()
	}

	return strings.Join(strings.Fields(full), " "), base
}
