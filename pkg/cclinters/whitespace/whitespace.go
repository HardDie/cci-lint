// Package whitespace reports white space that nobody needs: at the end of lines and files,
// and at the edges of blocks.
package whitespace

import (
	"bytes"
	"strconv"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// New returns the whitespace linter; nil settings mean the default ones.
func New(settings *config.WhitespaceSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.Whitespace
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: "whitespace",
		Doc:  "Reports trailing white space, blank lines at the edges of blocks and wrong ends of files.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			c := &checker{WhitespaceSettings: s, p: p, cursor: cursor{src: p.Src, tokens: p.Tokens()}}
			c.run()

			return nil
		},
	}
}

type checker struct {
	config.WhitespaceSettings
	p *ccanalysis.Pass
	cursor
	// blank lines seen since the last other line; the first one is at runStart.
	blank    int
	runStart ccsyntax.Position
	// before is what is in front of the run.
	before context
}

// context is what the tokens say about the start of a line.
type context struct {
	// inside is the string or comment that goes over the start of the line; Kind 0 for none.
	inside ccsyntax.Token
	// prev is the last token before the line; Kind 0 for none.
	prev ccsyntax.Token
	// block means that prev is the "{" of a block.
	block bool
}

func (c *checker) run() {
	src := c.p.Src
	if len(src) == 0 {
		return
	}

	line := 1

	for start := 0; start < len(src); line++ {
		end := len(src)
		if i := bytes.IndexByte(src[start:], '\n'); i >= 0 {
			end = start + i
		}

		// A line may end with several "\r" after a bad conversion.
		text := bytes.TrimRight(src[start:end], "\r")
		trimmed := bytes.TrimRight(text, " \t")

		if len(trimmed) > 0 && c.blank > 0 {
			c.endRun(start, line)
			c.blank = 0
		}

		if len(trimmed) < len(text) {
			c.trailing(ccsyntax.Position{Offset: start + len(trimmed), Line: line, Column: len(trimmed) + 1}, trimmed)
		}

		if len(trimmed) == 0 {
			if c.blank == 0 {
				c.runStart = ccsyntax.Position{Offset: start, Line: line, Column: 1}
				c.before = c.context(start)
			}

			c.blank++
		}

		start = end + 1
	}

	c.endOfFile(line - 1)
}

func (c *checker) trailing(pos ccsyntax.Position, text []byte) {
	if !c.Trailing {
		return
	}

	inside := c.context(pos.Offset).inside
	if inside.Kind == ccsyntax.TokenString {
		return // a raw string: the spaces are part of the value
	}

	// Compilers disagree on whether such a line is continued.
	if bytes.HasSuffix(text, []byte(`\`)) && inside.Kind != ccsyntax.TokenBlockComment {
		c.p.Reportf(pos, "trailing whitespace after '\\' may break the line continuation")
		return
	}

	end := pos.Offset + len(c.p.Src[pos.Offset:]) - len(bytes.TrimLeft(c.p.Src[pos.Offset:], " \t"))

	switch {
	case continues(text): // a comment
		c.p.Reportf(pos, "trailing whitespace")
	case end == len(c.p.Src) && c.FinalNewline && len(text) > 0:
		// The same fix as for the missing line break, because two fixes at one place exclude each other.
		c.p.ReportFix(pos, pos.Offset, end, c.lineBreak(), "trailing whitespace")
	default:
		c.p.ReportFix(pos, pos.Offset, end, "", "trailing whitespace")
	}
}

// continues reports whether the line goes on in the next one, for some compilers at least.
func continues(line []byte) bool {
	line = bytes.TrimRight(line, " \t\r")
	return bytes.HasSuffix(line, []byte(`\`)) || bytes.HasSuffix(line, []byte("??/"))
}

// lineBreak returns the last line break of the file.
func (c *checker) lineBreak() string {
	if i := bytes.LastIndexByte(c.p.Src, '\n'); i > 0 && c.p.Src[i-1] == '\r' {
		return "\r\n"
	}

	return "\n"
}

// reportRun reports the run of blank lines up to the offset end. The fix leaves keep of them.
func (c *checker) reportRun(keep, end int, format string, args ...any) {
	src, start := c.p.Src, c.runStart.Offset

	// The line after the run would become a part of the one before it.
	if keep == 0 && start > 0 {
		before := src[:start-1]
		if continues(before[bytes.LastIndexByte(before, '\n')+1:]) {
			c.p.Reportf(c.runStart, format, args...)
			return
		}
	}

	for range keep {
		start += bytes.IndexByte(src[start:], '\n') + 1
	}

	c.p.ReportFix(c.runStart, start, end, "", format, args...)
}

// endRun looks at a run of blank lines; the line after it starts at offset next.
func (c *checker) endRun(next, line int) {
	if c.before.inside.Kind != 0 {
		return
	}

	if c.BlockEdges {
		// A form feed line between the brace and the run is not in the tokens.
		if c.before.block && c.before.prev.Pos.Line == c.runStart.Line-1 {
			c.reportRun(0, next, "%s after '{'", lines(c.blank))
			return
		}

		if c.closesBlock(next, line) {
			c.reportRun(0, next, "%s before '}'", lines(c.blank))
			return
		}
	}

	c.checkMax(next)
}

func (c *checker) checkMax(end int) {
	if c.MaxBlankLines > 0 && c.blank > c.MaxBlankLines {
		c.reportRun(c.MaxBlankLines, end, "%s in a row, max is %d", lines(c.blank), c.MaxBlankLines)
	}
}

func (c *checker) endOfFile(lastLine int) {
	src := c.p.Src
	last := src[len(src)-1]

	switch {
	case c.blank > 0 && c.before.inside.Kind != 0: // an unterminated comment
	case c.blank > 0 && !c.FinalNewline:
		c.checkMax(len(src))
	case c.blank > 0:
		// Spaces after the last line break are one finding, not two.
		if !c.Trailing || c.blank > 1 || last == '\n' {
			c.reportRun(0, len(src), "%s at the end of the file", lines(c.blank))
		}
	case c.FinalNewline && last != '\n' && last != '\r':
		c.noFinalNewline(lastLine)
	}
}

func (c *checker) noFinalNewline(lastLine int) {
	const text = "no line break at the end of the file"

	src := c.p.Src
	line := src[bytes.LastIndexByte(src, '\n')+1:]
	pos := ccsyntax.Position{Offset: len(src), Line: lastLine, Column: len(line) + 1}

	if continues(line) {
		c.p.Reportf(pos, text)
		return
	}

	start := len(src)
	if blanks := len(bytes.TrimRight(src, " \t")); c.Trailing && c.context(blanks).inside.Kind != ccsyntax.TokenString {
		start = blanks
	}

	c.p.ReportFix(pos, start, len(src), c.lineBreak(), text)
}

func lines(n int) string {
	if n == 1 {
		return "blank line"
	}

	return strconv.Itoa(n) + " blank lines"
}
