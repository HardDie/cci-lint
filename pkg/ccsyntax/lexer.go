package ccsyntax

import (
	"bytes"
	"strings"
)

// TokenKind is the kind of a Token.
type TokenKind int

// Token kinds.
const (
	// TokenIdent is an identifier or a keyword; the lexer does not tell them apart.
	TokenIdent TokenKind = iota + 1
	TokenNumber
	// TokenString is a string literal with its prefix, raw strings included.
	TokenString
	// TokenChar is a character literal with its prefix.
	TokenChar
	TokenPunct
	// TokenLineComment is "// ..." without the line break.
	TokenLineComment
	TokenBlockComment
	// TokenHeaderName is <file> or "file" in an #include, delimiters included.
	TokenHeaderName
	// TokenOther is a byte that starts no C token, such as a stray backslash or "@".
	TokenOther
)

// Position is a place in a file. Line and Column are 1-based; Column counts bytes.
type Position struct {
	Offset int
	Line   int
	Column int
}

// Token is a piece of source text. White space and line breaks are not tokens.
type Token struct {
	Kind TokenKind
	// Pos is the position of the first byte; End is the offset after the last one.
	Pos Position
	End int
	// Directive marks the tokens of a preprocessor line, from its "#" on, comments included.
	Directive bool
	// FirstOnLine means that only white space is before the token on its line.
	FirstOnLine bool
}

// IsComment reports whether the token is a comment of either form.
func (t Token) IsComment() bool {
	return t.Kind == TokenLineComment || t.Kind == TokenBlockComment
}

// Text returns the token as written in src, the bytes that were lexed.
func (t Token) Text(src []byte) string { return string(src[t.Pos.Offset:t.End]) }

// Is reports whether the token is exactly text.
func (t Token) Is(src []byte, text string) bool { return string(src[t.Pos.Offset:t.End]) == text }

// Lex splits src into tokens. It never fails: an unterminated string ends at the end of its
// line, and an unterminated comment at the end of the file.
//
// Nothing is preprocessed: all #if branches are there and macros are as written.
// A backslash at the end of a line continues it, as in the language. Such a break inside of a
// token stays in its text.
func Lex(lang Language, src []byte) []Token {
	l := &lexer{src: src, cpp: lang == CPP, line: 1, first: true}
	if bytes.HasPrefix(src, []byte("\xef\xbb\xbf")) {
		l.pos, l.lineStart = 3, 0
	}

	l.tokens = make([]Token, 0, len(src)/5)
	l.run()

	return l.tokens
}

type lexer struct {
	src       []byte
	cpp       bool
	pos       int
	line      int
	lineStart int
	first     bool // no token on this line yet
	directive bool
	// include is set between "#include" and its file name.
	include bool
	tokens  []Token
}

func (l *lexer) at(i int) byte {
	if i < len(l.src) {
		return l.src[i]
	}

	return 0
}

// splice returns the length of a line continuation at i, or 0.
func (l *lexer) splice(i int) int {
	if l.at(i) != '\\' {
		return 0
	}

	switch {
	case l.at(i+1) == '\n':
		return 2
	case l.at(i+1) == '\r' && l.at(i+2) == '\n':
		return 3
	default:
		return 0
	}
}

func (l *lexer) newLine(next int) {
	l.line++
	l.lineStart = next
}

func (l *lexer) run() {
	for l.pos < len(l.src) {
		c := l.src[l.pos]

		if n := l.splice(l.pos); n > 0 {
			l.pos += n
			l.newLine(l.pos)

			continue
		}

		switch c {
		case '\n':
			l.pos++
			l.newLine(l.pos)
			l.first, l.directive, l.include = true, false, false

			continue
		case ' ', '\t', '\r', '\f', '\v':
			l.pos++
			continue
		}

		l.token(c)
	}
}

