package headerguard

import (
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// file is a header as a list of what is at its top level.
type file struct {
	src   []byte
	items []item
	// once means that there is a #pragma once.
	once bool
	// code has the tokens that are not in directives.
	code []ccsyntax.Token
	// params are the macros that the header checks and undefines but never defines.
	params bool
	// checked counts the names in #if, #ifdef and the like.
	checked map[string]int
	// undef means that there is an #undef at the top level.
	undef bool
}

// item is a directive, a run of code or a whole #if ... #endif at the top level.
type item struct {
	pos ccsyntax.Position
	// size is the number of tokens, without comments.
	size int
	// harmless is what may stand outside of a guard: #pragma, #error, and an #if around them.
	harmless bool
	// guard is set if the item may be an include guard.
	guard *guard
}

type guard struct {
	pos  ccsyntax.Position
	name string
	item int
	// defined means that the name is defined somewhere inside.
	defined bool
	// value means that the name is defined as something.
	value bool
	// wrong is the other name that the first #define inside has.
	wrong *ccsyntax.Token
	// first is set until the first token inside.
	first bool
}

func parse(src []byte, tokens []ccsyntax.Token) *file {
	f := &file{src: src, checked: map[string]int{}}
	directives := ccsyntax.Directives(tokens, src)

	var (
		depth    int
		inCode   bool
		defined  = map[string]bool{}
		undefs   []string
		nextHash int
	)

	add := func(it item) { f.items = append(f.items, it) }

	for _, t := range tokens {
		if t.IsComment() {
			continue
		}

		if !t.Directive {
			f.code = append(f.code, t)

			if depth == 0 && !inCode {
				add(item{pos: t.Pos})
			}

			inCode = true
			last := &f.items[len(f.items)-1]
			last.size++
			last.harmless = false

			if last.guard != nil {
				last.guard.first = false
			}

			continue
		}

		if nextHash == len(directives) || t.Pos.Offset != directives[nextHash].Hash.Pos.Offset {
			continue
		}

		d := directives[nextHash]
		nextHash++
		inCode = false

		switch d.Name {
		case "if", "ifdef", "ifndef":
			if depth == 0 {
				add(item{pos: t.Pos, harmless: true, guard: f.condition(d, len(f.items))})
			}

			depth++
		case "endif":
			if depth > 0 {
				depth--
			}

			continue
		case "pragma", "error", "warning":
			if d.Name == "pragma" && len(d.Args) == 1 && d.Args[0].Is(src, "once") {
				f.once = true
			}

			if depth == 0 {
				add(item{pos: t.Pos, harmless: true})
			}

			continue
		default:
			if depth == 0 {
				add(item{pos: t.Pos})
			}

			if d.Name != "else" && d.Name != "elif" {
				f.items[len(f.items)-1].harmless = false
			}
		}

		if strings.HasPrefix(d.Name, "if") || strings.HasPrefix(d.Name, "elif") {
			for _, a := range d.Args {
				if a.Kind == ccsyntax.TokenIdent {
					f.checked[a.Text(src)]++
				}
			}
		}

		if len(d.Args) > 0 {
			switch name := d.Args[0].Text(src); d.Name {
			case "define":
				defined[name] = true
				f.define(d, depth)
			case "undef":
				undefs = append(undefs, name)
				f.undef = f.undef || depth == 0
			}
		}

		last := &f.items[len(f.items)-1]
		last.size += len(d.Args) + 1

		if last.guard != nil && last.guard.pos != t.Pos {
			last.guard.first = false
		}
	}

	for _, name := range undefs {
		if f.checked[name] > 0 && !defined[name] {
			f.params = true
		}
	}

	return f
}

// condition returns the guard that d may open: #ifndef X, #if !defined(X) or #if !defined X.
func (f *file) condition(d ccsyntax.Directive, item int) *guard {
	args := d.Args

	if d.Name == "if" {
		if len(args) < 3 || !args[0].Is(f.src, "!") || !args[1].Is(f.src, "defined") {
			return nil
		}

		args = args[2:]
		if len(args) == 3 && args[0].Is(f.src, "(") && args[2].Is(f.src, ")") {
			args = args[1:2]
		}
	}

	if d.Name == "ifdef" || len(args) != 1 || args[0].Kind != ccsyntax.TokenIdent {
		return nil
	}

	return &guard{pos: d.Hash.Pos, name: args[0].Text(f.src), item: item, first: true}
}

// define looks at a #define inside of the last item.
func (f *file) define(d ccsyntax.Directive, depth int) {
	g := f.items[len(f.items)-1].guard
	if g == nil || depth != 1 {
		return
	}

	switch {
	case d.Args[0].Is(f.src, g.name):
		g.defined = true
		g.value = len(d.Args) > 1
	case g.first && len(d.Args) == 1:
		g.wrong = &d.Args[0]
	}
}

// findGuard returns the item that is meant as the include guard, or nil. "#ifndef X" is also used
// for defaults of macros and for platforms, so it must have the name of the file or most of the code.
func (f *file) findGuard(stem string) *guard {
	total := 0
	for _, it := range f.items {
		total += it.size
	}

	like := func(name string) bool { return isGuardName(name, stem) }

	for _, it := range f.items {
		g := it.guard
		if g == nil {
			continue
		}

		most := it.size > total/2

		switch {
		case g.defined && (most || like(g.name)):
			g.wrong = nil
			return g
		case g.defined || !most:
		case g.wrong != nil && (like(g.name) || like(g.wrong.Text(f.src)) || similar(g.name, g.wrong.Text(f.src))):
			return g
		case g.wrong == nil && like(g.name):
			return g
		}
	}

	return nil
}

var guardSuffix = regexp.MustCompile(`^(H|HH|HPP|HXX|INC|INCLUDE|INCLUDED|GUARD|ONCE)*$`)

// isGuardName reports whether name is made of the name of the file: "PROJECT_FOO_H" for foo.h,
// but not "FOO_SIZE".
func isGuardName(name, stem string) bool {
	name = normalize(name)
	i := strings.LastIndex(name, stem)

	return stem != "" && i >= 0 && guardSuffix.MatchString(name[i+len(stem):])
}

// similar reports whether the names look like one name with a typo.
func similar(a, b string) bool {
	const longest = 100

	a, b = normalize(a), normalize(b)
	if len(a) < 6 || len(a) > longest || len(b) > longest {
		return a == b
	}

	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}

	for i := range len(a) {
		diagonal := row[0]
		row[0] = i + 1

		for j := range len(b) {
			cost := diagonal
			if a[i] != b[j] {
				cost++
			}

			diagonal = row[j+1]
			row[j+1] = min(cost, row[j]+1, diagonal+1)
		}
	}

	return row[len(b)] <= 2
}

