// Package commentstyle is the comment-style linter: the form of comments, not what they say.
package commentstyle

import (
	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "comment-style"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.CommentStyleSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.CommentStyle
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports multi-line comments that are not in the configured form.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, s config.CommentStyleSettings) {
	if s.Block != config.CommentBlockKernel {
		return
	}

	top := true // no code yet

	for _, t := range p.Tokens() {
		switch {
		case !t.IsComment():
			top = false
		case t.Kind == ccsyntax.TokenBlockComment:
			checkKernel(p, t, top)
		}
	}
}
