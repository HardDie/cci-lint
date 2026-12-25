// Package macrostyle is the macro-style linter: how macros are written.
//
// It reads the replacement as a list of statements without expanding anything. Where that is not
// sure, it stays quiet: a macro may stand for declarations, a part of a statement or anything else.
package macrostyle

import (
	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "macro-style"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.MacroStyleSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.MacroStyle
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports macros with several statements that are not wrapped in do { ... } while (0).",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, s config.MacroStyleSettings) {
	if !s.DoWhile {
		return
	}

	directives := ccsyntax.Directives(p.Tokens(), p.Src)
	names := map[string]bool{}

	for _, d := range directives {
		if d.Name == "define" && len(d.Args) > 0 {
			names[d.Args[0].Text(p.Src)] = true
		}
	}

	for _, d := range directives {
		if m, ok := parseDefine(p.Src, d); ok {
			checkDoWhile(p, m, names)
		}
	}
}

// macro is a #define with a replacement.
type macro struct {
	name   ccsyntax.Token
	params map[string]bool
	body   []ccsyntax.Token
}

func parseDefine(src []byte, d ccsyntax.Directive) (macro, bool) {
	if d.Name != "define" || len(d.Args) < 2 || d.Args[0].Kind != ccsyntax.TokenIdent {
		return macro{}, false
	}

	m := macro{name: d.Args[0], body: d.Args[1:]}

	// Only a "(" right after the name starts parameters.
	if !m.body[0].Is(src, "(") || m.body[0].Pos.Offset != m.name.End {
		return m, true
	}

	m.params = map[string]bool{"__VA_ARGS__": true}

	for i, t := range m.body {
		if t.Is(src, ")") {
			m.body = m.body[i+1:]
			return m, len(m.body) > 0
		}

		if t.Kind == ccsyntax.TokenIdent {
			m.params[t.Text(src)] = true
		}
	}

	return m, false
}

func checkDoWhile(p *ccanalysis.Pass, m macro, names map[string]bool) {
	name := m.name.Text(p.Src)

	switch parseBody(p.Src, m, names) {
	case bodySeveral:
		p.Reportf(m.name.Pos, "macro '%s' has several statements, wrap them in do { ... } while (0)", name)
	case bodySemicolon:
		p.Reportf(m.name.Pos, "macro '%s' has a ';' after while (0), which belongs to its uses", name)
	}
}
