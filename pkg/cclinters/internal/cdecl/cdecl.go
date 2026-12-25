// Package cdecl takes the declarators of declarations and typedefs apart.
package cdecl

import (
	"slices"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// Node is a node of the syntax tree.
type Node = ccsyntax.Node

// LayerKind is what a layer of a declarator makes of the type around it.
type LayerKind int

// The kinds of layers. A pointer to a member is a Pointer.
const (
	Pointer LayerKind = iota + 1
	Reference
	Array
	Function
)

// Layer is one "*", "&", "[]" or "()" of a declarator.
type Layer struct {
	Kind LayerKind
	Node Node
}

// Declarator is one name in a declaration.
type Declarator struct {
	// Name is an identifier, or a structured_binding_declarator. It is zero in "using T = int *".
	Name Node
	// Layers are in the order of reading: "*a[3]" is an Array of Pointer, "(*f)(void)" is a
	// Pointer to a Function.
	Layers []Layer
}

// Is reports whether the first layer, which decides what the name is, has that kind.
func (d Declarator) Is(kind LayerKind) bool {
	return len(d.Layers) > 0 && d.Layers[0].Kind == kind
}

// Has reports whether any layer has that kind.
func (d Declarator) Has(kind LayerKind) bool {
	return slices.ContainsFunc(d.Layers, func(l Layer) bool { return l.Kind == kind })
}

// All returns the declarators of n: a declaration, also one in the condition of an if, or a
// type_definition.
func All(n Node) []Declarator {
	var (
		res       []Declarator
		typ       = n.Field("type")
		afterType = typ.IsZero()
	)

	for c := range n.Children() {
		switch {
		case c == typ:
			afterType = true
		case c.Kind() == "=": // if (int a = b)
			return res
		case afterType:
			if d, ok := Parse(c); ok {
				res = append(res, d)
			}
		}
	}

	return res
}

// Parse takes one declarator apart, also one without a name as in "using T = int *".
// It returns false if n is something else.
func Parse(n Node) (Declarator, bool) {
	var d Declarator

	ok := d.add(n)
	slices.Reverse(d.Layers)

	return d, ok
}

// add walks from the outside to the name.
func (d *Declarator) add(n Node) bool {
	switch n.Kind() {
	case "identifier", "type_identifier", "field_identifier", "primitive_type", "structured_binding_declarator":
		d.Name = n
		return true
	case "qualified_identifier":
		// int A::*p
		for n.Kind() == "qualified_identifier" {
			n = n.Field("name")
		}

		return n.Kind() == "pointer_type_declarator" && d.add(n)
	case "init_declarator":
		return d.add(n.Field("declarator"))
	case "pointer_declarator", "pointer_type_declarator", "abstract_pointer_declarator":
		return d.layer(Pointer, n, n.Field("declarator"))
	case "array_declarator", "abstract_array_declarator":
		return d.layer(Array, n, n.Field("declarator"))
	case "function_declarator", "abstract_function_declarator":
		return d.layer(Function, n, n.Field("declarator"))
	case "reference_declarator", "abstract_reference_declarator":
		return d.layer(Reference, n, inner(n))
	case "parenthesized_declarator", "attributed_declarator", "abstract_parenthesized_declarator":
		return d.add(inner(n))
	default:
		return false
	}
}

func (d *Declarator) layer(kind LayerKind, n, next Node) bool {
	d.Layers = append(d.Layers, Layer{Kind: kind, Node: n})

	return next.IsZero() || d.add(next)
}

// inner returns the declarator in n for the kinds where the grammar has no field for it.
func inner(n Node) Node {
	for c := range n.Children() {
		if _, ok := Parse(c); ok {
			return c
		}
	}

	return Node{}
}
