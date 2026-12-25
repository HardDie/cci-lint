package signature

import (
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// Node is a node of the syntax tree.
type Node = ccsyntax.Node

// Param is a parameter of a function.
type Param struct {
	Name string
	// Type is the type in a form in which equal types mostly have equal text:
	// "const char *s", "char const *" and "const char s[]" are all "const char*".
	Type string
	// Base is the part of Type without const, "*" and the like.
	Base string
	// Default is set if there is a default argument.
	Default bool
	// Pack is set for "T... args".
	Pack bool
}

// normalizer writes types. names are the template parameters and what to write for them.
type normalizer struct {
	names map[string]string
}

// TypeOf returns the type that a declaration or a type_descriptor gives to decl, one of its
// declarators; the zero Node means the first one.
func TypeOf(n, decl Node) string {
	if decl.IsZero() {
		decl = n.Field("declarator")
	}

	z := normalizer{}

	return z.typeOf(n, decl, n.Kind() != "type_descriptor").Type
}

// params returns the parameters of a parameter_list. variadic is set if it ends with "...".
func (z *normalizer) params(list Node) (params []Param, variadic bool) {
	for c := range list.Children() {
		switch c.Kind() {
		case "parameter_declaration", "optional_parameter_declaration", "variadic_parameter_declaration":
			p := z.typeOf(c, c.Field("declarator"), true)
			p.Default = c.Kind() == "optional_parameter_declaration"
			params = append(params, p)
		case "...", "variadic_parameter":
			variadic = true
		}
	}

	if len(params) == 1 && params[0].Type == "void" {
		return nil, variadic
	}

	return params, variadic
}

// typeOf reads the declaration n with the declarator decl. If top is set, a const of the object
// itself is dropped, as it is not a part of the function type.
func (z *normalizer) typeOf(n, decl Node, top bool) Param {
	d := declarator{z: z, top: top}
	d.read(decl)

	var (
		quals, base []string
		first       = n.Field("declarator") // of several: "int a, *b"
	)

	for c := range n.Children() {
		if c.Kind() == "=" || c == decl || c == first {
			break
		}

		switch c.Kind() {
		case "type_qualifier":
			if q := c.Text(); q == "const" || q == "volatile" {
				quals = append(quals, q)
			}
		case "comment", "storage_class_specifier", "attribute_declaration", "attribute_specifier",
			"ms_declspec_modifier", "ms_call_modifier", "alignas_qualifier":
		default:
			base = append(base, z.text(c))
		}
	}

	if top && d.text == "" {
		quals = nil
	}

	slices.Sort(quals)

	words := append(slices.Compact(quals), base...)

	return Param{
		Name: d.name, Type: strings.Join(words, " ") + d.text, Base: strings.Join(base, " "), Pack: d.pack,
	}
}

// text writes a type without its declarator.
func (z *normalizer) text(n Node) string {
	switch n.Kind() {
	case "comment", "typename", "attribute_declaration":
		return ""
	case "sized_type_specifier":
		return sized(n.Text())
	case "struct_specifier", "class_specifier", "union_specifier", "enum_specifier":
		return z.text(n.Field("name"))
	case "qualified_identifier":
		// The scope may be left out where it is not needed, so it says nothing.
		return z.text(n.Field("name"))
	case "type_descriptor":
		return z.typeOf(n, n.Field("declarator"), false).Type
	}

	var (
		b    strings.Builder
		leaf = true
	)

	for c := range n.Children() {
		leaf = false

		b.WriteString(z.text(c))
	}

	if !leaf {
		return b.String()
	}

	text := n.Text()
	if s, ok := z.names[text]; ok {
		return s
	}

	return text
}

// sized gives "unsigned" for "unsigned int" and "int" for "signed".
func sized(text string) string {
	words := strings.Fields(text)
	char := slices.Contains(words, "char")

	words = slices.DeleteFunc(words, func(w string) bool {
		return w == "int" || w == "signed" && !char || w == "const" || w == "volatile"
	})
	if len(words) == 0 {
		return "int"
	}

	slices.Sort(words)

	return strings.Join(words, " ")
}

type declarator struct {
	z    *normalizer
	top  bool
	name string
	text string
	pack bool
}

// read appends what the declarator adds to the type, such as "*" and "[4]".
func (d *declarator) read(n Node) {
	if n.IsZero() {
		return
	}

	inner := innerDeclarator(n)
	last := inner.IsZero() || !isDeclarator(inner)

	switch n.Kind() {
	case "pointer_declarator", "abstract_pointer_declarator":
		d.text += "*"

		if !last || !d.top {
			for c := range n.Children() {
				if q := c.Text(); c.Kind() == "type_qualifier" && (q == "const" || q == "volatile") {
					d.text += q
				}
			}
		}

		d.read(inner)
	case "reference_declarator", "abstract_reference_declarator":
		for c := range n.Children() {
			if k := c.Kind(); k == "&" || k == "&&" {
				d.text += k
			}
		}

		d.read(inner)
	case "array_declarator", "abstract_array_declarator":
		d.read(inner)

		if last && d.top { // an array parameter is a pointer
			d.text += "*"
		} else {
			d.text += "[" + strings.Join(strings.Fields(n.Field("size").Text()), "") + "]"
		}
	case "function_declarator", "abstract_function_declarator":
		d.read(inner)

		if last && d.top { // and so is a function
			d.text += "*"
		}

		params, variadic := d.z.params(n.Field("parameters"))
		d.text += "(" + join(params, variadic) + ")"
	case "variadic_declarator":
		d.pack = true
		d.text += "..."
		d.read(inner)
	case "identifier", "field_identifier", "type_identifier":
		d.name = n.Text()
	default: // parentheses, attributes
		d.read(inner)
	}
}

func isDeclarator(n Node) bool { return strings.HasSuffix(n.Kind(), "declarator") }

func innerDeclarator(n Node) Node {
	for c := range n.Children() {
		switch c.Kind() {
		case "identifier", "field_identifier", "type_identifier", "qualified_identifier",
			"operator_name", "destructor_name", "template_function", "template_method", "operator_cast":
			return c
		case "parameter_list", "[":
			return Node{}
		}

		if isDeclarator(c) {
			return c
		}
	}

	return Node{}
}

func join(params []Param, variadic bool) string {
	types := make([]string, 0, len(params)+1)
	for _, p := range params {
		types = append(types, p.Type)
	}

	if variadic {
		types = append(types, "...")
	}

	return strings.Join(types, ",")
}
