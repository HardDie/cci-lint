package typedefstyle

import (
	"slices"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
)

// taggedType is a type as C knows it without a typedef, such as "struct foo".
type taggedType struct{ keyword, tag string }

// alias is a typedef name that is exactly a taggedType: no pointer, no array, no const.
type alias struct {
	name ccsyntax.Node
	// end is the offset where the name may be unknown again, because its #if branch ends.
	end int
}

// tags has what a C file does with its tagged types.
type tags struct {
	// aliases are those of the whole file; local ones are left out.
	aliases map[taggedType][]alias
	// unsure has types with a typedef that the parser did not understand, or that is in a
	// branch which it did not see.
	unsure map[taggedType]bool
	// definitions are those at file scope, also of variables: "struct foo { ... } x;".
	definitions []ccsyntax.Node
	// uses are "struct foo" in front of a name, in a cast and so on.
	uses []ccsyntax.Node
}

func checkTags(p *ccanalysis.Pass, s *config.TypedefStyleSettings) {
	t := collectTags(p)

	t.checkRequire(p, s.Require)

	if s.SameName {
		checkSameName(p)
	}

	if s.NoKeyword {
		t.checkNoKeyword(p)
	}

	if s.Keyword {
		t.checkKeyword(p)
	}
}

func collectTags(p *ccanalysis.Pass) *tags {
	t := &tags{aliases: map[taggedType][]alias{}, unsure: map[taggedType]bool{}}
	understood := map[int]bool{}

	p.Tree.Reliable(func(n ccsyntax.Node) {
		if n.Kind() == kindTypedef {
			understood[n.Pos().Offset] = true

			if typ, ok := typeOf(n.Field("type")); ok && atFileScope(n) {
				for _, name := range exactNames(n) {
					t.aliases[typ] = append(t.aliases[typ], alias{name: name, end: branchEnd(n)})
				}
			}

			return
		}

		_, tagged := typeOf(n)

		switch {
		case !tagged:
		case isDefinition(n):
			if atFileScope(n) {
				t.definitions = append(t.definitions, n)
			}
		case isUse(n):
			t.uses = append(t.uses, n)
		}
	}, kindTypedef, "struct_specifier", "union_specifier", "enum_specifier")

	t.addUnsure(p, understood)

	return t
}

// addUnsure looks for typedefs in the tokens, which have all of the file.
func (t *tags) addUnsure(p *ccanalysis.Pass, understood map[int]bool) {
	var words []string // from "typedef" to the tag

	for _, tok := range p.Tokens() {
		text := tok.Text(p.Src)

		switch {
		case tok.IsComment():
		case text == "typedef":
			words = nil
			if !understood[tok.Pos.Offset] {
				words = []string{text}
			}
		case len(words) == 0:
		case tok.Kind != ccsyntax.TokenIdent:
			words = nil
		default:
			if last := words[len(words)-1]; last == "struct" || last == "union" || last == "enum" {
				t.unsure[taggedType{last, text}] = true
			}

			words = append(words, text)
		}
	}
}

func (t *tags) checkRequire(p *ccanalysis.Pass, require []string) {
	used := map[taggedType]bool{}

	for _, n := range t.uses {
		typ, _ := typeOf(n)
		used[typ] = true
	}

	reported := map[taggedType]bool{}

	for _, n := range t.definitions {
		setting, _ := typeKind(n)
		typ, _ := typeOf(n)

		if !slices.Contains(require, setting) || len(t.aliases[typ]) > 0 || t.unsure[typ] || reported[typ] {
			continue
		}

		// The typedef may be in the header of this source. If so, the source has no need to
		// write "struct foo". An enum can't be split like that.
		if setting != config.TypedefEnum && !fsutils.IsHeader(p.File) &&
			!used[typ] && n.Parent().Kind() != "declaration" {
			continue
		}

		reported[typ] = true
		p.Reportf(n.Field("name").Pos(), "%s '%s' has no typedef", typ.keyword, typ.tag)
	}
}

