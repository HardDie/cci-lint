// Package blockheader finds the standard header comments of the id Software style: a block
// comment with text between two lines of "=".
//
//	/*
//	====================
//	Name
//
//	  Description
//	====================
//	*/
package blockheader

import (
	"regexp"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

const (
	// minRuler is the lowest number of "=" in a ruler. The style shows 20 and 79, real code has all lengths.
	minRuler = 4
	// maxBlank is the number of blank lines after which a comment is not about the code below.
	maxBlank = 2
)

// Header is a standard header comment.
type Header struct {
	// Lines are the lines between the rulers without white space around them; blank ones are left out.
	Lines []string
	// Start and End are the offsets of the comment.
	Start, End int
}

// File has the headers of one file.
type File struct {
	src     []byte
	tokens  []ccsyntax.Token
	headers []*Header
	// license is the offset of the license comment, or -1.
	license int
}

// New finds the headers in the file of p.
func New(p *ccanalysis.Pass) *File {
	f := &File{src: p.Src, tokens: p.Tokens(), license: -1}

	for i, t := range f.tokens {
		if t.Kind != ccsyntax.TokenBlockComment {
			continue
		}

		text := t.Text(p.Src)
		if i == 0 && licenseText.MatchString(text) {
			f.license = t.Pos.Offset
			continue // often has the same shape
		}

		if lines, ok := parse(text); ok {
			f.headers = append(f.headers, &Header{Lines: lines, Start: t.Pos.Offset, End: t.End})
		}
	}

	return f
}

var licenseText = regexp.MustCompile(`(?i)copyright|licen[sc]e|rights reserved`)

// parse returns the lines between the rulers.
func parse(comment string) ([]string, bool) {
	comment = strings.TrimSuffix(strings.TrimPrefix(comment, "/*"), "*/")

	var lines []string

	for line := range strings.Lines(comment) {
		line = strings.TrimSpace(line)
		// Some write a "*" before each line.
		if line = strings.TrimSpace(strings.TrimPrefix(line, "*")); line != "" {
			lines = append(lines, line)
		}
	}

	if len(lines) < 2 || !isRuler(lines[0]) || !isRuler(lines[len(lines)-1]) {
		return nil, false
	}

	return lines[1 : len(lines)-1], true
}

func isRuler(line string) bool {
	return len(line) >= minRuler && strings.Trim(line, "=") == ""
}

// Last returns the last header before offset, whatever is between, or nil.
func (f *File) Last(offset int) *Header {
	i, _ := slices.BinarySearchFunc(f.headers, offset, func(h *Header, o int) int { return h.Start - o })
	if i == 0 {
		return nil
	}

	return f.headers[i-1]
}

// Above looks at the comments directly above the code at offset. It returns the nearest header
// among them, or nil, and whether another comment is nearer.
//
// Only comments and the lines of #if and the like can be between. Not looked at are the license,
// comments behind code, comments for tools and those without words.
func (f *File) Above(offset int) (h *Header, other bool) {
	i, _ := slices.BinarySearchFunc(f.tokens, offset, func(t ccsyntax.Token, o int) int { return t.Pos.Offset - o })
	if i == len(f.tokens) {
		return nil, false
	}

	below := f.tokens[i].Pos.Line

	for i--; i >= 0; i-- {
		t := f.tokens[i]

		if t.Directive {
			for i > 0 && (!f.tokens[i].FirstOnLine || !f.tokens[i].Is(f.src, "#")) {
				i--
			}

			if !conditional[f.tokens[i+1].Text(f.src)] {
				break
			}

			below = f.tokens[i].Pos.Line

			continue
		}

		text := t.Text(f.src)
		last := t.Pos.Line + strings.Count(text, "\n")

		if !t.IsComment() || !t.FirstOnLine || t.Pos.Offset == f.license || below-last-1 > maxBlank {
			break
		}

		below = t.Pos.Line

		if last := f.Last(offset); last != nil && last.Start == t.Pos.Offset {
			return last, other
		}

		if !toolComment.MatchString(text) && letters.MatchString(text) {
			other = true
		}
	}

	return nil, other
}

var (
	conditional = map[string]bool{
		"if": true, "ifdef": true, "ifndef": true, "elif": true, "elifdef": true, "elifndef": true,
		"else": true, "endif": true,
	}
	letters     = regexp.MustCompile(`\pL`)
	toolComment = regexp.MustCompile(`^/[/*]\s*(?i:nolint|clang-format|cppcheck-suppress)`)
)

// Start returns the offset where the declaration of n starts, "template <...>" and
// extern "C" included.
func Start(n ccsyntax.Node) int {
	for {
		switch p := n.Parent(); p.Kind() {
		case "template_declaration", "linkage_specification", "declaration":
			n = p
		default:
			return n.Pos().Offset
		}
	}
}
