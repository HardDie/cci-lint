package repeatedliterals

import (
	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// scope is what a pair of braces is.
type scope int

const (
	scopeCode scope = iota
	// scopeOuter is a namespace, a class or the file: constants in it are for all of the code.
	scopeOuter
	// scopeData is an initializer or an enum. The values in it have a place of their own already.
	scopeData
)

// use is a place where a literal counts.
type use struct {
	literal

	pos ccsyntax.Position
}

// scanner collects the literals and the constants of a file.
type scanner struct {
	src     []byte
	numbers bool
	// code has no comments and preprocessor lines.
	code []ccsyntax.Token
	// afterDirective has the indexes in code that follow a preprocessor line.
	afterDirective map[int]bool
	scopes         []scope
	uses           []use

	// names maps the key of a literal to its constants, values the constant to its key.
	names  map[string][]string
	values map[string]string
}

func newScanner(p *ccanalysis.Pass, numbers bool) *scanner {
	s := &scanner{
		src: p.Src, numbers: numbers, afterDirective: map[int]bool{},
		names: map[string][]string{}, values: map[string]string{},
	}

	for _, t := range p.Tokens() {
		switch {
		case t.IsComment():
		case t.Directive:
			s.afterDirective[len(s.code)] = true
		default:
			s.code = append(s.code, t)
		}
	}

	return s
}

// is reports whether the token at i, which may be out of range, is one of texts.
func (s *scanner) is(i int, texts ...string) bool {
	if i < 0 || i >= len(s.code) {
		return false
	}

	for _, text := range texts {
		if s.code[i].Is(s.src, text) {
			return true
		}
	}

	return false
}

func (s *scanner) kind(i int) ccsyntax.TokenKind {
	if i < 0 || i >= len(s.code) {
		return 0
	}

	return s.code[i].Kind
}

// define remembers a constant. One with several values, as in #if branches, is good for none.
func (s *scanner) define(name, key string) {
	if old, ok := s.values[name]; ok {
		if old != key {
			s.values[name] = ""
		}

		return
	}

	s.values[name] = key
	s.names[key] = append(s.names[key], name)
}

// constant returns the name of the constant with this literal, or "".
func (s *scanner) constant(key string) string {
	for _, name := range s.names[key] {
		if s.values[name] == key {
			return name
		}
	}

	return ""
}

// defines looks for #define NAME "abc".
func (s *scanner) defines(p *ccanalysis.Pass) {
	for _, d := range ccsyntax.Directives(p.Tokens(), p.Src) {
		if d.Name != "define" || len(d.Args) == 0 {
			continue
		}

		name, value := d.Args[0], d.Args[1:]
		if len(value) > 2 && value[0].Is(p.Src, "(") && value[0].Pos.Offset > name.End && value[len(value)-1].Is(p.Src, ")") {
			value = value[1 : len(value)-1]
		}

		key := ""
		if l, ok := parseAll(p.Src, value); ok {
			key = l.key()
		}

		s.define(name.Text(p.Src), key)
	}
}

// parseAll reads tokens that are one literal.
func parseAll(src []byte, tokens []ccsyntax.Token) (literal, bool) {
	if len(tokens) == 1 && isPlainNumber(src, tokens[0]) {
		return parseNumber(tokens[0].Text(src)), true
	}

	var res literal

	for i, t := range tokens {
		if t.Kind != ccsyntax.TokenString {
			return literal{}, false
		}

		part, ok := parseString(t.Text(src))
		if !ok {
			return literal{}, false
		}

		if i == 0 {
			res = part
		} else if !res.join(part) {
			return literal{}, false
		}
	}

	return res, len(tokens) > 0
}

func (s *scanner) scan() {
	for i := 0; i < len(s.code); i++ {
		switch t := s.code[i]; t.Kind {
		case ccsyntax.TokenPunct:
			if s.is(i, "[") && s.is(i+1, "[") {
				i = s.skipGroup(i, "[", "]")
				continue
			}

			s.punct(i)
		case ccsyntax.TokenIdent:
			if skippedCalls[t.Text(s.src)] {
				i = s.skipCall(i)
			}
		case ccsyntax.TokenNumber:
			if s.numbers && isPlainNumber(s.src, t) {
				s.add(i, i+1, parseNumber(t.Text(s.src)))
			}
		case ccsyntax.TokenString:
			i = s.str(i) - 1
		}
	}
}

func (s *scanner) scope() scope {
	if len(s.scopes) == 0 {
		return scopeOuter
	}

	return s.scopes[len(s.scopes)-1]
}

func (s *scanner) punct(i int) {
	switch {
	case s.is(i, "{"):
		s.scopes = append(s.scopes, s.open(i))
	case s.is(i, "}"):
		if len(s.scopes) > 0 {
			s.scopes = s.scopes[:len(s.scopes)-1]
		}
	case s.is(i, ";"):
		// A lambda in an initializer, or a brace that is closed in another #if branch.
		if s.scope() == scopeData {
			s.scopes[len(s.scopes)-1] = scopeCode
		}
	}
}

// open tells what the brace at i starts.
func (s *scanner) open(i int) scope {
	if s.scope() == scopeData || s.is(i-1, "=", ",", "(", "return") {
		return scopeData
	}

	if s.kind(i-1) == ccsyntax.TokenString && s.is(i-2, "extern") {
		return scopeOuter
	}

	// Back over the head, such as "class A : public B<C>".
	for i--; s.kind(i) == ccsyntax.TokenIdent || s.is(i, "::", ":", ",", "<", ">"); i-- {
		switch {
		case s.is(i, "enum") || s.is(i, "class", "struct") && s.is(i-1, "enum"):
			return scopeData
		case s.is(i, "namespace", "class", "struct", "union"):
			return scopeOuter
		}
	}

	return scopeCode
}

// skippedCalls have strings that must be literals, or that are text for people.
var skippedCalls = map[string]bool{
	"asm": true, "__asm": true, "__asm__": true, "_Pragma": true, "__pragma": true,
	"__attribute__": true, "__attribute": true, "__declspec": true,
	"static_assert": true, "_Static_assert": true,
	// The tools for translations collect the literals from the source.
	"_": true, "N_": true, "C_": true, "NC_": true, "Q_": true, "P_": true,
	"gettext": true, "gettext_noop": true, "dgettext": true, "dcgettext": true, "ngettext": true, "dngettext": true,
	"pgettext": true, "npgettext": true, "tr": true, "QT_TR_NOOP": true, "QT_TRANSLATE_NOOP": true,
	"i18n": true, "i18nc": true, "i18np": true,
}

// skipCall returns the index of the last token of the call at i, or i if it is none.
func (s *scanner) skipCall(i int) int {
	open := i + 1
	for s.is(open, "volatile", "__volatile__", "__volatile", "goto", "inline") {
		open++
	}

	if !s.is(open, "(") {
		return i
	}

	return s.skipGroup(open, "(", ")")
}

// skipGroup returns the index of the bracket that closes the one at i.
// Without one it stops before the next statement.
func (s *scanner) skipGroup(i int, opening, closing string) int {
	depth := 0

	for ; i < len(s.code); i++ {
		switch {
		case s.is(i, opening):
			depth++
		case s.is(i, closing):
			depth--
			if depth == 0 {
				return i
			}
		case s.is(i, ";", "{", "}"):
			return i - 1
		}
	}

	return i
}

// str handles the string at i and returns the index after its last part.
func (s *scanner) str(i int) int {
	end := i + 1
	whole := true

	for s.kind(end) == ccsyntax.TokenString {
		whole = whole && !s.afterDirective[end]
		end++
	}

	l, ok := parseAll(s.src, s.code[i:end])
	if !ok || !whole {
		return end
	}

	if s.kind(end) == ccsyntax.TokenIdent {
		// Either a suffix, as in "abc"sv, or a macro, as in "%" PRIu64.
		if s.code[end].Pos.Offset != s.code[end-1].End {
			return end
		}

		l.suffix = s.code[end].Text(s.src)
	}

	switch {
	case s.kind(i-1) == ccsyntax.TokenIdent && !s.is(i-1, "return", "co_return", "co_yield", "throw", "else", "sizeof", "case"):
		// extern "C", or a macro in front.
	case s.is(i-1, "&&", "!"):
		// assert(ok && "message")
	default:
		s.add(i, end, l)
	}

	return end
}

// add counts the literal in the tokens from i up to end, unless it is data or defines a constant.
func (s *scanner) add(i, end int, l literal) {
	switch s.scope() {
	case scopeData:
		return
	case scopeOuter:
		if name := s.declared(i, end); name != "" {
			s.define(name, l.key())
			return
		}
	}

	s.uses = append(s.uses, use{literal: l, pos: s.code[i].Pos})
}

// declared returns the name of the constant whose value is in the tokens from i up to end, or "".
func (s *scanner) declared(i, end int) string {
	if !s.is(i-1, "=") || !s.is(end, ";") {
		return ""
	}

	at := i - 2
	if s.is(at, "]") {
		for at--; at >= 0 && !s.is(at, "[", ";"); at-- {
		}

		at--
	}

	if s.kind(at) != ccsyntax.TokenIdent {
		return ""
	}

	name := s.code[at].Text(s.src)
	pointer := false

	for at--; at >= 0 && !s.is(at, ";", "{", "}", ")"); at-- {
		switch {
		case s.is(at, "constexpr"):
			return name
		case s.is(at, "*"):
			pointer = true // a "const" before it is not for the name
		case s.is(at, "const") && !pointer:
			return name
		}
	}

	return ""
}