// checkSameName is quiet about a second name for a type that has the right one in this file.
func checkSameName(p *ccanalysis.Pass) {
	type wrong struct {
		typ  taggedType
		name ccsyntax.Node
	}

	var (
		found []wrong
		good  = map[taggedType]bool{}
	)

	p.Tree.Reliable(func(n ccsyntax.Node) {
		typ, ok := typeOf(n.Field("type"))
		names := exactNames(n)

		switch {
		case !ok || len(names) == 0:
		case slices.ContainsFunc(names, func(name ccsyntax.Node) bool { return name.Text() == typ.tag }):
			good[typ] = true
		default:
			found = append(found, wrong{typ, names[0]})
		}
	}, kindTypedef)

	for _, w := range found {
		if !good[w.typ] {
			p.Reportf(w.name.Pos(), "typedef '%s' should have the name of %s '%s'",
				w.name.Text(), w.typ.keyword, w.typ.tag)
		}
	}
}

func (t *tags) checkNoKeyword(p *ccanalysis.Pass) {
	for _, n := range t.uses {
		typ, _ := typeOf(n)
		pos := n.Pos()

		for _, a := range t.aliases[typ] {
			if a.name.Pos().Offset < pos.Offset && pos.Offset < a.end {
				p.Reportf(pos, "use the typedef '%s' instead of '%s %s'", a.name.Text(), typ.keyword, typ.tag)
				break
			}
		}
	}
}

func (t *tags) checkKeyword(p *ccanalysis.Pass) {
	type named struct {
		alias

		typ taggedType
	}

	names := map[string][]named{}

	for typ, aliases := range t.aliases {
		for _, a := range aliases {
			names[a.name.Text()] = append(names[a.name.Text()], named{a, typ})
		}
	}

	if len(names) == 0 {
		return
	}

	p.Tree.Reliable(func(n ccsyntax.Node) {
		pos := n.Pos()

		// The name of a new typedef is a type_identifier too.
		if typ := n.Parent().Field("type"); typ.IsZero() || typ.Pos() != pos || !isUse(n) {
			return
		}

		for _, a := range names[n.Text()] {
			if a.name.Pos().Offset < pos.Offset && pos.Offset < a.end {
				p.Reportf(pos, "use '%s %s' instead of the typedef '%s'", a.typ.keyword, a.typ.tag, n.Text())
				break
			}
		}
	}, "type_identifier")
}

// typeOf returns false for types without a tag, and for all that is no struct, union or enum.
func typeOf(n ccsyntax.Node) (taggedType, bool) {
	_, keyword := typeKind(n)
	tag := n.Field("name")

	return taggedType{keyword, tag.Text()}, keyword != "" && !tag.IsZero()
}

func isDefinition(n ccsyntax.Node) bool { return !n.Field("body").IsZero() }

// isUse leaves out forward declarations, and typedefs that give the type a name.
func isUse(n ccsyntax.Node) bool {
	switch parent := n.Parent(); parent.Kind() {
	case "declaration", "function_definition", "parameter_declaration", "type_descriptor":
		return true
	case "field_declaration":
		return !parent.Field("declarator").IsZero()
	case kindTypedef:
		return !slices.ContainsFunc(cdecl.All(parent), func(d cdecl.Declarator) bool { return len(d.Layers) == 0 })
	default:
		return false
	}
}

// exactNames returns the names in a typedef that are its type itself. A const type is another one.
func exactNames(n ccsyntax.Node) []ccsyntax.Node {
	for c := range n.Children() {
		if c.Kind() == "type_qualifier" {
			return nil
		}
	}

	var names []ccsyntax.Node

	for _, d := range cdecl.All(n) {
		if len(d.Layers) == 0 {
			names = append(names, d.Name)
		}
	}

	return names
}

// atFileScope reports whether n is in no function and no other type.
func atFileScope(n ccsyntax.Node) bool {
	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		switch p.Kind() {
		case "translation_unit", "declaration", "linkage_specification", "declaration_list", kindTypedef,
			"preproc_if", "preproc_ifdef", "preproc_elif", "preproc_elifdef", "preproc_else":
		default:
			return false
		}
	}

	return true
}

// branchEnd returns the end of the #if branch around n, or of the file.
func branchEnd(n ccsyntax.Node) int {
	for p := n.Parent(); ; p = p.Parent() {
		switch p.Kind() {
		case "preproc_if", "preproc_ifdef", "preproc_elif", "preproc_elifdef", "preproc_else":
			if other := p.Field("alternative"); !other.IsZero() {
				return other.Pos().Offset
			}

			return p.End().Offset
		case "translation_unit":
			return p.End().Offset
		}
	}
}