// checkOutside reports the first code before the guard and the first code after it.
func (f *file) checkOutside(p *ccanalysis.Pass, g *guard) {
	// Such headers do something else when included again, like assert.h, on purpose.
	if f.undef || f.checked[g.name] > 1 {
		return
	}

	where, reported := "before", false

	for i, it := range f.items {
		switch {
		case i == g.item:
			where, reported = "after", false
		case !it.harmless && !reported:
			p.Reportf(it.pos, "code %s the include guard '%s'", where, g.name)

			reported = true
		}
	}
}

// isRepeated reports whether the header looks made for being included several times: it takes
// macros as parameters and undefines them, or it is only a list of data or macro calls.
func (f *file) isRepeated() bool { return f.params || len(f.code) > 0 && f.isData() }

// isData reports whether all code is rows such as "X(a, b)", "{1, 2}," and "NAME,". Any other
// name, as in "int a;", makes it a header with declarations.
func (f *file) isData() bool {
	depth := 0

	for i, t := range f.code {
		text := t.Text(f.src)

		next := ""
		if i+1 < len(f.code) {
			next = f.code[i+1].Text(f.src)
		}

		switch text {
		case "(", "{", "[":
			// "MACRO(x) { ... }" is a function.
			if depth == 0 && i > 0 && text == "{" && !f.code[i-1].Is(f.src, ",") && !f.code[i-1].Is(f.src, "}") {
				return false
			}

			depth++

			continue
		case ")", "}", "]":
			depth--
			continue
		}

		if depth == 0 && t.Kind == ccsyntax.TokenIdent && next != "(" && next != "," && next != "" && next != "=" {
			return false
		}

		if text == ";" && depth > 0 {
			return false
		}
	}

	return true
}
