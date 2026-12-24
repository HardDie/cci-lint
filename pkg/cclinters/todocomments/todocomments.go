// Package todocomments reports TODO, FIXME and similar comments (golangci-lint analog: godox).
package todocomments

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// maxText is the highest number of characters of the comment in a message.
const maxText = 80

// New returns the linter for the given settings.
func New(settings *config.TodoCommentsSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.TodoComments
	}

	var keywords []string

	for _, k := range settings.Keywords {
		if k = strings.TrimLeft(strings.TrimSpace(k), `\@`); k != "" {
			keywords = append(keywords, k)
		}
	}

	return &ccanalysis.Analyzer{
		Name: "todo-comments",
		Doc:  "Reports comments that start with TODO, FIXME and similar keywords.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			for _, tok := range p.Tokens() {
				if tok.IsComment() {
					checkComment(p, tok, keywords)
				}
			}

			return nil
		},
	}
}

func checkComment(p *ccanalysis.Pass, tok ccsyntax.Token, keywords []string) {
	text := p.Src[tok.Pos.Offset:tok.End]
	if tok.Kind == ccsyntax.TokenBlockComment {
		text = bytes.TrimSuffix(text, []byte("*/"))
	}

	pos := tok.Pos

	for line := range bytes.Lines(text) {
		if start := find(line, keywords); start >= 0 {
			at := pos
			at.Offset += start
			at.Column += start
			p.Reportf(at, "%s", shorten(line[start:]))
		}

		pos.Offset += len(line)
		pos.Line++
		pos.Column = 1
	}
}

// find returns the offset of a keyword at the start of a comment line, or -1.
func find(line []byte, keywords []string) int {
	// Comment marks, the "*" of block comments, doxygen's "!" and "<", and list bullets.
	start := len(line) - len(bytes.TrimLeft(line, " \t/*!<-"))
	command := false

	if start < len(line) && (line[start] == '\\' || line[start] == '@') {
		command = true
		start++
	}

	rest := line[start:]

	for _, k := range keywords {
		if len(rest) < len(k) || !strings.EqualFold(string(rest[:len(k)]), k) {
			continue
		}

		after := rest[len(k):]
		if !endsWord(k, after) {
			continue
		}

		// In another case than configured it may be prose: "todo list", "xxx bytes".
		if command || string(rest[:len(k)]) == k || isMarked(after) {
			return start
		}
	}

	return -1
}

// endsWord reports whether the keyword is a whole word. "XXX-XXX" and "TODO.txt" are not.
func endsWord(keyword string, after []byte) bool {
	last, _ := utf8.DecodeLastRuneInString(keyword)
	if !isWord(last) {
		return true
	}

	next, size := utf8.DecodeRune(after)
	if size == 0 {
		return true
	}

	if strings.ContainsRune("-./", next) {
		next, _ = utf8.DecodeRune(after[size:])
	}

	return !isWord(next)
}

func isWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// isMarked reports whether what follows the keyword shows that it is one: "todo:", "todo(name)" or nothing.
func isMarked(after []byte) bool {
	after = bytes.TrimSpace(after)
	return len(after) == 0 || after[0] == ':' || after[0] == '('
}

func shorten(text []byte) string {
	s := strings.Join(strings.Fields(strings.ToValidUTF8(string(text), "?")), " ")
	s = strings.TrimSuffix(s, ` \`) // a continued line

	if utf8.RuneCountInString(s) <= maxText {
		return s
	}

	return strings.TrimSpace(string([]rune(s)[:maxText])) + "..."
}