func (l *lexer) token(c byte) {
	start := Position{Offset: l.pos, Line: l.line, Column: l.pos - l.lineStart + 1}

	if c == '#' && l.first {
		l.directive = true
	}

	tok := Token{Pos: start, Directive: l.directive, FirstOnLine: l.first}
	next := l.at(l.pos + 1)

	switch {
	case c == '/' && next == '/':
		tok.Kind = TokenLineComment
		l.lineComment()
	case c == '/' && next == '*':
		tok.Kind = TokenBlockComment
		l.blockComment()
	case l.include && (c == '<' || c == '"') && l.headerName(c):
		tok.Kind = TokenHeaderName
	case c == '"':
		tok.Kind = TokenString
		l.quoted('"')
	case c == '\'':
		tok.Kind = TokenChar
		l.quoted('\'')
	case isDigit(c) || c == '.' && isDigit(next):
		tok.Kind = TokenNumber
		l.number()
	case isIdentStart(c):
		tok.Kind = l.word()
	default:
		tok.Kind = TokenPunct
		l.punct(c)
		if l.pos == start.Offset {
			tok.Kind = TokenOther
			l.pos++
		}
	}

	tok.End = l.pos
	l.setInclude(tok)

	// A comment before "#" does not stop a directive.
	if tok.Kind != TokenBlockComment {
		l.first = false
	}

	l.tokens = append(l.tokens, tok)
}

// setInclude looks for "# include".
func (l *lexer) setInclude(tok Token) {
	if tok.IsComment() {
		return
	}

	l.include = false

	if tok.Kind != TokenIdent || !tok.Directive {
		return
	}

	for i := len(l.tokens) - 1; i >= 0; i-- {
		if prev := l.tokens[i]; !prev.IsComment() {
			if prev.Is(l.src, "#") && prev.FirstOnLine {
				switch tok.Text(l.src) {
				case "include", "include_next", "import", "embed":
					l.include = true
				}
			}

			return
		}
	}
}

// skipSplices moves over line continuations and reports whether there were any.
func (l *lexer) skipSplices() bool {
	found := false

	for n := l.splice(l.pos); n > 0; n = l.splice(l.pos) {
		l.pos += n
		l.newLine(l.pos)

		found = true
	}

	return found
}

func (l *lexer) lineComment() {
	for l.pos < len(l.src) {
		if l.skipSplices() {
			continue
		}

		if l.src[l.pos] == '\n' || l.src[l.pos] == '\r' && l.at(l.pos+1) == '\n' {
			return
		}

		l.pos++
	}
}

func (l *lexer) blockComment() {
	for l.pos += 2; l.pos < len(l.src); l.pos++ {
		switch l.src[l.pos] {
		case '\n':
			l.newLine(l.pos + 1)
		case '*':
			if l.at(l.pos+1) == '/' {
				l.pos += 2
				return
			}
		}
	}
}

// headerName reports whether there is a complete name on this line, and moves over it.
func (l *lexer) headerName(open byte) bool {
	end := open
	if open == '<' {
		end = '>'
	}

	for i := l.pos + 1; i < len(l.src) && l.src[i] != '\n'; i++ {
		if l.src[i] == end {
			l.pos = i + 1
			return true
		}
	}

	return false
}

func (l *lexer) quoted(quote byte) {
	l.pos++

	for l.pos < len(l.src) {
		if l.skipSplices() {
			continue
		}

		switch c := l.src[l.pos]; {
		case c == quote:
			l.pos++
			return
		case c == '\n' || c == '\r' && l.at(l.pos+1) == '\n':
			return
		case c == '\\' && l.pos+1 < len(l.src) && l.src[l.pos+1] != '\r':
			l.pos += 2
		default:
			l.pos++
		}
	}
}

// rawString moves over (delimiter)"text" after R; false means that it is not one.
func (l *lexer) rawString() bool {
	const maxDelimiter = 16

	open := bytes.IndexByte(l.src[l.pos+1:min(len(l.src), l.pos+2+maxDelimiter)], '(')
	if open < 0 {
		return false
	}

	delimiter := l.src[l.pos+1 : l.pos+1+open]
	if bytes.ContainsAny(delimiter, " \t\r\n\\)\"") {
		return false
	}

	end := bytes.Index(l.src[l.pos:], []byte(")"+string(delimiter)+`"`))
	if end < 0 {
		end = len(l.src)
	} else {
		end += l.pos + open + 2
	}

	for ; l.pos < end; l.pos++ {
		if l.src[l.pos] == '\n' {
			l.newLine(l.pos + 1)
		}
	}

	return true
}

