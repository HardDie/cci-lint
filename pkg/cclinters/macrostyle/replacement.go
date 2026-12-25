package macrostyle

import (
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// replacement answers what the tokens of a replacement stand for.
type replacement struct {
	*parser

	cpp bool
	// opener is the index of the opening bracket, by the index of the closing one.
	opener map[int]int
	// outer is the index of the bracket that is around a token, or -1.
	outer []int
}

// readReplacement returns false if it is not C, or if it is a part of something.
func readReplacement(p *ccanalysis.Pass, m macro) (*replacement, bool) {
	// The lexer keeps the break of the line in a name that has no space before it.
	toks := slices.Clone(m.body)
	for i, t := range toks {
		toks[i].End -= len(t.Text(p.Src)) - len(strings.TrimRight(t.Text(p.Src), "\\\r\n"))
	}

	r := &replacement{
		parser: &parser{src: p.Src, params: m.params, toks: toks, end: len(toks)},
		cpp:    p.Lang == ccsyntax.CPP, opener: map[int]int{},
	}

	if !r.match() || r.hasBareAssembly() {
		return nil, false
	}

	for open, end := range r.partner {
		r.opener[end] = open
	}

	outer := -1

	for i, t := range r.toks {
		if t.Kind == ccsyntax.TokenOther {
			return nil, false
		}

		if open, ok := r.opener[i]; ok {
			outer = r.outer[open]
		}

		r.outer = append(r.outer, outer)

		if _, ok := r.partner[i]; ok {
			outer = i
		}
	}

	return r, true
}

func set(words ...string) map[string]bool {
	res := map[string]bool{}
	for _, w := range words {
		res[w] = true
	}

	return res
}

var (
	binary = set("+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>", "<", ">", "<=", ">=", "==", "!=", "&&", "||",
		"<=>", ".*", "->*")
	unary = set("+", "-", "*", "&", "!", "~", "++", "--")
	// beforeValue are words that a value or a statement follows, while other words are types or names there.
	beforeValue = set("return", "case", "else", "do", "throw", "delete", "sizeof", "co_return", "co_yield", "co_await",
		"and", "or", "not", "xor", "bitand", "bitor", "compl")
	beforeType = set("struct", "union", "enum", "class", "typename", "new", "const", "volatile", "static", "extern",
		"register", "inline", "typedef", "constexpr")
	// unevaluated are words with parentheses where the code is not run, or is not C.
	unevaluated = set("sizeof", "typeof", "__typeof__", "__typeof", "typeof_unqual", "decltype", "alignof", "_Alignof",
		"__alignof__", "__alignof", "_Alignas", "alignas", "offsetof", "__builtin_offsetof", "__builtin_constant_p",
		"__builtin_types_compatible_p", "__attribute__", "__attribute", "__declspec", "typeid", "noexcept",
		"asm", "__asm__", "__asm", "_asm")
)

func (r *replacement) isLiteral(i int) bool {
	return i >= 0 && i < len(r.toks) &&
		(r.toks[i].Kind == ccsyntax.TokenNumber || r.toks[i].Kind == ccsyntax.TokenChar || r.isString(i))
}

func (r *replacement) isString(i int) bool {
	return i >= 0 && i < len(r.toks) && r.toks[i].Kind == ccsyntax.TokenString
}

func (r *replacement) isStar(i int) bool { return r.is(i, "*") || r.is(i, "&") || r.is(i, "&&") }

// afterStars returns the index of the first token from i on that is not a star.
func (r *replacement) afterStars(i int) int {
	for r.isStar(i) {
		i++
	}

	return i
}

// isWord reports whether there is a name of a type, a variable or the like at i.
func (r *replacement) isWord(i int) bool { return r.isIdent(i) && !beforeValue[r.text(i)] }

// isCast reports whether the parentheses that open at i can be a cast of what follows them.
func (r *replacement) isCast(i int) bool {
	return r.is(i, "(") && r.after(i) > i+2 && !r.isWord(i-1) && !r.is(i-1, "sizeof") && !r.is(i-1, ")") && !r.is(i-1, "]") && !r.is(i-1, ">")
}

// isPointer tells the name in "type *name" from a factor.
func (r *replacement) isPointer(i int) bool {
	last := i - 1
	for r.isStar(last) {
		last--
	}

	if last == i-1 || !r.isIdent(i) {
		return false
	}

	// void (*name)(int)
	if o := r.outer[i]; last >= 0 && o == last && r.is(i+1, ")") && (r.is(i+2, "(") || r.isIdent(i+2)) &&
		(r.isWord(o-1) || r.isStar(o-1)) {
		return true
	}

	if !r.isWord(last) {
		return r.is(last, "}") || r.cpp && r.is(last, ">")
	}

	start := last
	for r.isWord(start-1) || r.is(start-1, "::") {
		start--
	}

	if start < last && !r.is(last-1, "::") || typeWord.MatchString(r.text(last)) {
		return true
	}

	if start > 0 {
		switch r.text(start - 1) {
		case ";", "{", "}", "(", ",", ":":
		default:
			return false
		}
	}

	// if (a * b), but void f(a *b)
	if o := r.outer[i]; o >= 0 && !r.is(o, "{") {
		switch word := r.text(o - 1); {
		case !r.isWord(o-1) && word != ")", word == "if", word == "while", word == "switch":
			return false
		}

		// void class::f(a * b)
		name := o - 1
		for r.is(name-1, "::") || r.is(name-1, "##") {
			name -= 2
		}

		if r.isWord(name - 1) {
			return true
		}
	}

	switch {
	case !r.params[r.text(i)] && !lower.MatchString(r.text(i)):
		return false // WIDTH *HEIGHT
	case last < i-2, r.is(i+1, ";"), r.is(i+1, "="):
		return true
	}

	// Only the white space is left to tell "type *name" from "a * b" and "a*b".
	before := r.toks[last].End < r.toks[last+1].Pos.Offset
	after := r.toks[i-1].End < r.toks[i].Pos.Offset

	return before != after
}

// isDeclared reports whether the name at i is declared there.
func (r *replacement) isDeclared(i int) bool { return r.isWord(i-1) || r.isPointer(i) }

// isType reports whether the name at i is a type there. It may also be a macro next to a name.
func (r *replacement) isType(i int) bool {
	if beforeType[r.text(i-1)] || r.isIdent(i+1) && !beforeValue[r.text(i+1)] {
		return true
	}

	if next := r.afterStars(i + 1); next > i+1 {
		switch r.text(next) {
		case ")", ">", ",", "":
			return true
		}

		return r.isIdent(next) && r.isPointer(next)
	}

	if r.is(i-1, "(") && r.is(i+1, ")") && r.isCast(i-1) {
		return r.isIdent(i+2) && !beforeValue[r.text(i+2)] || r.isLiteral(i+2) ||
			r.is(i+2, "(") || r.is(i+2, "{") || r.is(i+2, "~") || r.is(i+2, "!")
	}

	// A template, also in a header that is read as C.
	return r.is(i-1, "<") && r.is(i+1, ">") || r.is(i+1, "<") && r.isWord(i+2) && (r.is(i+3, ">") || r.cpp && r.is(i+3, ",")) ||
		r.cpp && (r.is(i-1, "<") && r.is(i+1, ",") || r.is(i-1, ",") && r.is(i+1, ">"))
}
