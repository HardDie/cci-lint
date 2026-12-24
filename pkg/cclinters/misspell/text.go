package misspell

import (
	"bytes"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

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
		if b[i] == '\\' {
			n := escape(b[i:])
			i += n - 1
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
		b[0] = joint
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

// joint stands for a line continuation inside of a string.
const joint = 0

// checkText reports the misspelled words of text, which starts at pos.
func checkText(p *ccanalysis.Pass, pos ccsyntax.Position, text []byte, dict *dictionary) {
	for i := 0; i < len(text); {
		if isSpace(text[i]) {
			if text[i] == '\n' {
				pos.Line++
				pos.Offset += i + 1
				pos.Column = 1
				text = text[i+1:]
				i = 0

				continue
			}

			i++

			continue
		}

		end := i
		for end < len(text) && !isSpace(text[end]) {
			end++
		}

		if isProse(text[i:end]) {
			checkChunk(p, pos, text, i, end, dict)
		}

		i = end
	}
}

// isProse is false for paths, URLs, e-mail addresses, doxygen commands and command line options.
func isProse(chunk []byte) bool {
	return !bytes.ContainsAny(chunk, `/\@`) && (chunk[0] != '-' || len(chunk) == 1)
}

// checkChunk checks the words in text[start:end], which has no white space.
func checkChunk(p *ccanalysis.Pass, pos ccsyntax.Position, text []byte, start, end int, dict *dictionary) {
	for i := start; i < end; {
		if !isWordByte(text[i]) {
			i++
			continue
		}

		from := i
		plain := true

		for ; i < end && isWordByte(text[i]); i++ {
			plain = plain && (isLetter(text[i]) || text[i] == '\'')
		}

		if !plain || isCode(text[start:end], from-start, i-start) {
			continue
		}

		word := text[from:i]
		trimmed := bytes.TrimLeft(word, "'")
		from += len(word) - len(trimmed)
		word = bytes.TrimSuffix(bytes.TrimRight(trimmed, "'"), []byte("'s"))

		if len(word) == 0 {
			continue
		}

		if correction := dict.correct(string(word)); correction != "" {
			at := pos
			at.Offset += from
			at.Column += from
			p.Reportf(at, "`%s` is a misspelling of `%s`", word, correction)
		}
	}
}

// isCode reports whether the word chunk[from:to] looks like a name in code: a.b, a->b, a::b, f(),
// a[0], $a, %s, #a, &a, `a`.
func isCode(chunk []byte, from, to int) bool {
	before, after := chunk[:from], chunk[to:]

	if len(before) > 0 {
		switch before[len(before)-1] {
		case '$', '%', '#', '&', '`', joint:
			return true
		case '.':
			if len(before) > 1 && isWordByte(before[len(before)-2]) {
				return true
			}
		}

		if bytes.HasSuffix(before, []byte("->")) || bytes.HasSuffix(before, []byte("::")) {
			return true
		}
	}

	if len(after) == 0 {
		return false
	}

	switch after[0] {
	case '(', '[', joint:
		return true
	case '.':
		return len(after) > 1 && isWordByte(after[1])
	}

	return bytes.HasPrefix(after, []byte("->")) || bytes.HasPrefix(after, []byte("::"))
}

func isSpace(c byte) bool { return c == ' ' || c >= '\t' && c <= '\r' }

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

// isWordByte takes non-ASCII letters too: a part of a foreign word is not an English one.
func isWordByte(c byte) bool {
	return isLetter(c) || c >= '0' && c <= '9' || c == '_' || c == '\'' || c >= 0x80
}
