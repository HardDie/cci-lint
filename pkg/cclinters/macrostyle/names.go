package macrostyle

import (
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// standardNames are variables and namespaces of the standard library, and words of the language that
// can stand for a value.
var standardNames = set("stdin", "stdout", "stderr", "errno", "environ", "optarg", "optind", "opterr", "optopt",
	"std", "cin", "cout", "cerr", "clog", "endl", "true", "false", "nullptr", "nil", "this", "defined", "static_cast", "reinterpret_cast", "const_cast", "dynamic_cast")

// variable matches names that variables have: Names and NAMES are mostly types and constants.
var variable = regexp.MustCompile(`^_*[a-z]`)

// checkNames looks for variables of the caller: names that a replacement uses and nobody declares.
func checkNames(p *ccanalysis.Pass, macros []macro, directives []ccsyntax.Directive) {
	known, functionLike := knownNames(p, macros, directives)

	for _, m := range macros {
		if r, ok := readReplacement(p, m); ok && !r.isAlias() {
			for _, i := range r.unknownNames(known, functionLike) {
				p.Reportf(r.toks[i].Pos, "macro '%s' uses '%s', which is neither a parameter nor known in this file",
					m.name.Text(p.Src), r.text(i))
			}
		}
	}
}

// knownNames returns the names that the file has outside of functions, and those of its macros with parameters.
func knownNames(p *ccanalysis.Pass, macros []macro, directives []ccsyntax.Directive) (known, functionLike map[string]bool) {
	known, functionLike = fileNames(p), map[string]bool{}

	for _, m := range macros {
		if m.params != nil {
			functionLike[m.name.Text(p.Src)] = true
		}
	}

	for _, d := range directives {
		args := d.Args
		if d.Name == "define" && len(args) > 0 {
			args = args[:1]
		}

		for _, t := range args {
			known[t.Text(p.Src)] = true
		}
	}

	return known, functionLike
}

// fileNames returns all names outside of the bodies and the parameters of functions.
func fileNames(p *ccanalysis.Pass) map[string]bool {
	var (
		toks  []ccsyntax.Token
		open  []int // of parentheses
		group int   // the start of the last closed parentheses
		body  int   // the depth of braces in a function
	)

	for _, t := range p.Tokens() {
		if t.Directive || t.IsComment() {
			continue
		}

		text := t.Text(p.Src)

		if body > 0 {
			switch text {
			case "{":
				body++
			case "}":
				body--
			}

			continue
		}

		switch text {
		case "(":
			open = append(open, len(toks))
		case ")":
			if len(open) > 0 {
				group, open = open[len(open)-1], open[:len(open)-1]
			}
		case "{":
			if len(toks) > 0 {
				switch toks[len(toks)-1].Text(p.Src) {
				case ")", "const", "noexcept", "override":
					toks, body, open = toks[:group], 1, nil
					continue
				}
			}
		}

		toks = append(toks, t)
	}

	known := map[string]bool{}

	for _, t := range toks {
		if t.Kind == ccsyntax.TokenIdent {
			known[t.Text(p.Src)] = true
		}
	}

	return known
}

// isAlias reports whether the macro only gives another name to something: a name, or a path to a member.
func (r *replacement) isAlias() bool {
	for i := range r.toks {
		if r.isIdent(i) == (i%2 != 0) || i%2 != 0 && !r.is(i, ".") && !r.is(i, "->") && !r.is(i, "::") {
			return false
		}
	}

	return len(r.toks)%2 != 0
}

// unknownNames returns the index of the first use of each variable that nobody declares.
func (r *replacement) unknownNames(known, functionLike map[string]bool) []int {
	var res []int

	seen := r.declared()

	for i := 0; i < len(r.toks); i++ {
		name := r.text(i)

		if unevaluated[name] && r.is(i+1, "(") {
			i = r.after(i+1) - 1
			continue
		}

		if !r.isIdent(i) || seen[name] || known[name] || r.params[name] || !r.isVariable(i, functionLike) {
			continue
		}

		seen[name] = true

		res = append(res, i)
	}

	return res
}

// isVariable reports whether the name at i can only be a variable.
func (r *replacement) isVariable(i int, functionLike map[string]bool) bool {
	name := r.text(i)
	if standardNames[name] || notValue[name] || beforeValue[name] || strings.HasPrefix(name, "__") ||
		strings.HasSuffix(name, "_t") || !variable.MatchString(name) {
		return false
	}

	// The lexer knows "::" only in C++, and a header may be read as C.
	if r.is(i-1, ":") && r.is(i-2, ":") || r.is(i+1, ":") && r.is(i+2, ":") {
		return false
	}

	switch r.text(i - 1) {
	case ".", "->", "::", "#", "##", "goto":
		return false
	}

	switch r.text(i + 1) {
	case "(", "::", "##", "{":
		return false
	case ":":
		// A label, unless it is the middle of a condition.
		if prev := r.text(i - 1); prev == "" || prev == ";" || prev == "{" || prev == "}" || prev == ":" || prev == ")" {
			return false
		}
	}

	// LIST(name): the argument of a macro may be a type or a part of a name.
	o := r.outer[i]
	if r.is(o, "(") && r.isIdent(o-1) && (o == i-1 || r.is(i-1, ",")) && (r.is(i+1, ",") || r.is(i+1, ")")) {
		if callee := r.text(o - 1); r.params[callee] || functionLike[callee] || !lower.MatchString(callee) {
			return false
		}
	}

	return !r.isType(i)
}

// declared returns the names that the replacement declares.
func (r *replacement) declared() map[string]bool {
	res := map[string]bool{}

	for i := range r.toks {
		if !r.isIdent(i) || !r.isDeclared(i) {
			continue
		}

		res[r.text(i)] = true

		// int a = 1, *b;
		for next := i + 1; next < len(r.toks) && !r.is(next, ";") && r.outer[next] == r.outer[i]; next = r.after(next) {
			if r.is(next, ",") {
				res[r.text(r.afterStars(next+1))] = true
			}
		}
	}

	return res
}
