package macrostyle

import (
	"regexp"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// onlyMacro are words that mean something else in a function than at the place of the call.
var onlyMacro = set("return", "goto", "break", "continue", "case", "default", "co_return", "co_yield", "co_await",
	"__FILE__", "__LINE__", "__COUNTER__", "__func__", "__FUNCTION__", "__PRETTY_FUNCTION__", "__VA_ARGS__", "__VA_OPT__",
	"_Generic", "_Pragma", "__pragma", "va_start", "va_arg", "va_end", "va_copy",
	"setjmp", "sigsetjmp", "__builtin_choose_expr", "__builtin_return_address", "__builtin_frame_address", "defined")

// checkFunctions reports macros that a function could replace. All definitions of a name must allow it: a macro
// that is empty in another build does not even evaluate its arguments there. A name that this file does not know
// may be a local variable of the caller, so the macro is left to "unknown-names".
func checkFunctions(p *ccanalysis.Pass, macros []macro, directives []ccsyntax.Directive, ignore []*regexp.Regexp) {
	needed := constantUses(p, directives)
	possible := map[string]bool{}
	replacements := map[string][]*replacement{}
	known, functionLike := knownNames(p, macros, directives)

	for _, m := range macros {
		if m.params == nil {
			// The same name without parameters is something else.
			possible[m.name.Text(p.Src)] = false
			continue
		}

		name := m.name.Text(p.Src)
		r, ok := readReplacement(p, m)
		ok = ok && !needed[name] && r.isFunction(m) && len(r.unknownNames(known, functionLike)) == 0

		if before, seen := possible[name]; seen {
			ok = ok && before
		}

		possible[name] = ok

		if ok {
			replacements[name] = append(replacements[name], r)
		}
	}

	// A macro that uses one that must stay a macro has to stay one too.
	for changed := true; changed; {
		changed = false

		for name, list := range replacements {
			if possible[name] && slices.ContainsFunc(list, func(r *replacement) bool { return r.usesMacro(possible) }) {
				possible[name], changed = false, true
			}
		}
	}

	for _, m := range macros {
		name := m.name.Text(p.Src)
		if !possible[name] || m.params == nil {
			continue
		}

		possible[name] = false // once is enough for definitions in several #if branches

		if !slices.ContainsFunc(ignore, func(re *regexp.Regexp) bool { return re.MatchString(name) }) {
			kind := "a static inline"
			if p.Lang == ccsyntax.CPP {
				kind = "an inline"
			}

			p.Reportf(m.name.Pos, "macro '%s' could be %s function", name, kind)
		}
	}
}

// constantUses returns the names that stand where a call of a function can't: outside of functions, in #if,
// after case and in the size of an array.
func constantUses(p *ccanalysis.Pass, directives []ccsyntax.Directive) map[string]bool {
	names := fileNames(p)

	for _, d := range directives {
		if d.Name != "define" && d.Name != "undef" {
			for _, t := range d.Args {
				names[t.Text(p.Src)] = true
			}
		}
	}

	constant, depth := false, 0

	for _, t := range p.Tokens() {
		if t.Directive || t.IsComment() {
			continue
		}

		switch text := t.Text(p.Src); text {
		case "case":
			constant = true
		case ":", ";", "{":
			constant = false
		case "[":
			depth++
		case "]":
			depth = max(depth-1, 0)
		default:
			if constant || depth > 0 {
				names[text] = true
			}
		}
	}

	return names
}

func (r *replacement) usesMacro(possible map[string]bool) bool {
	for i := range r.toks {
		// A macro without parameters may be a constant, which is fine.
		if ok, known := possible[r.text(i)]; known && !ok && r.is(i+1, "(") && r.isIdent(i) {
			return true
		}
	}

	return false
}

// isFunction reports whether the replacement can be the body of a function with the same parameters.
func (r *replacement) isFunction(m macro) bool {
	if m.variadic || len(r.toks) == 0 || !r.isWhole() {
		return false
	}

	used, call := false, false

	for i := 0; i < len(r.toks); i++ {
		word := r.text(i)

		switch {
		case onlyMacro[word], strings.Contains(word, "alloca"), word == "#", word == "##", word == "#@":
			return false
		case word == "sizeof" && r.is(i+1, "("):
			// The size of an argument is another one in a function, if that is an array.
			end := r.after(i + 1)
			for j := i + 2; j < end; j++ {
				if r.params[r.text(j)] {
					return false
				}
			}

			i = end - 1
		case word == "sizeof", unevaluated[word]:
			return false
		case r.isIdent(i) && r.params[word]:
			if !r.isValue(i) {
				return false
			}

			used = true
		case r.isIdent(i) && r.is(i+1, "("):
			call = true
		}
	}

	// A macro that ignores its arguments turns something off.
	return (used || len(m.order) == 0 && call) && !r.isWrapper()
}

// isWhole reports whether the replacement is one expression, or statements with all that belongs to them.
func (r *replacement) isWhole() bool {
	first, last := r.text(0), len(r.toks)-1

	switch first {
	case "{":
		// Without a statement it is an initializer.
		return r.after(0) == last+1 && slices.ContainsFunc(r.toks, func(t ccsyntax.Token) bool { return t.Is(r.src, ";") })
	case "do":
		return true
	case "if", "for", "while", "switch":
		return r.is(last, ";") || r.is(last, "}") // else it is the head of a statement
	case "else", "typedef", "template", "using", "namespace", "try", "catch", "throw", "[", "@", ".", ",", "=", "->":
		return false
	}

	if beforeType[first] {
		return false
	}

	// A declaration would be for the user of the macro.
	for i := range r.toks {
		if r.outer[i] < 0 && (r.is(i, ",") || r.isIdent(i) && r.isDeclared(i)) {
			return false
		}
	}

	return !r.isOperator(last)
}

func (r *replacement) isOperator(i int) bool {
	return binary[r.text(i)] || isAssignment(r.text(i)) || r.is(i, "!") || r.is(i, "~") || r.is(i, "?") || r.is(i, ":")
}

// isValue reports whether the parameter at i is only read, as the one of a function is. What a pointer points to
// may change.
func (r *replacement) isValue(i int) bool {
	if r.isType(i) || r.isDeclared(i) || r.isString(i-1) || r.isString(i+1) || beforeType[r.text(i-1)] {
		return false
	}

	switch r.text(i - 1) {
	case ".", "->", "::":
		return false // the name of a member
	}

	start, end := i, i+1

	for {
		if r.is(start-1, "(") && r.is(end, ")") && !r.isIdent(start-2) {
			start, end = start-1, end+1
			continue
		}

		// A change of a member is one of the whole, unless there is a pointer in between.
		if r.is(end, ".") && r.isIdent(end+1) {
			end += 2
			continue
		}

		break
	}

	next, prev := r.text(end), r.text(start-1)

	switch {
	case next == "(", next == "{", next == "++", next == "--", isAssignment(next), prev == "++", prev == "--":
		return false
	case prev == "&":
		// The address of the argument, unless it is "a & b". A parameter that is a type is found by itself.
		if r.is(start-2, ")") {
			return !r.isCast(r.opener[start-2]) || r.params[r.text(start-3)]
		}

		return r.isWord(start-2) || r.isLiteral(start-2) || r.is(start-2, "]")
	}

	return !strings.HasPrefix(next, "::")
}

// isWrapper reports whether the replacement is only a parameter, maybe in parentheses or with a cast to void:
// a mark such as "_(text)" or "UNUSED(x)".
func (r *replacement) isWrapper() bool {
	for i := range r.toks {
		if !r.is(i, "(") && !r.is(i, ")") && !r.is(i, "void") && !r.is(i, ";") && !r.params[r.text(i)] {
			return false
		}
	}

	return true
}
