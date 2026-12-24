package processors

import (
	"cmp"
	"slices"

	"github.com/HardDie/cci-lint/pkg/result"
)

// SortResults orders issues by file, line, column, then linter and text.
type SortResults struct{}

// NewSortResults returns the sort processor.
func NewSortResults() *SortResults {
	return &SortResults{}
}

func (*SortResults) Name() string { return "sort_results" }

func (*SortResults) Process(issues []result.Issue) ([]result.Issue, error) {
	slices.SortStableFunc(issues, func(a, b result.Issue) int {
		return cmp.Or(
			cmp.Compare(a.Pos.Filename, b.Pos.Filename),
			cmp.Compare(a.Pos.Line, b.Pos.Line),
			cmp.Compare(a.Pos.Column, b.Pos.Column),
			cmp.Compare(a.FromLinter, b.FromLinter),
			cmp.Compare(a.Text, b.Text),
		)
	})

	return issues, nil
}
