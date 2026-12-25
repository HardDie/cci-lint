package commentedcode

import (
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// keywords may stand next to other words in code.
var keywords = map[string]bool{
	"auto": true, "bool": true, "case": true, "char": true, "class": true, "const": true, "constexpr": true,
	"defined": true, "delete": true, "do": true, "double": true, "else": true, "enum": true, "explicit": true,
	"extern": true, "float": true, "friend": true, "goto": true, "inline": true, "int": true, "long": true,
	"new": true, "operator": true, "register": true, "return": true, "short": true, "signed": true, "sizeof": true,
	"static": true, "struct": true, "template": true, "throw": true, "typedef": true, "typename": true,
	"union": true, "unsigned": true, "using": true, "virtual": true, "void": true, "volatile": true,
}

// isPlainWord reports whether the name may be a word of a sentence: "value" and "Value", but not
// "maxValue", "value_t" or "VALUE".
func isPlainWord(name string) bool {
	for i := range len(name) {
		if c := name[i]; (c < 'a' || c > 'z') && (i > 0 || c < 'A' || c > 'Z') {
			return false
		}
	}

	return true
}

// isCertain reports whether a statement or declaration is code and not a sentence that parses.
func isCertain(n ccsyntax.Node) bool {
	switch n.Kind() {
	case "expression_statement":
		for c := range n.Children() {
			return isCertainExpression(c)
		}

		return false
	case "return_statement":
		return isCertainReturn(n)
	case "declaration", "field_declaration", "function_definition":
		return isCertainDeclaration(n)
	case "if_statement", "while_statement", "switch_statement", "for_statement", "for_range_loop", "do_statement":
		return isCertainControl(n)
	case "compound_statement", "case_statement":
		return anyCertain(n)
	case "struct_specifier", "union_specifier", "enum_specifier", "class_specifier":
		return !n.Field("body").IsZero() || !isPlainWord(n.Field("name").Text())
	case "goto_statement", "type_definition", "break_statement", "continue_statement", "template_declaration":
		return true
	default: // also labels: "note: something;"
		return false
	}
}

func anyCertain(n ccsyntax.Node) bool {
	for c := range n.Children() {
		if isCertain(c) {
			return true
		}
	}

	return false
}

func isCertainExpression(n ccsyntax.Node) bool {
	switch n.Kind() {
	case "assignment_expression":
		return !isFormula(n)
	case "update_expression", "call_expression", "delete_expression":
		return true
	case "comma_expression":
		return isCertainExpression(n.Field("left")) || isCertainExpression(n.Field("right"))
	case "binary_expression": // a C++ stream
		return n.Field("operator").Kind() == "<<" && has(n, "string_literal", "qualified_identifier")
	default:
		return false
	}
}

// isFormula finds math such as "r = m * v;" and "d = x^2 + y^2;": a calculation with nothing but
// names of one or two characters, or a power.
func isFormula(n ccsyntax.Node) bool {
	const maxName = 2

	short, power := true, false

	n.Inspect(func(c ccsyntax.Node) bool {
		switch c.Kind() {
		case "identifier":
			short = short && len(c.Text()) <= maxName
		case "subscript_expression", "cast_expression", "<<", ">>":
			short = false
		case "field_expression":
			short = short && c.Parent().Kind() == "call_expression"
		case "binary_expression":
			power = power || c.Field("operator").Kind() == "^" && c.Field("right").Text() == "2"
		}

		return true
	})

	return power || short && has(n.Field("right"), "binary_expression", "unary_expression", "call_expression")
}

// isCertainReturn is false for "return value;".
func isCertainReturn(n ccsyntax.Node) bool {
	for c := range n.Children() {
		if c.IsNamed() {
			return c.Kind() != "identifier" || !isPlainWord(c.Text())
		}
	}

	return true
}

// isCertainDeclaration is false for "call foo();" and "some words;".
func isCertainDeclaration(n ccsyntax.Node) bool {
	if n.Field("declarator").IsZero() {
		return isCertain(n.Field("type"))
	}

	if n.Field("declarator").Kind() == "init_declarator" {
		return true
	}

	typ := n.Field("type")

	return typ.Kind() != "type_identifier" || !isPlainWord(typ.Text())
}

// isCertainControl is false for "if (possible) something;".
func isCertainControl(n ccsyntax.Node) bool {
	if n.Kind() == "for_statement" || n.Kind() == "for_range_loop" || anyCertain(n) {
		return true
	}

	for c := range n.Children() {
		if c.Kind() == "compound_statement" {
			return true
		}
	}

	return has(n.Field("condition"), "binary_expression", "unary_expression", "call_expression", "field_expression")
}

func has(n ccsyntax.Node, kinds ...string) bool {
	found := false

	n.Inspect(func(c ccsyntax.Node) bool {
		for _, k := range kinds {
			found = found || c.Kind() == k
		}

		return !found
	})

	return found
}
