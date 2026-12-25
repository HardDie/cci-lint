// Package conditioncomplexity is the condition-complexity linter: too many && and || in one condition.
//
// A condition is any whole logical expression: of an if or a loop, before the "?", but also one
// that is returned, assigned or passed to a function. Parentheses, "!", comparisons, arithmetic
// and casts are part of it. What is in the arguments of a call, in an index, in a lambda, in a
// nested "?:", on the right of an assignment or beside a comma is a condition of its own, so no
// operator counts twice.
//
// The conditions of #if count too. Not checked are the bodies of macros, and code about types:
// "if constexpr", concepts, requires and template arguments.
package conditioncomplexity

import (
	"slices"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "condition-complexity"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.ConditionComplexitySettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.ConditionComplexity
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports conditions with too many && and ||.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s)
			return nil
		},
	}
}

// parts are the kinds of nodes that a condition consists of, down to its operands.
var parts = []string{"binary_expression", "unary_expression", "parenthesized_expression", "cast_expression"}

func run(p *ccanalysis.Pass, s config.ConditionComplexitySettings) {
	p.Tree.Reliable(func(n ccsyntax.Node) {
		if isPart(n.Parent()) {
			return // counted with the outermost expression
		}

		if count := operators(n); count > s.Max && !isAboutTypes(n) {
			p.Reportf(start(n), "condition has %d logical operators, max is %d", count, s.Max)
		}
	}, parts...)
}

func isPart(n ccsyntax.Node) bool { return slices.Contains(parts, n.Kind()) }

// operators returns the number of && and || in the condition n.
func operators(n ccsyntax.Node) int {
	count := 0

	n.Inspect(func(n ccsyntax.Node) bool {
		if cfunc.LogicalOp(n) != "" {
			count++
		}

		return isPart(n)
	})

	return count
}

// start returns the position of n without the parentheses around all of it: in C those of an if
// belong to the expression.
func start(n ccsyntax.Node) ccsyntax.Position {
	for n.Kind() == "parenthesized_expression" {
		for c := range n.Children() {
			if c.IsNamed() && c.Kind() != "comment" {
				n = c
				break
			}
		}
	}

	return n.Pos()
}

// isAboutTypes reports whether the compiler evaluates n to choose between types or overloads.
func isAboutTypes(n ccsyntax.Node) bool {
	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		switch p.Kind() {
		case "concept_definition", "requires_clause", "requires_expression", "template_argument_list":
			return true
		case "condition_clause":
			for c := range p.Parent().Children() {
				if c.Kind() == "constexpr" {
					return true
				}
			}
		case "compound_statement":
			return false
		}
	}

	return false
}
