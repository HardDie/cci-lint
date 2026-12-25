// Package fileheader checks the comment at the start of files against a template
// (golangci-lint analog: goheader).
package fileheader

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// New returns the linter for the given settings.
func New(settings *config.FileHeaderSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.FileHeader
	}

	var (
		once sync.Once
		tmpl []templateLine
	)

	var inputs []string
	if settings.TemplatePath != "" {
		inputs = append(inputs, settings.TemplatePath)
	}

	return &ccanalysis.Analyzer{
		Name:   "file-header",
		Doc:    "Checks that files start with a comment that matches a template.",
		Load:   ccanalysis.LoadTokens,
		Inputs: inputs,
		Run: func(p *ccanalysis.Pass) error {
			var err error

			// The base directory is known only here. A bad template is an error of the first file only.
			once.Do(func() { tmpl, err = loadTemplate(settings, p.BaseDir) })

			if err != nil {
				return err
			}

			if len(tmpl) > 0 {
				check(p, tmpl)
			}

			return nil
		},
	}
}

func check(p *ccanalysis.Pass, tmpl []templateLine) {
	header, end, ok := firstComment(p)
	if !ok {
		p.Reportf(ccsyntax.Position{Line: 1, Column: 1}, "missing file header")
		return
	}

	for i, want := range tmpl {
		if i >= len(header) {
			p.Reportf(end, "file header differs: expected %s, got the end of the comment", quote(want.text))
			return
		}

		if got := header[i]; !want.re.MatchString(got.text) {
			p.Reportf(got.pos, "file header differs: expected %s, got %s", quote(want.text), quote(got.text))
			return
		}
	}
}

func quote(line string) string {
	if line == "" {
		return "an empty line"
	}

	return "`" + strings.ToValidUTF8(line, "?") + "`"
}

type headerLine struct {
	text string
	pos  ccsyntax.Position
}

// firstComment returns the text of the block comment or the run of line comments that the file
// starts with, and the position of its last line.
func firstComment(p *ccanalysis.Pass) (lines []headerLine, end ccsyntax.Position, ok bool) {
	tokens := p.Tokens()
	if len(tokens) == 0 || !tokens[0].IsComment() {
		return nil, end, false
	}

	add := func(tok ccsyntax.Token) {
		text := tok.Text(p.Src)

		body := strings.TrimPrefix(text, "//")
		if tok.Kind == ccsyntax.TokenBlockComment {
			body = strings.TrimSuffix(strings.TrimPrefix(text, "/*"), "*/")
		}

		pos := tok.Pos
		pos.Offset += 2
		pos.Column += 2

		for line := range strings.SplitAfterSeq(body, "\n") {
			end = pos

			if clean, start := cleanLine(line); !isRule(line) && (clean != "" || len(lines) > 0) {
				at := pos
				at.Offset += start
				at.Column += start
				lines = append(lines, headerLine{text: clean, pos: at})
			}

			pos.Offset += len(line)
			pos.Line++
			pos.Column = 1
		}
	}

	add(tokens[0])

	if tokens[0].Kind == ccsyntax.TokenLineComment {
		for i := 1; i < len(tokens); i++ {
			if tokens[i].Kind != ccsyntax.TokenLineComment || tokens[i].Pos.Line != end.Line+1 {
				break
			}

			add(tokens[i])
		}
	}

	return lines, end, true
}

// loadTemplate returns nil if there is no template.
func loadTemplate(settings *config.FileHeaderSettings, baseDir string) ([]templateLine, error) {
	text := settings.Template

	if settings.TemplatePath != "" {
		if text != "" {
			return nil, errors.New("template and template-path are both set")
		}

		data, err := readTemplate(settings.TemplatePath, baseDir)
		if err != nil {
			return nil, fmt.Errorf("can't read the template: %w", err)
		}

		text = data
	}

	return parseTemplate(text)
}
