// Package linelength reports lines longer than a limit (golangci-lint analog: lll).
package linelength

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

const linterName = "line-length"

// Linter is the line-length linter.
type Linter struct {
	max      int
	tabWidth int
}

// New returns the linter for the given settings.
func New(settings *config.LineLengthSettings) *Linter {
	l := &Linter{max: 120, tabWidth: 1}

	if settings != nil {
		if settings.Max > 0 {
			l.max = settings.Max
		}

		if settings.TabWidth > 0 {
			l.tabWidth = settings.TabWidth
		}
	}

	return l
}

func (*Linter) Name() string { return linterName }

func (*Linter) Desc() string { return "Reports lines longer than the limit." }

func (l *Linter) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	var issues []result.Issue

	for _, path := range lc.Files {
		if err := ctx.Err(); err != nil {
			return issues, err
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return issues, fmt.Errorf("can't read %s: %w", path, err)
		}

		issues = append(issues, l.check(path, data)...)
	}

	return issues, nil
}

func (l *Linter) check(path string, data []byte) []result.Issue {
	var issues []result.Issue

	for i, line := range bytes.Split(data, []byte("\n")) {
		line = bytes.TrimSuffix(line, []byte("\r"))

		width := Width(line, l.tabWidth)
		if width <= l.max {
			continue
		}

		issues = append(issues, result.Issue{
			FromLinter: linterName,
			Text:       fmt.Sprintf("line is %d characters long, max is %d", width, l.max),
			Pos:        result.Position{Filename: path, Line: i + 1, Column: 1},
		})
	}

	return issues
}

// Width returns the display width of line: one column per rune, tabs advance to the next tab stop.
func Width(line []byte, tabWidth int) int {
	if tabWidth < 1 {
		tabWidth = 1
	}

	n := 0

	for _, r := range string(line) {
		if r == '\t' {
			n += tabWidth - n%tabWidth
			continue
		}

		n++
	}

	return n
}
