// Package nolintlint reports bad nolint directives (golangci-lint analog: nolintlint).
//
// Here are the checks that need only the directive itself. Unknown names and directives that
// suppress nothing are found by the nolint processor, which knows all linters and issues.
package nolintlint

import (
	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/nolint"
)

// New returns the linter for the given settings.
func New(settings *config.NolintlintSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.Nolintlint
	}

	return &ccanalysis.Analyzer{
		Name: nolint.LinterName,
		Doc:  "Reports nolint directives that are malformed, unknown, unused or without a reason.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			for _, d := range nolint.Scan(p.Tokens(), p.Src) {
				if len(d.Suspect) > 0 {
					continue // it may be prose
				}

				if d.Empty() {
					p.Reportf(d.Pos, "`%s`: no linter names after the colon", &d)
					continue
				}

				if settings.RequireSpecific && d.All {
					p.Reportf(d.Pos, "`%s`: name the linters, such as `nolint:line-length`", &d)
				}

				if settings.RequireReason && d.Reason == "" {
					p.Reportf(d.Pos, "`%s`: no reason, add `// reason`", &d)
				}
			}

			return nil
		},
	}
}
