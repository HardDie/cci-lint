// Package prose finds the text for people in a file: comments and strings.
package prose

import (
	"bytes"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// Each calls fn for the comments and the strings in tokens, which come from Lex(_, src). In text,
// all that is not prose is blanked, such as comment marks, quotes and escapes, but nothing moves:
// text[i] is src[t.Pos.Offset+i]. It is only valid until fn returns.
//
// Strings in directives are left out if they are file names and the like.
func Each(src []byte, tokens []ccsyntax.Token, fn func(t ccsyntax.Token, text []byte)) {
	var (
		buf       []byte
		directive string
		prev      ccsyntax.Token
	)

	for _, t := range tokens {
		switch {
		case t.IsComment():
			buf = append(buf[:0], src[t.Pos.Offset:t.End]...)
			blankCommentMarks(buf)
			fn(t, buf)

			continue
		case t.Directive && t.FirstOnLine && t.Is(src, "#"):
			directive = ""
		case t.Directive && prev.FirstOnLine && prev.Is(src, "#"):
			directive = t.Text(src)
		case t.Kind == ccsyntax.TokenString && (!t.Directive || hasProse(directive)):
			buf = append(buf[:0], src[t.Pos.Offset:t.End]...)
			blankStringMarks(buf)
			fn(t, buf)
		}

		prev = t
	}
}

// hasProse tells directives whose strings are for people from those with file names and the like.
func hasProse(directive string) bool {
	switch directive {
	case "define", "error", "warning":
		return true
	default:
		return false
	}
}

// The functions below overwrite what is not text and keep its length, so that positions stay right.

func blank(b []byte) {
	for i := range b {
		if b[i] != '\n' {
			b[i] = ' '
		}
	}
}

// blankCommentMarks blanks the marks at both ends. A "/" elsewhere belongs to a path.
func blankCommentMarks(b []byte) {
	blank(b[:len(b)-len(bytes.TrimLeft(b, "/*!<"))])

	if bytes.HasSuffix(b, []byte("*/")) {
		blank(b[len(b)-2:])
	}
}

// blankStringMarks blanks the prefix, the quotes and the escapes of a string literal.
func blankStringMarks(b []byte) {
	open := bytes.IndexByte(b, '"')
	if open < 0 {
		return
	}

	if open > 0 && b[open-1] == 'R' {
		if paren := bytes.IndexByte(b, '('); paren >= 0 {
			blank(b[:paren+1])
		}

		if paren := bytes.LastIndexByte(b, ')'); paren >= 0 {
			blank(b[paren:])
		}

		return
	}

	blank(b[:open+1])

	for i := open + 1; i < len(b); i++ {
		switch b[i] {
		case '\\':
			n := escape(b[i:])
			i += n - 1
		case '"':
			blank(b[i : i+1])
		}
	}
}

// escape overwrites the escape sequence at the start of b and returns its length.
func escape(b []byte) int {
	if len(b) == 1 {
		blank(b)
		return 1
	}

	n := 2

	switch c := b[1]; {
	case c == '\n' || c == '\r':
		b[0] = Joint
		return 1
	case c == '\\':
		return n // stays, as in a Windows path
	case c == 'x':
		n += digits(b[2:], len(b), isHex)
	case c == 'u':
		n += digits(b[2:], 4, isHex)
	case c == 'U':
		n += digits(b[2:], 8, isHex)
	case c >= '0' && c <= '7':
		n += digits(b[2:], 2, func(c byte) bool { return c >= '0' && c <= '7' })
	default:
		blank(b[:n])
		return n
	}

	// It may be a letter, and then the rest is not a whole word: "\351ther".
	for i := range n {
		b[i] = '_'
	}

	return n
}

func digits(b []byte, limit int, is func(byte) bool) int {
	n := 0
	for n < len(b) && n < limit && is(b[n]) {
		n++
	}

	return n
}

func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// Joint stands for a line continuation inside of a string, in the text for the callback of Each.
const Joint = 0
