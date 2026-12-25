package ccsyntax

import (
	"bytes"
	"slices"
	"strings"
)

// guessMacros returns a copy of src that is easier to parse, or nil. It works without a list of
// macros: it looks at the statements where the parser had problems for the usual ways to use them.
//
//   - Attributes: "int argc UNUSED", "static NORETURN void f(void)", "void f(void) __must_hold(x) {".
//     They are blanked: a declaration has a type and a name, and no third word.
//   - Loops: "for_each_item (i, list) {". They become "while", so that they count as loops.
//     Other macros with a statement after them, such as "scoped_guard (x) {", are blanked.
//   - Types as arguments: "container_of(p, struct item, node)". They become plain names.
//
// Nothing moves, so positions stay right.
func guessMacros(src []byte, lang Language, tokens []Token, problems []Problem) []byte {
	g := &guesser{src: src, lang: lang, code: codeTokens(tokens)}

	var (
		next  int // problem
		depth int // of braces
	)

	for start := 0; start < len(g.code); {
		end, inner := g.statement(start, depth)

		// What is missing is missed at the end of the token before it.
		found := false
		for next < len(problems) && (end == len(g.code) || before(problems[next], g.code[end].Pos)) {
			found = true
			next++
		}

		// A problem at the start of a statement may come from the one before.
		if end < len(g.code) && next < len(problems) && problems[next].at(g.code[end].Pos) {
			found = true
		}

		if found {
			g.fix(start, end, depth)
		}

		start, depth = end, inner
	}

	return g.out
}

func before(p Problem, pos Position) bool {
	return p.Line < pos.Line || p.Line == pos.Line && p.Column < pos.Column
}

func (p Problem) at(pos Position) bool { return p.Line == pos.Line && p.Column == pos.Column }

type guesser struct {
	src  []byte
	lang Language
	code []Token
	out  []byte
	// parens has for each token how many "(" are open before it; nil until it is needed.
	parens []int
}

func (g *guesser) is(i int, texts ...string) bool {
	return i >= 0 && i < len(g.code) && slices.ContainsFunc(texts, func(s string) bool { return g.code[i].Is(g.src, s) })
}

func (g *guesser) text(i int) string { return g.code[i].Text(g.src) }

func (g *guesser) ident(i int) bool {
	return i >= 0 && i < len(g.code) && g.code[i].Kind == TokenIdent
}

// statement returns the end of the statement at start, past its ";", "{" or "}", and the depth there.
func (g *guesser) statement(start, depth int) (end, inner int) {
	for i := start; i < len(g.code); i++ {
		switch {
		case g.is(i, "{"):
			return i + 1, depth + 1
		case g.is(i, "}"):
			return i + 1, max(depth-1, 0)
		case g.is(i, ";"):
			return i + 1, depth
		}
	}

	return len(g.code), depth
}

// blank removes tokens from first up to end.
func (g *guesser) blank(first, end int) {
	if g.out == nil {
		g.out = slices.Clone(g.src)
	}

	for _, t := range g.code[first:end] {
		blankBytes(g.out[t.Pos.Offset:t.End])
	}
}

func (g *guesser) fix(start, end, depth int) {
	for i := start; i < end; {
		if !g.ident(i) || statementWords[g.text(i)] {
			if g.is(i, "case") {
				g.caseRange(i, end)
			}

			i++

			continue
		}

		// "out: }": a label needs a statement in old C, and so in the grammar.
		// A directive is none either.
		if depth > 0 && i == start && g.is(i+1, ":") && (g.is(i+2, "}") || g.directiveAfter(i+1)) {
			g.blank(i, i+2)

			i += 2

			continue
		}

		if g.is(i, "offsetof", "__builtin_offsetof") && g.is(i+1, "(") {
			i = g.offsetof(i + 1)
			continue
		}

		if depth > 0 && g.callWithStatement(i, start) {
			i++
			continue
		}

		if depth > 0 && g.is(i+1, "(") && !wordsWithTypes[g.text(i)] {
			g.typeArguments(i+1, end)
		}

		i = g.words(i, start, end, depth)
	}
}

