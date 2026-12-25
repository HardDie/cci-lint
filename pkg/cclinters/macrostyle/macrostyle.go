// Package macrostyle is the macro-style linter: how macros are written.
//
// It reads the tokens of one file and expands nothing. Where it is not sure what a replacement is, it
// stays quiet: a macro may stand for declarations, a part of a statement or anything else.
//
//   - do-while: several statements need do { ... } while (0).
//   - parentheses: a parameter next to an operator needs them, and so does a replacement with a binary
//     operator outside of parentheses. A parameter that is a type or a name in one place is never
//     reported. A unary operator on one value, such as -1, is fine.
//   - arguments: ++, -- and assignments in an argument, unless the macro evaluates it exactly once.
//     Calls count only if it is evaluated more than once. Knows only macros of the same file.
//   - unknown-names: a name that starts with a lower-case letter and that nothing outside of functions has
//     in this file. Calls, members, types and aliases (a replacement that is only a name) do not count.
//   - constants: one number, character or string, with a sign, a cast or parentheses. Fine is what
//     the preprocessor needs: names in other directives, strings next to strings, and all that is
//     before the first #include.
//   - functions: a macro with parameters whose replacement a function could have as its body. See functions.go
//     for what a function can't do.
package macrostyle

import (
	"errors"
	"fmt"
	"regexp"
	"sync"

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

	var (
		ignore []*regexp.Regexp
		errs   []error
		once   sync.Once
	)

	for _, i := range s.IgnoreFunctions {
		re, err := regexp.Compile(i)
		if err != nil {
			errs = append(errs, fmt.Errorf("ignore-functions: %w", err))
			continue
		}

		ignore = append(ignore, re)
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports macros that are not safe to use.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s, ignore)

			var err error

			once.Do(func() { err = errors.Join(errs...) }) // not again for every file

			return err
		},
	}
}

func run(p *ccanalysis.Pass, s config.MacroStyleSettings, ignore []*regexp.Regexp) {
	if !s.DoWhile && !s.Parentheses && !s.Arguments && !s.UnknownNames && !s.Constants && !s.Functions {
		return
	}

	directives := ccsyntax.Directives(p.Tokens(), p.Src)
	names := map[string]bool{}

	var macros []macro

	for _, d := range directives {
		if d.Name == "define" && len(d.Args) > 0 {
			names[d.Args[0].Text(p.Src)] = true
			macros = append(macros, parseDefine(p.Src, d))
		}
	}

	for _, m := range macros {
		if len(m.body) == 0 {
			continue
		}

		if s.DoWhile {
			checkDoWhile(p, m, names)
		}

		if s.Parentheses {
			checkParentheses(p, m)
		}
	}

	if s.Arguments {
		checkArguments(p, macros)
	}

	if s.UnknownNames {
		checkNames(p, macros, directives)
	}

	if s.Constants {
		checkConstants(p, macros, directives)
	}

	if s.Functions {
		checkFunctions(p, macros, directives, ignore)
	}
}

// macro is a #define.
type macro struct {
	name ccsyntax.Token
	// params are the names of the parameters, __VA_ARGS__ included; nil if there is no list of them.
	params map[string]bool
	// order has the parameters as written; the last one takes all arguments that are left if variadic.
	order    []string
	variadic bool
	// body is the replacement; it is also empty if the parameters can't be read.
	body []ccsyntax.Token
}

func parseDefine(src []byte, d ccsyntax.Directive) macro {
	m := macro{name: d.Args[0], body: d.Args[1:]}

	// Only a "(" right after the name starts parameters.
	if len(m.body) == 0 || !m.body[0].Is(src, "(") || m.body[0].Pos.Offset != m.name.End {
		return m
	}

	list := m.body
	m.params, m.body = map[string]bool{"__VA_ARGS__": true}, nil

	for i, t := range list {
		switch {
		case t.Is(src, ")"):
			m.body = list[i+1:]
			return m
		case t.Is(src, "..."):
			m.variadic = true
			if list[i-1].Kind != ccsyntax.TokenIdent {
				m.order = append(m.order, "__VA_ARGS__")
			}
		case t.Kind == ccsyntax.TokenIdent:
			m.params[t.Text(src)] = true
			m.order = append(m.order, t.Text(src))
		}
	}

	return m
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
