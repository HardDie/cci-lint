package processors

import (
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

// UniqByLine keeps one issue per line, whichever linter it is from: the first error, or the
// first issue if there is no error. It must run after SortResults.
type UniqByLine struct{}

// NewUniqByLine returns the processor.
func NewUniqByLine() *UniqByLine { return &UniqByLine{} }

func (*UniqByLine) Name() string { return "uniq_by_line" }

func (*UniqByLine) Process(issues []result.Issue) ([]result.Issue, error) {
	type line struct {
		file string
		line int
	}

	var (
		res  = issues[:0]
		seen = map[line]int{} // index in res
	)

	for _, issue := range issues {
		if issue.NoRule { // the user must see these to report them
			res = append(res, issue)
			continue
		}

		at := line{issue.Pos.Filename, issue.Pos.Line}

		i, ok := seen[at]
		switch {
		case !ok:
			seen[at] = len(res)
			res = append(res, issue)
		case issue.Severity == "error" && res[i].Severity != "error":
			res[i] = issue
		}
	}

	return res, nil
}

// Limit keeps the first issues of each group. It must run after SortResults.
type Limit struct {
	name string
	max  int
	key  func(*result.Issue) string
	log  logutils.Log
}

// NewMaxPerLinter keeps max issues of each linter; 0 means all.
func NewMaxPerLinter(maxIssues int, log logutils.Log) *Limit {
	return &Limit{
		name: "max-issues-per-linter", max: maxIssues, log: log,
		key: func(i *result.Issue) string { return i.FromLinter },
	}
}

// NewMaxSame keeps max issues with the same text of a linter; 0 means all.
func NewMaxSame(maxIssues int, log logutils.Log) *Limit {
	return &Limit{
		name: "max-same-issues", max: maxIssues, log: log,
		key: func(i *result.Issue) string { return i.FromLinter + "\x00" + i.Text },
	}
}

func (l *Limit) Name() string { return l.name }

func (l *Limit) Process(issues []result.Issue) ([]result.Issue, error) {
	if l.max <= 0 {
		return issues, nil
	}

	var (
		res   = issues[:0]
		count = map[string]int{}
		total = len(issues)
	)

	for _, issue := range issues {
		k := l.key(&issue)
		if count[k]++; count[k] <= l.max {
			res = append(res, issue)
		}
	}

	// Not to be missed: the user would think that these are all.
	if hidden := total - len(res); hidden > 0 {
		l.log.Warnf("%d more issues are hidden by issues.%s: %d; use --%s=0 to see all", hidden, l.name, l.max, l.name)
	}

	return res, nil
}
