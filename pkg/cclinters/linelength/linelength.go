// Package linelength reports lines longer than a limit (golangci-lint analog: lll).
package linelength

import (
	"bytes"
	"unicode/utf8"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// New returns the linter for the given settings.
func New(settings *config.LineLengthSettings) *ccanalysis.Analyzer {
	limits := config.NewDefault().Linters.Settings.LineLength

	if settings != nil {
		if settings.Max > 0 {
			limits.Max = settings.Max
		}

		if settings.TabWidth > 0 {
			limits.TabWidth = settings.TabWidth
		}
	}

	return &ccanalysis.Analyzer{
		Name: "line-length",
		Doc:  "Reports lines longer than the limit.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			run(p, limits)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, limits config.LineLengthSettings) {
	pos := ccsyntax.Position{Line: 1, Column: 1}

	for line := range bytes.Lines(p.Src) {
		text := bytes.TrimSuffix(bytes.TrimSuffix(line, []byte("\n")), []byte("\r"))

		if width := Width(text, limits.TabWidth); width > limits.Max {
			p.Reportf(pos, "line is %d characters long, max is %d", width, limits.Max)
		}

		pos.Line++
		pos.Offset += len(line)
	}
}

// Width returns the display width of line: one column per rune, tabs advance to the next tab stop.
func Width(line []byte, tabWidth int) int {
	if tabWidth < 1 {
		tabWidth = 1
	}

	n := 0

	for i := 0; i < len(line); n++ {
		if line[i] == '\t' {
			n += tabWidth - n%tabWidth - 1
		}

		_, size := utf8.DecodeRune(line[i:])
		i += size
	}

	return n
}
