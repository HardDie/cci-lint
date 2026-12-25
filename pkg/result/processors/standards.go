package processors

import (
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/standards"
)

// Standards adds the rules of coding standards to the issues that are about them.
type Standards struct {
	standards []*standards.Standard
}

// NewStandards returns the processor for the standards of the active presets.
func NewStandards(active []*standards.Standard) *Standards { return &Standards{standards: active} }

func (*Standards) Name() string { return "standards" }

func (p *Standards) Process(issues []result.Issue) ([]result.Issue, error) {
	for i := range issues {
		for _, s := range p.standards {
			issues[i].Rules = append(issues[i].Rules, s.RulesFor(&issues[i])...)
		}
	}

	return issues, nil
}
