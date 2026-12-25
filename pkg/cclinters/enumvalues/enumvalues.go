// Package enumvalues is the enum-values linter: enums whose first element has no explicit value.
//
// Every definition counts: anonymous ones, those in a typedef or a function, "enum class".
// Later elements may go without a value.
//
// The first element is the first one in the source, also if it stands in an #if. Not reported are
// enums that start with a macro as far as one file shows it: a name that the file defines before
// the enum, or anything that is no plain name. Nor are enums that start with an #if 0.
//
// There is no fix. The first name may be a macro of another file that stands for several elements,
// and " = 0" after it would then change the value of the last of them.
package enumvalues

import (
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// Name is the linter name.
const Name = "enum-values"

// New creates the linter.
func New() *ccanalysis.Analyzer {
	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports enums whose first element has no explicit value.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass) {
	p.Tree.Reliable(func(n ccsyntax.Node) {
		body := n.Field("body")

		first := firstElement(body)
		if first.IsZero() || !first.Field("value").IsZero() || first.Parent().Field("condition").Text() == "0" {
			return
		}

		name := first.Field("name")
		if !startsWith(p, body, name) || isMacro(p, name) {
			return
		}

		enum := "the enum"
		if tag := n.Field("name"); !tag.IsZero() {
			enum = "enum '" + strings.Join(strings.Fields(tag.Text()), " ") + "'"
		}

		p.Reportf(name.Pos(), "first element '%s' of %s has no explicit value", name.Text(), enum)
	}, "enum_specifier")
}

// firstElement returns the first element in the source, or the zero Node. It may be in an #if.
func firstElement(body ccsyntax.Node) ccsyntax.Node {
	var first ccsyntax.Node

	body.Inspect(func(n ccsyntax.Node) bool {
		if first.IsZero() && n.Kind() == "enumerator" {
			first = n
		}

		return first.IsZero()
	})

	return first
}

// startsWith reports whether name is the first code in body. The tree does not tell: branches of
// an #if and known macros may be left out of it.
func startsWith(p *ccanalysis.Pass, body, name ccsyntax.Node) bool {
	tokens := p.Tokens()

	i, _ := slices.BinarySearchFunc(tokens, body.Pos().Offset+1, func(t ccsyntax.Token, offset int) int {
		return t.Pos.Offset - offset
	})

	for ; i < len(tokens); i++ {
		if t := tokens[i]; !t.Directive && !t.IsComment() {
			return t.Pos.Offset == name.Pos().Offset
		}
	}

	return false
}

// isMacro reports whether the file defines a macro with that name before the element.
func isMacro(p *ccanalysis.Pass, name ccsyntax.Node) bool {
	return slices.ContainsFunc(ccsyntax.Directives(p.Tokens(), p.Src), func(d ccsyntax.Directive) bool {
		return d.Name == "define" && len(d.Args) > 0 && d.Hash.Pos.Offset < name.Pos().Offset &&
			d.Args[0].Is(p.Src, name.Text())
	})
}
