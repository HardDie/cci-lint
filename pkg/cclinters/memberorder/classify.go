package memberorder

import (
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

type node = ccsyntax.Node

const (
	kindClass    = "class_specifier"
	kindStruct   = "struct_specifier"
	kindUnion    = "union_specifier"
	kindFunction = "function_definition"
)

type memberKind int

const (
	// other is a member without a place in the order: a type, a macro, a comment.
	other memberKind = iota
	// unclear is code that the parser did not understand.
	unclear
	friend
	variable
	// constant is a static const or constexpr variable.
	constant
	method
)

var (
	word = regexp.MustCompile(`^\w+$`)
	// macroLabel is a label such as "signals:".
	macroLabel = regexp.MustCompile(`^\w+\s*:$`)
)

// classify returns the kind of a member and the node of its name. An anonymous union has no name;
// it is returned itself.
func (c *checker) classify(m node) (memberKind, node) {
	if badMember(m) {
		return unclear, node{}
	}

	switch m.Kind() {
	case "friend_declaration":
		return friend, node{}
	case "template_declaration":
		for t := range m.Children() {
			switch t.Kind() {
			case "friend_declaration", "declaration", "field_declaration", kindFunction, "template_declaration":
				return c.classify(t)
			}
		}

		return other, node{}
	case "declaration", "field_declaration", kindFunction:
		return c.classifyDeclaration(m)
	default:
		return other, node{}
	}
}

func (c *checker) classifyDeclaration(m node) (memberKind, node) {
	typ, declarator := m.Field("type"), m.Field("declarator")

	if declarator.IsZero() {
		isUnion := typ.Kind() == kindUnion || typ.Kind() == kindStruct
		if isUnion && typ.Field("name").IsZero() && !typ.Field("body").IsZero() {
			return variable, typ
		}

		return other, node{}
	}

	name, isMethod := declared(declarator)

	switch text := name.Text(); {
	case text == "public" || text == "protected" || text == "private":
		return unclear, node{} // "Q_OBJECT public:" looks like a bit-field
	case text == "": // also "int : 5;"
		return other, node{}
	case typ.IsZero():
		// Only constructors, destructors and conversions have no type. The rest are macros.
		if name.Kind() == "destructor_name" || name.Kind() == "operator_cast" || withoutArgs(text) == c.name {
			return method, name
		}

		return other, node{}
	case isMethod:
		return method, name
	case declarator.Kind() == "parenthesized_declarator":
		return other, node{} // MACRO( name )
	case isConstant(m):
		return constant, name
	default:
		return variable, name
	}
}

// declared returns the node of the declared name, and whether it is a function: what stands
// closest to the name decides, so "int (*f)( int )" is a variable and "int *f( int )" is not.
func declared(n node) (name node, isFunction bool) {
	for {
		switch n.Kind() {
		case "function_declarator":
			isFunction = true
		case "parenthesized_declarator":
			// Says nothing by itself.
		case "operator_cast":
			return n, true
		case "pointer_declarator", "pointer_type_declarator", "reference_declarator", "array_declarator",
			"attributed_declarator", "init_declarator":
			isFunction = false
		default:
			return n, isFunction
		}

		next := n.Field("declarator")
		if next.IsZero() { // some declarators have no field name for it
			for c := range n.Children() {
				if k := c.Kind(); strings.HasSuffix(k, "declarator") || strings.HasSuffix(k, "identifier") {
					next = c
					break
				}
			}
		}

		if next.IsZero() {
			return node{}, false
		}

		n = next
	}
}

func isConstant(m node) bool {
	var isStatic, isConst bool

	for c := range m.Children() {
		switch c.Text() {
		case "static":
			isStatic = true
		case "const":
			isConst = true
		case "constexpr":
			return true
		}
	}

	return isStatic && isConst
}

func className(class node) string { return withoutArgs(class.Field("name").Text()) }

// withoutArgs returns the last part of a name such as A::B<int>, without template arguments.
func withoutArgs(name string) string {
	name, _, _ = strings.Cut(name, "<")
	name = name[strings.LastIndex(name, ":")+1:]

	return strings.TrimSpace(name)
}

// badMember reports whether the parser did not understand m. Problems in the body of a method or a
// nested class do not matter, and neither does a macro without a semicolon.
func badMember(m node) bool {
	bad := false

	m.Inspect(func(n node) bool {
		switch {
		case bad || !n.HasProblem():
			return false
		case n.Kind() == "ERROR":
			bad = true
		case n.Kind() == "compound_statement", n.Kind() == "field_declaration_list" && n != m:
			// The body must have its brace, or it may have taken the members after it.
			bad = !strings.HasSuffix(n.Text(), "}")
			return false
		}

		return !bad
	})

	return bad
}

// inError reports whether a class is in code that the parser did not understand. Classes and
// functions around it are judged by themselves.
func inError(n node) bool {
	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		switch p.Kind() {
		case "ERROR":
			return true
		case kindClass, kindStruct, kindFunction:
			return false
		}
	}

	return false
}
