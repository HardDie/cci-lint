package sectionorder

import (
	"sort"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// uses knows where the names of a file stand. No scopes: a local variable with the same name
// counts too, and then the linter stays quiet.
type uses struct {
	src    []byte
	tokens []ccsyntax.Token
	// code has the offsets of each name outside of #define.
	code map[string][]int
	// macros are the names in the replacements of macros. They are looked up where the macro is
	// used, so they don't fix the place of the #define.
	macros map[string]bool
	// undef has the offset of the last #undef.
	undef map[string]int
}

func newUses(p *ccanalysis.Pass) *uses {
	u := &uses{
		src: p.Src, tokens: p.Tokens(),
		code: map[string][]int{}, macros: map[string]bool{}, undef: map[string]int{},
	}

	for _, t := range u.tokens {
		if t.Kind == ccsyntax.TokenIdent && !t.Directive {
			u.add(t)
		}
	}

	for _, d := range ccsyntax.Directives(u.tokens, p.Src) {
		for i, t := range d.Args {
			switch {
			case t.Kind != ccsyntax.TokenIdent:
			case d.Name == "undef":
				u.undef[t.Text(p.Src)] = t.Pos.Offset
			case d.Name != "define":
				u.add(t)
			case i > 0:
				u.macros[t.Text(p.Src)] = true
			}
		}
	}

	return u
}

func (u *uses) add(t ccsyntax.Token) {
	name := t.Text(u.src)
	u.code[name] = append(u.code[name], t.Pos.Offset)
}

// used reports whether the file uses the macro.
func (u *uses) used(name string) bool { return u.macros[name] || len(u.code[name]) > 0 }

// needs reports whether item i uses something that is declared from item first on and stays below
// its section.
func (u *uses) needs(items []item, fixed []bool, first, i int) bool {
	it := items[i]
	if it.isDirective() {
		return false
	}

	names := map[string]bool{}

	from := sort.Search(len(u.tokens), func(k int) bool { return u.tokens[k].Pos.Offset >= it.start })
	for _, t := range u.tokens[from:] {
		if t.Pos.Offset >= it.end {
			break
		}

		if t.Kind == ccsyntax.TokenIdent {
			names[t.Text(u.src)] = true
		}
	}

	delete(names, it.name) // a prototype after its function

	for k := first; k < i; k++ {
		if (items[k].rank > it.rank || fixed[k]) && names[items[k].name] {
			return true
		}
	}

	return false
}

// neededBefore reports whether something up to item last, which stays above the section of
// item i, uses item i.
func (u *uses) neededBefore(items []item, i, last int) bool {
	it := items[i]

	for _, offset := range u.code[it.name] {
		if offset < it.end || offset >= items[last].end {
			continue
		}

		// The item around the use. Without one it is something that has no section.
		k := sort.Search(len(items), func(k int) bool { return items[k].end > offset })
		if items[k].start > offset || items[k].rank < it.rank {
			return true
		}
	}

	return false
}

// hasParamsMacro finds "int f PROTO((int a));", which may look like a variable to the parser.
func (u *uses) hasParamsMacro(name ccsyntax.Node) bool {
	end := name.End().Offset

	i := sort.Search(len(u.tokens), func(k int) bool { return u.tokens[k].Pos.Offset >= end })
	if i+2 >= len(u.tokens) {
		return false
	}

	return u.tokens[i].Kind == ccsyntax.TokenIdent && u.tokens[i+1].Is(u.src, "(") && u.tokens[i+2].Is(u.src, "(")
}
