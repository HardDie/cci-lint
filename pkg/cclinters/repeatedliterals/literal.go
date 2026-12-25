package repeatedliterals

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// literal is a number, or a string whose adjacent parts are joined.
type literal struct {
	number bool
	raw    bool
	// prefix is the encoding, such as "L"; suffix is the one of a user-defined literal.
	prefix, suffix string
	// content is as written, without the quotes and line continuations.
	content string
}

// maxShown is the number of characters of a string in the message.
const maxShown = 40

var (
	splices    = strings.NewReplacer("\\\n", "", "\\\r\n", "")
	separators = strings.NewReplacer("'", "")

	escape = regexp.MustCompile(`\\(?:x[0-9a-fA-F]+|u[0-9a-fA-F]{4}|U[0-9a-fA-F]{8}|[0-7]{1,3}|.)`)

	// The conversions of printf, scanf and strftime, and the fields of std::format.
	format = regexp.MustCompile(`%(?:[0-9]+\$)?[-+#0-9.*']*(?:hh|h|ll|l|j|z|t|L|q|w|I64|I32)?[a-zA-Z%\[]|\{[0-9]*(?::[^{}"]*)?\}`)

	integerSuffix = regexp.MustCompile(`[uUlLzZ]+$`)
	floatSuffix   = regexp.MustCompile(`[fFlL]$`)
)

// parseString reads one string token; false means that it has no end.
func parseString(text string) (literal, bool) {
	open := strings.IndexByte(text, '"')
	if open < 0 {
		return literal{}, false
	}

	prefix, isRaw := strings.CutSuffix(text[:open], "R")
	if isRaw {
		from, to := strings.IndexByte(text, '('), strings.LastIndexByte(text, ')')
		if from < 0 || to < from {
			return literal{}, false
		}

		return literal{raw: true, prefix: prefix, content: text[from+1 : to]}, true
	}

	content, closed := strings.CutSuffix(splices.Replace(text[open+1:]), `"`)

	return literal{prefix: splices.Replace(prefix), content: content}, closed
}

func parseNumber(text string) literal {
	return literal{number: true, content: separators.Replace(splices.Replace(text))}
}

// join adds the next part of a string; false means that the parts do not fit.
func (l *literal) join(next literal) bool {
	if l.raw != next.raw || l.prefix != "" && next.prefix != "" && l.prefix != next.prefix {
		return false
	}

	if l.prefix == "" {
		l.prefix = next.prefix
	}

	l.content += next.content

	return true
}

// key is equal for the same literals only.
func (l literal) key() string {
	if l.number {
		return strings.ToLower(l.content)
	}

	return l.quote(l.content)
}

func (l literal) quote(content string) string {
	if l.raw {
		return l.prefix + `R"(` + content + `)"` + l.suffix
	}

	return l.prefix + `"` + content + `"` + l.suffix
}

// String is for the message.
func (l literal) String() string {
	if l.number {
		return "number " + l.content
	}

	shown, isCut := l.content, false
	if i := strings.IndexAny(shown, "\r\n"); i >= 0 {
		shown, isCut = shown[:i], true
	}

	if chars := []rune(shown); len(chars) > maxShown {
		shown, isCut = string(chars[:maxShown]), true
	}

	if isCut {
		shown += "..."
	}

	return "string " + l.quote(shown)
}

// length counts characters; an escape sequence is one.
func (l literal) length() int { return utf8.RuneCountInString(l.plain("_")) }

// isName is true for keys, paths, options and the like. It is false for separators, for values such
// as "0 0 1", and for messages: text of three words or more, or with a line break at the end.
func (l literal) isName() bool {
	const messageWords = 3

	text := l.plain(" ")

	return strings.ContainsFunc(text, unicode.IsLetter) &&
		len(strings.Fields(text)) < messageWords &&
		!strings.HasSuffix(l.content, "\n") && (l.raw || !strings.HasSuffix(l.content, `\n`))
}

func (l literal) plain(replacement string) string {
	if l.raw {
		return l.content
	}

	return escape.ReplaceAllLiteralString(l.content, replacement)
}

// isFormat reports whether the string is a format: it is read together with the arguments, and
// compilers check it only as a literal.
func (l literal) isFormat() bool { return format.MatchString(l.content) }

// isTrivial is true for numbers that explain themselves: 0 to 10, 0.5, 255, and powers of 2 and 10 up to 1024.
func isTrivial(number string) bool {
	trivial := []float64{0.5, 16, 32, 64, 100, 128, 255, 256, 512, 1000, 1024}

	if n, err := strconv.ParseUint(integerSuffix.ReplaceAllString(number, ""), 0, 64); err == nil {
		return n <= 10 || slices.Contains(trivial, float64(n))
	}

	f, err := strconv.ParseFloat(floatSuffix.ReplaceAllString(number, ""), 64)

	return err == nil && (f <= 10 && f == float64(int(f)) || slices.Contains(trivial, f))
}

// isPlainNumber is false for pieces of assembly and macro tricks, which are no numbers.
func isPlainNumber(src []byte, t ccsyntax.Token) bool {
	c := src[t.Pos.Offset]
	return t.Kind == ccsyntax.TokenNumber && (c >= '0' && c <= '9' || c == '.')
}
