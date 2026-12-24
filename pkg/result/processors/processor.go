// Package processors transforms the issue list between linters and printers.
package processors

import "github.com/HardDie/cci-lint/pkg/result"

// Processor filters or rewrites issues. Processors run in a fixed order.
type Processor interface {
	Name() string
	Process(issues []result.Issue) ([]result.Issue, error)
}

// Run applies processors in order.
func Run(issues []result.Issue, ps ...Processor) ([]result.Issue, error) {
	var err error

	for _, p := range ps {
		issues, err = p.Process(issues)
		if err != nil {
			return nil, err
		}
	}

	return issues, nil
}
