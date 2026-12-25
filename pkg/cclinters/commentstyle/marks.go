package commentstyle

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

var (
	// onlyLine matches comments that tools know only with "//": clang-format with a reason, PVS-Studio
	// and the class wizard of MFC. checkpatch wants an SPDX line in one form or the other, by file type.
	onlyLine = regexp.MustCompile(`^//(?: clang-format (?:on|off):|-V(?:\d|::)|\{\{|\}\}|\s*SPDX-License-Identifier:)`)
	// onlyBlock matches those known only with "/*": the words of lint, and "/*name=*/" before an
	// argument, which clang-tidy compares with the parameter.
	onlyBlock = regexp.MustCompile(`^/\*\s*(?:(?:NOTREACHED|FALLTHRU|FALLTHROUGH|ARGSUSED|VARARGS|LINTED|LINTLIBRARY|` +
		`PROTOTYPELIB|CONSTCOND|CONSTANTCONDITION|EMPTY)(?:\b|\d)|\w+\s*=\s*\*/$|SPDX-License-Identifier:)`)
	// forTool matches comments that work in both forms, but where each byte may matter.
	forTool = regexp.MustCompile(`(?i)nolint|clang-format|cppcheck-suppress|iwyu|^/[/*]\s*lint\b`)
)

// doxygen matches the comments that Doxygen reads, but not a rule such as "/*****" or "//////".
var doxygen = regexp.MustCompile(`^(?:/\*(?:\*(?:[^*/]|$)|!)|//(?:/(?:[^/]|$)|!))`)

// hasText matches lines that are more than a frame around the text, such as "//" or "// ======". Letters
// in other encodings than UTF-8 count.
var hasText = regexp.MustCompile(`[\pL\pN]|\x{FFFD}`)

// checkLength wants "//" if comment i has one line of text, and "/* */" if it has several.
func checkLength(p *ccanalysis.Pass, all [][]ccsyntax.Token, i int) {
	c := all[i]
	text := c[0].Text(p.Src)

	if doxygen.MatchString(text) {
		return
	}

	if c[0].Kind == ccsyntax.TokenBlockComment {
		if !strings.Contains(text, "\n") {
			wantLine(p, c[0], !hasNeighbor(p, all, i))
		}

		return
	}

	lines := 0

	for _, t := range c {
		text := t.Text(p.Src)
		if onlyLine.MatchString(text) || forTool.MatchString(text) {
			continue
		}

		for line := range strings.SplitSeq(text, "\n") {
			if hasText.MatchString(line) {
				lines++
			}
		}
	}

	if lines > 1 {
		wantBlock(p, c)
	}
}

// hasNeighbor reports whether there is another comment on the line before or after comment i. With
// "//" they would become one comment of several lines.
func hasNeighbor(p *ccanalysis.Pass, all [][]ccsyntax.Token, i int) bool {
	t := all[i][0]
	if !t.FirstOnLine {
		return false
	}

	if i > 0 {
		before := all[i-1]
		last := before[len(before)-1]

		if last.FirstOnLine && last.Pos.Line+strings.Count(last.Text(p.Src), "\n") == t.Pos.Line-1 {
			return true
		}
	}

	return i+1 < len(all) && all[i+1][0].FirstOnLine && all[i+1][0].Pos.Line == t.Pos.Line+1
}

// wantLine reports a block comment that could be a line comment: nothing follows it on its line,
// not even the backslash of a macro.
func wantLine(p *ccanalysis.Pass, t ccsyntax.Token, fix bool) {
	text := t.Text(p.Src)
	rest, _, _ := bytes.Cut(p.Src[t.End:], []byte("\n"))

	if len(text) < 4 || !strings.HasSuffix(text, "*/") || len(bytes.TrimSpace(rest)) > 0 || onlyBlock.MatchString(text) {
		return
	}

	const message = "use // instead of /* */"

	if body, ok := plain(text, text[2:len(text)-2]); ok && fix {
		p.ReportFix(t.Pos, t.Pos.Offset, t.End, "//"+body, message)
	} else {
		p.Reportf(t.Pos, message)
	}
}

// wantBlock reports a run of line comments. Only a single line gets a fix: several would better be
// one block, and how that should look is a matter of taste.
func wantBlock(p *ccanalysis.Pass, run []ccsyntax.Token) {
	i := slices.IndexFunc(run, func(t ccsyntax.Token) bool { return !onlyLine.MatchString(t.Text(p.Src)) })
	if i < 0 || isURL(p.Src, run[i]) {
		return
	}

	const message = "use /* */ instead of //"

	t := run[i]
	text := t.Text(p.Src)

	if body, ok := plain(text, text[2:]); ok && len(run) == 1 {
		p.ReportFix(t.Pos, t.Pos.Offset, t.End, "/*"+body+" */", message)
	} else {
		p.Reportf(t.Pos, message)
	}
}

// isURL reports whether the comment is the end of "http://" in an #error or the like.
func isURL(src []byte, t ccsyntax.Token) bool {
	return t.Directive && t.Pos.Offset > 0 && src[t.Pos.Offset-1] == ':'
}

// plain returns the body of a comment with white space in front and none at the end. It is false if
// the body can't get other marks: it is empty, has several lines or marks of its own, ends in
// a backslash (or its trigraph), or the comment is one for doxygen or another tool.
func plain(text, body string) (string, bool) {
	body = strings.TrimRight(body, " \t\r\f\v")

	if body == "" || strings.ContainsAny(body[:1], "/*!") || strings.Contains(body, "\n") ||
		strings.Contains(body, "/*") || strings.Contains(body, "*/") ||
		strings.HasSuffix(body, `\`) || strings.HasSuffix(body, "??/") || forTool.MatchString(text) {
		return "", false
	}

	if body[0] != ' ' && body[0] != '\t' {
		body = " " + body
	}

	return body, true
}
