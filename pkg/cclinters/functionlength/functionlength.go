// Package functionlength is the function-length linter: functions with too many lines, statements
// or loops.
//
// Lines are those between the lines of the outer braces, blank ones included.
//
// Statements are declarations of variables, expressions, if, switch, loops, try and jumps, at any
// depth and in lambdas. Not counted are blocks, labels, case, else, catch, empty statements,
// declarations of types, using, static_assert, and what is in the head of a for or an if.
//
// Loops are for, range-for, while and do-while, at any depth and in lambdas. Not counted are
// do { } while (0), which runs once, and loops that a macro hides, such as foreach (a, b) { }.
//
// Code in all branches of an #if counts. Functions of local classes are measured by themselves and
// not as a part of the function around.
package functionlength

import (
	"bytes"
	"regexp"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "function-length"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.FunctionLengthSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.FunctionLength
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports functions that are too long.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p, settings)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, settings *config.FunctionLengthSettings) {
	funcs := cfunc.All(p.Tree)
	if len(funcs) == 0 {
		return
	}

	var comments []int
	if settings.Lines > 0 && settings.IgnoreComments {
		comments = commentLines(p)
	}

	for _, f := range funcs {
		if settings.Lines > 0 {
			if n := lines(f, comments); n > settings.Lines {
				p.Reportf(f.Pos, "function '%s' has %d lines, max is %d", f.Name, n, settings.Lines)
			}
		}

		if settings.Statements > 0 {
			if n := statements(f); n > settings.Statements {
				p.Reportf(f.Pos, "function '%s' has %d statements, max is %d", f.Name, n, settings.Statements)
			}
		}

		if settings.Loops > 0 {
			if n := loops(f); n > settings.Loops {
				p.Reportf(f.Pos, "function '%s' has %d loops, max is %d", f.Name, n, settings.Loops)
			}
		}
	}
}

func lines(f *cfunc.Func, comments []int) int {
	n := between(f, comments)
	for _, inner := range f.Inner {
		n -= between(inner, comments)
	}

	return n
}

// between counts the lines between the braces, inner functions included.
func between(f *cfunc.Func, comments []int) int {
	open := f.Body
	if open.Kind() == "try_statement" {
		open = open.Field("body")
	}

	first, last := open.Pos().Line+1, f.Body.End().Line-1
	if last < first {
		return 0
	}

	n := last - first + 1
	if comments != nil {
		n -= comments[last] - comments[first-1]
	}

	return n
}

// commentLines returns for each line how many lines up to it have only comments.
func commentLines(p *ccanalysis.Pass) []int {
	const (
		comment = 1 << iota
		code
	)

	seen := make([]byte, bytes.Count(p.Src, []byte("\n"))+2)

	for _, tok := range p.Tokens() {
		mark := byte(code)
		if tok.IsComment() {
			mark = comment
		}

		last := tok.Pos.Line + bytes.Count(p.Src[tok.Pos.Offset:tok.End], []byte("\n"))
		for line := tok.Pos.Line; line <= last; line++ {
			seen[line] |= mark
		}
	}

	sums := make([]int, len(seen))

	for line := 1; line < len(seen); line++ {
		sums[line] = sums[line-1]
		if seen[line] == comment {
			sums[line]++
		}
	}

	return sums
}

var statementKinds = map[string]bool{
	"declaration":          true,
	"expression_statement": true,
	"if_statement":         true,
	"switch_statement":     true,
	"for_statement":        true,
	"for_range_loop":       true,
	"while_statement":      true,
	"do_statement":         true,
	"try_statement":        true,
	"seh_try_statement":    true,
	"return_statement":     true,
	"break_statement":      true,
	"continue_statement":   true,
	"goto_statement":       true,
	"throw_statement":      true,
	"co_return_statement":  true,
	"co_yield_statement":   true,
	"seh_leave_statement":  true,
}

func statements(f *cfunc.Func) int { return count(f, isStatement) }

func loops(f *cfunc.Func) int { return count(f, isLoop) }

// count returns the number of nodes in f that match; parent is the kind of the node around n.
func count(f *cfunc.Func, match func(f *cfunc.Func, parent string, n cfunc.Node) bool) int {
	total := 0

	var walk func(n cfunc.Node)

	walk = func(n cfunc.Node) {
		parent := n.Kind()

		for c := range f.Children(n) {
			if match(f, parent, c) {
				total++
			}

			walk(c)
		}
	}

	for _, n := range f.Code() {
		walk(n)
	}

	return total
}

func isStatement(f *cfunc.Func, parent string, n cfunc.Node) bool {
	kind := n.Kind()
	if !statementKinds[kind] {
		return false
	}

	switch {
	case parent == "init_statement": // if (int i = f(); i > 0)
		return false
	case kind == "declaration": // for (int i = 0; ...), if (int i = f())
		return parent != "for_statement" && parent != "condition_clause"
	case kind == "expression_statement":
		return !isEmpty(f, n)
	default:
		return true
	}
}

// isEmpty reports whether the statement is a lone ";".
func isEmpty(f *cfunc.Func, n cfunc.Node) bool {
	for range f.Children(n) {
		return false
	}

	return true
}

func isLoop(f *cfunc.Func, _ string, n cfunc.Node) bool {
	switch n.Kind() {
	case "for_statement", "for_range_loop", "while_statement":
		return true
	case "do_statement":
		return !isZero(f, n.Field("condition"))
	default:
		return false
	}
}

var zero = regexp.MustCompile(`^0[xXbB]?[0']*[uUlLzZ]*$`)

// isZero reports whether the condition is false or an integer 0, such as 0L or 0x0.
func isZero(f *cfunc.Func, n cfunc.Node) bool {
	switch n.Kind() {
	case "parenthesized_expression":
		for c := range f.Children(n) {
			return isZero(f, c)
		}
	case "false":
		return true
	case "number_literal":
		return zero.MatchString(n.Text())
	}

	return false
}