// directiveAfter reports whether there is a preprocessor line between the token and the next one.
func (g *guesser) directiveAfter(i int) bool {
	if i+1 >= len(g.code) {
		return false
	}

	for line := range bytes.Lines(g.src[g.code[i].End:g.code[i+1].Pos.Offset]) {
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte("#")) {
			return true
		}
	}

	return false
}

// caseRange turns "case 1 ... 5:" of GNU C into "case 1:".
func (g *guesser) caseRange(i, end int) {
	for dots := i; dots < end && !g.is(dots, ":"); dots++ {
		if !g.is(dots, "...") {
			continue
		}

		for last := dots; last < end; last++ {
			if g.is(last, ":") {
				g.blank(dots, last)
				return
			}
		}
	}
}

// offsetof leaves names of "offsetof(typeof(*p), a.b[1])" as the grammar knows only "offsetof(T, a)".
// It returns the index after the call.
func (g *guesser) offsetof(open int) int {
	args := callArgs(g.src, g.code[open:])
	if len(args) != 5 || len(args[1]) == 0 || len(args[3]) == 0 {
		return open + 1
	}

	first, comma := open+1, open+1+len(args[1])
	last := comma + 1 + len(args[3])

	if g.is(first, "typeof", "__typeof__") {
		g.name(first, comma)
	}

	g.blank(comma+2, last)

	return last
}

// closing returns the index of the bracket that closes the one at i, or -1.
func (g *guesser) closing(i int) int {
	depth := 0

	for ; i < len(g.code); i++ {
		switch {
		case g.is(i, "(", "[", "{"):
			depth++
		case g.is(i, ")", "]", "}"):
			if depth--; depth == 0 {
				return i
			}
		case g.is(i, ";"):
			if depth == 1 {
				return -1
			}
		}
	}

	return -1
}

// callWithStatement handles "name (...)" with a statement and no ";" after it.
func (g *guesser) callWithStatement(i, start int) bool {
	// In C++, "Name() {" in a class is a constructor.
	if g.lang != C || !g.is(i+1, "(") || i > start && !g.is(i-1, ")", "else", "do", ":") {
		return false
	}

	end := g.closing(i + 1)
	if end < 0 || !g.is(end+1, "{") && !g.ident(end+1) {
		return false
	}

	// "__cold" in "foo(x) __cold;" is no statement.
	if g.ident(end+1) && g.is(end+2, ";") && !statementWords[g.text(end+1)] {
		return false
	}

	const while = "while"

	if name := g.code[i]; isLoopName(g.text(i)) && name.End-name.Pos.Offset >= len(while) && end > i+2 {
		g.blank(i, i+1)
		copy(g.out[name.Pos.Offset:], while)
	} else {
		g.blank(i, end+1)
	}

	return true
}

func isLoopName(name string) bool {
	name = strings.ToLower(name)

	return slices.ContainsFunc([]string{"each", "for", "loop", "while", "iter"}, func(s string) bool {
		return strings.Contains(name, s)
	})
}

// typeArguments replaces arguments that are types, such as "struct a *", by names.
func (g *guesser) typeArguments(open, end int) {
	last := g.closing(open)
	if last < 0 || last > end {
		return
	}

	for i := open; i < last; i++ {
		first := i + 1
		if !g.is(i, "(", ",") || !g.ident(first) {
			continue
		}

		if t := g.text(first); !typeWords[t] && !tagWords[t] && t != "const" {
			continue
		}

		// A cast is not in a call.
		if g.is(i, "(") && (!g.ident(i-1) || statementWords[g.text(i-1)] || wordsWithTypes[g.text(i-1)]) {
			continue
		}

		stop := first
		for g.ident(stop) || g.is(stop, "*") {
			stop++
		}

		if !g.is(stop, ",", ")") {
			continue
		}

		g.name(first, stop)
	}
}

