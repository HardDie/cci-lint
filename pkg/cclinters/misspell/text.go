package misspell

import (
	"bytes"

	"github.com/HardDie/cci-lint/pkg/cclinters/internal/prose"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

type reportFunc func(pos ccsyntax.Position, word, correction string)

// checkText reports the misspelled words of text, which starts at pos.
func checkText(pos ccsyntax.Position, text []byte, dict *dictionary, report reportFunc) {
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
			checkChunk(pos, text, i, end, dict, report)
		}

		i = end
	}
}

// isProse is false for paths, URLs, e-mail addresses, doxygen commands and command line options.
func isProse(chunk []byte) bool {
	return !bytes.ContainsAny(chunk, `/\@`) && (chunk[0] != '-' || len(chunk) == 1)
}

// checkChunk checks the words in text[start:end], which has no white space.
func checkChunk(pos ccsyntax.Position, text []byte, start, end int, dict *dictionary, report reportFunc) {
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
			report(at, string(word), correction)
		}
	}
}

// isCode reports whether the word chunk[from:to] looks like a name in code: a.b, a->b, a::b, f(),
// a[0], $a, %s, #a, &a, `a`.
func isCode(chunk []byte, from, to int) bool {
	before, after := chunk[:from], chunk[to:]

	if len(before) > 0 {
		switch before[len(before)-1] {
		case '$', '%', '#', '&', '`', prose.Joint:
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
	case '(', '[', prose.Joint:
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
