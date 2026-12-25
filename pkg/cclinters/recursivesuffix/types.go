package recursivesuffix

import (
	"strings"

	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/signature"
)

// Types of arguments that have no name.
const (
	typeUnknown = ""
	typeNumber  = "#number"
	typeZero    = "#zero"
	typeString  = "#string"
	typePointer = "#pointer"
	// typeNot is before a type that the argument surely does not have.
	typeNot = "#not "
)

// otherTypes reports whether an argument has another type than the parameter. Such a call may be
// for an overload of a header: "float abs( vec v ) { return abs( v.x ); }".
func (d *declarations) otherTypes(f *signature.Func, args []cfunc.Node, vars map[string]string) bool {
	for i, arg := range args {
		if arg.Kind() == "parameter_pack_expansion" {
			return true
		}

		if i < len(f.Params) && isOther(f.Params[i].Type, d.typeOf(arg, vars, f)) {
			return true
		}
	}

	return false
}

func isOther(param, arg string) bool {
	plain := bare(param)
	pointer := strings.HasSuffix(plain, "*")
	reference := strings.Contains(param, "&")

	switch arg {
	case typeUnknown:
		return false
	case typeNumber:
		return pointer || reference && !signature.IsNumber(plain)
	case typeZero:
		return !pointer && reference && !signature.IsNumber(plain)
	case typeString:
		return plain != "char*"
	case typePointer:
		return !pointer
	}

	if not, ok := strings.CutPrefix(arg, typeNot); ok {
		return plain == not
	}

	return bare(arg) != plain
}

// bare removes const and references.
func bare(t string) string {
	t = strings.NewReplacer("const ", "", "volatile ", "", "*const", "*", "*volatile", "*", "&", "").Replace(t)
	return strings.TrimSpace(t)
}

// typeOf returns the type of an expression as far as it can be seen in the function.
func (d *declarations) typeOf(n cfunc.Node, vars map[string]string, f *signature.Func) string {
	switch n.Kind() {
	case "number_literal":
		if n.Text() == "0" {
			return typeZero
		}

		return typeNumber
	case "char_literal", "true", "false":
		return typeNumber
	case "string_literal", "raw_string_literal", "concatenated_string":
		return typeString
	case "identifier":
		return vars[n.Text()]
	case "this":
		return typePointer
	case "parenthesized_expression":
		for c := range n.Children() {
			if c.IsNamed() && c.Kind() != "comment" {
				return d.typeOf(c, vars, f)
			}
		}
	case "cast_expression", "compound_literal_expression":
		if t := n.Field("type"); t.Kind() == "type_descriptor" {
			return signature.TypeOf(t, cfunc.Node{})
		} else if !t.IsZero() {
			return signature.WithoutArgs(t.Text())
		}
	case "call_expression":
		if fn := n.Field("function"); fn.Kind() == "field_expression" {
			if fn.Field("field").Text() == "c_str" {
				return typeString
			}

			return d.typeOf(fn, vars, f)
		}

		return d.callType(n)
	case "pointer_expression":
		return pointerType(n.Field("operator").Kind(), d.typeOf(n.Field("argument"), vars, f), n, f)
	case "subscript_expression":
		return elementType(d.typeOf(n.Field("argument"), vars, f))
	case "field_expression":
		// "v.x" has another type than v, and "v.x()" mostly too.
		if t := d.typeOf(n.Field("argument"), vars, f); isNamed(t) && n.Field("operator").Kind() == "." {
			return typeNot + bare(t)
		}
	}

	return typeUnknown
}

// isNamed reports whether t is the known type of a variable.
func isNamed(t string) bool { return t != typeUnknown && !strings.HasPrefix(t, "#") }

func pointerType(op, t string, n cfunc.Node, f *signature.Func) string {
	switch {
	case op == "&" && isNamed(t):
		return bare(t) + "*"
	case op == "&":
		return typePointer
	case isNamed(t):
		return elementType(t)
	case isThis(n.Field("argument")) && f.Scope != "":
		return f.Scope[strings.LastIndex(f.Scope, ":")+1:]
	}

	return typeUnknown
}

// elementType returns the type of "*p" and "p[i]".
func elementType(t string) string {
	if !isNamed(t) {
		return typeUnknown
	}

	t = bare(t)
	if e, ok := strings.CutSuffix(t, "*"); ok {
		return e
	}

	if strings.HasSuffix(t, "]") {
		return typeUnknown
	}

	return typeNot + t
}

// callType knows casts and constructors: "float( x )", "static_cast<float>( x )", "vec( 1, 2 )".
func (d *declarations) callType(n cfunc.Node) string {
	fn := n.Field("function")

	switch fn.Kind() {
	case "primitive_type", "sized_type_specifier", "template_type":
		return fn.Text()
	case "identifier":
		if d.types[fn.Text()] {
			return fn.Text()
		}
	case "template_function":
		if !strings.HasSuffix(fn.Field("name").Text(), "_cast") {
			break
		}

		for c := range fn.Field("arguments").Children() {
			if c.Kind() == "type_descriptor" {
				return signature.TypeOf(c, cfunc.Node{})
			}
		}
	}

	return typeUnknown
}

// variables returns the types of the parameters and local variables of f. A name that stands for
// variables of different types is not known.
func variables(f *cfunc.Func, self *signature.Func) map[string]string {
	vars := map[string]string{}

	add := func(name, t string) {
		if old, ok := vars[name]; ok && old != t || strings.Contains(t, "auto") {
			t = typeUnknown
		}

		vars[name] = t
	}

	for _, p := range self.Params {
		add(p.Name, p.Type)
	}

	f.Body.Inspect(func(n cfunc.Node) bool {
		if n.Kind() != "declaration" {
			return true
		}

		for c := range n.Children() {
			if c.Kind() == "init_declarator" {
				c = c.Field("declarator")
			}

			if c.Kind() != "identifier" && !strings.HasSuffix(c.Kind(), "declarator") {
				continue
			}

			if name := declared(c); name != "" {
				add(name, signature.TypeOf(n, c))
			}
		}

		return true
	})

	return vars
}

// declared returns the name that a declarator declares.
func declared(n cfunc.Node) string {
	name := ""

	n.Inspect(func(c cfunc.Node) bool {
		if c.Kind() == "identifier" && name == "" {
			name = c.Text()
		}

		return name == ""
	})

	return name
}