// name replaces the tokens from first up to end by one name.
func (g *guesser) name(first, end int) {
	g.blank(first, end)

	for k := g.code[first].Pos.Offset; k < g.code[first].End; k++ {
		g.out[k] = 'T'
	}
}

// word is a word of a declaration: one token, or "struct x", or "unsigned long", or a macro
// with arguments.
type word struct {
	first, end int
	builtin    bool // a type of the language
	macro      bool // looks like the name of a macro
}

// words looks at the words from i on, and returns the index after them.
func (g *guesser) words(i, start, end, depth int) int {
	var (
		list  []word
		begin = i
	)

	for i < end && g.ident(i) && !statementWords[g.text(i)] {
		name := g.text(i)
		w := word{first: i, end: i + 1}

		switch {
		case qualifiers[name]:
			i++
			continue
		case tagWords[name]:
			w.builtin = true
			if g.ident(i + 1) {
				w.end++
			}
		case typeWords[name]:
			w.builtin = true
			for g.ident(w.end) && typeWords[g.text(w.end)] {
				w.end++
			}
		case wordsWithTypes[name]: // __attribute__((x)), typeof(x)
			if g.is(i+1, "(") {
				if c := g.closing(i + 1); c > 0 && c < end {
					i = c + 1
					continue
				}
			}

			i++

			continue
		default:
			w.macro = isMacroName(name)

			// "__printf(1, 2) void": the arguments belong to the word if more words follow.
			if w.macro && g.is(i+1, "(") {
				if c := g.closing(i + 1); c > 0 && c+1 < end && (g.ident(c+1) && !statementWords[g.text(c+1)] || len(list) > 1) {
					w.end = c + 1
				}
			}
		}

		list = append(list, w)
		i = w.end
	}

	if i == begin {
		return i + 1
	}

	// Attributes after the parameters of a function.
	if begin > start && g.is(begin-1, ")") {
		if depth == 0 && !g.is(begin, "const", "volatile") {
			for _, w := range list {
				if w.builtin {
					return i // parameters of an old C function
				}
			}

			if len(list) > 0 && g.is(i, "{", ";", "(") {
				g.dropAll(list, i)
			}
		}

		return i
	}

	switch {
	case begin > start && g.is(begin-1, "]"): // "int a[8] __aligned(8);"
		if g.is(i, ";", "=", ",", "(") {
			g.dropAll(list, i)
		}
	case begin > 0 && g.is(begin-1, "}") && g.is(i, ";", "=", ",", "[") && len(list) > 0 && list[0].macro: // "} __packed a = {"
		for len(list) > 1 && list[0].macro {
			g.blank(list[0].first, list[0].end)
			list = list[1:]
		}
	case len(list) == 1 && list[0].macro && list[0].first > begin && g.is(i, "(") && g.endsStatement(i):
		g.blank(begin, list[0].first) // "static DEFINE_MUTEX(a);" is no declaration for the grammar
	default:
		g.dropExtra(list, i, g.allowed(begin, i, start))
	}

	return i
}

// endsStatement reports whether nothing but ";" follows the arguments at open.
func (g *guesser) endsStatement(open int) bool {
	c := g.closing(open)
	return c > 0 && g.is(c+1, ";")
}

func (g *guesser) dropAll(list []word, next int) {
	for k, w := range list {
		if !w.macro {
			return
		}

		// "void f(void) __must_hold(x)": the last one still has its arguments in front.
		if k == len(list)-1 && g.is(next, "(") {
			if c := g.closing(next); c > 0 && g.is(c+1, "{", ";", "=", ",") {
				w.end = c + 1
			}
		}

		g.blank(w.first, w.end)
	}
}

