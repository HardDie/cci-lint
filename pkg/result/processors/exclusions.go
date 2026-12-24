package processors

import (
	"regexp"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

// Exclusions drops the issues that "linters.exclusions" does not want. It needs absolute paths.
type Exclusions struct {
	paths      []*regexp.Regexp
	rules      []*matcher
	baseDir    string
	warnUnused bool
	log        logutils.Log
}

// NewExclusions compiles cfg. Its paths are relative to baseDir.
func NewExclusions(cfg config.Exclusions, baseDir string, log logutils.Log) (*Exclusions, error) {
	p := &Exclusions{baseDir: baseDir, warnUnused: cfg.WarnUnused, log: log}

	for _, s := range cfg.Paths {
		re, err := regexp.Compile(s)
		if err != nil {
			return nil, err
		}

		p.paths = append(p.paths, re)
	}

	for _, r := range cfg.Rules {
		m, err := newMatcher(r.IssueMatch)
		if err != nil {
			return nil, err
		}

		p.rules = append(p.rules, m)
	}

	return p, nil
}

func (*Exclusions) Name() string { return "exclusions" }

func (p *Exclusions) Process(issues []result.Issue) ([]result.Issue, error) {
	var (
		res       = issues[:0]
		src       = newSources()
		pathsUsed = make([]bool, len(p.paths))
		rulesUsed = make([]bool, len(p.rules))
	)

	for _, issue := range issues {
		var (
			path = relPath(p.baseDir, &issue)
			drop bool
		)

		// All of them are tried, or a rule behind another one would look unused.
		for i, re := range p.paths {
			if (!drop || p.warnUnused) && re.MatchString(path) {
				drop, pathsUsed[i] = true, true
			}
		}

		for i, m := range p.rules {
			if (!drop || p.warnUnused) && m.match(&issue, path, src) {
				drop, rulesUsed[i] = true, true
			}
		}

		if !drop {
			res = append(res, issue)
		}
	}

	if p.warnUnused {
		for i, used := range pathsUsed {
			if !used {
				p.log.Warnf("linters.exclusions.paths: %q matches no issue", p.paths[i])
			}
		}

		for i, used := range rulesUsed {
			if !used {
				p.log.Warnf("linters.exclusions.rules: rule #%d matches no issue", i+1)
			}
		}
	}

	return res, nil
}
