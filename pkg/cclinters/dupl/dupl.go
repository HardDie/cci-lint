// Package dupl reports duplicated code in functions, across all linted files
// (golangci-lint analog: dupl).
//
// Code is split into statements, and a duplicate is a run of equal statements. This way it never
// starts or ends in the middle of one, and there is much less to compare than with tokens.
//
// Statements are equal when their tokens are: names and literals count, comments, white space and
// preprocessor lines do not. Comparing only the shape would report most tables and switches of C.
package dupl

import (
	"context"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

const linterName = "dupl"

// Linter is the dupl linter. It is not a ccanalysis.Analyzer: those see one file at a time.
type Linter struct {
	threshold int
}

// New returns the linter for the given settings.
func New(settings *config.DuplSettings) *Linter {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.Dupl
	}

	return &Linter{threshold: max(1, settings.Threshold)}
}

func (*Linter) Name() string { return linterName }

func (*Linter) Desc() string { return "Reports duplicated code in functions, also across files." }

// Run compares all files, headers included. A file that can't be read does not stop the others.
func (l *Linter) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	files := make([][]statement, len(lc.Files))
	indexes := make([]int, len(lc.Files))

	for i := range indexes {
		indexes[i] = i
	}

	_, readErr := toolrun.ForEach(ctx, lc.Pool, indexes, func(ctx context.Context, i int) ([]result.Issue, error) {
		var (
			statements []statement
			err        error
		)

		canceled := lc.Pool.Do(ctx, func() {
			defer lc.Timing.Since(linterName, time.Now())

			statements, err = read(lc, lc.Files[i])
		})
		if canceled != nil {
			return nil, canceled
		}

		if err != nil {
			return nil, fmt.Errorf("%s: %w", lc.Files[i], err)
		}

		if weigh(statements) >= l.threshold { // or there can't be a duplicate in it
			files[i] = statements
		}

		return nil, nil
	})
	if ctx.Err() != nil {
		return nil, readErr
	}

	start := time.Now()
	defer lc.Timing.Since(linterName, start)

	c := newCorpus(files)

	duplicates, err := c.duplicates(ctx, l.threshold)
	if err != nil {
		return nil, err
	}

	issues := make([]result.Issue, 0, len(duplicates))
	for _, d := range duplicates {
		issues = append(issues, c.issue(lc, d))
	}

	return issues, readErr
}

func read(lc *linter.Context, path string) ([]statement, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lang, ok := lc.Languages.ForPath(path)
	if !ok {
		lang = ccsyntax.C // named on the command line
	}

	return split(src, ccsyntax.Lex(lang, src)), nil
}

func weigh(statements []statement) int {
	sum := 0
	for i := range statements {
		sum += int(statements[i].weight)
	}

	return sum
}

func (c *corpus) issue(lc *linter.Context, d duplicate) result.Issue {
	path, first, last := c.lines(d.start, d.length)
	otherPath, otherFirst, otherLast := c.lines(d.other, d.length)

	lines := "1 line is"
	if n := last - first + 1; n > 1 {
		lines = fmt.Sprintf("%d lines are", n)
	}

	text := fmt.Sprintf("%s a duplicate of %s:%d-%d", lines,
		fsutils.RelSlash(lc.BaseDir, lc.Files[otherPath]), otherFirst, otherLast)
	if d.copies > 2 {
		text += fmt.Sprintf(" (%d copies in total)", d.copies)
	}

	return result.Issue{
		FromLinter: linterName,
		Text:       text,
		Pos:        result.Position{Filename: lc.Files[path], Line: first, Column: int(c.statements[d.start].column)},
	}
}

// lines returns the index of the file, the first and the last line of a run of statements.
func (c *corpus) lines(start, length int) (file, first, last int) {
	file, found := slices.BinarySearch(c.fileStarts, start)
	if !found {
		file--
	}

	return file, int(c.statements[start].line), int(c.statements[start+length-1].endLine)
}
