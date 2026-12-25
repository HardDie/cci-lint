// Package repeatedwords is the repeated-words linter: "the the" in comments and strings
// (golangci-lint analog: dupword).
//
// Few false reports matter more than finding all. Only a pair of words with lower-case ASCII
// letters counts, the first may have a capital: names such as "Duran Duran" are fine. These do not
// count: words with punctuation or more than one space between them, as in lists and tables; three
// or more in a row, as in "ha ha ha"; single letters except "a"; a pair before ";", "(" and the
// like, which is code.
//
// A pair that is all of the text, or that is in quotes, is a name or a value.
//
// A pair may also be on two lines of a comment, where it is easy to miss. There only words such as
// "the" and "of" count, which end no sentence: others are often a heading and the text under it.
package repeatedwords

import (
	"bytes"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/prose"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "repeated-words"

// fineWords are right twice in a row, as in "all that that function does", "long long" and "very very",
// or are values, as in "(a nil nil)".
var fineWords = []string{"bla", "blah", "far", "had", "if", "long", "many", "more", "much", "nil", "really", "that", "very"}

// joining are the words that count on two lines. They stand between others of the same sentence.
var joining = map[string]bool{
	"a": true, "an": true, "and": true, "are": true, "as": true, "at": true, "be": true, "but": true,
	"by": true, "can": true, "from": true, "has": true, "have": true, "in": true, "is": true, "it": true,
	"its": true, "not": true, "of": true, "on": true, "or": true, "our": true, "should": true, "the": true,
	"their": true, "this": true, "to": true, "was": true, "we": true, "were": true, "when": true,
	"which": true, "will": true, "with": true, "you": true, "your": true,
}

// New creates the linter; nil settings mean the defaults.
func New(settings *config.RepeatedWordsSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.RepeatedWords
	}

	ignored := map[string]bool{}
	for _, w := range fineWords {
		ignored[w] = true
	}

	for _, w := range settings.IgnoreWords {
		ignored[strings.ToLower(w)] = true
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports words that are written twice in a row in comments and strings.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			run(p, ignored)
			return nil
		},
	}
}

// chunk is text without white space.
type chunk struct {
	pos  ccsyntax.Position
	text string
	// next tells that it follows the chunk before it as in a sentence: after one space, or at the
	// start of the next line.
	next bool
	// newLine tells that it is the first one of its line.
	newLine bool
}

func run(p *ccanalysis.Pass, ignored map[string]bool) {
	var (
		chunks  []chunk
		comment bool
		last    ccsyntax.Token // of a run of line comments
	)

	flush := func() {
		check(p, chunks, comment, ignored)
		chunks = chunks[:0]
	}

	prose.Each(p.Src, p.Tokens(), func(t ccsyntax.Token, text []byte) {
		alone := t.Kind == ccsyntax.TokenLineComment && t.FirstOnLine
		goesOn := alone && last.Pos.Line > 0 && isNextLine(p.Src[last.End:t.Pos.Offset])

		if !goesOn {
			flush()
		}

		comment = t.IsComment()
		chunks = split(chunks, t.Pos, text, comment)

		last = ccsyntax.Token{}
		if alone {
			last = t
		}
	})

	flush()
}

// isNextLine reports whether between has one line break and no code.
func isNextLine(between []byte) bool {
	return len(bytes.TrimSpace(between)) == 0 && bytes.Count(between, []byte("\n")) == 1
}

// split adds the chunks of text, which starts at pos.
func split(chunks []chunk, pos ccsyntax.Position, text []byte, comment bool) []chunk {
	for n, line := range bytes.SplitAfter(text, []byte("\n")) {
		if n > 0 {
			pos.Line++
			pos.Column = 1
		}

		var (
			first = true
			end   = 0 // of the chunk before
		)

		for i := 0; i < len(line); {
			if isSpace(line[i]) {
				i++
				continue
			}

			from := i
			for i < len(line) && !isSpace(line[i]) {
				i++
			}

			word := string(line[from:i])
			if first && n > 0 && comment && word == "*" { // the left edge of a block comment
				continue
			}

			at := pos
			at.Offset += from
			at.Column += from

			next := line[max(from-1, 0)] == ' ' && from-end == 1
			if first {
				next = comment && len(chunks) > 0 && chunks[len(chunks)-1].pos.Line == pos.Line-1
			}

			chunks = append(chunks, chunk{pos: at, text: word, next: next, newLine: first})
			first, end = false, i
		}

		pos.Offset += len(line)
	}

	return chunks
}

