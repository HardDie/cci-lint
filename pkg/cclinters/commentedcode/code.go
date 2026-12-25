package commentedcode

import (
	"bytes"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// finder looks for code in the text of one comment.
type finder struct {
	lang ccsyntax.Language
	// members also accepts what may only stand in a class.
	members bool
	// directives also accepts preprocessor lines.
	directives bool
	// trailing means that code is before the comment on its line.
	trailing bool
	// written means that code after a sentence is an example.
	written bool
}

// find returns the offset of the first line that is code, or -1.
func (f finder) find(text []byte) (int, error) {
	lines := splitLines(ccsyntax.Lex(f.lang, text))

	for i, line := range lines {
		if f.isProse(text, line) {
			return -1, nil
		}

		if line[0].Is(text, "#") {
			if f.directives && isDirective(text, line) {
				return line[0].Pos.Offset, nil
			}

			continue
		}

		code := statement(text, lines[i:])
		if code == nil {
			continue
		}

		// "return value;" may be the end of a sentence, but not without one.
		if len(lines) == 1 && len(code) == 3 && code[0].Is(text, "return") {
			return code[0].Pos.Offset, nil
		}

		found, err := f.isCode(text, code)
		if err != nil {
			return -1, err
		}

		if found {
			return code[0].Pos.Offset, nil
		}
	}

	return -1, nil
}

// isProse finds a line that says that the next ones are no old code.
func (f finder) isProse(text []byte, line []ccsyntax.Token) bool {
	switch last := line[len(line)-1]; {
	case line[0].Is(text, "#"):
		return false
	case last.Is(text, ":"): // "Use it like this:"
		return isSentence(text, line)
	case !f.written:
		return false
	}

	return isBanner(text, line) || !endsCode(text, line) && isSentence(text, line)
}

// isBanner finds a line such as "======".
func isBanner(text []byte, line []ccsyntax.Token) bool {
	first := line[0].Text(text)

	return len(line) > 2 && line[0].Kind == ccsyntax.TokenPunct && line[1].Is(text, first) && line[2].Is(text, first)
}

func endsCode(text []byte, line []ccsyntax.Token) bool {
	switch text[line[len(line)-1].Pos.Offset] {
	case ';', '{', '}':
		return true
	default:
		return false
	}
}

// splitLines groups the tokens by line and leaves out comments in the comment.
func splitLines(tokens []ccsyntax.Token) [][]ccsyntax.Token {
	var (
		res  [][]ccsyntax.Token
		last int
	)

	for _, t := range tokens {
		switch {
		case t.IsComment():
		case t.Pos.Line == last:
			res[len(res)-1] = append(res[len(res)-1], t)
		default:
			res = append(res, []ccsyntax.Token{t})
			last = t.Pos.Line
		}
	}

	return res
}

// statement returns the tokens of the first line, and of the next ones while a parenthesis is
// open. It returns nil if that can't be code.
func statement(text []byte, lines [][]ccsyntax.Token) []ccsyntax.Token {
	const maxLines = 20

	var (
		res   []ccsyntax.Token
		depth int
	)

	for _, line := range lines[:min(len(lines), maxLines)] {
		words := 0

		for _, t := range line {
			switch {
			case t.Kind == ccsyntax.TokenOther:
				return nil
			case t.Kind != ccsyntax.TokenIdent || keywords[t.Text(text)]:
				words = 0
			case words == 2: // three words in a row are a sentence
				return nil
			default:
				words++
			}

			switch text[t.Pos.Offset] {
			case '(':
				depth++
			case ')':
				depth--
			}
		}

		res = append(res, line...)

		if depth <= 0 {
			break
		}
	}

	if !endsCode(text, res) {
		return nil
	}

	// The rest of an "if" from the lines before.
	for len(res) > 0 && (res[0].Is(text, "}") || res[0].Is(text, "else")) {
		res = res[1:]
	}

	if depth != 0 || len(res) < 2 {
		return nil
	}

	return res
}

// isCode parses the tokens as statements, or as members of a class.
func (f finder) isCode(text []byte, code []ccsyntax.Token) (bool, error) {
	var (
		src  = bytes.Clone(text[code[0].Pos.Offset:code[len(code)-1].End])
		open int
	)

	for _, t := range code {
		switch at := t.Pos.Offset - code[0].Pos.Offset; src[at] {
		case '{':
			open++
		case '}':
			if open == 0 {
				src[at] = ' '
			} else {
				open--
			}
		}
	}

	// The lines after this one have the other braces.
	if open > 0 {
		src = append(src, strings.Repeat("}", open)+";"...)
	}

	wrappers := []string{"void f(void) {"}
	if f.members {
		wrappers = append(wrappers, "struct s {")
	}

	for _, w := range wrappers {
		tree, err := ccsyntax.Parse(f.lang, []byte(w+"\n"+string(src)+"\n};"))
		if err != nil {
			return false, err
		}

		found := !tree.HasError() && f.allCode(tree)
		tree.Close()

		if found {
			return true, nil
		}
	}

	return false, nil
}

// allCode reports whether each statement in the wrapper is code.
func (f finder) allCode(tree *ccsyntax.Tree) bool {
	var body ccsyntax.Node

	tree.Root().Inspect(func(n ccsyntax.Node) bool {
		if body.IsZero() && (n.Kind() == "compound_statement" || n.Kind() == "field_declaration_list") {
			body = n
		}

		return body.IsZero()
	})

	found := false

	for c := range body.Children() {
		if !c.IsNamed() || c.Kind() == "comment" || c.Text() == ";" {
			continue
		}

		if !isCertain(c) || f.trailing && isAssignment(c) {
			return false
		}

		found = true
	}

	return found
}

// isAssignment finds what explains the code before it: "x = Sqrt(y); // x = y^0.5;".
func isAssignment(n ccsyntax.Node) bool {
	for c := range n.Children() {
		return n.Kind() == "expression_statement" && c.Kind() == "assignment_expression"
	}

	return false
}

// isDirective tells a preprocessor line from a sentence that starts with "#if".
func isDirective(text []byte, line []ccsyntax.Token) bool {
	if len(line) < 2 {
		return false
	}

	args := line[2:]

	switch line[1].Text(text) {
	case "include":
		return len(args) == 1 && args[0].Kind == ccsyntax.TokenHeaderName
	case "ifdef", "ifndef", "undef":
		return len(args) == 1 && args[0].Kind == ccsyntax.TokenIdent
	case "else", "endif":
		return len(args) == 0
	case "define", "if", "elif", "pragma":
		return len(args) > 0 && !isSentence(text, args)
	default:
		return false
	}
}

// isSentence looks for two plain words in a row.
func isSentence(text []byte, tokens []ccsyntax.Token) bool {
	last := false

	for _, t := range tokens {
		word := t.Text(text)
		plain := t.Kind == ccsyntax.TokenIdent && isPlainWord(word) && !keywords[word]

		if plain && last || t.Kind == ccsyntax.TokenOther || word == "#" {
			return true
		}

		last = plain
	}

	return false
}
