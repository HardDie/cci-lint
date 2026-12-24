package processors

import (
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/result"
)

// Severity sets the severity of issues from "severity" in the config. It needs absolute paths.
type Severity struct {
	def     string
	rules   []*matcher
	values  []string
	baseDir string
}

// NewSeverity compiles cfg. Its paths are relative to baseDir.
func NewSeverity(cfg config.Severity, baseDir string) (*Severity, error) {
	p := &Severity{def: cfg.Default, baseDir: baseDir}

	for _, r := range cfg.Rules {
		m, err := newMatcher(r.IssueMatch)
		if err != nil {
			return nil, err
		}

		p.rules = append(p.rules, m)
		p.values = append(p.values, r.Severity)
	}

	return p, nil
}

func (*Severity) Name() string { return "severity" }

func (p *Severity) Process(issues []result.Issue) ([]result.Issue, error) {
	src := newSources()

	for i := range issues {
		var (
			path  = relPath(p.baseDir, &issues[i])
			value = p.def
		)

		for j, m := range p.rules {
			if m.match(&issues[i], path, src) {
				value = p.values[j]
				break
			}
		}

		if value != "" && value != config.SeverityLinter {
			issues[i].Severity = value
		}
	}

	return issues, nil
}
