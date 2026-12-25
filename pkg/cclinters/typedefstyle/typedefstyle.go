// Package typedefstyle is the typedef-style linter: typedefs that hide a struct, a union, an enum
// or a pointer.
//
// What counts is what the new name is. "typedef struct a *b" is a pointer and not a struct.
// Not reported are names of functions, of pointers to functions and of arrays: without a typedef
// they are hard to read. So is everything that needs knowledge of other files, such as
// "typedef other_t name".
//
// "using A = B" in C++ is the same as a typedef. Not reported are template aliases, and pointers
// that are members of a class, such as "pointer" and "iterator": generic code asks for them.
//
// The settings for the opposite style look at C files only: in C++ the tag is a name of the type
// already. They see one file, and only the typedefs in it.
//
// "require" is about definitions with a tag at file scope. A forward declaration is not enough,
// and neither is a typedef for a pointer to the type: that is another type. A source may have the
// typedef of its struct or union in a header. So there the definition is reported only if it also
// declares a variable, or if the file writes "struct foo" somewhere else.
//
// "same-name" compares the tag with the names that are the type itself. One right name in the
// file is enough.
//
// "no-keyword" reports "struct foo" after the typedef, except in declarations of the type and in
// typedefs that give it one more name. A typedef in an #if branch counts up to the end of the
// branch. Bodies of macros, and arguments such as in va_arg, are not looked at.
//
// "keyword" is the opposite of "no-keyword" and looks at the same places: it reports "foo" where
// "struct foo" is possible. A type without a tag has only its typedef. A name in "sizeof(foo)" is
// not reported, as it may be a variable.
package typedefstyle

import (
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "typedef-style"

const (
	kindAlias   = "alias_declaration"
	kindTypedef = "type_definition"
)

// New creates the linter; nil settings mean the defaults.
func New(settings *config.TypedefStyleSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.TypedefStyle
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports typedefs that hide a struct, union, enum or pointer, or C types without a typedef.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			if len(settings.Forbid) > 0 {
				run(p, settings.Forbid)
			}

			if p.Lang == ccsyntax.C && (len(settings.Require) > 0 || settings.SameName || settings.NoKeyword || settings.Keyword) {
				checkTags(p, settings)
			}

			return nil
		},
	}
}

func run(p *ccanalysis.Pass, forbid []string) {
	p.Tree.Reliable(func(n ccsyntax.Node) {
		if n.Kind() == kindAlias {
			checkAlias(p, forbid, n)
			return
		}

		for _, d := range cdecl.All(n) {
			check(p, forbid, n, "typedef", n.Field("type"), d)
		}
	}, kindTypedef, kindAlias)
}

func checkAlias(p *ccanalysis.Pass, forbid []string, n ccsyntax.Node) {
	if n.Parent().Kind() == "template_declaration" {
		return
	}

	var (
		target = n.Field("type")
		d      cdecl.Declarator
	)

	if declarator := target.Field("declarator"); !declarator.IsZero() {
		var ok bool
		if d, ok = cdecl.Parse(declarator); !ok {
			return
		}
	}

	d.Name = n.Field("name")
	check(p, forbid, n, "alias", target.Field("type"), d)
}

// check reports the name d, which decl declares, if it hides something that is forbidden.
func check(p *ccanalysis.Pass, forbid []string, decl ccsyntax.Node, what string, typ ccsyntax.Node, d cdecl.Declarator) {
	if d.Name.IsZero() || d.Has(cdecl.Function) {
		return
	}

	if d.Is(cdecl.Pointer) {
		if slices.Contains(forbid, config.TypedefPointer) && !isMember(decl) {
			p.Reportf(d.Name.Pos(), "%s '%s' hides a pointer, write the '*' where it is used", what, d.Name.Text())
		}

		return
	}

	setting, keyword := typeKind(typ)
	if len(d.Layers) > 0 || !slices.Contains(forbid, setting) {
		return
	}

	article := "a"
	if keyword == "enum" {
		article = "an"
	}

	if tag := typ.Field("name"); !tag.IsZero() {
		p.Reportf(d.Name.Pos(), "%s '%s' hides %s %s, write '%s %s'",
			what, d.Name.Text(), article, keyword, keyword, strings.Join(strings.Fields(tag.Text()), " "))
	} else {
		p.Reportf(d.Name.Pos(), "%s '%s' hides %s %s, give the %s a tag instead",
			what, d.Name.Text(), article, keyword, keyword)
	}
}

// typeKind returns the setting that forbids the type, and its keyword. The setting is "" for
// types that may have a typedef.
func typeKind(typ ccsyntax.Node) (setting, keyword string) {
	switch typ.Kind() {
	case "struct_specifier":
		return config.TypedefStruct, "struct"
	case "class_specifier":
		return config.TypedefStruct, "class"
	case "union_specifier":
		return config.TypedefUnion, "union"
	case "enum_specifier":
		return config.TypedefEnum, "enum"
	default:
		return "", ""
	}
}

// isMember reports whether n is a member of a class.
func isMember(n ccsyntax.Node) bool {
	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		switch p.Kind() {
		case "field_declaration_list":
			return true
		case "compound_statement":
			return false
		}
	}

	return false
}
