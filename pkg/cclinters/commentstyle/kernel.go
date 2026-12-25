package commentstyle

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// tabWidth is the one of the kernel style.
const tabWidth = 8

var (
	license = regexp.MustCompile(`(?i)copyright|licen[sc]e|SPDX-`)
	// directive matches comments for tools, which may depend on their line.
	directive = regexp.MustCompile(`(?i)nolint|clang-format|cppcheck-suppress`)
)

// checkKernel wants this form, or the same with "/**" for kernel-doc:
//
//	/*
//	 * Text.
//	 */
//
// It reports the first line that differs. Not looked at are comments on one line, after something else
// on their line or in a preprocessor line, boxes, and the license at the top of the file.
func checkKernel(p *ccanalysis.Pass, t ccsyntax.Token, top bool) {
	text := t.Text(p.Src)
	if t.Directive || !t.FirstOnLine || !strings.Contains(text, "\n") || len(text) < 4 || !strings.HasSuffix(text, "*/") {
		return
	}

	if top && license.MatchString(text) {
		return
	}

	c := newComment(p.Src, t, text)
	if strings.Trim(c.indent, " \t") != "" || c.isBox() { // another comment is before it
		return
	}

	starred := c.wrongLine() == 0

	switch {
	case c.lines[0] != "":
		const message = "multi-line comment has text on the line of '%s'"

		if starred && !directive.MatchString(text) {
			p.ReportFix(t.Pos, t.Pos.Offset, t.End, c.fixed(), message, c.open)
		} else {
			p.Reportf(t.Pos, message, c.open)
		}
	case !starred:
		p.Reportf(c.position(c.wrongLine()), "line of a multi-line comment does not start with an aligned ' *'")
	case c.closing() != "":
		const message = "multi-line comment has text on the line of '*/'"

		pos := c.position(len(c.lines) - 1)
		if directive.MatchString(text) {
			p.Reportf(pos, message)
		} else {
			p.ReportFix(pos, t.Pos.Offset, t.End, c.fixed(), message)
		}
	}
}

// comment is a block comment of several lines.
type comment struct {
	start ccsyntax.Position
	// open is "/*" or "/**".
	open string
	// indent is what is before the comment on its line.
	indent string
	// eol is the line break after the first line.
	eol string
	// raw are the lines without line breaks; the first one without open, the last one without "*/".
	raw []string
	// lines are the same without white space at the end.
	lines []string
}

func newComment(src []byte, t ccsyntax.Token, text string) *comment {
	c := &comment{start: t.Pos, open: "/*", eol: "\n"}
	c.indent = string(src[bytes.LastIndexByte(src[:t.Pos.Offset], '\n')+1 : t.Pos.Offset])

	body := strings.TrimSuffix(text[2:], "*/")
	if strings.HasPrefix(body, "*") {
		c.open, body = "/**", body[1:]
	}

	if i := strings.IndexByte(body, '\n'); i > 0 && body[i-1] == '\r' {
		c.eol = "\r\n"
	}

	for line := range strings.SplitSeq(body, "\n") {
		c.raw = append(c.raw, strings.TrimSuffix(line, "\r"))
		c.lines = append(c.lines, strings.TrimRight(line, " \t\r\f\v"))
	}

	return c
}

// isBox reports whether the first line is a rule, such as "/*****" or "/* ------".
func (c *comment) isBox() bool {
	first := strings.TrimSpace(c.lines[0])
	return first != "" && strings.Trim(first, "*-=+#~_/\\|. \t") == ""
}

// wrongLine returns the index of the first line without an aligned star, or 0.
// The first line has none, and the last one needs none before "*/".
func (c *comment) wrongLine() int {
	last := len(c.lines) - 1

	for i := 1; i <= last; i++ {
		line := c.lines[i]
		if i == last && line == "" {
			line = c.raw[i] // the star is the one of "*/"
		} else {
			var ok bool
			if line, _, ok = strings.Cut(line, "*"); !ok {
				return i
			}
		}

		if line != c.indent+" " && (strings.TrimLeft(line, " \t") != "" || width(line) != width(c.indent)+1) {
			return i
		}
	}

	return 0
}

// closing returns the text before "*/" on the last line. "**/" is an old form of kernel-doc.
func (c *comment) closing() string {
	line := strings.TrimSpace(c.lines[len(c.lines)-1])
	if line == "*" {
		return ""
	}

	return line
}

// fixed returns the comment with "/*" and "*/" on their own lines. All other lines have a star.
func (c *comment) fixed() string {
	var b strings.Builder

	b.WriteString(c.open)

	if c.lines[0] != "" {
		b.WriteString(c.eol + c.indent + " *")

		if c.lines[0][0] != ' ' && c.lines[0][0] != '\t' {
			b.WriteByte(' ')
		}
	}

	last := len(c.lines) - 1

	b.WriteString(c.lines[0])

	for i := 1; i < last; i++ {
		b.WriteString(c.eol + c.raw[i])
	}

	b.WriteString(c.eol)

	if c.closing() == "" {
		b.WriteString(c.raw[last])
	} else {
		b.WriteString(c.lines[last] + c.eol + c.indent + " ")
	}

	b.WriteString("*/")

	return b.String()
}

// position returns the start of the text on line i of the comment.
func (c *comment) position(i int) ccsyntax.Position {
	line := c.raw[i]

	return ccsyntax.Position{
		Line:   c.start.Line + i,
		Column: len(line) - len(strings.TrimLeft(line, " \t")) + 1,
	}
}

// width returns the number of columns that white space takes.
func width(s string) int {
	n := 0

	for _, r := range s {
		if r == '\t' {
			n += tabWidth - n%tabWidth
		} else {
			n++
		}
	}

	return n
}
