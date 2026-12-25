// Package signature finds the declared functions of a C++ file with their scopes and parameter
// types, for the linters that must tell one overload from another.
//
// Types are compared as text: a typedef and its meaning are different types.
package signature

import (
	"strconv"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// Func is a declaration or a definition of a function. Constructors, destructors and operators
// are not among them.
type Func struct {
	// Name is the plain name.
	Name string
	// Pos is the position of the name with its scope.
	Pos ccsyntax.Position
	// Qualifier is the scope that is written before the name: "A" in "void A::f()".
	Qualifier string
	// Scope are the names of all namespaces and classes around the function, with the qualifier,
	// but without template arguments: "N::A".
	Scope string
	// Class is the name of the class if the function is declared in the class body.
	Class string
	// Body identifies that class body; it is -1 outside of classes.
	Body int

	Params   []Param
	Variadic bool
	// Template tells the parameters of a template function: "" if it is none,
	// "<type,value>" for "template<class T, int N>".
	Template string

	// Definition is set if there is a body.
	Definition bool

	Override bool
	Deleted  bool
	Friend   bool
	// Linkage is set in extern "C".
	Linkage bool
	// Specialization is set for "template<> void f<int>()".
	Specialization bool
	// Broken is set if the parser did not understand something around the function, so that the
	// scope may be wrong.
	Broken bool
}

// Key is equal for declarations of the same function in one scope, and for const twins.
func (f *Func) Key() string { return f.Template + "(" + join(f.Params, f.Variadic) + ")" }

// All returns the declared functions of the tree in source order. Declarations in function bodies
// and those that the parser did not understand are left out.
func All(tree *ccsyntax.Tree) []*Func {
	var funcs []*Func

	tree.Reliable(func(n Node) {
		if n.Field("type").IsZero() {
			return
		}

		for c := range n.Children() {
			if !isDeclarator(c) {
				continue
			}

			if fd, name := function(c); !name.IsZero() {
				if f := newFunc(n, fd, name); f != nil {
					funcs = append(funcs, f)
				}
			}
		}
	}, "function_definition", "declaration", "field_declaration")

	return funcs
}

// function returns the function_declarator with the name in it. "int (*f)(int)" is not a function.
func function(n Node) (fd, name Node) {
	for isDeclarator(n) {
		inner := innerDeclarator(n)
		if n.Kind() == "function_declarator" && !inner.IsZero() && !isDeclarator(inner) {
			return n, inner
		}

		if n.Kind() == "init_declarator" {
			break
		}

		n = inner
	}

	return Node{}, Node{}
}

func newFunc(n, fd, name Node) *Func {
	f := &Func{Pos: name.Pos(), Body: -1, Definition: !n.Field("body").IsZero()}

	last := name
	for last.Kind() == "qualified_identifier" {
		last = last.Field("name")
	}

	switch last.Kind() {
	case "identifier", "field_identifier", "type_identifier":
		f.Name = last.Text()
	case "template_function", "template_method":
		f.Name = last.Field("name").Text()
		f.Specialization = true
	default:
		return nil
	}

	f.Qualifier = scopeText(name.Text()[:last.Pos().Offset-name.Pos().Offset])

	z := normalizer{names: map[string]string{}}
	if !f.around(n, &z) {
		return nil
	}

	f.Params, f.Variadic = z.params(fd.Field("parameters"))

	for c := range fd.Children() {
		if c.Kind() == "virtual_specifier" {
			f.Override = true
		}
	}

	for c := range n.Children() {
		if c.Kind() == "delete_method_clause" {
			f.Deleted = true
		}
	}

	return f
}

// scopeText removes white space and the last "::".
func scopeText(s string) string {
	return strings.TrimSuffix(strings.Join(strings.Fields(s), ""), "::")
}

// around looks at what the declaration n is in. It returns false in a function body.
func (f *Func) around(n Node, z *normalizer) bool {
	var (
		scope []string // from the inside to the outside
		body  bool     // a class body was the last step
	)

	if f.Qualifier != "" {
		scope = append(scope, WithoutArgs(strings.TrimPrefix(f.Qualifier, "::")))
	}

	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		switch p.Kind() {
		case "template_declaration":
			if f.Body < 0 {
				f.template(p.Field("parameters"), z)
			}
		case "template_instantiation":
			f.Specialization = true
		case "friend_declaration":
			f.Friend = true
		case "linkage_specification":
			f.Linkage = true
		case "namespace_definition":
			name := scopeText(p.Field("name").Text())
			if name == "" {
				name = "(anonymous)"
			}

			scope = append(scope, name)
		case "field_declaration_list":
			if f.Body < 0 {
				f.Body = p.Pos().Offset
			}

			body = true

			continue
		case "class_specifier", "struct_specifier", "union_specifier":
			if !body {
				break
			}

			name := WithoutArgs(scopeText(p.Field("name").Text()))
			if f.Body == p.Field("body").Pos().Offset {
				f.Class = name
			}

			scope = append(scope, name)
		case "ERROR":
			f.Broken = true
		case "compound_statement":
			if f.Body < 0 {
				return false
			}

			scope = append(scope, "{"+strconv.Itoa(p.Pos().Offset)+"}")
		}

		body = false
	}

	var b strings.Builder

	for i := len(scope) - 1; i >= 0; i-- {
		if b.Len() > 0 {
			b.WriteString("::")
		}

		b.WriteString(scope[i])
	}

	f.Scope = b.String()

	return true
}

// template reads a template_parameter_list. The names of the parameters may differ between
// declarations, so they are numbered.
func (f *Func) template(list Node, z *normalizer) {
	var kinds []string

	for c := range list.Children() {
		if !c.IsNamed() || c.Kind() == "comment" {
			continue
		}

		kind, name := "type", ""

		switch c.Kind() {
		case "parameter_declaration", "optional_parameter_declaration", "variadic_parameter_declaration":
			p := z.typeOf(c, c.Field("declarator"), true)
			kind, name = "value", p.Name
		case "optional_type_parameter_declaration":
			name = c.Field("name").Text()
		default:
			c.Inspect(func(n Node) bool {
				if n.Kind() == "type_identifier" {
					name = n.Text() // the last one: "template<class U> class T"
				}

				return true
			})
		}

		if name != "" {
			z.names[name] = "$" + strconv.Itoa(len(z.names))
		}

		kinds = append(kinds, kind)
	}

	if len(kinds) == 0 {
		f.Specialization = true
	}

	f.Template = "<" + strings.Join(kinds, ",") + ">" + f.Template
}

// WithoutArgs removes template arguments: "A<int>::B" becomes "A::B".
func WithoutArgs(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}

	var (
		b     strings.Builder
		depth int
	)

	for _, r := range s {
		switch r {
		case '<':
			depth++
		case '>':
			depth--
		default:
			if depth == 0 {
				b.WriteRune(r)
			}
		}
	}

	return b.String()
}

// IsNumber reports whether t, a type without const and pointers, is a built-in arithmetic type.
func IsNumber(t string) bool {
	for w := range strings.FieldsSeq(t) {
		switch w {
		case "int", "unsigned", "signed", "short", "long", "char", "float", "double", "bool":
		default:
			return false
		}
	}

	return t != ""
}
