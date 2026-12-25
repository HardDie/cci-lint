// Package switchcases is the switch-cases linter: code before the first case, and cases that run
// on into the next one without saying so.
//
// Before the first case, the first declaration or statement is reported. Types, prototypes and
// code that a goto or a hidden case may reach are fine there.
//
// A fall-through is allowed by a comment between the last statement and the next label, by the
// attribute "fallthrough", or by a macro with that word in its name. Labels in a row are no
// fall-through, and what the last case does is not looked at.
//
// Macros are not expanded: one at the end of a case may hide a jump, so the case is not reported.
// Names in upper case and those that the file defines are taken for macros. Also not reported are a
// case that ends in only some of the #if branches, and case labels inside of other statements, as
// in Duff's device. A function that does not return is known by name if it is in the C library, if
// the file declares it so, or if it is in "run.no-return".
package switchcases

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "switch-cases"

// New creates the linter; nil settings mean the defaults. noReturn are functions of the project
// that do not return.
func New(settings *config.SwitchCasesSettings, noReturn ...string) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.SwitchCases
	}

	var (
		s        = *settings
		errOnce  sync.Once
		re, fail = regexp.Compile(s.Comment)
	)

	if fail != nil {
		fail = fmt.Errorf("comment: %w", fail)
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports declarations before the first case and fall-through without a comment.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			var err error

			errOnce.Do(func() { err = fail })

			run(p, s.Declarations, s.FallThrough && fail == nil, re, noReturn)

			return err
		},
	}
}

func run(p *ccanalysis.Pass, declarations, fallThrough bool, comment *regexp.Regexp, noReturn []string) {
	var f *flow

	p.Tree.Root().Inspect(func(n ccsyntax.Node) bool {
		if !isSwitch(n) || !readable(n) || inError(n) {
			return true
		}

		// Without a case, a macro may hide the labels.
		body := n.Field("body")
		if !contains(body, isCase, isSwitch) {
			return true
		}

		if f == nil {
			f = newFlow(p, noReturn)
		}

		if declarations {
			if first, _ := f.beforeCases(statements(body)); !first.IsZero() {
				reportBefore(p, first)
			}
		}

		if fallThrough {
			f.list(state{}, statements(body), func(last state, next ccsyntax.Node) {
				if last.reach == yes && last.code && !last.label.IsZero() && !allowed(p, comment, last.end, next) {
					p.Reportf(next.Pos(), "%s falls through to the next one without a comment", labelText(p.Src, last.label))
				}
			})
		}

		return true
	})
}

// readable reports whether the parser has understood n. The grammar does not know
// "__attribute__((fallthrough));", but that is an error with nothing else in it.
func readable(n ccsyntax.Node) bool {
	if !n.HasProblem() {
		return true
	}

	children := slices.Collect(n.Children())
	if n.Kind() == kindError {
		return len(children) == 1 && children[0].Kind() == "attribute_specifier" && saysFallThrough(n.Text())
	}

	return len(children) > 0 && !slices.ContainsFunc(children, func(c ccsyntax.Node) bool { return !readable(c) })
}

// inError reports whether n is in code that the parser gave up on, like Tree.Reliable.
func inError(n ccsyntax.Node) bool {
	for ; !n.IsZero() && n.Kind() != kindFunction; n = n.Parent() {
		if n.Kind() == kindError {
			return true
		}
	}

	return false
}

// beforeCases returns the first of the nodes that never runs or has no use before the first case.
// done tells that a label was found, or something that may hide one: the rest is not looked at.
func (f *flow) beforeCases(nodes []ccsyntax.Node) (first ccsyntax.Node, done bool) {
	for _, n := range nodes {
		switch kind := n.Kind(); {
		case isConditional(n):
			for _, b := range branches(n) {
				unused, d := f.beforeCases(statements(b))
				if !unused.IsZero() {
					return unused, true
				}

				done = done || d
			}

			if done {
				return first, true
			}
		case kind == "preproc_include", contains(n, isCase, isSwitch), contains(n, isLabel, nil), f.isMacro(n):
			return first, true
		case kind == "expression_statement" || kind == "declaration" && !onlyDeclares(n),
			strings.HasSuffix(kind, "_statement"), kind == "for_range_loop":
			if n.Text() != ";" {
				return n, true
			}
		}
	}

	return first, false
}

// onlyDeclares reports whether the declaration n makes no variable.
func onlyDeclares(n ccsyntax.Node) bool {
	for c := range n.Children() {
		if c.Kind() == kindStorage && c.Text() == "extern" {
			return true
		}
	}

	return !slices.ContainsFunc(cdecl.All(n), func(d cdecl.Declarator) bool { return !d.Is(cdecl.Function) })
}

func reportBefore(p *ccanalysis.Pass, n ccsyntax.Node) {
	if n.Kind() != "declaration" {
		p.Reportf(n.Pos(), "code before the first case never runs")
		return
	}

	hasInit, static := false, false

	for c := range n.Children() {
		hasInit = hasInit || c.Kind() == "init_declarator"
		static = static || c.Kind() == kindStorage && c.Text() == "static" || c.Text() == "constexpr"
	}

	if hasInit && !static {
		p.Reportf(n.Pos(), "declaration before the first case, its initializer never runs")
	} else {
		p.Reportf(n.Pos(), "declaration before the first case, move it out of the switch")
	}
}

// allowed reports whether a comment before the label next allows the fall-through, or whether
// there is code that the tree does not have. The last statement in the tree ends at end.
func allowed(p *ccanalysis.Pass, comment *regexp.Regexp, end int, next ccsyntax.Node) bool {
	tokens := p.Tokens()

	i, _ := slices.BinarySearchFunc(tokens, next.Pos().Offset, func(t ccsyntax.Token, offset int) int {
		return t.Pos.Offset - offset
	})

	for i--; i >= 0; i-- {
		t := tokens[i]

		switch {
		case t.IsComment():
			if comment.MatchString(t.Text(p.Src)) {
				return true
			}
		case t.Directive:
		case t.End > end:
			return true // the parser left out a macro or an #if branch
		case !t.Is(p.Src, "}"):
			return !t.Is(p.Src, ";") // a macro without a semicolon
		}
	}

	return false
}

// labelText returns "case 'X'" or "default".
func labelText(src []byte, label ccsyntax.Node) string {
	if label.Field("value").IsZero() {
		return "default"
	}

	// Not the text of the value: the parser does not see all of "1 ... 5".
	value := strings.Join(strings.Fields(string(src[label.Pos().Offset+len("case"):labelEnd(label)-1])), " ")
	if strings.HasPrefix(value, "'") {
		return "case " + value
	}

	return "case '" + value + "'"
}

// labelEnd returns the offset after the ":" of a case.
func labelEnd(label ccsyntax.Node) int {
	for c := range label.Children() {
		if c.Kind() == ":" {
			return c.End().Offset
		}
	}

	return label.End().Offset
}
