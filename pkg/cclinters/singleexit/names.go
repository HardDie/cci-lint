package singleexit

import (
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// findLocals returns the variables and parameters whose value belongs to one call of f.
func findLocals(f *cfunc.Func, cpp bool) map[string]bool {
	locals, others := map[string]bool{}, map[string]bool{}

	f.Body.Parent().Inspect(func(n Node) bool {
		switch n.Kind() {
		case "lambda_expression":
			return false
		case "declaration", "parameter_declaration", "optional_parameter_declaration":
			own := isOwn(n)

			for _, d := range cdecl.All(n) {
				if own && !d.Is(cdecl.Reference) && (!cpp || !isClass(n, d)) {
					locals[d.Name.Text()] = true
				} else {
					others[d.Name.Text()] = true
				}
			}
		}

		return true
	})

	for name := range others {
		delete(locals, name)
	}

	return locals
}

// isOwn reports whether the function itself must release what is in the declared variables.
func isOwn(decl Node) bool {
	for c := range decl.Children() {
		switch c.Kind() {
		case "storage_class_specifier":
			switch c.Text() {
			case "static", "extern", "thread_local":
				return false
			}
		case "attribute_specifier":
			if strings.Contains(c.Text(), "cleanup") {
				return false
			}
		}
	}

	return true
}

// isClass reports whether d may be an object with a destructor. The type is only a name here.
func isClass(decl Node, d cdecl.Declarator) bool {
	switch decl.Field("type").Kind() {
	case "type_identifier", "qualified_identifier", "template_type":
		return len(d.Layers) == 0
	default:
		return false
	}
}

// findMethods returns the names of the methods that a C++ file declares or defines. Their calls
// look like those of plain functions.
func findMethods(tree *ccsyntax.Tree) map[string]bool {
	methods := map[string]bool{}

	tree.Reliable(func(n Node) {
		switch d := n.Field("declarator"); d.Kind() {
		case "field_identifier", "qualified_identifier":
			methods[lastPart(functionName(d))] = true
		}
	}, "function_declarator")

	return methods
}

// functionName returns a name with its scopes and without template arguments, or "" for
// anything else, such as a member of an object.
func functionName(n Node) string {
	switch n.Kind() {
	case "identifier", "namespace_identifier", "field_identifier", "type_identifier":
		return n.Text()
	case "template_function", "template_type":
		return functionName(n.Field("name"))
	case "qualified_identifier":
		return functionName(n.Field("scope")) + "::" + functionName(n.Field("name"))
	default:
		return ""
	}
}

// acquires returns the name of the function if n is a call of one in the settings, or "".
func (w *walker) acquires(n Node) string {
	if n.Kind() != "call_expression" {
		return ""
	}

	called := functionName(n.Field("function"))

	name := strings.TrimPrefix(called, "::")
	if w.functions[name] && !w.methods[called] {
		return name
	}

	// The C library is in std too.
	if plain, ok := strings.CutPrefix(name, "std::"); ok && w.functions[plain] {
		return plain
	}

	return ""
}

var (
	// release matches functions that release their arguments.
	release = regexp.MustCompile(`(?i)free|close|release|destroy|delete|dispose|unmap`)
	// adopt matches functions that give their arguments another owner: list_add, push_back.
	adopt = regexp.MustCompile(`(^|_)(add|append|insert|push|enqueue|reset)|Add([^r]|$)|Append|Insert|Push|Enqueue|Reset`)
)

// calledName returns the last part of the name in a call, also of a method.
func calledName(call Node) string {
	fn := call.Field("function")
	if fn.Kind() == "field_expression" {
		fn = fn.Field("field")
	}

	return lastPart(fn.Text())
}

// strip removes parentheses, casts, "&" and the macros that tell the compiler what is likely.
func strip(n Node) Node {
	for {
		inner := Node{}

		switch n.Kind() {
		case "parenthesized_expression":
			inner = firstNamed(n)
		case "cast_expression":
			inner = n.Field("value")
		case "pointer_expression":
			if n.Field("operator").Kind() == "&" {
				inner = n.Field("argument")
			}
		case "call_expression":
			switch name := functionName(n.Field("function")); {
			case isCast(name), name == "likely", name == "unlikely", name == "__builtin_expect":
				inner = firstNamed(n.Field("arguments"))
			}
		}

		if inner.IsZero() {
			return n
		}

		n = inner
	}
}

func isCast(name string) bool { return name == "static_cast" || name == "reinterpret_cast" }

func firstNamed(n Node) Node {
	for c := range n.Children() {
		if c.IsNamed() && c.Kind() != "comment" {
			return c
		}
	}

	return Node{}
}

// target returns the variable that the value of n is stored in, or the zero Node.
func target(n Node) Node {
	for {
		up := n.Parent()

		switch up.Kind() {
		case "parenthesized_expression", "cast_expression":
		case "conditional_expression":
			if up.Field("condition") == n {
				return Node{}
			}
		case "argument_list":
			if up = up.Parent(); !isCast(functionName(up.Field("function"))) {
				return Node{}
			}
		case "assignment_expression":
			// In "a.b = p = malloc(n)" the memory has another owner.
			if up.Field("operator").Kind() != "=" || up.Parent().Kind() == "assignment_expression" {
				return Node{}
			}

			return up.Field("left")
		case "init_declarator":
			d, _ := cdecl.Parse(up.Field("declarator"))
			return d.Name
		case "declaration": // if (int *p = f())
			for _, d := range cdecl.All(up) {
				return d.Name
			}

			return Node{}
		default:
			return Node{}
		}

		n = up
	}
}
