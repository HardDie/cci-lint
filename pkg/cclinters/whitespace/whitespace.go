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

	c.p.Reportf(pos, "trailing whitespace")
}

// endRun looks at a run of blank lines; the line after it starts at offset next.
func (c *checker) endRun(next, line int) {
	if c.before.inside.Kind != 0 {
		return
	}

	if c.BlockEdges {
		// A form feed line between the brace and the run is not in the tokens.
		if c.before.block && c.before.prev.Pos.Line == c.runStart.Line-1 {
			c.p.Reportf(c.runStart, "%s after '{'", lines(c.blank))
			return
		}

		if c.closesBlock(next, line) {
			c.p.Reportf(c.runStart, "%s before '}'", lines(c.blank))
			return
		}
	}

	c.checkMax()
}

func (c *checker) checkMax() {
	if c.MaxBlankLines > 0 && c.blank > c.MaxBlankLines {
		c.p.Reportf(c.runStart, "%s in a row, max is %d", lines(c.blank), c.MaxBlankLines)
	}
}

func (c *checker) endOfFile(lastLine int) {
	src := c.p.Src
	last := src[len(src)-1]

	switch {
	case c.blank > 0 && c.before.inside.Kind != 0: // an unterminated comment
	case c.blank > 0 && !c.FinalNewline:
		c.checkMax()
	case c.blank > 0:
		// Spaces after the last line break are one finding, not two.
		if !c.Trailing || c.blank > 1 || last == '\n' {
			c.p.Reportf(c.runStart, "%s at the end of the file", lines(c.blank))
		}
	case c.FinalNewline && last != '\n' && last != '\r':
		start := bytes.LastIndexByte(src, '\n') + 1
		c.p.Reportf(ccsyntax.Position{Offset: len(src), Line: lastLine, Column: len(src) - start + 1},
			"no line break at the end of the file")
	}
}

func lines(n int) string {
	if n == 1 {
		return "blank line"
	}

	return strconv.Itoa(n) + " blank lines"
}
