package processors

import (
	"github.com/HardDie/cci-lint/pkg/gitdiff"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

// Diff keeps the issues of changed code (see ADR 012).
type Diff struct {
	changes    *gitdiff.Changes
	wholeFiles bool
}

// NewDiff returns a processor that keeps issues on changed lines, or with wholeFiles all issues
// in changed files. The issues must have absolute paths.
//
// An issue about a file as a whole is on line 1, or on none. It is old if the file is, so it is
// kept only in new files, or if line 1 changed.
//
// An issue about several lines, such as one of a formatter, moves to the first changed one.
//
// Compiler errors are always kept: code that does not compile is not checked, and without them
// it would look clean. A changed header can also break a source that did not change.
func NewDiff(changes *gitdiff.Changes, wholeFiles bool) *Diff {
	return &Diff{changes: changes, wholeFiles: wholeFiles}
}

func (*Diff) Name() string { return "diff" }

func (p *Diff) Process(issues []result.Issue) ([]result.Issue, error) {
	var res []result.Issue

	files := map[string]*gitdiff.File{}

	for _, issue := range issues {
		if issue.FromLinter == linter.Typecheck {
			res = append(res, issue)
			continue
		}

		name := issue.FilePath()

		f, ok := files[name]
		if !ok {
			f = p.changes.File(name)
			files[name] = f
		}

		if f == nil {
			continue
		}

		if p.wholeFiles || f.Has(issue.Line()) {
			res = append(res, issue)
			continue
		}

		if line := firstChanged(f, issue.Lines); line > 0 {
			issue.Pos.Line, issue.Pos.Column = line, 0
			issue.Fix = nil // it starts in old code, which must stay as it is
			res = append(res, issue)
		}
	}

	return res, nil
}

// firstChanged returns the first changed line in ranges, or 0.
func firstChanged(f *gitdiff.File, ranges []result.LineRange) int {
	for _, r := range ranges {
		for line := r.First; line <= r.Last; line++ {
			if f.Has(line) {
				return line
			}
		}
	}

	return 0
}
