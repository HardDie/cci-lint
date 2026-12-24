// Package cognitive is the cognitive linter: functions that are hard to follow.
//
// It counts the cognitive complexity of SonarSource:
//   - if, ?:, switch, for, while, do and catch add 1, and 1 more for each level they are nested in;
//   - "else if" and "else" add 1;
//   - a sequence of the same logical operator adds 1: "a && b && c" is 1, "a && b || c" is 2;
//   - goto adds 1;
//   - a function that calls itself by its plain name adds 1, however often it does.
//
// The bodies of all of these and of lambdas are one level deeper. Unlike in the original, #if adds
// nothing; the code in all of its branches is counted. Macros are not expanded.
package cognitive

import (
	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "cognitive"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.ComplexitySettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.Cognitive
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports functions with a high cognitive complexity.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			for _, f := range cfunc.All(p.Tree) {
				if n := complexity(f); n > settings.Max {
					p.Reportf(f.Pos, "function '%s' has cognitive complexity %d, max is %d", f.Name, n, settings.Max)
				}
			}

			return nil
		},
	}
}

func complexity(f *cfunc.Func) int {
	c := &counter{f: f}
	for _, n := range f.Code() {
		c.visit(n, 0)
	}

	if c.recursive {
		c.total++
	}

	return c.total
}

type counter struct {
	f         *cfunc.Func
	total     int
	recursive bool
}

func (c *counter) children(n cfunc.Node, nesting int) {
	for child := range c.f.Children(n) {
		c.visit(child, nesting)
	}
}

func (c *counter) visit(n cfunc.Node, nesting int) {
	switch n.Kind() {
	case "if_statement":
		c.total += 1 + nesting
		c.ifParts(n, nesting)
	case "for_statement", "for_range_loop", "while_statement", "do_statement", "switch_statement",
		"catch_clause", "seh_except_clause":
		c.total += 1 + nesting
		c.withBody(n, nesting)
	case "lambda_expression":
		c.withBody(n, nesting)
	case "conditional_expression":
		c.total += 1 + nesting
		c.ternary(n, nesting)
	case "goto_statement":
		c.total++
	case "binary_expression":
		if cfunc.LogicalOp(n) == "" {
			c.children(n, nesting)
			return
		}

		last := ""
		c.logical(n, nesting, &last)
	case "call_expression":
		if fn := n.Field("function"); c.f.BaseName != "" && fn.Kind() == "identifier" && fn.Text() == c.f.BaseName {
			c.recursive = true
		}

		c.children(n, nesting)
	default:
		c.children(n, nesting)
	}
}

// ifParts visits what is in an if_statement; the if itself is already counted.
func (c *counter) ifParts(n cfunc.Node, nesting int) {
	body := n.Field("consequence").Pos()

	for child := range c.f.Children(n) {
		switch {
		case child.Kind() == "else_clause":
			c.total++

			if elseIf := c.f.ElseIf(child); !elseIf.IsZero() {
				c.ifParts(elseIf, nesting)
			} else {
				c.children(child, nesting+1)
			}
		case child.Pos() == body:
			c.visit(child, nesting+1)
		default:
			c.visit(child, nesting)
		}
	}
}

// withBody visits the children of n, its body one level deeper.
func (c *counter) withBody(n cfunc.Node, nesting int) {
	body := n.Field("body").Pos()

	for child := range c.f.Children(n) {
		if child.Pos() == body {
			c.visit(child, nesting+1)
		} else {
			c.visit(child, nesting)
		}
	}
}

func (c *counter) ternary(n cfunc.Node, nesting int) {
	condition := n.Field("condition").Pos()

	for child := range c.f.Children(n) {
		if child.Pos() == condition {
			c.visit(child, nesting)
		} else {
			c.visit(child, nesting+1)
		}
	}
}

// logical counts how often the operator changes when the expression is read from left to right.
// Parentheses do not start a new sequence, "!" does.
func (c *counter) logical(n cfunc.Node, nesting int, last *string) {
	inner := n
	for inner.Kind() == "parenthesized_expression" {
		next := cfunc.Node{}
		for child := range c.f.Children(inner) {
			next = child
		}

		inner = next
	}

	op := cfunc.LogicalOp(inner)
	if op == "" {
		c.visit(n, nesting)
		return
	}

	c.logical(inner.Field("left"), nesting, last)

	if op != *last {
		c.total++
		*last = op
	}

	c.logical(inner.Field("right"), nesting, last)
}
