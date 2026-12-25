// Package filelength is the file-length linter: files with too many lines.
//
// All lines count, also blank ones and comments. A line ends with LF or CRLF, as in the other
// linters; a CR alone does not end one. The text after the last line break is a line unless empty.
//
// The issue is on line 1: it is about the whole file, and a nolint before any code covers that line.
package filelength

import (
	"bytes"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "file-length"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.FileLengthSettings) *ccanalysis.Analyzer {
	limit := config.NewDefault().Linters.Settings.FileLength.Max

	if settings != nil && settings.Max > 0 {
		limit = settings.Max
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports files with too many lines.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			if n := lines(p.Src); n > limit {
				p.Reportf(ccsyntax.Position{Line: 1, Column: 1}, "file has %d lines, max is %d", n, limit)
			}

			return nil
		},
	}
}

func lines(src []byte) int {
	n := bytes.Count(src, []byte("\n"))

	if len(src) > 0 && src[len(src)-1] != '\n' {
		n++
	}

	return n
}
