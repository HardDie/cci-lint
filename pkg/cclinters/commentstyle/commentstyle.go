// Package commentstyle is the comment-style linter: the form of comments, not what they say.
//
// Each setting is a check of its own: the layout of multi-line comments (block), "//" or "/* */"
// (marks), and the alphabets of the text (scripts). By default all of them are off.
//
// For marks and scripts, "//" comments on consecutive lines are one comment if nothing else is on
// these lines. It gets one issue.
//
// "by-length" wants "//" for a comment on one line and "/* */" for one on several. It leaves alone
// Doxygen comments, which have a form of their own, and counts neither lines for tools nor lines
// without text, such as the frame of a box.
package commentstyle

import (
	"bytes"
	"sync"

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
	scripts, scriptsErr := newScripts(s.Scripts)

	var once sync.Once

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports comments that are not in the configured form.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s, scripts)

			var err error

			once.Do(func() { err = scriptsErr })

			return err
		},
	}
}

func run(p *ccanalysis.Pass, s config.CommentStyleSettings, scripts *scripts) {
	if s.Block == config.CommentBlockKernel {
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

	line, block := s.Marks == config.CommentMarksLine, s.Marks == config.CommentMarksBlock

	byLength := s.Marks == config.CommentMarksByLength
	if !line && !block && !byLength && scripts == nil {
		return
	}

	all := comments(p)
	for i, c := range all {
		switch {
		case byLength:
			checkLength(p, all, i)
		case line && c[0].Kind == ccsyntax.TokenBlockComment:
			wantLine(p, c[0], true)
		case block && c[0].Kind == ccsyntax.TokenLineComment:
			wantBlock(p, c)
		}

		if scripts != nil {
			scripts.check(p, c)
		}
	}
}

// comments returns the comments of the file. A run of line comments is one of them; all others have
// one token.
func comments(p *ccanalysis.Pass) [][]ccsyntax.Token {
	var (
		res  [][]ccsyntax.Token
		next = 0 // the line on which the last run may go on, or 0
		used = 0 // the last line of the token before
	)

	for _, t := range p.Tokens() {
		last := t.Pos.Line + bytes.Count(p.Src[t.Pos.Offset:t.End], []byte("\n"))
		alone := t.Kind == ccsyntax.TokenLineComment && t.FirstOnLine && t.Pos.Line > used

		switch {
		case alone && t.Pos.Line == next:
			res[len(res)-1] = append(res[len(res)-1], t)
		case t.IsComment():
			res = append(res, []ccsyntax.Token{t})
		}

		next, used = 0, last
		if alone {
			next = last + 1
		}
	}

	return res
}
