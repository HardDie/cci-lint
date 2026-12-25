package zeroinit

import (
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// types are the names of types that the file defines.
type types struct {
	cpp bool
	// keywords has "struct" or "union" for a name, or "" if it is, or may be, something else.
	// In C++ that includes structs that are not like in C.
	keywords map[string]string
}

func newTypes(p *ccanalysis.Pass) types {
	t := types{cpp: p.Lang == ccsyntax.CPP, keywords: map[string]string{}}

	p.Tree.Reliable(func(n ccsyntax.Node) {
		switch n.Kind() {
		case "type_definition":
			typ := n.Field("type")

			for _, d := range cdecl.All(n) {
				name := d.Name.Text()

				switch {
				case t.cpp && name == typ.Field("name").Text(): // typedef struct s s;
				case len(d.Layers) > 0:
					t.add(name, "")
				default:
					t.add(name, t.keyword(typ))
				}
			}
		case "alias_declaration":
			t.add(n.Field("name").Text(), "")
		default:
			// In C, "struct s" says what it is, and "s" alone is another name.
			if name := n.Field("name"); t.cpp && !name.IsZero() && !n.Field("body").IsZero() {
				t.add(name.Text(), t.definition(n))
			}
		}
	}, "type_definition", "alias_declaration", "struct_specifier", "union_specifier", "class_specifier")

	return t
}

// add stores a name. If it has two meanings, in #if branches or scopes, it is unknown.
func (t types) add(name, keyword string) {
	if old, ok := t.keywords[name]; ok && old != keyword {
		keyword = ""
	}

	t.keywords[name] = keyword
}

func isStruct(n ccsyntax.Node) bool {
	return n.Kind() == "struct_specifier" || n.Kind() == "union_specifier"
}

// keyword returns "struct" or "union" if a variable of that type has no value without an
// initializer, or "" if that is not known.
func (t types) keyword(typ ccsyntax.Node) string {
	switch {
	case typ.Kind() == "type_identifier":
		return t.keywords[typ.Text()]
	case !isStruct(typ):
		return ""
	case !t.cpp:
		return strings.TrimSuffix(typ.Kind(), "_specifier")
	case !typ.Field("body").IsZero():
		return t.definition(typ)
	default:
		return t.keywords[typ.Field("name").Text()]
	}
}

// definition returns the keyword of a struct or union with a body in C++, or "" if it is not like
// in C: it has a constructor, a destructor, virtual functions, bases or initializers of members. A
// member of an unknown type may have a constructor, and then "= {}" does not fill it with zero.
func (t types) definition(n ccsyntax.Node) string {
	if !isStruct(n) || n.Parent().Kind() == "template_declaration" {
		return ""
	}

	for c := range n.Children() {
		if c.Kind() == "base_class_clause" {
			return ""
		}
	}

	if !t.arePlain(n.Field("body")) {
		return ""
	}

	return strings.TrimSuffix(n.Kind(), "_specifier")
}

// arePlain reports whether all members in body, or in an #if there, are like in C.
func (t types) arePlain(body ccsyntax.Node) bool {
	for m := range body.Children() {
		switch kind := m.Kind(); {
		case kind == "field_declaration":
			if !m.Field("default_value").IsZero() || has(m, "virtual") || !t.isPlainField(m) {
				return false
			}
		case kind == "function_definition":
			// Constructors, destructors and conversions have no type.
			if m.Field("type").IsZero() || has(m, "virtual") {
				return false
			}
		case strings.HasPrefix(kind, "preproc_if"), strings.HasPrefix(kind, "preproc_el"):
			if !t.arePlain(m) {
				return false
			}
		case !m.IsNamed(), kind == "comment", kind == "access_specifier", kind == "type_definition",
			strings.HasPrefix(kind, "preproc_"), m == body.Field("condition"), m == body.Field("name"):
		default:
			return false
		}
	}

	return true
}

func (t types) isPlainField(m ccsyntax.Node) bool {
	typ := m.Field("type")

	declarators := cdecl.All(m)
	if len(declarators) == 0 {
		// Only "union { int a; };" adds members, the others are types.
		return !isStruct(typ) || !typ.Field("name").IsZero() || t.keyword(typ) != ""
	}

	for _, d := range declarators {
		if !d.Is(cdecl.Function) && !has(m, "storage_class_specifier") && !t.isPlain(typ, d) {
			return false
		}
	}

	return true
}

// isPlain reports whether d, or each item of the array d, has a built-in type or is like in C.
func (t types) isPlain(typ ccsyntax.Node, d cdecl.Declarator) bool {
	for _, l := range d.Layers {
		if l.Kind != cdecl.Array {
			return l.Kind == cdecl.Pointer
		}
	}

	switch typ.Kind() {
	case "primitive_type", "sized_type_specifier", "enum_specifier":
		return true
	default:
		return t.keyword(typ) != ""
	}
}

func has(n ccsyntax.Node, kind string) bool {
	for c := range n.Children() {
		if c.Kind() == kind {
			return true
		}
	}

	return false
}
