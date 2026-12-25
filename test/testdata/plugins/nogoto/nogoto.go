// Package nogoto is a module plugin for cci-lint: it reports goto, except to allowed labels.
package nogoto

import (
	"slices"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/plugin"
)

const name = "no-goto"

func init() { plugin.Register(name, newLinter) }

type settings struct {
	AllowedLabels []string `mapstructure:"allowed-labels"`
}

func newLinter(raw map[string]any) (*linter.Config, error) {
	var s settings
	if err := plugin.DecodeSettings(raw, &s); err != nil {
		return nil, err
	}

	return linter.NewConfig(ccanalysis.NewLinter(&ccanalysis.Analyzer{
		Name: name,
		Doc:  "Reports goto statements.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			tokens := p.Tokens()

			for i := range len(tokens) - 1 {
				label := tokens[i+1].Text(p.Src)

				if tokens[i].Is(p.Src, "goto") && !slices.Contains(s.AllowedLabels, label) {
					p.Reportf(tokens[i].Pos, "goto %s", label)
				}
			}

			return nil
		},
	})), nil
}