// fixable are the joining words that are never right twice in a row. For the others there is no fix:
// "in state state" may be about a variable, and "what it is is not clear" is good English.
var fixable = map[string]bool{
	"a": true, "an": true, "and": true, "from": true, "of": true, "or": true, "our": true, "the": true,
	"their": true, "to": true, "with": true, "your": true,
}

// quotes are the marks around a name or a value in text.
const quotes = "\"'"

func check(p *ccanalysis.Pass, chunks []chunk, comment bool, ignored map[string]bool) {
	const message = "word '%s' is repeated"

	for i := 1; i < len(chunks); i++ {
		first, second := chunks[i-1], chunks[i]
		if !second.next {
			continue
		}

		word, ok := lastWord(first.text)
		if !ok {
			continue
		}

		again, after := firstWord(second.text)
		if again == "" || again != strings.ToLower(word[:1])+word[1:] || ignored[again] || !endsWord(after) {
			continue
		}

		if second.newLine && !joining[again] {
			continue
		}

		// Letters as in "a a b b".
		if len(again) == 1 && (again != "a" || i > 1 && len(chunks[i-2].text) == 1 ||
			i+1 < len(chunks) && len(chunks[i+1].text) == 1) {
			continue
		}

		// "@param size size of the list"
		if i > 1 && first.next && strings.ContainsAny(chunks[i-2].text[:1], `@\`) {
			continue
		}

		// A name or a value: the pair is all there is, or it is in quotes.
		isQuoted := strings.ContainsAny(first.text[:1], quotes) && strings.ContainsAny(after, quotes)
		if isQuoted || len(chunks) == 2 && !joining[again] {
			continue
		}

		// Three in a row.
		if i > 1 && first.next && strings.EqualFold(strings.TrimLeft(chunks[i-2].text, openers), again) ||
			i+1 < len(chunks) && after == "" && chunks[i+1].next && beginsWith(chunks[i+1].text, again) {
			continue
		}

		// No fix in a string either: it is a part of what the program does.
		start, end := first.pos.Offset+len(first.text), second.pos.Offset+len(again)

		switch {
		case !comment || !fixable[again]:
			p.Reportf(second.pos, message, again)
			continue
		case second.newLine:
			// The line break stays, so the word goes with the space after it.
			start, end = second.pos.Offset, end+1
			if after != "" || i+1 == len(chunks) || chunks[i+1].newLine || !chunks[i+1].next {
				p.Reportf(second.pos, message, again)
				continue
			}
		}

		p.ReportFix(second.pos, start, end, "", message, again)
	}
}

// openers may stand before a word in a sentence.
const openers = "(\"'"

// lastWord returns the word that text is, after an opening bracket or quote.
func lastWord(text string) (string, bool) {
	word := strings.TrimLeft(text, openers)
	if word == "" || !isLower(word[1:]) || !isLower(strings.ToLower(word[:1])) {
		return "", false
	}

	return word, true
}

// firstWord returns the lower-case letters at the start of text and the rest.
func firstWord(text string) (word, after string) {
	n := 0
	for n < len(text) && isLower(text[n:n+1]) {
		n++
	}

	return text[:n], text[n:]
}

func beginsWith(text, word string) bool {
	first, _ := firstWord(text)
	return first == word
}

// endsWord reports whether after can follow a word in a sentence.
func endsWord(after string) bool { return strings.Trim(after, ".,:!?)\"'") == "" }

func isLower(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r < 'a' || r > 'z' }) < 0
}

func isSpace(c byte) bool { return c == ' ' || c >= '\t' && c <= '\r' }
