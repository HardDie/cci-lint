package processors

import "github.com/HardDie/cci-lint/pkg/result"

// UniqTypecheck keeps one compiler error per position. Every tool with a compiler front end
// meets the same error, and the wording differs between compilers.
// It must run after SortResults, so the choice is stable.
type UniqTypecheck struct {
	name string
}

// NewUniqTypecheck returns the processor; name is the linter name of compiler errors.
func NewUniqTypecheck(name string) *UniqTypecheck {
	return &UniqTypecheck{name: name}
}

func (*UniqTypecheck) Name() string { return "uniq_typecheck" }

func (p *UniqTypecheck) Process(issues []result.Issue) ([]result.Issue, error) {
	seen := map[result.Position]bool{}
	res := issues[:0]

	for _, issue := range issues {
		if issue.FromLinter == p.name {
			if seen[issue.Pos] {
				continue
			}

			seen[issue.Pos] = true
		}

		res = append(res, issue)
	}

	return res, nil
}