// number moves over a preprocessing number: it takes 1e+5, 0x1p-3 and 1'000.
func (l *lexer) number() {
	for l.pos < len(l.src) {
		if l.skipSplices() {
			continue
		}

		c := l.src[l.pos]

		switch {
		case isIdentPart(c), c == '.':
		case (c == '+' || c == '-') && strings.IndexByte("eEpP", l.src[l.pos-1]) >= 0:
		case c == '\'' && isIdentPart(l.at(l.pos+1)) && l.cpp:
		default:
			return
		}

		l.pos++
	}
}

// word moves over an identifier, or over a literal with a prefix.
func (l *lexer) word() TokenKind {
	start := l.pos

	for l.pos < len(l.src) {
		if l.skipSplices() {
			continue
		}

		if !isIdentPart(l.src[l.pos]) {
			break
		}

		l.pos++
	}

	quote := l.at(l.pos)
	if quote != '"' && quote != '\'' {
		return TokenIdent
	}

	switch word := string(l.src[start:l.pos]); word {
	case "L", "u", "U", "u8":
		l.quoted(quote)

		if quote == '"' {
			return TokenString
		}

		return TokenChar
	case "R", "LR", "uR", "UR", "u8R":
		if l.cpp && quote == '"' && l.rawString() {
			return TokenString
		}
	}

	return TokenIdent
}

// puncts are the operators of more than one byte, longest first.
var puncts = []string{
	"<<=", ">>=", "...", "->*", "<=>",
	"->", "++", "--", "<<", ">>", "<=", ">=", "==", "!=", "&&", "||",
	"*=", "/=", "%=", "+=", "-=", "&=", "^=", "|=", "::", ".*", "##",
}

func (l *lexer) punct(c byte) {
	rest := l.src[l.pos:]

	for _, p := range puncts {
		if p[0] == c && bytes.HasPrefix(rest, []byte(p)) {
			if !l.cpp && (p == "->*" || p == "<=>" || p == "::" || p == ".*") {
				continue
			}

			l.pos += len(p)

			return
		}
	}

	if strings.IndexByte("[](){}.&*+-~!/%<>^|?:;=,#", c) >= 0 {
		l.pos++
	}
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// isIdentStart takes "$" and every non-ASCII byte, as compilers do for UTF-8 names.
func isIdentStart(c byte) bool {
	return c == '_' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func isIdentPart(c byte) bool { return isIdentStart(c) || isDigit(c) }

// Directive is one preprocessor line, continuation lines included.
type Directive struct {
	// Hash is the "#" token.
	Hash Token
	// Name is the word after it, such as "include"; "" for a lone "#" and for "# 1".
	Name string
	// Args are the tokens after the name, without comments.
	Args []Token
}

// Directives returns the preprocessor lines in tokens, which come from Lex(_, src).
func Directives(tokens []Token, src []byte) []Directive {
	var res []Directive

	for i, t := range tokens {
		switch {
		case !t.Directive || t.IsComment():
		case t.FirstOnLine && t.Is(src, "#") && (i == 0 || startsLine(tokens, i)):
			res = append(res, Directive{Hash: t})
		case len(res) == 0: // can't be: the first one is "#"
		default:
			d := &res[len(res)-1]
			if d.Name == "" && len(d.Args) == 0 && t.Kind == TokenIdent {
				d.Name = t.Text(src)
			} else {
				d.Args = append(d.Args, t)
			}
		}
	}

	return res
}

// startsLine tells "#" at the start of a directive from one inside of it.
func startsLine(tokens []Token, i int) bool {
	prev := tokens[i-1]
	return !prev.Directive || prev.IsComment() || tokens[i].Pos.Line > prev.Pos.Line
}
