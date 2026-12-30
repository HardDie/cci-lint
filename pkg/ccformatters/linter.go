package ccformatters

import (
	"context"

	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

// checker is a formatter as a linter: it reports what the formatter would change.
type checker struct{ Formatter }

// LinterConfigs returns the formatters as linters for "run".
func LinterConfigs(formatters []Formatter) []*linter.Config {
	var res []*linter.Config
	for _, f := range formatters {
		res = append(res, linter.NewConfig(checker{f}).WithTools(f.Tools()...))
	}

	return res
}

func (c checker) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	changes, err := Format(ctx, lc, []Formatter{c.Formatter})

	var issues []result.Issue

	for _, change := range changes {
		for _, hunk := range change.Hunks() {
			issues = append(issues, result.Issue{
				FromLinter: c.Name(),
				Text:       "File is not properly formatted",
				Pos:        result.Position{Filename: change.File, Line: hunk.Line},
				Fix:        hunk.Fix,
				Lines:      hunk.Lines,
			})
		}
	}

	return issues, err
}
