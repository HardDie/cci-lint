package macrostyle

import (
	"regexp"
	"slices"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// bodyKind is what the replacement of a macro is.
type bodyKind int

const (
	// bodyOther is all that is fine or that nobody can be sure about.
	bodyOther bodyKind = iota
	// bodySeveral is several statements, bare or in a block.
	bodySeveral
	// bodySemicolon is do { ... } while (0) with a semicolon.
	bodySemicolon
)

// evidence is how sure it is that some tokens are a statement and not a declaration.
type evidence int

const (
	// none is an empty statement.
	none evidence = iota
	// unsure may be a declaration, or a macro that stands for one.
	unsure
	// call is a call of something that has the name of a function.
	call
	// sure can stand only in a function.
	sure
)

// tally sums up a list of statements.
type tally struct {
	count int
	best  evidence
	// block is the content of the last statement if that is a bare block.
	block *tally
}

// scope is what is around a statement.
type scope struct {
	// top means that names declared here are visible to the user of the macro.
	top            bool
	loop, inSwitch bool
}

// parser reads statements from the replacement. All brackets in it have a partner.
type parser struct {
	src    []byte
	params map[string]bool
	// macros are the names that the file defines: calls of them may be anything.
	macros map[string]bool
	toks   []ccsyntax.Token
	// partner is the index of the closing bracket, by the index of the opening one.
	partner map[int]int
	// i is the next token; the current list of statements ends before end.
	i, end int

	// quiet means that do { ... } while (0) may not be possible, or that the parser is lost.
	quiet bool
	// fileScope means that there may be declarations for the file scope, where macros look like calls.
	fileScope bool
	// semicolon means that the last statement is do { ... } while (0) with a semicolon.
	semicolon bool
}

func parseBody(src []byte, m macro, macros map[string]bool) bodyKind {
	if !slices.ContainsFunc(m.body, func(t ccsyntax.Token) bool { return t.Is(src, ";") }) {
		return bodyOther
	}

	p := &parser{src: src, params: m.params, macros: macros, toks: m.body, end: len(m.body)}
	if !p.match() || p.hasBareAssembly() {
		return bodyOther
	}

	t := p.list(scope{top: true})
	if p.quiet {
		return bodyOther
	}

	if t.count == 1 {
		if p.semicolon {
			return bodySemicolon
		}

		if t.block == nil {
			return bodyOther
		}

		t = *t.block
	}

	if t.count > 1 && (t.best == sure || t.best == call && !p.fileScope) {
		return bodySeveral
	}

	return bodyOther
}

// match finds the partners of the brackets. False means that the macro opens or closes something.
func (p *parser) match() bool {
	p.partner = map[int]int{}

	var open []int

	for i, t := range p.toks {
		if t.Kind != ccsyntax.TokenPunct {
			continue
		}

		switch c := p.src[t.Pos.Offset]; c {
		case '(', '[', '{':
			open = append(open, i)
		case ')', ']', '}':
			if len(open) == 0 {
				return false
			}

			last := open[len(open)-1]
			if want := map[byte]string{')': "(", ']': "[", '}': "{"}[c]; !p.is(last, want) {
				return false
			}

			p.partner[last], open = i, open[:len(open)-1]
		}
	}

	return len(open) == 0
}

// hasBareAssembly looks for __asm without parentheses, where nothing is as in C.
func (p *parser) hasBareAssembly() bool {
	for i := range p.toks {
		if isAssembly(p.text(i)) {
			switch p.text(i + 1) {
			case "(", "volatile", "__volatile__", "__volatile", "goto", "inline", "__inline__", "__inline":
			default:
				return true
			}
		}
	}

	return false
}

func isAssembly(word string) bool {
	return word == "asm" || word == "__asm__" || word == "__asm" || word == "_asm"
}

// text returns the token at i, or "" if there is none.
func (p *parser) text(i int) string {
	if i < 0 || i >= len(p.toks) {
		return ""
	}

	return p.toks[i].Text(p.src)
}

func (p *parser) is(i int, text string) bool {
	return i >= 0 && i < len(p.toks) && p.toks[i].Is(p.src, text)
}

func (p *parser) isIdent(i int) bool {
	return i >= 0 && i < len(p.toks) && p.toks[i].Kind == ccsyntax.TokenIdent
}

func (p *parser) isPunct(i int) bool {
	return i >= 0 && i < len(p.toks) && p.toks[i].Kind == ccsyntax.TokenPunct
}

// after returns the index behind the token at i, or behind its partner.
func (p *parser) after(i int) int {
	if end, ok := p.partner[i]; ok {
		return end + 1
	}

	return i + 1
}

// list reads statements up to p.end.
func (p *parser) list(in scope) tally {
	var t tally

	for p.i < p.end && !p.quiet {
		p.skipPragmas()

		start := p.i
		if start >= p.end {
			break
		}

		p.semicolon = false

		var block *tally

		if p.is(start, "{") {
			inner := p.block(in)
			block = &inner
		}

		var best evidence
		if block != nil {
			best = max(block.best, unsure)
		} else {
			best = p.statement(in)
		}

		if best != none {
			t.count++
			t.best, t.block = max(t.best, best), block
		}
	}

	return t
}

// block reads { ... }.
func (p *parser) block(in scope) tally {
	end, after := p.end, p.after(p.i)

	p.i, p.end = p.i+1, after-1
	in.top = false
	t := p.list(in)
	p.i, p.end = after, end
	p.semicolon = false

	return t
}

func (p *parser) skipPragmas() {
	for p.i < p.end {
		switch p.text(p.i) {
		case "_Pragma", "__pragma":
			p.i = p.after(p.i + 1)
		case "__extension__":
			p.i++
		default:
			return
		}
	}
}

// statement reads one statement with all that is nested in it.
func (p *parser) statement(in scope) evidence {
	p.skipPragmas()

	if p.i >= p.end {
		p.quiet = true // the macro stops where a statement has to follow
		return none
	}

	switch word := p.text(p.i); word {
	case ";":
		p.i++
		return none
	case "{":
		return max(p.block(in).best, unsure)
	case "if":
		p.i++
		if p.is(p.i, "constexpr") {
			p.i++
		}

		p.condition()
		p.nested(in)

		if p.i < p.end && p.is(p.i, "else") {
			p.i++
			p.nested(in)
		}

		return sure
	case "for", "while":
		p.i++
		p.condition()

		in.loop = true
		p.nested(in)

		return sure
	case "switch":
		p.i++
		p.condition()

		in.inSwitch = true
		p.nested(in)

		return sure
	case "do":
		p.doWhile(in)
		return sure
	case "try":
		p.i++
		p.nested(in)

		for p.i < p.end && p.is(p.i, "catch") {
			p.i++
			p.condition()
			p.nested(in)
		}

		return sure
	case "case", "default":
		if in.inSwitch {
			for p.i < p.end && !p.is(p.i, ":") {
				p.i = p.after(p.i)
			}

			p.i++

			return unsure
		}

		p.quiet = true
	case "break", "continue":
		// It is for a loop or a switch around the macro. In do { ... } while (0) it would do nothing.
		if !in.loop && (word == "continue" || !in.inSwitch) {
			p.quiet = true
		}
	case "else", "catch", "public", "private", "protected", "friend", "namespace", "template", "extern",
		"using", "typedef", "virtual", "explicit":
		p.quiet = true
	}

	if p.quiet {
		return none
	}

	if p.isIdent(p.i) && p.i+1 < p.end && p.is(p.i+1, ":") {
		p.i += 2
		return max(p.statement(in), unsure)
	}

	return p.simple(in)
}

// condition moves over the parentheses after a keyword.
func (p *parser) condition() {
	if p.i >= p.end || !p.is(p.i, "(") {
		p.quiet = true
		return
	}

	p.i = p.after(p.i)
}

// nested reads the statement that a keyword is for.
func (p *parser) nested(in scope) {
	if !p.quiet {
		in.top = false
		p.statement(in)
	}
}

func (p *parser) doWhile(in scope) {
	p.i++
	in.loop = true
	p.nested(in)

	if p.quiet || !p.is(p.i, "while") || p.i >= p.end {
		p.quiet = true
		return
	}

	p.i++
	start := p.i
	p.condition()

	if p.quiet {
		return
	}

	once := false

	if p.i == start+3 {
		switch p.text(start + 1) {
		case "0", "false", "FALSE":
			once = true
		}
	}

	if p.i < p.end && p.is(p.i, ";") {
		p.i++
		p.semicolon = once
	}
}

// simple reads a declaration or an expression up to its semicolon.
func (p *parser) simple(in scope) evidence {
	start := p.i
	aggregate, value := false, false

	switch p.text(start) {
	case "struct", "union", "enum", "class":
		aggregate = true
	case "return", "throw", "co_return", "co_yield", "co_await":
		value = true
	}

	for ; p.i < p.end; p.i = p.after(p.i) {
		switch t := p.text(p.i); {
		case t == ";":
			p.i++
			return p.classify(start, p.i-1, in, true)
		case t == "else" && p.i > start:
			return p.classify(start, p.i, in, true)
		case t == "operator":
			p.quiet = true
			return none
		case isAssignment(t):
			value = true
		case t == "{" && aggregate:
			p.fileScope = true
		case t == "{" && !value:
			// The body of a function, or of a loop that a macro starts: list_for_each(...) { ... }
			if !p.isIdent(start) || !p.is(start+1, "(") || p.after(start+1) != p.i {
				p.quiet = true
			}

			p.i = p.after(p.i)

			return unsure
		}
	}

	return p.classify(start, p.i, in, false)
}

func isAssignment(op string) bool {
	switch op {
	case "=", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>=":
		return true
	default:
		return false
	}
}

var (
	// declares matches names of macros that stand for declarations, such as module_init.
	declares = regexp.MustCompile(`(?i)^_*(module|define|declare|decl|def|export|static_assert)(_|$)|initcall|^_*(attribute|declspec|alignas)_*$`)
	// starts matches names of macros that need a statement after them.
	starts = regexp.MustCompile(`(?i)for_?each|^_*(for|if|while|until|unless)_`)
	// typeWord matches words that start a parameter and not an argument.
	typeWord = regexp.MustCompile(`^(const|volatile|struct|union|enum|class|unsigned|signed|void|bool|_Bool|char|short|int|long|float|double)$`)
	lower    = regexp.MustCompile(`[a-z]`)
)

// classify tells what the tokens from start to end are. Without a semicolon the user writes it.
func (p *parser) classify(start, end int, in scope, terminated bool) evidence {
	first, last := p.text(start), end-1

	if !terminated && p.isOpen(start, last) {
		p.quiet = true
		return none
	}

	switch first {
	case "return", "goto", "break", "continue", "throw", "delete", "co_return", "co_yield", "co_await", "++", "--":
		return sure
	case "static", "inline", "constexpr":
		p.fileScope = true
	case "*", "(":
	default:
		if isAssembly(first) {
			return unsure
		}

		if p.isPunct(start) {
			// "+ b" goes on with what is before the macro, ".globl x" is assembly.
			p.quiet = p.quiet || first != "[" && first != "::" && first != "#" && first != "~" && first != "!"
			return unsure
		}
	}

	if p.is(last, "++") || p.is(last, "--") {
		return sure
	}

	return p.expression(start, end, in)
}

// isOpen reports whether the last statement of the macro goes on after its use.
func (p *parser) isOpen(start, last int) bool {
	if start == last {
		return true // "printf" in: #define LOG prefix(); printf
	}

	if p.isPunct(last) {
		switch p.text(last) {
		case ")":
			return p.isIdent(start) && p.is(start+1, "(") && p.after(start+1) == last+1 && starts.MatchString(p.text(start))
		case "]", "}", "++", "--":
			return false
		default:
			return true
		}
	}

	switch p.text(last) {
	case "return", "goto", "throw", "delete", "sizeof", "case", "new":
		return true
	default:
		return false
	}
}

// expression looks for a name with calls, indexes and members, and at what follows it.
func (p *parser) expression(start, end int, in scope) evidence {
	i := start
	for i < end && p.is(i, "*") {
		i++
	}

	nameStart := i
	group := p.is(i, "(")

	if !group && !p.isIdent(i) {
		return unsure
	}

	i = p.after(i)
	member, lastArgs, param := false, -1, !group && p.params[p.text(nameStart)]

loop:
	for i < end {
		switch t := p.text(i); {
		case (t == "##" || t == "::") && p.isIdent(i+1):
			param = param || p.params[p.text(i+1)]
			i, lastArgs = i+2, -1
		case (t == "." || t == "->") && i+1 < end:
			member = true
			i, lastArgs = p.after(i+1), -1
		case t == "(":
			lastArgs = i
			i = p.after(i)
		case t == "[":
			i, lastArgs = p.after(i), -1
		default:
			break loop
		}
	}

	op := p.text(i)

	switch {
	case i < end && op == "<<":
		return sure
	case i < end && isAssignment(op):
		// In a class: T(const T &) = delete;
		if lastArgs >= 0 && !group {
			return unsure
		}

		return sure
	case group && i == end && i == p.after(nameStart):
		return unsure // only parentheses
	case group:
		return sure // a cast, or a call through a pointer
	case i < end:
		p.declaration(start, end, in)
		return unsure
	case member:
		return sure
	case lastArgs < 0:
		return unsure
	}

	name := p.text(lastArgs - 1)

	switch {
	case declares.MatchString(p.text(nameStart)):
		p.fileScope = true
		return unsure
	case param, p.macros[name], !lower.MatchString(name), typeWord.MatchString(p.text(lastArgs + 1)):
		return unsure
	default:
		return call
	}
}

// declaration looks at the name in a declaration such as "int *a = b". A macro that declares names
// for the code after it can't be wrapped.
func (p *parser) declaration(start, end int, in scope) {
	if !in.top {
		return
	}

	name := -1

scan:
	for i := start; i < end; i = p.after(i) {
		switch t := p.text(i); {
		case t == "=" || t == "[" || t == "(" || t == ",":
			break scan
		case p.isIdent(i):
			name = i
		}
	}

	if name < 0 || p.is(name-1, "##") || p.is(name+1, "##") || p.params[p.text(name)] {
		p.quiet = true
		return
	}

	uses := 0

	for i := range p.toks {
		switch p.text(i) {
		case p.text(name):
			uses++
		case "return", "goto":
			// T *t = find(x); if (!t) return;
			p.quiet = true
		}
	}

	if uses < 2 {
		p.quiet = true
	}
}
