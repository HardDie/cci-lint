package macrostyle

import (
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// checkArguments looks at the uses of the macros that this file defines, in code and in other macros.
func checkArguments(p *ccanalysis.Pass, macros []macro) {
	c := &argumentChecker{pass: p, macros: map[string][]macroUse{}}

	for _, m := range macros {
		if m.params != nil {
			name := m.name.Text(p.Src)
			c.macros[name] = append(c.macros[name], macroUse{macro: m, evaluated: evaluations(p, m)})
		}
	}

	if len(c.macros) == 0 {
		return
	}

	var code []ccsyntax.Token

	for _, t := range p.Tokens() {
		if !t.Directive && !t.IsComment() {
			code = append(code, t)
		}
	}

	c.check(code)

	for _, m := range macros {
		c.check(m.body)
	}
}

// macroUse is a macro with the number of times that each parameter is evaluated: 0, 1 or 2 for more.
// A parameter that is not there has no known number.
type macroUse struct {
	macro

	evaluated map[string]int
}

func evaluations(p *ccanalysis.Pass, m macro) map[string]int {
	r, ok := readReplacement(p, m)
	if !ok {
		return nil
	}

	res := map[string]int{}
	for _, name := range m.order {
		res[name] = 0
	}

	loop := false

	for i := 0; i < len(r.toks); i++ {
		word := r.text(i)

		switch {
		case unevaluated[word]:
			if r.is(i+1, "(") {
				i = r.after(i+1) - 1
			} else {
				i++
			}
		case word == "for" && r.is(i+1, "("):
			// What is before the first semicolon runs once.
			end := r.after(i + 1)
			for i++; i < end && !r.is(i, ";"); i++ {
				r.count(res, i, false)
			}

			loop = true
		case word == "while" && (!r.is(i+2, "0") || !r.is(i+3, ")")) && !r.is(i+2, "false"):
			loop = true
		default:
			r.count(res, i, loop)
		}
	}

	return res
}

func (r *replacement) count(res map[string]int, i int, loop bool) {
	name := r.text(i)

	n, ok := res[name]
	if !ok || r.is(i-1, "#") {
		return
	}

	// An argument that is code, a type or a part of a name is not for the linter to judge.
	statement := (i == 0 || r.is(i-1, ";") || r.is(i-1, "{") || r.is(i-1, "}") || r.is(i-1, ")") && !r.isCast(r.opener[i-1])) &&
		(i+1 == len(r.toks) && i > 0 || r.is(i+1, ";") || r.is(i+1, "}"))
	if statement || r.is(i-1, "##") || r.is(i+1, "##") || r.isType(i) || r.isDeclared(i) {
		delete(res, name)
		return
	}

	if loop {
		n++
	}

	res[name] = min(n+1, 2)
}

type argumentChecker struct {
	pass   *ccanalysis.Pass
	macros map[string][]macroUse
}

func (c *argumentChecker) check(toks []ccsyntax.Token) {
	for i, t := range toks {
		if t.Kind != ccsyntax.TokenIdent || i+1 >= len(toks) || !toks[i+1].Is(c.pass.Src, "(") {
			continue
		}

		if uses := c.macros[t.Text(c.pass.Src)]; uses != nil {
			c.checkUse(uses, t.Text(c.pass.Src), c.split(toks[i+2:]))
		}
	}
}

// split returns the arguments, up to the closing parenthesis.
func (c *argumentChecker) split(toks []ccsyntax.Token) [][]ccsyntax.Token {
	var args [][]ccsyntax.Token

	depth, start := 0, 0

	for i, t := range toks {
		switch t.Text(c.pass.Src) {
		case "(":
			depth++
		case ")":
			if depth == 0 {
				return append(args, toks[start:i])
			}

			depth--
		case ",":
			if depth == 0 {
				args = append(args, toks[start:i])
				start = i + 1
			}
		}
	}

	return nil
}

func (c *argumentChecker) checkUse(uses []macroUse, name string, args [][]ccsyntax.Token) {
	for i, arg := range args {
		// One of several definitions is enough: each is for some build.
		lost, repeated := false, false

		for _, m := range uses {
			if len(args) < len(m.order) || len(args) > len(m.order) && !m.variadic {
				continue
			}

			if n, ok := m.evaluated[m.order[min(i, len(m.order)-1)]]; ok {
				lost, repeated = lost || n == 0, repeated || n > 1
			}
		}

		if !lost && !repeated {
			continue
		}

		switch changes, calls := c.effects(arg); {
		case changes:
			c.pass.Reportf(arg[0].Pos, "argument of macro '%s' has a side effect: '%s'", name, c.text(arg))
		case calls && repeated:
			c.pass.Reportf(arg[0].Pos, "argument of macro '%s' has a call that runs more than once: '%s'", name, c.text(arg))
		}
	}
}

// effects looks for ++, -- and assignments, and for calls of anything but macros of this file.
func (c *argumentChecker) effects(arg []ccsyntax.Token) (changes, calls bool) {
	src := c.pass.Src

	for i := 0; i < len(arg); i++ {
		word := arg[i].Text(src)

		switch {
		case word == "{":
			// Initializers have "=" as well, and the body of a lambda may never run.
			return false, false
		case unevaluated[word]:
			for depth := 0; i+1 < len(arg); i++ {
				if arg[i+1].Is(src, "(") {
					depth++
				} else if arg[i+1].Is(src, ")") {
					depth--
				}

				if depth == 0 {
					break
				}
			}
		case word == "++", word == "--", isAssignment(word):
			changes = true
		case arg[i].Kind == ccsyntax.TokenIdent && i+1 < len(arg) && arg[i+1].Is(src, "("):
			calls = calls || !notValue[word] && !beforeValue[word] && c.macros[word] == nil && lower.MatchString(word)
		}
	}

	return changes, calls
}

// text returns the argument on one line, shortened.
func (c *argumentChecker) text(arg []ccsyntax.Token) string {
	const longest = 40

	s := string(c.pass.Src[arg[0].Pos.Offset:arg[len(arg)-1].End])
	s = strings.Join(strings.Fields(strings.NewReplacer("\\\n", " ", "\\\r\n", " ").Replace(s)), " ")

	if runes := []rune(s); len(runes) > longest {
		return string(runes[:longest]) + "..."
	}

	return s
}
