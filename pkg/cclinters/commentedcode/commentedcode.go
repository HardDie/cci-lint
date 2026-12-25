// Package commentedcode is the commented-code linter: it finds code that was commented out.
//
// A comment, or a run of "//" comments on lines of their own, is reported once if at least one
// of its lines is code beyond doubt: it ends with ";" or a brace, it parses, and it is more than
// words with a semicolon. Not reported are documentation comments, comments with "@code" or a
// markdown fence, comments on preprocessor lines, examples after a sentence with a colon, math
// such as "r = m * v;", and an assignment after code on the same line, which explains that code.
package commentedcode

import (
	"bytes"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "commented-code"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.CommentedCodeSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.CommentedCode
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports comments that contain code.",
		Load: ccanalysis.LoadSyntax,
		Run:  func(p *ccanalysis.Pass) error { return run(p, s) },
	}
}

func run(p *ccanalysis.Pass, s config.CommentedCodeSettings) error {
	var (
		bodies []span
		listed bool
	)

	for _, c := range comments(p) {
		if !mayHaveCode(p.Src[c.start:c.end], s.WholeFile) {
			continue
		}

		// Most files have no such comment, so this waits until it is needed.
		if !listed {
			bodies, listed = functionBodies(p.Tree), true
		}

		inFunction := c.in(bodies)
		if !inFunction && !s.WholeFile {
			continue
		}

		text, stars := c.text(p.Src)

		f := finder{
			lang:       p.Lang,
			members:    !inFunction && p.Lang == ccsyntax.CPP,
			directives: s.WholeFile,
			trailing:   !c.tokens[0].FirstOnLine,
			written:    stars || !inFunction && c.tokens[0].Kind == ccsyntax.TokenBlockComment,
		}

		at, err := f.find(text)
		if err != nil {
			return err
		}

		if at >= 0 {
			p.Reportf(c.position(p.Src, at), "comment contains code, remove it")
		}
	}

	return nil
}

// span is a range of bytes.
type span struct{ start, end int }

func functionBodies(tree *ccsyntax.Tree) []span {
	var res []span

	for _, f := range cfunc.All(tree) {
		res = append(res, span{f.Body.Pos().Offset, f.Body.End().Offset})
	}

	return res
}

// comment is a block comment, or line comments that belong together.
type comment struct {
	span
	tokens []ccsyntax.Token
}

func (c *comment) in(spans []span) bool {
	for _, s := range spans {
		if s.start < c.start && c.end < s.end {
			return true
		}
	}

	return false
}

// comments returns the comments that may have code. Line comments on consecutive lines are one.
func comments(p *ccanalysis.Pass) []comment {
	var (
		res  []comment
		next int // the line where a "//" comment continues the last one
		used int // the last line with a token
	)

	for _, t := range p.Tokens() {
		alone := t.Kind == ccsyntax.TokenLineComment && t.FirstOnLine && t.Pos.Line > used
		text := p.Src[t.Pos.Offset:t.End]
		used = t.Pos.Line + bytes.Count(text, []byte("\n"))

		joins := alone && t.Pos.Line == next
		next = 0

		if !t.IsComment() || t.Directive || isDocumentation(text) {
			continue
		}

		if alone {
			next = used + 1
		}

		if joins {
			last := &res[len(res)-1]
			last.end = t.End
			last.tokens = append(last.tokens, t)
		} else {
			res = append(res, comment{span{t.Pos.Offset, t.End}, []ccsyntax.Token{t}})
		}
	}

	return res
}

// isDocumentation finds the marks of doxygen. "////" and "/***" are only decoration.
func isDocumentation(text []byte) bool {
	if len(text) < 4 {
		return false
	}

	switch string(text[:3]) {
	case "//!", "/*!":
		return true
	case "///":
		return text[3] != '/'
	case "/**":
		return text[3] != '*' && text[3] != '/'
	default:
		return false
	}
}

// mayHaveCode is a fast test that nearly all comments fail.
func mayHaveCode(text []byte, directives bool) bool {
	signs := ";{}"
	if directives {
		signs += "#"
	}

	if !bytes.ContainsAny(text, signs) {
		return false
	}

	for _, mark := range []string{"@code", `\code`, "```"} {
		if bytes.Contains(text, []byte(mark)) {
			return false
		}
	}

	return true
}

// text returns the comment with spaces instead of its marks, so that offsets stay. It also
// reports whether there was a "*" in front of the lines.
func (c *comment) text(src []byte) ([]byte, bool) {
	res := bytes.Clone(src[c.start:c.end])

	if c.tokens[0].Kind == ccsyntax.TokenBlockComment {
		blank(res[:2])

		if body := bytes.TrimSuffix(res, []byte("*/")); len(body) < len(res) {
			blank(res[len(body):])
		}

		return res, blankStars(res)
	}

	for _, t := range c.tokens {
		line := res[t.Pos.Offset-c.start : t.End-c.start]
		blank(line[:len(line)-len(bytes.TrimLeft(line, "/"))])
	}

	return res, false
}

// blankStars removes the "*" in front of the lines, if all lines have it. Otherwise it may be
// a pointer.
func blankStars(text []byte) bool {
	var stars []int

	offset := 0

	for line := range bytes.Lines(text) {
		trimmed := bytes.TrimLeft(line, " \t")

		switch {
		case offset == 0 || len(bytes.TrimSpace(line)) == 0:
		case trimmed[0] == '*':
			stars = append(stars, offset+len(line)-len(trimmed))
		default:
			return false
		}

		offset += len(line)
	}

	for _, i := range stars {
		text[i] = ' '
	}

	return len(stars) > 0
}

func blank(b []byte) {
	for i := range b {
		b[i] = ' '
	}
}

// position returns the place of an offset in the text of the comment.
func (c *comment) position(src []byte, offset int) ccsyntax.Position {
	first := c.tokens[0].Pos
	before := src[c.start : c.start+offset]

	pos := ccsyntax.Position{Offset: c.start + offset, Line: first.Line + bytes.Count(before, []byte("\n"))}
	if pos.Line == first.Line {
		return first
	}

	pos.Column = offset - bytes.LastIndexByte(before, '\n')

	return pos
}
