package processors

import (
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/result"
)

// UniqByTool makes one issue of those that several tools have for the same rule and line.
// The first tool by name wins. If it has several issues there, all of them stay.
type UniqByTool struct{}

// NewUniqByTool returns the processor.
func NewUniqByTool() *UniqByTool { return &UniqByTool{} }

func (*UniqByTool) Name() string { return "uniq_by_tool" }

func (*UniqByTool) Process(issues []result.Issue) ([]result.Issue, error) {
	type place struct {
		linter, file string
		line         int
	}

	at := func(i *result.Issue) place { return place{i.FromLinter, i.Pos.Filename, i.Pos.Line} }

	best := map[place]string{}

	for i := range issues {
		tool, p := toolOf(&issues[i]), at(&issues[i])
		if b, ok := best[p]; tool != "" && (!ok || tool < b) {
			best[p] = tool
		}
	}

	var (
		res   []result.Issue
		first = map[place]int{} // index in res
		rest  []result.Issue
	)

	for i := range issues {
		issue, p := issues[i], at(&issues[i])

		if tool := toolOf(&issue); tool != "" && tool != best[p] {
			rest = append(rest, issue)
			continue
		}

		if _, ok := first[p]; !ok {
			first[p] = len(res)
		}

		res = append(res, issue)
	}

	// What is left out still counts for the coding standards and the severity.
	for i := range rest {
		kept := &res[first[at(&rest[i])]]
		kept.Checks = slices.Concat(kept.Checks, rest[i].Checks)

		if rest[i].Severity == "error" {
			kept.Severity = "error"
		}
	}

	return res, nil
}

func toolOf(i *result.Issue) string {
	if len(i.Checks) == 0 {
		return ""
	}

	tool, _, _ := strings.Cut(i.Checks[0], ":")

	return tool
}
