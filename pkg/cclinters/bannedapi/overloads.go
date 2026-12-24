package bannedapi

import (
	"slices"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// overloads finds calls such as sprintf(str, "...") where str is an object: in C++ this is
// an overload of the project, because the library functions take pointers there.
type overloads struct {
	// locals are the variables of the last function looked at.
	locals map[string][]local
	// function is the offset of that function.
	function int
}

type local struct {
	offset int
	object bool
}

func (o *overloads) isCall(call ccsyntax.Node) bool {
	fn := call.Field("function")
	if fn.Kind() != "identifier" || !slices.ContainsFunc(DefaultFunctions, func(f config.BannedFunction) bool {
		return f.Name == fn.Text()
	}) {
		return false
	}

	var first ccsyntax.Node

	for n := range call.Field("arguments").Children() {
		if n.IsNamed() && n.Kind() != "comment" {
			first = n
			break
		}
	}

	if first.Kind() != "identifier" {
		return false
	}

	function := call.Parent()
	for !function.IsZero() && function.Kind() != "function_definition" {
		function = function.Parent()
	}

	if function.IsZero() {
		return false
	}

	if o.locals == nil || o.function != function.Pos().Offset {
		o.locals, o.function = localsOf(function), function.Pos().Offset
	}

	// The nearest declaration before the call wins.
	object := false

	for _, l := range o.locals[first.Text()] {
		if l.offset < call.Pos().Offset {
			object = l.object
		}
	}

	return object
}

// localsOf returns the parameters and variables of a function in the order of the source.
func localsOf(function ccsyntax.Node) map[string][]local {
	res := map[string][]local{}

	function.Inspect(func(n ccsyntax.Node) bool {
		switch n.Kind() {
		case "declaration", "parameter_declaration":
		default:
			return true
		}

		typ := n.Field("type").Kind()
		named := typ == "type_identifier" || typ == "qualified_identifier" || typ == "template_type"

		for c := range n.Children() {
			if name, plain := declared(c); name != "" {
				res[name] = append(res[name], local{offset: n.Pos().Offset, object: named && plain})
			}
		}

		return true
	})

	return res
}

// declared returns the name in a declarator; plain means that it is no pointer and no array.
func declared(n ccsyntax.Node) (name string, plain bool) {
	plain = true

	for {
		switch n.Kind() {
		case "identifier":
			return n.Text(), plain
		case "init_declarator":
			n = n.Field("declarator")
		case "pointer_declarator", "array_declarator":
			plain = false
			n = n.Field("declarator")
		case "function_declarator":
			// "Str s(a);" may be read as a function.
			n = n.Field("declarator")
		case "reference_declarator":
			// The grammar has no field here.
			var inner ccsyntax.Node

			for c := range n.Children() {
				if c.IsNamed() {
					inner = c
				}
			}

			n = inner
		default:
			return "", false
		}
	}
}
