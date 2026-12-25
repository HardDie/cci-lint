package macrostyle

import (
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

func checkConstants(p *ccanalysis.Pass, macros []macro, directives []ccsyntax.Directive) {
	needed, firstInclude := map[string]bool{}, 0

	for _, d := range directives {
		if d.Name == "include" && firstInclude == 0 {
			firstInclude = d.Hash.Pos.Offset
		}

		if d.Name != "define" {
			for _, t := range d.Args {
				needed[t.Text(p.Src)] = true
			}
		}
	}

	constants, texts := map[string]bool{}, map[string]bool{}

	for _, m := range macros {
		if r, ok := readReplacement(p, m); ok && m.params == nil && r.isConstant(0, len(r.toks)) {
			constants[m.name.Text(p.Src)] = true

			if r.isString(0) {
				texts[m.name.Text(p.Src)] = true
			}
		}
	}

	findJoined(p, texts, needed)

	for _, m := range macros {
		name := m.name.Text(p.Src)
		if constants[name] && !needed[name] && m.name.Pos.Offset > firstInclude && !strings.HasPrefix(name, "_") {
			constants[name] = false // once is enough for definitions in several #if branches
			p.Reportf(m.name.Pos, "macro '%s' is a constant, use an enum or const", name)
		}
	}
}

// findJoined adds the names of strings that stand next to another string.
func findJoined(p *ccanalysis.Pass, texts, needed map[string]bool) {
	var prev ccsyntax.Token

	isText := func(t ccsyntax.Token) bool { return t.Kind == ccsyntax.TokenString || texts[t.Text(p.Src)] }

	for i, t := range p.Tokens() {
		if t.IsComment() {
			continue
		}

		// The name in its own #define is not a use.
		defined := i > 0 && prev.Is(p.Src, "define") && t.Directive

		if !defined && isText(t) && isText(prev) {
			needed[t.Text(p.Src)], needed[prev.Text(p.Src)] = true, true
		}

		if prev = t; defined {
			prev = ccsyntax.Token{}
		}
	}
}

// isConstant reports whether the tokens from start to end are one literal, with a sign, a cast and
// parentheses around it.
func (r *replacement) isConstant(start, end int) bool {
	for start < end {
		switch {
		case r.is(start, "(") && r.after(start) == end:
			start, end = start+1, end-1
		case r.isCast(start) && r.isTypeName(start+1, r.after(start)-1):
			start = r.after(start)
		case r.is(start, "-"), r.is(start, "+"), r.is(start, "~"):
			start++
		case r.isString(start):
			for start < end && r.isString(start) {
				start++
			}

			return start == end
		default:
			return r.isLiteral(start) && start+1 == end
		}
	}

	return false
}
