package dupl

import (
	"bytes"
	"hash/maphash"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// digest identifies the text of a statement. With 128 bits, two different ones never meet.
type digest [2]uint64

// seeds are other ones in every process. Only the equality of digests is used, never their order.
var seeds = [2]maphash.Seed{maphash.MakeSeed(), maphash.MakeSeed()}

// none is the statement.partner of one that is not a brace, or whose other brace is missing.
const none = -1

type braceKind uint8

const (
	noBrace braceKind = iota
	opens
	closes
)

// statement is the code up to a ";", or up to a "{" as in "if (x) {". A "}" is one by itself.
type statement struct {
	digest digest
	// weight is the number of tokens that count: only code in functions does, and tables do not.
	weight int32
	// partner is the statement with the other brace.
	partner int32
	// line and column are of the first token, endLine is of the last one.
	line, column, endLine int32
	brace                 braceKind
	// continues means that the statement makes no sense at the start of a duplicate, such as "else".
	continues bool
}

// block is a pair of braces.
type block struct {
	parent *block
	// open is the index of the "{" token.
	open int
	// parens is the depth of parentheses around the block, as for a lambda in a call.
	parens int
	// code means that the block has statements. Others are initializers, enums and empty bodies.
	code bool
	// outer means that the block has declarations, as of a class or a namespace.
	outer bool
	// statement is the index of the one with the "{".
	statement int
}

// scope is where the splitter is. Blocks are linked to their parents, so a copy is a snapshot.
type scope struct {
	block  *block
	parens int
}

// conditions handles #if. All branches start in the same scope, or the braces of
// "#if A / if (a) { / #else / if (b) { / #endif" would not match for the rest of the file.
type conditions struct {
	starts []scope
}

func (c *conditions) directive(name string, now scope) scope {
	switch name {
	case "if", "ifdef", "ifndef":
		c.starts = append(c.starts, now)
	case "else", "elif", "elifdef", "elifndef":
		if n := len(c.starts); n > 0 {
			return c.starts[n-1]
		}
	case "endif":
		if n := len(c.starts); n > 0 {
			c.starts = c.starts[:n-1]
		}
	}

	return now
}

// split returns the statements of a file.
func split(src []byte, tokens []ccsyntax.Token) []statement {
	s := &splitter{src: src, tokens: tokens, code: codeBlocks(src, tokens)}
	s.hashes[0].SetSeed(seeds[0])
	s.hashes[1].SetSeed(seeds[1])
	walk(src, tokens, &s.scope, s.token)
	s.end(noBrace)

	return s.statements
}

// walk calls fn for the tokens of the code. Directives only change the scope.
func walk(src []byte, tokens []ccsyntax.Token, now *scope, fn func(i int, text []byte)) {
	var (
		conds conditions
		hash  bool // the last token is the "#" of a directive
	)

	for i := range tokens {
		t := &tokens[i]

		switch text := src[t.Pos.Offset:t.End]; {
		case t.IsComment():
		case t.Directive:
			if hash {
				*now = conds.directive(string(text), *now)
			}

			hash = t.FirstOnLine && string(text) == "#"
		default:
			hash = false

			fn(i, text)
		}
	}
}

// codeBlocks returns the indexes of the "{" tokens of blocks with a ";" inside.
func codeBlocks(src []byte, tokens []ccsyntax.Token) map[int]bool {
	var (
		res = map[int]bool{}
		now scope
	)

	walk(src, tokens, &now, func(i int, text []byte) {
		switch string(text) {
		case "{":
			now.block = &block{parent: now.block, open: i}
		case "}":
			if now.block != nil {
				now.block = now.block.parent
			}
		case ";":
			for b := now.block; b != nil && !b.code; b = b.parent {
				b.code = true
				res[b.open] = true
			}
		}
	})

	return res
}

type splitter struct {
	src    []byte
	tokens []ccsyntax.Token
	code   map[int]bool
	scope  scope

	statements []statement
	hashes     [2]maphash.Hash

	// The rest is about the current statement.
	current statement
	size    int // in tokens
	// typeWord, namespace, params: there is such a word, or a "(" as of a function.
	typeWord, namespace, params bool
	last                        ccsyntax.Token
	// body is a block without statements that ends the statement, such as "{}" of a function.
	body *block
}

// inFunction reports whether the scope is the body of a function.
func (s *splitter) inFunction() bool {
	b := s.scope.block
	for b != nil && !b.code { // an initializer
		b = b.parent
	}

	return b != nil && !b.outer
}

// inTable reports whether the scope is a block without statements.
func (s *splitter) inTable() bool { return s.scope.block != nil && !s.scope.block.code }

func (s *splitter) token(i int, text []byte) {
	word := string(text)

	if word == "}" && !s.inTable() {
		s.end(noBrace) // code without a ";", such as a macro
	}

	previous := s.last
	s.add(s.tokens[i], text)

	switch word {
	case "(":
		s.scope.parens++
		s.params = s.params || !s.inTable() && !attributes[string(s.text(previous))]
	case ")":
		s.scope.parens = max(0, s.scope.parens-1)
	case "{":
		s.open(i, previous)
	case "}":
		s.close()
	case ";":
		if s.scope.parens == 0 || !s.inFunction() { // not in "for (;;)"
			s.scope.parens = 0
			s.end(noBrace)
		}
	case "class", "struct", "union":
		s.typeWord = true
	case "namespace":
		s.namespace = true
	}
}

// attributes may stand in front of "(" in the head of a class.
var attributes = map[string]bool{"__attribute__": true, "__declspec": true, "alignas": true, "_Alignas": true, "(": true}

func (s *splitter) text(t ccsyntax.Token) []byte { return s.src[t.Pos.Offset:t.End] }

func (s *splitter) open(i int, previous ccsyntax.Token) {
	b := &block{parent: s.scope.block, open: i, parens: s.scope.parens, code: s.code[i], statement: len(s.statements)}

	if !b.code {
		s.scope = scope{block: b}

		switch string(s.text(previous)) {
		case ")", "else", "do", "const", "override", "noexcept":
			if b.parens == 0 {
				s.body = b
			}
		}

		return
	}

	if !s.inFunction() {
		linkage := previous.Kind == ccsyntax.TokenString // extern "C" {
		b.outer = !s.params && (s.typeWord || s.namespace || linkage)

		if !b.outer {
			s.current.weight = int32(s.size) // the head of a function is a part of it
		}
	}

	s.end(opens)
	s.scope = scope{block: b}
}

func (s *splitter) close() {
	b := s.scope.block
	if b == nil {
		s.end(closes)
		return
	}

	s.scope = scope{block: b.parent, parens: b.parens}

	if !b.code {
		if s.body == b {
			s.end(noBrace)
		}

		return
	}

	closing := len(s.statements)
	s.end(closes)
	s.statements[closing].partner = int32(b.statement)
	s.statements[b.statement].partner = int32(closing)
}

func (s *splitter) add(t ccsyntax.Token, text []byte) {
	if s.size == 0 {
		s.current.line, s.current.column = int32(t.Pos.Line), int32(t.Pos.Column)

		switch string(text) {
		case "else", "catch", "break", ";":
			s.current.continues = true
		}
	}

	s.current.endLine = int32(t.Pos.Line)

	if bytes.IndexByte(text, '\n') >= 0 {
		s.current.endLine += int32(bytes.Count(text, []byte("\n")))
		text = joinLines(text)
	}

	for i := range s.hashes {
		_, _ = s.hashes[i].Write(text)
		_ = s.hashes[i].WriteByte(0) // "a b" is not "ab"
	}

	if s.inFunction() && !s.inTable() {
		s.current.weight++
	}

	s.size++
	s.last = t
}

// joinLines removes what depends on the line breaks of the file from a token of several lines.
func joinLines(text []byte) []byte {
	text = bytes.ReplaceAll(text, []byte("\r\n"), []byte("\n"))
	return bytes.ReplaceAll(text, []byte("\\\n"), nil)
}

// end finishes the current statement, if there is one.
func (s *splitter) end(brace braceKind) {
	if s.size > 0 {
		s.current.brace, s.current.partner = brace, none
		s.current.digest = digest{s.hashes[0].Sum64(), s.hashes[1].Sum64()}
		s.statements = append(s.statements, s.current)
	}

	s.hashes[0].Reset()
	s.hashes[1].Reset()
	s.current, s.size = statement{}, 0
	s.typeWord, s.namespace, s.params = false, false, false
	s.last, s.body = ccsyntax.Token{}, nil
}