// allowed returns how many words may stand between the tokens before begin and at next.
func (g *guesser) allowed(begin, next, start int) int {
	switch {
	case begin > start && g.is(begin-1, "*", "&"): // "* name"
		return 1
	case g.is(next, "*"): // "type *"
		return 1
	case begin > start && g.is(begin-1, ",") && !g.inParens(start, begin): // "int a UNINIT, b UNINIT;"
		return 1
	case begin > start+1 && g.is(begin-1, "(") && (!g.ident(begin-2) || statementWords[g.text(begin-2)]) && !g.is(begin-2, ")") && g.is(next, ")"): // a cast
		return 1
	default: // "type name"
		return 2
	}
}

// inParens reports whether more "(" than ")" stand from start up to i. The counts are kept, because
// a table of data is one statement with very many names.
func (g *guesser) inParens(start, i int) bool {
	if g.parens == nil {
		g.parens = make([]int, len(g.code)+1)

		for k := range g.code {
			g.parens[k+1] = g.parens[k]

			switch {
			case g.is(k, "("):
				g.parens[k+1]++
			case g.is(k, ")"):
				g.parens[k+1]--
			}
		}
	}

	return g.parens[i] > g.parens[start]
}

// dropExtra blanks the words that a declaration has no place for.
func (g *guesser) dropExtra(list []word, next, allowed int) {
	drop := func(k int) {
		g.blank(list[k].first, list[k].end)
		list = slices.Delete(list, k, k+1)
	}

	// Nothing but an attribute can stand before a type of the language.
	for k := 0; k+1 < len(list); {
		if list[k+1].builtin && !list[k].builtin {
			drop(k)
		} else {
			k++
		}
	}

	for len(list) > allowed {
		last := len(list) - 1

		// From the most to the least likely place.
		var order []int

		for k, w := range list {
			if w.macro && w.end > w.first+1 { // with arguments, or a whole "MACRO(x)" before the declaration
				order = append(order, k)
			}
		}

		if !g.is(next, "(", "::") {
			order = append(order, last)
		}

		for k := 1; k < last; k++ {
			order = append(order, k)
		}

		order = append(order, 0)

		k := slices.IndexFunc(order, func(k int) bool { return list[k].macro })

		switch {
		case k >= 0:
			drop(order[k])
		case g.is(next, "(", "::") && !list[0].builtin: // "noinline size_t f("
			drop(0)
		case g.is(next, "(", "*"): // "int notrace f("
			drop(1)
		default:
			return
		}
	}
}

// isMacroName reports whether name is written as macros for attributes usually are: "UNUSED",
// "_GL_UNUSED" or "__init".
func isMacroName(name string) bool {
	if rest, ok := strings.CutPrefix(name, "__"); ok && rest != "" && rest[0] >= 'a' && rest[0] <= 'z' {
		return true
	}

	letters := 0

	for i := range len(name) {
		switch c := name[i]; {
		case c >= 'a' && c <= 'z':
			return false
		case c >= 'A' && c <= 'Z':
			letters++
		}
	}

	return letters > 2
}

func set(words string) map[string]bool {
	res := map[string]bool{}
	for w := range strings.FieldsSeq(words) {
		res[w] = true
	}

	return res
}

var (
	typeWords = set("void char short int long float double signed unsigned bool _Bool __int128 __signed__")
	tagWords  = set("struct union enum class")
	// Not counted as words of a declaration.
	qualifiers = set("static extern inline const volatile register typedef auto restrict constexpr virtual explicit " +
		"friend mutable thread_local typename __inline __inline__ __restrict __restrict__ __const __volatile__ __extension__ " +
		"_Thread_local _Noreturn _Atomic")
	statementWords = set("if else for while do switch case default return goto break continue sizeof asm __asm__ __asm " +
		"new delete throw try catch operator template using namespace public private protected and or not xor co_return " +
		"co_yield co_await")
	// They take types as arguments, and the grammar knows them.
	wordsWithTypes = set("__attribute__ __attribute __declspec typeof __typeof__ __typeof typeof_unqual decltype alignof " +
		"_Alignof __alignof__ _Alignas alignas _Generic noexcept static_assert _Static_assert")
)
